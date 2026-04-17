package converter

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/zhangleimxnavi/issue2md/internal/github"
)

// ----- ConvertIssue tests (T3.3) -----

func TestConvertIssue(t *testing.T) {
	baseTime := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)

	tests := []struct {
		name          string
		issue         *github.Issue
		opts          Options
		wantContain   []string
		wantNotContain []string
	}{
		{
			name: "standard open issue with comments",
			issue: &github.Issue{
				Title:     "test issue",
				URL:       "https://github.com/owner/repo/issues/1",
				Author:    github.User{Login: "gopher"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{"bug"},
				Body:      "issue body content",
				Comments: []github.Comment{
					{Author: github.User{Login: "reviewer"}, CreatedAt: baseTime.Add(time.Hour), Body: "first comment"},
					{Author: github.User{Login: "contributor"}, CreatedAt: baseTime.Add(2 * time.Hour), Body: "second comment"},
				},
			},
			opts: Options{},
			wantContain: []string{
				"type: issue",
				"status: open",
				"# test issue",
				"**Posted by gopher on 2025-03-15**",
				"issue body content",
				"## Comments",
				"### Comment by reviewer",
				"first comment",
				"### Comment by contributor",
				"second comment",
			},
		},
		{
			name: "closed issue",
			issue: &github.Issue{
				Title:     "closed issue",
				URL:       "https://github.com/owner/repo/issues/2",
				Author:    github.User{Login: "dev"},
				CreatedAt: baseTime,
				Status:    github.StatusClosed,
				Labels:    []string{},
				Body:      "body",
				Comments:  []github.Comment{},
			},
			opts: Options{},
			wantContain: []string{
				"status: closed",
			},
		},
		{
			name: "issue without comments has no comments section",
			issue: &github.Issue{
				Title:     "no comments",
				URL:       "https://github.com/owner/repo/issues/3",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments:  []github.Comment{},
			},
			opts:          Options{},
			wantNotContain: []string{"## Comments"},
		},
		{
			name: "deleted comment author shows brackets",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/4",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []github.Comment{
					{Author: github.User{Login: "[deleted]"}, CreatedAt: baseTime, Body: "deleted comment"},
				},
			},
			opts: Options{},
			wantContain: []string{
				"Comment by [deleted]",
			},
		},
		{
			name: "edited comment shows edited marker",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/5",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []github.Comment{
					{Author: github.User{Login: "v"}, CreatedAt: baseTime, Body: "edited comment", Edited: true},
				},
			},
			opts: Options{},
			wantContain: []string{
				"*(edited)*",
			},
		},
		{
			name: "hidden comment shows hidden marker",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/6",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []github.Comment{
					{Author: github.User{Login: "v"}, CreatedAt: baseTime, Body: "hidden comment", Hidden: true},
				},
			},
			opts: Options{},
			wantContain: []string{
				"*(hidden)*",
			},
		},
		{
			name: "reactions enabled shows reactions",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/7",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []github.Comment{
					{
						Author:    github.User{Login: "v"},
						CreatedAt: baseTime,
						Body:      "comment",
						Reactions: []github.ReactionGroup{
							{Content: "THUMBS_UP", Count: 3},
							{Content: "HEART", Count: 1},
						},
					},
				},
			},
			opts: Options{EnableReactions: true},
			wantContain: []string{
				"\U0001F44D x3 | \u2764\uFE0F x1",
			},
		},
		{
			name: "reactions disabled hides reactions",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/8",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []github.Comment{
					{
						Author:    github.User{Login: "v"},
						CreatedAt: baseTime,
						Body:      "comment",
						Reactions: []github.ReactionGroup{
							{Content: "THUMBS_UP", Count: 3},
						},
					},
				},
			},
			opts:          Options{EnableReactions: false},
			wantNotContain: []string{"\U0001F44D x3"},
		},
		{
			name: "user links enabled renders markdown links",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/9",
				Author:    github.User{Login: "gopher"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []github.Comment{
					{Author: github.User{Login: "reviewer"}, CreatedAt: baseTime, Body: "comment"},
				},
			},
			opts: Options{EnableUserLinks: true},
			wantContain: []string{
				"**Posted by [gopher](https://github.com/gopher)",
				"Comment by [reviewer](https://github.com/reviewer)",
			},
		},
		{
			name: "user links disabled renders plain text",
			issue: &github.Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/10",
				Author:    github.User{Login: "gopher"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments:  []github.Comment{},
			},
			opts:          Options{EnableUserLinks: false},
			wantNotContain: []string{"[gopher](https://github.com/gopher)"},
			wantContain: []string{
				"**Posted by gopher",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := ConvertIssue(&buf, tt.issue, tt.opts); err != nil {
				t.Fatalf("ConvertIssue error: %v", err)
			}
			got := buf.String()

			for _, want := range tt.wantContain {
				if !strings.Contains(got, want) {
					t.Errorf("output missing %q\nGot:\n%s", want, got)
				}
			}
			for _, notWant := range tt.wantNotContain {
				if strings.Contains(got, notWant) {
					t.Errorf("output should not contain %q\nGot:\n%s", notWant, got)
				}
			}
		})
	}
}

