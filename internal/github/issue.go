package github

import (
	"context"
	"fmt"

	githubapi "github.com/google/go-github/v69/github"
)

// FetchIssue fetches a GitHub Issue and all its comments.
// Comments are sorted by creation time in ascending order.
// Pagination is handled automatically.
func (c *Client) FetchIssue(ctx context.Context, owner, repo string, number int) (*Issue, error) {
	issue, _, err := c.restClient.Issues.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("fetch issue %s/%s#%d: %w", owner, repo, number, err)
	}

	comments, err := c.fetchIssueComments(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("fetch issue %s/%s#%d comments: %w", owner, repo, number, err)
	}

	result := &Issue{
		Title:     issue.GetTitle(),
		URL:       issue.GetHTMLURL(),
		Author:    mapUser(issue.GetUser()),
		CreatedAt: issue.GetCreatedAt().Time,
		Status:    mapIssueState(issue.GetState()),
		Labels:    mapLabels(issue.Labels),
		Body:      issue.GetBody(),
		Comments:  comments,
	}

	return result, nil
}

func (c *Client) fetchIssueComments(ctx context.Context, owner, repo string, number int) ([]Comment, error) {
	var allComments []Comment
	opts := &githubapi.IssueListCommentsOptions{
		ListOptions: githubapi.ListOptions{PerPage: 100},
	}

	for {
		comments, resp, err := c.restClient.Issues.ListComments(ctx, owner, repo, number, opts)
		if err != nil {
			return nil, fmt.Errorf("list comments page %d: %w", opts.Page, err)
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

func mapUser(u *githubapi.User) User {
	if u == nil {
		return User{Login: "[deleted]"}
	}
	return User{Login: u.GetLogin()}
}

func mapLabels(labels []*githubapi.Label) []string {
	result := make([]string, len(labels))
	for i, l := range labels {
		result[i] = l.GetName()
	}
	return result
}

func mapIssueState(state string) ResourceStatus {
	switch state {
	case "open":
		return StatusOpen
	case "closed":
		return StatusClosed
	default:
		return ResourceStatus(state)
	}
}
