package github

import (
	"context"
	"net/http"

	githubapi "github.com/google/go-github/v69/github"
	"github.com/shurcooL/githubv4"
)

// Fetcher defines the ability to fetch data from GitHub.
type Fetcher interface {
	FetchIssue(ctx context.Context, owner, repo string, number int) (*Issue, error)
	FetchPullRequest(ctx context.Context, owner, repo string, number int) (*PullRequest, error)
	FetchDiscussion(ctx context.Context, owner, repo string, number int) (*Discussion, error)
}

// Client implements Fetcher using GitHub REST and GraphQL APIs.
type Client struct {
	restClient    *githubapi.Client
	graphqlClient *githubv4.Client
}

// NewClient creates a new GitHub API client.
// If token is empty, anonymous mode is used (60 requests/hour).
// If token is non-empty, authenticated mode is used (5000 requests/hour).
func NewClient(token string) *Client {
	var httpClient *http.Client
	if token != "" {
		httpClient = &http.Client{
			Transport: &bearerTransport{token: token},
		}
	}
	restClient := githubapi.NewClient(httpClient)
	graphqlClient := githubv4.NewClient(httpClient)
	return &Client{
		restClient:    restClient,
		graphqlClient: graphqlClient,
	}
}

// bearerTransport adds a Bearer Authorization header to every request.
type bearerTransport struct {
	token string
	base  http.RoundTripper
}

func (t *bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

// NewClientWithHTTPClient creates a Client with a custom http.Client.
// This is primarily used in tests with httptest.Server.
func NewClientWithHTTPClient(client *http.Client) *Client {
	return &Client{
		restClient:    githubapi.NewClient(client),
		graphqlClient: githubv4.NewClient(client),
	}
}

// Compile-time check: Client implements Fetcher.
var _ Fetcher = (*Client)(nil)
