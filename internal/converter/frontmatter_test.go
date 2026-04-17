package converter

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteFrontmatter(t *testing.T) {
	tests := []struct {
		name        string
		data        map[string]any
		wantContain []string
		wantNotContain []string
	}{
		{
			name: "issue frontmatter",
			data: map[string]any{
				"title":      `net/http: consider adding Client.Timeout`,
				"url":        "https://github.com/golang/go/issues/12345",
				"author":     "gopher-dev",
				"created_at": "2025-03-15T10:30:00Z",
				"status":     "closed",
				"type":       "issue",
				"labels":     []string{"proposal", "NeedsDecision"},
			},
			wantContain: []string{
				"---\n",
				"title:",
				"net/http: consider adding Client.Timeout",
				"url: https://github.com/golang/go/issues/12345",
				"author: gopher-dev",
				"created_at: 2025-03-15T10:30:00Z",
				"status: closed",
				"type: issue",
				"  - proposal",
				"  - NeedsDecision",
				"---\n",
			},
		},
		{
			name: "pull request frontmatter",
			data: map[string]any{
				"title":      "add Client.Timeout support",
				"url":        "https://github.com/golang/go/pull/12346",
				"author":     "gopher-dev",
				"created_at": "2025-03-20T08:00:00Z",
				"status":     "merged",
				"type":       "pull_request",
				"labels":     []string{"release-soon"},
			},
			wantContain: []string{
				"type: pull_request",
				"status: merged",
			},
		},
		{
			name: "discussion frontmatter with category",
			data: map[string]any{
				"title":      "What is the best approach?",
				"url":        "https://github.com/golang/go/discussions/100",
				"author":     "learner-dev",
				"created_at": "2025-04-01T09:00:00Z",
				"status":     "answered",
				"type":       "discussion",
				"category":   "Q&A",
				"labels":     []string{},
			},
			wantContain: []string{
				"type: discussion",
				"category: Q&A",
				"status: answered",
			},
		},
		{
			name: "empty labels",
			data: map[string]any{
				"title":      "simple issue",
				"url":        "https://github.com/owner/repo/issues/1",
				"author":     "dev",
				"created_at": "2025-01-01T00:00:00Z",
				"status":     "open",
				"type":       "issue",
				"labels":     []string{},
			},
			wantContain: []string{
				"labels: []",
			},
		},
		{
			name: "no category field when empty",
			data: map[string]any{
				"title":      "issue",
				"url":        "https://github.com/owner/repo/issues/1",
				"author":     "dev",
				"created_at": "2025-01-01T00:00:00Z",
				"status":     "open",
				"type":       "issue",
				"labels":     []string{},
			},
			wantNotContain: []string{
				"category:",
			},
		},
		{
			name: "title with special characters is quoted",
			data: map[string]any{
				"title":      `What about "quotes" and: colons?`,
				"url":        "https://github.com/owner/repo/issues/1",
				"author":     "dev",
				"created_at": "2025-01-01T00:00:00Z",
				"status":     "open",
				"type":       "issue",
				"labels":     []string{},
			},
			wantContain: []string{
				`"What about \"quotes\" and: colons?"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := writeFrontmatter(&buf, tt.data); err != nil {
				t.Fatalf("writeFrontmatter error: %v", err)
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
