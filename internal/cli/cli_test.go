package cli

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangleimxnavi/issue2md/internal/github"
	githubapi "github.com/google/go-github/v69/github"
)

// stubFetcher implements github.Fetcher for testing.
type stubFetcher struct {
	issue      *github.Issue
	pr         *github.PullRequest
	discussion *github.Discussion
	err        error
}

func (f *stubFetcher) FetchIssue(ctx context.Context, owner, repo string, number int) (*github.Issue, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.issue, nil
}

func (f *stubFetcher) FetchPullRequest(ctx context.Context, owner, repo string, number int) (*github.PullRequest, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.pr, nil
}

func (f *stubFetcher) FetchDiscussion(ctx context.Context, owner, repo string, number int) (*github.Discussion, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.discussion, nil
}

func TestRunWithFetcher(t *testing.T) {
	baseTime := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)

	issue := &github.Issue{
		Title:     "test issue",
		URL:       "https://github.com/owner/repo/issues/1",
		Author:    github.User{Login: "dev"},
		CreatedAt: baseTime,
		Status:    github.StatusOpen,
		Labels:    []string{"bug"},
		Body:      "issue body content",
		Comments:  []github.Comment{},
	}

	pr := &github.PullRequest{
		Title:          "test pr",
		URL:            "https://github.com/owner/repo/pull/10",
		Author:         github.User{Login: "dev"},
		CreatedAt:      baseTime,
		Status:         github.StatusOpen,
		Labels:         []string{"enhancement"},
		Body:           "pr description",
		ReviewComments: []github.Comment{},
	}

	discussion := &github.Discussion{
		Title:     "How to handle errors?",
		URL:       "https://github.com/owner/repo/discussions/5",
		Author:    github.User{Login: "dev"},
		CreatedAt: baseTime,
		Status:    github.StatusOpen,
		Category:  "Q&A",
		Body:      "discussion body",
		Replies:   []github.DiscussionReply{},
	}

	tmpDir := t.TempDir()

	tests := []struct {
		name           string
		args           []string
		fetcher        github.Fetcher
		wantCode       int
		wantContain    []string
		wantErrContain []string
		checkFile      string // if set, verify this file instead of stdout
	}{
		{
			name:     "issue url produces markdown to stdout",
			args:     []string{"https://github.com/owner/repo/issues/1"},
			fetcher:  &stubFetcher{issue: issue},
			wantCode: 0,
			wantContain: []string{
				"type: issue",
				"# test issue",
				"issue body content",
			},
		},
		{
			name:     "pull request url produces markdown to stdout",
			args:     []string{"https://github.com/owner/repo/pull/10"},
			fetcher:  &stubFetcher{pr: pr},
			wantCode: 0,
			wantContain: []string{
				"type: pull_request",
				"# test pr",
				"pr description",
			},
		},
		{
			name:     "discussion url produces markdown to stdout",
			args:     []string{"https://github.com/owner/repo/discussions/5"},
			fetcher:  &stubFetcher{discussion: discussion},
			wantCode: 0,
			wantContain: []string{
				"type: discussion",
				"category: Q&A",
				"# How to handle errors?",
				"discussion body",
			},
		},
		{
			name:           "invalid url returns exit 1",
			args:           []string{"https://example.com/not-github"},
			fetcher:        &stubFetcher{},
			wantCode:       1,
			wantErrContain: []string{"invalid GitHub URL"},
		},
		{
			name:      "output file writes to file",
			args:      []string{"https://github.com/owner/repo/issues/1", filepath.Join(tmpDir, "output.md")},
			fetcher:   &stubFetcher{issue: issue},
			wantCode:  0,
			checkFile: filepath.Join(tmpDir, "output.md"),
			wantContain: []string{
				"type: issue",
				"# test issue",
			},
		},
		{
			name:           "non-existent output directory returns exit 1",
			args:           []string{"https://github.com/owner/repo/issues/1", filepath.Join(tmpDir, "no-such-dir", "output.md")},
			fetcher:        &stubFetcher{issue: issue},
			wantCode:       1,
			wantErrContain: []string{"cannot write to"},
		},
		{
			name: "api 404 returns exit 1 with friendly message",
			args: []string{"https://github.com/owner/repo/issues/999"},
			fetcher: &stubFetcher{
				err: &githubapi.ErrorResponse{
					Response: &http.Response{StatusCode: http.StatusNotFound},
					Message:  "Not Found",
				},
			},
			wantCode:       1,
			wantErrContain: []string{"not found"},
		},
		{
			name: "api 403 rate limit returns exit 3",
			args: []string{"https://github.com/owner/repo/issues/1"},
			fetcher: &stubFetcher{
				err: &githubapi.ErrorResponse{
					Response: &http.Response{StatusCode: http.StatusForbidden},
					Message:  "API rate limit exceeded",
				},
			},
			wantCode:       3,
			wantErrContain: []string{"rate limit"},
		},
		{
			name:           "no args returns exit 1",
			args:           []string{},
			fetcher:        &stubFetcher{},
			wantCode:       1,
			wantErrContain: []string{"Error"},
		},
		{
			name:     "enable-reactions flag passed through",
			args:     []string{"--enable-reactions", "https://github.com/owner/repo/issues/1"},
			fetcher:  &stubFetcher{issue: issue},
			wantCode: 0,
			wantContain: []string{
				"type: issue",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := RunWithFetcher(tt.args, tt.fetcher, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d\nstdout: %s\nstderr: %s", code, tt.wantCode, stdout.String(), stderr.String())
			}

			output := stdout.String()
			if tt.checkFile != "" {
				data, err := os.ReadFile(tt.checkFile)
				if err != nil {
					t.Fatalf("read output file: %v", err)
				}
				output = string(data)
			}

			for _, want := range tt.wantContain {
				if !strings.Contains(output, want) {
					t.Errorf("output missing %q\nGot:\n%s", want, output)
				}
			}

			errOutput := stderr.String()
			for _, want := range tt.wantErrContain {
				if !strings.Contains(errOutput, want) {
					t.Errorf("stderr missing %q\nGot:\n%s", want, errOutput)
				}
			}
		})
	}
}
