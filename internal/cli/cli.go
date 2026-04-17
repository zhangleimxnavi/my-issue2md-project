package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"

	"github.com/zhangleimxnavi/issue2md/internal/config"
	"github.com/zhangleimxnavi/issue2md/internal/converter"
	"github.com/zhangleimxnavi/issue2md/internal/github"
	"github.com/zhangleimxnavi/issue2md/internal/parser"
)

// Exit codes.
const (
	ExitSuccess     = 0
	ExitError       = 1
	ExitNetwork     = 2
	ExitRateLimited = 3
)

// Run is the main CLI entry point.
func Run(args []string) int {
	client := github.NewClient(os.Getenv("GITHUB_TOKEN"))
	return RunWithFetcher(args, client, os.Stdout, os.Stderr)
}

// RunWithFetcher runs with an injected fetcher, primarily for testing.
func RunWithFetcher(args []string, fetcher github.Fetcher, stdout, stderr io.Writer) int {
	cfg, err := config.Load(args)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return ExitError
	}

	parsed, err := parser.Parse(cfg.URL)
	if err != nil {
		fmt.Fprintf(stderr, "Error: invalid GitHub URL %q. Please provide a valid URL like https://github.com/{owner}/{repo}/issues/{number}\n", cfg.URL)
		return ExitError
	}

	var w io.Writer = stdout
	if cfg.OutputFile != "" {
		f, err := os.Create(cfg.OutputFile)
		if err != nil {
			fmt.Fprintf(stderr, "Error: cannot write to %q: %v\n", cfg.OutputFile, err)
			return ExitError
		}
		defer f.Close()
		w = f
	}

	ctx := context.Background()
	opts := converter.Options{
		EnableReactions: cfg.EnableReactions,
		EnableUserLinks: cfg.EnableUserLinks,
	}

	switch parsed.Type {
	case github.ResourceIssue:
		issue, err := fetcher.FetchIssue(ctx, parsed.Owner, parsed.Repo, parsed.Number)
		if err != nil {
			return handleFetchError(err, stderr)
		}
		if err := converter.ConvertIssue(w, issue, opts); err != nil {
			fmt.Fprintf(stderr, "Error: %v\n", err)
			return ExitError
		}

	case github.ResourcePullRequest:
		pr, err := fetcher.FetchPullRequest(ctx, parsed.Owner, parsed.Repo, parsed.Number)
		if err != nil {
			return handleFetchError(err, stderr)
		}
		if err := converter.ConvertPullRequest(w, pr, opts); err != nil {
			fmt.Fprintf(stderr, "Error: %v\n", err)
			return ExitError
		}

	case github.ResourceDiscussion:
		disc, err := fetcher.FetchDiscussion(ctx, parsed.Owner, parsed.Repo, parsed.Number)
		if err != nil {
			return handleFetchError(err, stderr)
		}
		if err := converter.ConvertDiscussion(w, disc, opts); err != nil {
			fmt.Fprintf(stderr, "Error: %v\n", err)
			return ExitError
		}
	}

	return ExitSuccess
}

func handleFetchError(err error, stderr io.Writer) int {
	if github.IsRateLimitError(err) {
		fmt.Fprintf(stderr, "Error: GitHub API rate limit exceeded. Set GITHUB_TOKEN environment variable to increase the limit.\n")
		return ExitRateLimited
	}

	if github.IsNotFoundError(err) {
		fmt.Fprintf(stderr, "Error: resource not found. Please check the URL is correct and the repository is public.\n")
		return ExitError
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		fmt.Fprintf(stderr, "Error: network error. Please check your internet connection.\n")
		return ExitNetwork
	}

	fmt.Fprintf(stderr, "Error: %v\n", err)
	return ExitError
}
