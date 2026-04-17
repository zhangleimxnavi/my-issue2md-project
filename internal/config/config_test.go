package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Save and restore GITHUB_TOKEN
	origToken := os.Getenv("GITHUB_TOKEN")
	t.Cleanup(func() {
		os.Setenv("GITHUB_TOKEN", origToken)
	})

	tests := []struct {
		name              string
		envToken          string
		args              []string
		wantURL           string
		wantOutputFile    string
		wantToken         string
		wantReactions     bool
		wantUserLinks     bool
		wantErr           bool
	}{
		{
			name:     "url only",
			args:     []string{"https://github.com/owner/repo/issues/1"},
			wantURL:  "https://github.com/owner/repo/issues/1",
		},
		{
			name:           "url with output file",
			args:           []string{"https://github.com/owner/repo/issues/1", "output.md"},
			wantURL:        "https://github.com/owner/repo/issues/1",
			wantOutputFile: "output.md",
		},
		{
			name:          "enable reactions flag",
			args:          []string{"--enable-reactions", "https://github.com/owner/repo/issues/1"},
			wantURL:       "https://github.com/owner/repo/issues/1",
			wantReactions: true,
		},
		{
			name:          "enable user links flag",
			args:          []string{"--enable-user-links", "https://github.com/owner/repo/issues/1"},
			wantURL:       "https://github.com/owner/repo/issues/1",
			wantUserLinks: true,
		},
		{
			name:          "all flags combined",
			args:          []string{"--enable-reactions", "--enable-user-links", "https://github.com/owner/repo/issues/1", "out.md"},
			wantURL:       "https://github.com/owner/repo/issues/1",
			wantOutputFile: "out.md",
			wantReactions: true,
			wantUserLinks: true,
		},
		{
			name:     "reads token from env",
			envToken: "ghp_test123",
			args:     []string{"https://github.com/owner/repo/issues/1"},
			wantURL:  "https://github.com/owner/repo/issues/1",
			wantToken: "ghp_test123",
		},
		{
			name:    "no args returns error",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "only flags no url returns error",
			args:    []string{"--enable-reactions"},
			wantErr: true,
		},
		{
			name:    "help flag returns error",
			args:    []string{"--help"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("GITHUB_TOKEN", tt.envToken)

			cfg, err := Load(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Error("Load() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if cfg.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", cfg.URL, tt.wantURL)
			}
			if cfg.OutputFile != tt.wantOutputFile {
				t.Errorf("OutputFile = %q, want %q", cfg.OutputFile, tt.wantOutputFile)
			}
			if cfg.Token != tt.wantToken {
				t.Errorf("Token = %q, want %q", cfg.Token, tt.wantToken)
			}
			if cfg.EnableReactions != tt.wantReactions {
				t.Errorf("EnableReactions = %v, want %v", cfg.EnableReactions, tt.wantReactions)
			}
			if cfg.EnableUserLinks != tt.wantUserLinks {
				t.Errorf("EnableUserLinks = %v, want %v", cfg.EnableUserLinks, tt.wantUserLinks)
			}
		})
	}
}