// ----- ConvertPullRequest tests (T3.5) -----

func TestConvertPullRequest(t *testing.T) {
	baseTime := time.Date(2025, 3, 20, 8, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		pr             *github.PullRequest
		opts           Options
		wantContain    []string
		wantNotContain []string
	}{
		{
			name: "open pr with review comments",
			pr: &github.PullRequest{
				Title:          "test pr",
				URL:            "https://github.com/owner/repo/pull/10",
				Author:         github.User{Login: "dev"},
				CreatedAt:      baseTime,
				Status:         github.StatusOpen,
				Labels:         []string{"enhancement"},
				Body:           "pr description",
				ReviewComments: []github.Comment{
					{Author: github.User{Login: "reviewer"}, CreatedAt: baseTime.Add(time.Hour), Body: "LGTM"},
				},
			},
			opts: Options{},
			wantContain: []string{
				"type: pull_request",
				"status: open",
				"# test pr",
				"## Review Comments",
				"### Comment by reviewer",
				"LGTM",
			},
		},
		{
			name: "merged pr",
			pr: &github.PullRequest{
				Title:          "merged pr",
				URL:            "https://github.com/owner/repo/pull/20",
				Author:         github.User{Login: "dev"},
				CreatedAt:      baseTime,
				Status:         github.StatusMerged,
				Labels:         []string{},
				Body:           "body",
				ReviewComments: []github.Comment{},
			},
			opts: Options{},
			wantContain: []string{
				"status: merged",
			},
		},
		{
			name: "pr without review comments",
			pr: &github.PullRequest{
				Title:          "no reviews",
				URL:            "https://github.com/owner/repo/pull/30",
				Author:         github.User{Login: "dev"},
				CreatedAt:      baseTime,
				Status:         github.StatusOpen,
				Labels:         []string{},
				Body:           "body",
				ReviewComments: []github.Comment{},
			},
			opts:          Options{},
			wantNotContain: []string{"## Review Comments"},
		},
		{
			name: "pr with reactions and user links",
			pr: &github.PullRequest{
				Title:     "pr",
				URL:       "https://github.com/owner/repo/pull/40",
				Author:    github.User{Login: "dev"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Labels:    []string{},
				Body:      "body",
				ReviewComments: []github.Comment{
					{
						Author:    github.User{Login: "reviewer"},
						CreatedAt: baseTime,
						Body:      "nice",
						Reactions: []github.ReactionGroup{{Content: "HOORAY", Count: 5}},
					},
				},
			},
			opts: Options{EnableReactions: true, EnableUserLinks: true},
			wantContain: []string{
				"\U0001F389 x5",
				"[reviewer](https://github.com/reviewer)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := ConvertPullRequest(&buf, tt.pr, tt.opts); err != nil {
				t.Fatalf("ConvertPullRequest error: %v", err)
			}
			got := buf.String()

			for _, want := range tt.wantContain {
				if !strings.Contains(got, want) {
					t.Errorf("output missing %q\nGot:\n%s", want, got)
				}
			}
			for _, notWant := range tt.wantNotContain {
				if strings.Contains(got, notWant) {
					t.Errorf("output should not contain %q\nGot:\n%s", notWant, got)
				}
			}
		})
	}
}

