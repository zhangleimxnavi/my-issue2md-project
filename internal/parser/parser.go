package parser

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/zhangleimxnavi/issue2md/internal/github"
)

// ParsedURL holds the structured result of parsing a GitHub URL.
type ParsedURL struct {
	Owner  string
	Repo   string
	Type   github.ResourceType
	Number int
}

// Parse parses a GitHub URL and returns its structured components.
//
// Supported formats:
//   - https://github.com/{owner}/{repo}/issues/{number}
//   - https://github.com/{owner}/{repo}/pull/{number}
//   - https://github.com/{owner}/{repo}/discussions/{number}
func Parse(rawURL string) (ParsedURL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ParsedURL{}, fmt.Errorf("parse url %q: %w", rawURL, err)
	}

	if u.Host != "github.com" {
		return ParsedURL{}, fmt.Errorf("unsupported url %q: expected github.com host", rawURL)
	}

	path := strings.TrimSuffix(u.Path, "/")
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")

	// Expected: {owner}/{repo}/{type}/{number}
	if len(parts) < 4 {
		return ParsedURL{}, fmt.Errorf("unsupported url %q: expected format github.com/{owner}/{repo}/{type}/{number}", rawURL)
	}

	owner := parts[0]
	repo := parts[1]
	typeStr := parts[2]
	numberStr := parts[3]

	var resourceType github.ResourceType
	switch typeStr {
	case "issues":
		resourceType = github.ResourceIssue
	case "pull":
		resourceType = github.ResourcePullRequest
	case "discussions":
		resourceType = github.ResourceDiscussion
	default:
		return ParsedURL{}, fmt.Errorf("unsupported resource type %q in url %q: expected issues, pull, or discussions", typeStr, rawURL)
	}

	number, err := strconv.Atoi(numberStr)
	if err != nil {
		return ParsedURL{}, fmt.Errorf("invalid resource number %q in url %q: %w", numberStr, rawURL, err)
	}

	return ParsedURL{
		Owner:  owner,
		Repo:   repo,
		Type:   resourceType,
		Number: number,
	}, nil
}
