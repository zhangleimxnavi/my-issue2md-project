package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	githubapi "github.com/google/go-github/v69/github"
)

func TestFetchIssue(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		repo    string
		number  int
		handler http.HandlerFunc
		want    *Issue
		wantErr bool
	}{
		{
			name:   "open issue with comments",
			owner:  "golang",
			repo:   "go",
			number: 12345,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/golang/go/issues/12345":
					writeJSON(w, map[string]any{
						"title":      "test issue",
						"html_url":   "https://github.com/golang/go/issues/12345",
						"state":      "open",
						"user":       map[string]any{"login": "gopher"},
						"created_at": "2025-03-15T10:30:00Z",
						"body":       "issue body content",
						"labels": []any{
							map[string]any{"name": "bug"},
							map[string]any{"name": "help wanted"},
						},
					})
				case "/repos/golang/go/issues/12345/comments":
					writeJSON(w, []any{
						map[string]any{
							"user":       map[string]any{"login": "reviewer"},
							"created_at": "2025-03-15T11:00:00Z",
							"body":       "first comment",
						},
						map[string]any{
							"user":       map[string]any{"login": "contributor"},
							"created_at": "2025-03-16T09:00:00Z",
							"body":       "second comment",
						},
					})
				}
			},
			want: &Issue{
				Title:     "test issue",
				URL:       "https://github.com/golang/go/issues/12345",
				Author:    User{Login: "gopher"},
				CreatedAt: time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
				Status:    StatusOpen,
				Labels:    []string{"bug", "help wanted"},
				Body:      "issue body content",
				Comments: []Comment{
					{Author: User{Login: "reviewer"}, CreatedAt: time.Date(2025, 3, 15, 11, 0, 0, 0, time.UTC), Body: "first comment"},
					{Author: User{Login: "contributor"}, CreatedAt: time.Date(2025, 3, 16, 9, 0, 0, 0, time.UTC), Body: "second comment"},
				},
			},
		},
		{
			name:   "closed issue",
			owner:  "owner",
			repo:   "repo",
			number: 1,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/issues/1":
					writeJSON(w, map[string]any{
						"title":      "closed issue",
						"html_url":   "https://github.com/owner/repo/issues/1",
						"state":      "closed",
						"user":       map[string]any{"login": "dev"},
						"created_at": "2025-01-01T00:00:00Z",
						"body":       "body",
						"labels":     []any{},
					})
				case "/repos/owner/repo/issues/1/comments":
					writeJSON(w, []any{})
				}
			},
			want: &Issue{
				Title:     "closed issue",
				URL:       "https://github.com/owner/repo/issues/1",
				Author:    User{Login: "dev"},
				CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				Status:    StatusClosed,
				Labels:    []string{},
				Body:      "body",
				Comments:  []Comment{},
			},
		},
		{
			name:   "issue with no comments",
			owner:  "owner",
			repo:   "repo",
			number: 2,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/issues/2":
					writeJSON(w, map[string]any{
						"title":      "no comments",
						"html_url":   "https://github.com/owner/repo/issues/2",
						"state":      "open",
						"user":       map[string]any{"login": "u"},
						"created_at": "2025-01-01T00:00:00Z",
						"body":       "body",
						"labels":     []any{},
					})
				case "/repos/owner/repo/issues/2/comments":
					writeJSON(w, []any{})
				}
			},
			want: &Issue{
				Title:     "no comments",
				URL:       "https://github.com/owner/repo/issues/2",
				Author:    User{Login: "u"},
				CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				Status:    StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments:  []Comment{},
			},
		},
		{
			name:   "comment with deleted author",
			owner:  "owner",
			repo:   "repo",
			number: 3,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/issues/3":
					writeJSON(w, map[string]any{
						"title":      "issue",
						"html_url":   "https://github.com/owner/repo/issues/3",
						"state":      "open",
						"user":       map[string]any{"login": "u"},
						"created_at": "2025-01-01T00:00:00Z",
						"body":       "body",
						"labels":     []any{},
					})
				case "/repos/owner/repo/issues/3/comments":
					writeJSON(w, []any{
						map[string]any{
							"user":       nil,
							"created_at": "2025-01-02T00:00:00Z",
							"body":       "deleted user comment",
						},
					})
				}
			},
			want: &Issue{
				Title:     "issue",
				URL:       "https://github.com/owner/repo/issues/3",
				Author:    User{Login: "u"},
				CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				Status:    StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []Comment{
					{Author: User{Login: "[deleted]"}, CreatedAt: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC), Body: "deleted user comment"},
				},
			},
		},
		{
			name:   "paginated comments merged",
			owner:  "owner",
			repo:   "repo",
			number: 5,
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/owner/repo/issues/5":
					writeJSON(w, map[string]any{
						"title":      "paginated",
						"html_url":   "https://github.com/owner/repo/issues/5",
						"state":      "open",
						"user":       map[string]any{"login": "u"},
						"created_at": "2025-01-01T00:00:00Z",
						"body":       "body",
						"labels":     []any{},
					})
				case "/repos/owner/repo/issues/5/comments":
					page := r.URL.Query().Get("page")
					if page == "" || page == "1" {
						w.Header().Set("Link", `<http://127.0.0.1/repos/owner/repo/issues/5/comments?page=2>; rel="next"`)
						writeJSON(w, []any{
							map[string]any{
								"user":       map[string]any{"login": "a"},
								"created_at": "2025-01-01T01:00:00Z",
								"body":       "page 1 comment",
							},
						})
					} else {
						writeJSON(w, []any{
							map[string]any{
								"user":       map[string]any{"login": "b"},
								"created_at": "2025-01-01T02:00:00Z",
								"body":       "page 2 comment",
							},
						})
					}
				}
			},
			want: &Issue{
				Title:     "paginated",
				URL:       "https://github.com/owner/repo/issues/5",
				Author:    User{Login: "u"},
				CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				Status:    StatusOpen,
				Labels:    []string{},
				Body:      "body",
				Comments: []Comment{
					{Author: User{Login: "a"}, CreatedAt: time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC), Body: "page 1 comment"},
					{Author: User{Login: "b"}, CreatedAt: time.Date(2025, 1, 1, 2, 0, 0, 0, time.UTC), Body: "page 2 comment"},
				},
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
		{
			name:   "403 rate limited",
			owner:  "owner",
			repo:   "repo",
			number: 1,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				writeJSON(w, map[string]any{"message": "API rate limit exceeded"})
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

			got, err := client.FetchIssue(context.Background(), tt.owner, tt.repo, tt.number)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertIssueEqual(t, tt.want, got)
		})
	}
}

func assertIssueEqual(t *testing.T, want, got *Issue) {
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
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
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
	if len(got.Comments) != len(want.Comments) {
		t.Fatalf("Comments length = %d, want %d", len(got.Comments), len(want.Comments))
	}
	for i, c := range got.Comments {
		if c.Author.Login != want.Comments[i].Author.Login {
			t.Errorf("Comments[%d].Author = %q, want %q", i, c.Author.Login, want.Comments[i].Author.Login)
		}
		if c.Body != want.Comments[i].Body {
			t.Errorf("Comments[%d].Body = %q, want %q", i, c.Body, want.Comments[i].Body)
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
