package github

import (
	"context"
	"fmt"

	"github.com/shurcooL/githubv4"
)

// replyNode represents a single reply in a Discussion comment thread.
// Supports 3 levels of nesting: comment -> reply -> sub-reply.
type replyNode struct {
	Author    *struct{ Login string } `graphql:"author"`
	CreatedAt githubv4.DateTime       `graphql:"createdAt"`
	Body      string                  `graphql:"body"`
	IsAnswer  bool                    `graphql:"isAnswer"`
	Reactions struct {
		Groups []struct {
			Content string `graphql:"content"`
			Users   struct {
				TotalCount int `graphql:"totalCount"`
			} `graphql:"users"`
		} `graphql:"groups"`
	} `graphql:"reactions"`
	Replies struct {
		Nodes []struct {
			Author    *struct{ Login string } `graphql:"author"`
			CreatedAt githubv4.DateTime       `graphql:"createdAt"`
			Body      string                  `graphql:"body"`
			IsAnswer  bool                    `graphql:"isAnswer"`
			Reactions struct {
				Groups []struct {
					Content string `graphql:"content"`
					Users   struct {
						TotalCount int `graphql:"totalCount"`
					} `graphql:"users"`
				} `graphql:"groups"`
			} `graphql:"reactions"`
		} `graphql:"nodes"`
	} `graphql:"replies(first: 100)"`
}

// discussionQuery is the GraphQL query for fetching a Discussion.
type discussionQuery struct {
	Repository struct {
		Discussion *struct {
			Title     string `graphql:"title"`
			URL       string `graphql:"url"`
			Author    *struct{ Login string } `graphql:"author"`
			CreatedAt githubv4.DateTime       `graphql:"createdAt"`
			Body      string                  `graphql:"body"`
			Answer    *struct{ ID string }    `graphql:"answer"`
			Category  struct{ Name string }   `graphql:"category"`
			Comments  struct {
				PageInfo struct {
					HasNextPage bool   `graphql:"hasNextPage"`
					EndCursor   string `graphql:"endCursor"`
				} `graphql:"pageInfo"`
				Nodes []struct {
					Author    *struct{ Login string } `graphql:"author"`
					CreatedAt githubv4.DateTime       `graphql:"createdAt"`
					Body      string                  `graphql:"body"`
					IsAnswer  bool                    `graphql:"isAnswer"`
					Reactions struct {
						Groups []struct {
							Content string `graphql:"content"`
							Users   struct {
								TotalCount int `graphql:"totalCount"`
							} `graphql:"users"`
						} `graphql:"groups"`
					} `graphql:"reactions"`
					Replies struct {
						PageInfo struct {
							HasNextPage bool   `graphql:"hasNextPage"`
							EndCursor   string `graphql:"endCursor"`
						} `graphql:"pageInfo"`
						Nodes []replyNode `graphql:"nodes"`
					} `graphql:"replies(first: 100)"`
				} `graphql:"nodes"`
			} `graphql:"comments(first: 100, after: $commentsCursor)"`
		} `graphql:"discussion(number: $number)"`
	} `graphql:"repository(owner: $owner, name: $repo)"`
}

// FetchDiscussion fetches a GitHub Discussion and its nested replies using GraphQL API.
// Requires a valid GITHUB_TOKEN.
func (c *Client) FetchDiscussion(ctx context.Context, owner, repo string, number int) (*Discussion, error) {
	if c.graphqlClient == nil {
		return nil, fmt.Errorf("fetch discussion %s/%s#%d: GraphQL client requires GITHUB_TOKEN", owner, repo, number)
	}

	var q discussionQuery
	variables := map[string]any{
		"owner":          githubv4.String(owner),
		"repo":           githubv4.String(repo),
		"number":         githubv4.Int(number),
		"commentsCursor": (*githubv4.String)(nil),
	}

	if err := c.graphqlClient.Query(ctx, &q, variables); err != nil {
		return nil, fmt.Errorf("fetch discussion %s/%s#%d: %w", owner, repo, number, err)
	}

	if q.Repository.Discussion == nil {
		return nil, fmt.Errorf("fetch discussion %s/%s#%d: discussion not found", owner, repo, number)
	}

	d := q.Repository.Discussion

	result := &Discussion{
		Title:     d.Title,
		URL:       d.URL,
		Author:    mapGraphQLUser(d.Author),
		CreatedAt: d.CreatedAt.Time,
		Body:      d.Body,
		Category:  d.Category.Name,
		Replies:   make([]DiscussionReply, 0),
	}

	if d.Answer != nil {
		result.Status = StatusAnswered
	} else {
		result.Status = StatusOpen
	}

	for _, c := range d.Comments.Nodes {
		reply := DiscussionReply{
			Author:    mapGraphQLUser(c.Author),
			CreatedAt: c.CreatedAt.Time,
			Body:      c.Body,
			IsAnswer:  c.IsAnswer,
			Reactions: mapReactionGroups(c.Reactions.Groups),
			Replies:   make([]DiscussionReply, 0),
		}
		for _, r := range c.Replies.Nodes {
			subReply := mapReplyNode(r)
			reply.Replies = append(reply.Replies, subReply)
		}
		result.Replies = append(result.Replies, reply)
	}

	return result, nil
}

func mapReplyNode(n replyNode) DiscussionReply {
	reply := DiscussionReply{
		Author:    mapGraphQLUser(n.Author),
		CreatedAt: n.CreatedAt.Time,
		Body:      n.Body,
		IsAnswer:  n.IsAnswer,
		Reactions: mapReactionGroups(n.Reactions.Groups),
		Replies:   make([]DiscussionReply, 0),
	}
	for _, r := range n.Replies.Nodes {
		subReply := DiscussionReply{
			Author:    mapGraphQLUser(r.Author),
			CreatedAt: r.CreatedAt.Time,
			Body:      r.Body,
			IsAnswer:  r.IsAnswer,
			Reactions: mapReactionGroups(r.Reactions.Groups),
			Replies:   []DiscussionReply{},
		}
		reply.Replies = append(reply.Replies, subReply)
	}
	return reply
}

func mapReactionGroups(groups []struct {
	Content string `graphql:"content"`
	Users   struct {
		TotalCount int `graphql:"totalCount"`
	} `graphql:"users"`
}) []ReactionGroup {
	result := make([]ReactionGroup, 0, len(groups))
	for _, g := range groups {
		if g.Users.TotalCount > 0 {
			result = append(result, ReactionGroup{
				Content: g.Content,
				Count:   g.Users.TotalCount,
			})
		}
	}
	return result
}

func mapGraphQLUser(u *struct{ Login string }) User {
	if u == nil {
		return User{Login: "[deleted]"}
	}
	return User{Login: u.Login}
}
