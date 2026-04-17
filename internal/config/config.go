package config

import (
	"flag"
	"fmt"
	"os"
)

// Config holds all runtime configuration for the tool.
type Config struct {
	Token           string // GitHub Personal Access Token from GITHUB_TOKEN env var
	URL             string // Positional: GitHub Issue/PR/Discussion URL
	OutputFile      string // Positional: output file path (optional, defaults to stdout)
	EnableReactions bool   // Flag: --enable-reactions
	EnableUserLinks bool   // Flag: --enable-user-links
}

// Load parses command-line flags and positional arguments, and reads
// the GITHUB_TOKEN environment variable.
//
// The expected args format is: [flags] <url> [output_file]
func Load(args []string) (*Config, error) {
	fs := flag.NewFlagSet("issue2md", flag.ContinueOnError)

	enableReactions := fs.Bool("enable-reactions", false, "include Reactions statistics in output")
	enableUserLinks := fs.Bool("enable-user-links", false, "render usernames as links to GitHub profiles")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: issue2md [flags] <url> [output_file]\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("parse arguments: %w", err)
	}

	if fs.NArg() < 1 {
		return nil, fmt.Errorf("missing required argument: issue2md [flags] <url> [output_file]")
	}

	cfg := &Config{
		URL:             fs.Arg(0),
		Token:           os.Getenv("GITHUB_TOKEN"),
		EnableReactions: *enableReactions,
		EnableUserLinks: *enableUserLinks,
	}

	if fs.NArg() >= 2 {
		cfg.OutputFile = fs.Arg(1)
	}

	return cfg, nil
}
