package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	githubapi "github.com/google/go-github/v69/github"
)

func TestFetchPullRequest(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		repo    string
		number  int
		handler http.HandlerFunc
		want    *PullRequest
		wantErr bool
	}{
		{
			name:   "open pr with review comments",
			owner:  "owner",
			repo:   "repo",
			number: 10,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/pulls/10":
					writeJSON(w, map[string]any{
						"title":      "test pr",
						"html_url":   "https://github.com/owner/repo/pull/10",
						"state":      "open",
						"user":       map[string]any{"login": "dev"},
						"created_at": "2025-03-20T08:00:00Z",
						"body":       "pr description",
						"merged":     false,
						"labels": []any{
							map[string]any{"name": "enhancement"},
						},
					})
				case "/repos/owner/repo/pulls/10/comments":
					writeJSON(w, []any{
						map[string]any{
							"user":       map[string]any{"login": "reviewer"},
							"created_at": "2025-03-20T10:00:00Z",
							"body":       "LGTM",
						},
					})
				}
			},
			want: &PullRequest{
				Title:     "test pr",
				URL:       "https://github.com/owner/repo/pull/10",
				Author:    User{Login: "dev"},
				CreatedAt: time.Date(2025, 3, 20, 8, 0, 0, 0, time.UTC),
				Status:    StatusOpen,
				Labels:    []string{"enhancement"},
				Body:      "pr description",
				ReviewComments: []Comment{
					{Author: User{Login: "reviewer"}, CreatedAt: time.Date(2025, 3, 20, 10, 0, 0, 0, time.UTC), Body: "LGTM"},
				},
			},
		},
		{
			name:   "merged pr",
			owner:  "owner",
			repo:   "repo",
			number: 20,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/pulls/20":
					writeJSON(w, map[string]any{
						"title":      "merged pr",
						"html_url":   "https://github.com/owner/repo/pull/20",
						"state":      "closed",
						"user":       map[string]any{"login": "dev"},
						"created_at": "2025-03-20T08:00:00Z",
						"body":       "body",
						"merged":     true,
						"merged_at":  "2025-03-21T00:00:00Z",
						"labels":     []any{},
					})
				case "/repos/owner/repo/pulls/20/comments":
					writeJSON(w, []any{})
				}
			},
			want: &PullRequest{
				Title:          "merged pr",
				URL:            "https://github.com/owner/repo/pull/20",
				Author:         User{Login: "dev"},
				CreatedAt:      time.Date(2025, 3, 20, 8, 0, 0, 0, time.UTC),
				Status:         StatusMerged,
				Labels:         []string{},
				Body:           "body",
				ReviewComments: []Comment{},
			},
		},
		{
			name:   "closed but not merged pr",
			owner:  "owner",
			repo:   "repo",
			number: 30,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/pulls/30":
					writeJSON(w, map[string]any{
						"title":      "closed pr",
						"html_url":   "https://github.com/owner/repo/pull/30",
						"state":      "closed",
						"user":       map[string]any{"login": "dev"},
						"created_at": "2025-03-20T08:00:00Z",
						"body":       "body",
						"merged":     false,
						"labels":     []any{},
					})
				case "/repos/owner/repo/pulls/30/comments":
					writeJSON(w, []any{})
				}
			},
			want: &PullRequest{
				Title:          "closed pr",
				URL:            "https://github.com/owner/repo/pull/30",
				Author:         User{Login: "dev"},
				CreatedAt:      time.Date(2025, 3, 20, 8, 0, 0, 0, time.UTC),
				Status:         StatusClosed,
				Labels:         []string{},
				Body:           "body",
				ReviewComments: []Comment{},
			},
		},
		{
			name:   "pr without review comments",
			owner:  "owner",
			repo:   "repo",
			number: 40,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/pulls/40":
					writeJSON(w, map[string]any{
						"title":      "no reviews",
						"html_url":   "https://github.com/owner/repo/pull/40",
						"state":      "open",
						"user":       map[string]any{"login": "dev"},
						"created_at": "2025-03-20T08:00:00Z",
						"body":       "body",
						"merged":     false,
						"labels":     []any{},
					})
				case "/repos/owner/repo/pulls/40/comments":
					writeJSON(w, []any{})
				}
			},
			want: &PullRequest{
				Title:          "no reviews",
				URL:            "https://github.com/owner/repo/pull/40",
				Author:         User{Login: "dev"},
				CreatedAt:      time.Date(2025, 3, 20, 8, 0, 0, 0, time.UTC),
				Status:         StatusOpen,
				Labels:         []string{},
				Body:           "body",
				ReviewComments: []Comment{},
			},
		},
		{
			name:   "404 not found",
			owner:  "owner",
			repo:   "repo",
			number: 999,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				writeJSON(w, map[string]any{"message": "Not Found"})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			client := &Client{
				restClient: githubapi.NewClient(nil),
			}
			client.restClient.BaseURL, _ = url.Parse(server.URL + "/")

			got, err := client.FetchPullRequest(context.Background(), tt.owner, tt.repo, tt.number)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertPREqual(t, tt.want, got)
		})
	}
}

func assertPREqual(t *testing.T, want, got *PullRequest) {
	t.Helper()
	if got.Title != want.Title {
		t.Errorf("Title = %q, want %q", got.Title, want.Title)
	}
	if got.URL != want.URL {
		t.Errorf("URL = %q, want %q", got.URL, want.URL)
	}
	if got.Author.Login != want.Author.Login {
		t.Errorf("Author.Login = %q, want %q", got.Author.Login, want.Author.Login)
	}
	if got.Status != want.Status {
		t.Errorf("Status = %q, want %q", got.Status, want.Status)
	}
	if got.Body != want.Body {
		t.Errorf("Body = %q, want %q", got.Body, want.Body)
	}
	if len(got.Labels) != len(want.Labels) {
		t.Fatalf("Labels length = %d, want %d", len(got.Labels), len(want.Labels))
	}
	for i, l := range got.Labels {
		if l != want.Labels[i] {
			t.Errorf("Labels[%d] = %q, want %q", i, l, want.Labels[i])
		}
	}
	if len(got.ReviewComments) != len(want.ReviewComments) {
		t.Fatalf("ReviewComments length = %d, want %d", len(got.ReviewComments), len(want.ReviewComments))
	}
	for i, c := range got.ReviewComments {
		if c.Author.Login != want.ReviewComments[i].Author.Login {
			t.Errorf("ReviewComments[%d].Author = %q, want %q", i, c.Author.Login, want.ReviewComments[i].Author.Login)
		}
		if c.Body != want.ReviewComments[i].Body {
			t.Errorf("ReviewComments[%d].Body = %q, want %q", i, c.Body, want.ReviewComments[i].Body)
		}
	}
}
