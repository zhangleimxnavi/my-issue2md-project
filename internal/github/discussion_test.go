package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shurcooL/githubv4"
)

func TestFetchDiscussion(t *testing.T) {
	tests := []struct {
		name        string
		owner       string
		repo        string
		number      int
		handler     http.HandlerFunc
		want        *Discussion
		wantErr     bool
		skipGraphQL bool
	}{
		{
			name:   "discussion with nested replies",
			owner:  "golang",
			repo:   "go",
			number: 100,
			handler: func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, map[string]any{
					"data": map[string]any{
						"repository": map[string]any{
							"discussion": map[string]any{
								"title":     "How to handle errors?",
								"url":       "https://github.com/golang/go/discussions/100",
								"author":    map[string]any{"login": "learner"},
								"createdAt": "2025-04-01T09:00:00Z",
								"body":      "What is the best approach?",
								"answer":    map[string]any{"id": "ANSWER_ID"},
								"category":  map[string]any{"name": "Q&A"},
								"comments": map[string]any{
									"pageInfo": map[string]any{"hasNextPage": false},
									"nodes": []any{
										map[string]any{
											"author":    map[string]any{"login": "expert"},
											"createdAt": "2025-04-01T09:30:00Z",
											"body":      "Use fmt.Errorf with %w",
											"isAnswer":  false,
											"reactions": map[string]any{
												"groups": []any{
													map[string]any{"content": "THUMBS_UP", "users": map[string]any{"totalCount": 10}},
												},
											},
											"replies": map[string]any{
												"pageInfo": map[string]any{"hasNextPage": false},
												"nodes": []any{
													map[string]any{
														"author":    map[string]any{"login": "expert"},
														"createdAt": "2025-04-01T10:00:00Z",
														"body":      "Also consider custom error types.",
														"isAnswer":  false,
														"reactions": map[string]any{"groups": []any{}},
														"replies":   map[string]any{"nodes": []any{}},
													},
												},
											},
										},
										map[string]any{
											"author":    map[string]any{"login": "maintainer"},
											"createdAt": "2025-04-01T11:00:00Z",
											"body":      "The canonical way is errors.Is and errors.As.",
											"isAnswer":  true,
											"reactions": map[string]any{
												"groups": []any{
													map[string]any{"content": "HOORAY", "users": map[string]any{"totalCount": 15}},
												},
											},
											"replies": map[string]any{
												"pageInfo": map[string]any{"hasNextPage": false},
												"nodes":    []any{},
											},
										},
									},
								},
							},
						},
					},
				})
			},
			want: &Discussion{
				Title:     "How to handle errors?",
				URL:       "https://github.com/golang/go/discussions/100",
				Author:    User{Login: "learner"},
				CreatedAt: time.Date(2025, 4, 1, 9, 0, 0, 0, time.UTC),
				Status:    StatusAnswered,
				Category:  "Q&A",
				Body:      "What is the best approach?",
				Replies: []DiscussionReply{
					{
						Author: User{Login: "expert"}, CreatedAt: time.Date(2025, 4, 1, 9, 30, 0, 0, time.UTC),
						Body: "Use fmt.Errorf with %w", IsAnswer: false,
						Reactions: []ReactionGroup{{Content: "THUMBS_UP", Count: 10}},
						Replies: []DiscussionReply{
							{Author: User{Login: "expert"}, CreatedAt: time.Date(2025, 4, 1, 10, 0, 0, 0, time.UTC), Body: "Also consider custom error types."},
						},
					},
					{
						Author: User{Login: "maintainer"}, CreatedAt: time.Date(2025, 4, 1, 11, 0, 0, 0, time.UTC),
						Body: "The canonical way is errors.Is and errors.As.", IsAnswer: true,
						Reactions: []ReactionGroup{{Content: "HOORAY", Count: 15}},
					},
				},
			},
		},
		{
			name:   "discussion with empty replies",
			owner:  "owner",
			repo:   "repo",
			number: 1,
			handler: func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, map[string]any{
					"data": map[string]any{
						"repository": map[string]any{
							"discussion": map[string]any{
								"title":     "empty discussion",
								"url":       "https://github.com/owner/repo/discussions/1",
								"author":    map[string]any{"login": "u"},
								"createdAt": "2025-01-01T00:00:00Z",
								"body":      "body",
								"answer":    nil,
								"category":  map[string]any{"name": "General"},
								"comments": map[string]any{
									"pageInfo": map[string]any{"hasNextPage": false},
									"nodes":    []any{},
								},
							},
						},
					},
				})
			},
			want: &Discussion{
				Title:     "empty discussion",
				URL:       "https://github.com/owner/repo/discussions/1",
				Author:    User{Login: "u"},
				CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				Status:    StatusOpen,
				Category:  "General",
				Body:      "body",
				Replies:   []DiscussionReply{},
			},
		},
		{
			name:   "graphql returns null discussion",
			owner:  "owner",
			repo:   "repo",
			number: 999,
			handler: func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, map[string]any{
					"data": map[string]any{
						"repository": map[string]any{
							"discussion": nil,
						},
					},
				})
			},
			wantErr: true,
		},
		{
			name:        "no token returns error",
			skipGraphQL: true,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipGraphQL {
				client := &Client{graphqlClient: nil}
				_, err := client.FetchDiscussion(context.Background(), "owner", "repo", 1)
				if err == nil {
					t.Error("expected error for nil graphql client")
				}
				return
			}

			server := httptest.NewServer(tt.handler)
			defer server.Close()

			graphqlClient := githubv4.NewEnterpriseClient(serverURL(server), server.Client())

			client := &Client{
				graphqlClient: graphqlClient,
			}

			got, err := client.FetchDiscussion(context.Background(), tt.owner, tt.repo, tt.number)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertDiscussionEqual(t, tt.want, got)
		})
	}
}

// serverURL returns the test server URL as a graphql endpoint.
func serverURL(server *httptest.Server) string {
	return server.URL
}

func assertDiscussionEqual(t *testing.T, want, got *Discussion) {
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
	if got.Category != want.Category {
		t.Errorf("Category = %q, want %q", got.Category, want.Category)
	}
	if got.Body != want.Body {
		t.Errorf("Body = %q, want %q", got.Body, want.Body)
	}
	if len(got.Replies) != len(want.Replies) {
		t.Fatalf("Replies length = %d, want %d", len(got.Replies), len(want.Replies))
	}
	for i, r := range got.Replies {
		wantR := want.Replies[i]
		if r.Author.Login != wantR.Author.Login {
			t.Errorf("Replies[%d].Author = %q, want %q", i, r.Author.Login, wantR.Author.Login)
		}
		if r.Body != wantR.Body {
			t.Errorf("Replies[%d].Body = %q, want %q", i, r.Body, wantR.Body)
		}
		if r.IsAnswer != wantR.IsAnswer {
			t.Errorf("Replies[%d].IsAnswer = %v, want %v", i, r.IsAnswer, wantR.IsAnswer)
		}
		if len(r.Replies) != len(wantR.Replies) {
			t.Errorf("Replies[%d].Replies length = %d, want %d", i, len(r.Replies), len(wantR.Replies))
		}
		if len(r.Reactions) != len(wantR.Reactions) {
			t.Errorf("Replies[%d].Reactions length = %d, want %d", i, len(r.Reactions), len(wantR.Reactions))
		}
	}
}
