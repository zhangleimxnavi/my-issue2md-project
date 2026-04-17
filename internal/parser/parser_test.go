package parser

import (
	"testing"

	"github.com/zhangleimxnavi/issue2md/internal/github"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantOwner  string
		wantRepo   string
		wantType   github.ResourceType
		wantNumber int
		wantErr    bool
	}{
		{
			name:       "standard issue url",
			url:        "https://github.com/golang/go/issues/12345",
			wantOwner:  "golang",
			wantRepo:   "go",
			wantType:   github.ResourceIssue,
			wantNumber: 12345,
		},
		{
			name:       "standard pull request url",
			url:        "https://github.com/golang/go/pull/67890",
			wantOwner:  "golang",
			wantRepo:   "go",
			wantType:   github.ResourcePullRequest,
			wantNumber: 67890,
		},
		{
			name:       "standard discussion url",
			url:        "https://github.com/cli/cli/discussions/1234",
			wantOwner:  "cli",
			wantRepo:   "cli",
			wantType:   github.ResourceDiscussion,
			wantNumber: 1234,
		},
		{
			name:       "url with query parameters",
			url:        "https://github.com/owner/repo/issues/1?foo=bar",
			wantOwner:  "owner",
			wantRepo:   "repo",
			wantType:   github.ResourceIssue,
			wantNumber: 1,
		},
		{
			name:       "url with trailing slash",
			url:        "https://github.com/owner/repo/issues/42/",
			wantOwner:  "owner",
			wantRepo:   "repo",
			wantType:   github.ResourceIssue,
			wantNumber: 42,
		},
		{
			name:    "non github domain",
			url:     "https://example.com/not-github",
			wantErr: true,
		},
		{
			name:    "missing number",
			url:     "https://github.com/golang/go",
			wantErr: true,
		},
		{
			name:    "missing number with type path",
			url:     "https://github.com/golang/go/issues",
			wantErr: true,
		},
		{
			name:    "invalid url",
			url:     "://not-a-valid-url",
			wantErr: true,
		},
		{
			name:    "unsupported resource type",
			url:     "https://github.com/owner/repo/releases/1",
			wantErr: true,
		},
		{
			name:    "non-numeric number",
			url:     "https://github.com/owner/repo/issues/abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.url)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Parse(%q) expected error, got nil", tt.url)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tt.url, err)
			}
			if got.Owner != tt.wantOwner {
				t.Errorf("Owner = %q, want %q", got.Owner, tt.wantOwner)
			}
			if got.Repo != tt.wantRepo {
				t.Errorf("Repo = %q, want %q", got.Repo, tt.wantRepo)
			}
			if got.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", got.Type, tt.wantType)
			}
			if got.Number != tt.wantNumber {
				t.Errorf("Number = %d, want %d", got.Number, tt.wantNumber)
			}
		})
	}
}
