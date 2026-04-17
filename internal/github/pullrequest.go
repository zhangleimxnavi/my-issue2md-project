package github

import (
	"context"
	"fmt"

	githubapi "github.com/google/go-github/v69/github"
)

// FetchPullRequest fetches a GitHub Pull Request and its review-level comments.
// Diff, commits, and inline review comments are excluded.
func (c *Client) FetchPullRequest(ctx context.Context, owner, repo string, number int) (*PullRequest, error) {
	pr, _, err := c.restClient.PullRequests.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("fetch pull request %s/%s#%d: %w", owner, repo, number, err)
	}

	reviewComments, err := c.fetchReviewComments(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("fetch pull request %s/%s#%d review comments: %w", owner, repo, number, err)
	}

	result := &PullRequest{
		Title:          pr.GetTitle(),
		URL:            pr.GetHTMLURL(),
		Author:         mapUser(pr.GetUser()),
		CreatedAt:      pr.GetCreatedAt().Time,
		Status:         mapPRState(pr),
		Labels:         mapLabels(pr.Labels),
		Body:           pr.GetBody(),
		ReviewComments: reviewComments,
	}

	return result, nil
}

func (c *Client) fetchReviewComments(ctx context.Context, owner, repo string, number int) ([]Comment, error) {
	var allComments []Comment
	opts := &githubapi.PullRequestListCommentsOptions{
		ListOptions: githubapi.ListOptions{PerPage: 100},
	}

	for {
		comments, resp, err := c.restClient.PullRequests.ListComments(ctx, owner, repo, number, opts)
		if err != nil {
			return nil, fmt.Errorf("list review comments page %d: %w", opts.Page, err)
		}

		for _, c := range comments {
			allComments = append(allComments, Comment{
				Author:    mapUser(c.GetUser()),
				CreatedAt: c.GetCreatedAt().Time,
				Body:      c.GetBody(),
			})
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	if allComments == nil {
		allComments = []Comment{}
	}
	return allComments, nil
}

func mapPRState(pr *githubapi.PullRequest) ResourceStatus {
	if pr.GetMerged() {
		return StatusMerged
	}
	return mapIssueState(pr.GetState())
}