// ----- ConvertDiscussion tests (T3.7) -----

func TestConvertDiscussion(t *testing.T) {
	baseTime := time.Date(2025, 4, 1, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		discussion     *github.Discussion
		opts           Options
		wantContain    []string
		wantNotContain []string
	}{
		{
			name: "discussion with nested replies",
			discussion: &github.Discussion{
				Title:     "How to handle errors?",
				URL:       "https://github.com/golang/go/discussions/100",
				Author:    github.User{Login: "learner"},
				CreatedAt: baseTime,
				Status:    github.StatusAnswered,
				Category:  "Q&A",
				Body:      "What is the best approach?",
				Replies: []github.DiscussionReply{
					{
						Author:    github.User{Login: "expert"},
						CreatedAt: baseTime.Add(30 * time.Minute),
						Body:      "Use fmt.Errorf with %w",
						Replies: []github.DiscussionReply{
							{
								Author:    github.User{Login: "expert"},
								CreatedAt: baseTime.Add(time.Hour),
								Body:      "Also consider custom error types.",
							},
						},
					},
					{
						Author:    github.User{Login: "maintainer"},
						CreatedAt: baseTime.Add(2 * time.Hour),
						Body:      "The canonical way is errors.Is and errors.As.",
						IsAnswer:  true,
					},
				},
			},
			opts: Options{},
			wantContain: []string{
				"type: discussion",
				"category: Q&A",
				"status: answered",
				"## Replies",
				"### Comment by expert",
				"Use fmt.Errorf with %w",
				"> **expert** replied:",
				"> Also consider custom error types.",
				"### [Answer] Comment by maintainer",
				"The canonical way is errors.Is and errors.As.",
			},
		},
		{
			name: "discussion with empty replies",
			discussion: &github.Discussion{
				Title:     "empty discussion",
				URL:       "https://github.com/owner/repo/discussions/1",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Category:  "General",
				Body:      "body",
				Replies:   []github.DiscussionReply{},
			},
			opts:          Options{},
			wantNotContain: []string{"## Replies"},
		},
		{
			name: "discussion with reactions and user links",
			discussion: &github.Discussion{
				Title:     "discussion",
				URL:       "https://github.com/owner/repo/discussions/2",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Category:  "General",
				Body:      "body",
				Replies: []github.DiscussionReply{
					{
						Author:    github.User{Login: "expert"},
						CreatedAt: baseTime,
						Body:      "answer",
						Reactions: []github.ReactionGroup{{Content: "THUMBS_UP", Count: 10}},
						Replies: []github.DiscussionReply{
							{
								Author:    github.User{Login: "novice"},
								CreatedAt: baseTime,
								Body:      "thanks!",
								Reactions: []github.ReactionGroup{{Content: "HEART", Count: 2}},
							},
						},
					},
				},
			},
			opts: Options{EnableReactions: true, EnableUserLinks: true},
			wantContain: []string{
				"\U0001F44D x10",
				"> \u2764\uFE0F x2",
				"[expert](https://github.com/expert)",
				"[novice](https://github.com/novice)",
			},
		},
		{
			name: "discussion with category in frontmatter",
			discussion: &github.Discussion{
				Title:     "discussion",
				URL:       "https://github.com/owner/repo/discussions/3",
				Author:    github.User{Login: "u"},
				CreatedAt: baseTime,
				Status:    github.StatusOpen,
				Category:  "Q&A",
				Body:      "body",
				Replies:   []github.DiscussionReply{},
			},
			opts: Options{},
			wantContain: []string{
				"category: Q&A",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := ConvertDiscussion(&buf, tt.discussion, tt.opts); err != nil {
				t.Fatalf("ConvertDiscussion error: %v", err)
			}
			got := buf.String()

			for _, want := range tt.wantContain {
				if !strings.Contains(got, want) {
					t.Errorf("output missing %q\nGot:\n%s", want, got)
				}
			}
			for _, notWant := range tt.wantNotContain {
				if strings.Contains(got, notWant) {
					t.Errorf("output should not contain %q\nGot:\n%s", notWant, got)
				}
			}
		})
	}
}
