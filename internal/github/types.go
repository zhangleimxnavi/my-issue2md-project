package github

import "time"

// ResourceType represents the type of a GitHub resource.
type ResourceType int

const (
	ResourceIssue ResourceType = iota
	ResourcePullRequest
	ResourceDiscussion
)

func (t ResourceType) String() string {
	switch t {
	case ResourceIssue:
		return "issue"
	case ResourcePullRequest:
		return "pull_request"
	case ResourceDiscussion:
		return "discussion"
	default:
		return "unknown"
	}
}

// ResourceStatus represents the lifecycle status of a GitHub resource.
type ResourceStatus string

const (
	StatusOpen     ResourceStatus = "open"
	StatusClosed   ResourceStatus = "closed"
	StatusMerged   ResourceStatus = "merged"
	StatusAnswered ResourceStatus = "answered"
)

// User represents a GitHub user.
type User struct {
	Login string
}

// ReactionGroup represents a single reaction type and its count.
type ReactionGroup struct {
	Content string // THUMBS_UP, THUMBS_DOWN, LAUGH, HOORAY, CONFUSED, HEART, ROCKET, EYES
	Count   int
}

// Comment represents a single comment (Issue comment or PR Review comment).
type Comment struct {
	Author    User
	CreatedAt time.Time
	Body      string
	Edited    bool
	Deleted   bool
	Hidden    bool
	Reactions []ReactionGroup
}

// Issue represents a GitHub Issue with all its data.
type Issue struct {
	Title     string
	URL       string
	Author    User
	CreatedAt time.Time
	Status    ResourceStatus
	Labels    []string
	Body      string
	Comments  []Comment
}

// PullRequest represents a GitHub Pull Request with all its data.
type PullRequest struct {
	Title          string
	URL            string
	Author         User
	CreatedAt      time.Time
	Status         ResourceStatus
	Labels         []string
	Body           string
	ReviewComments []Comment
}

// DiscussionReply represents a reply in a Discussion.
// Nested replies are supported via the Replies field.
type DiscussionReply struct {
	Author    User
	CreatedAt time.Time
	Body      string
	Edited    bool
	IsAnswer  bool
	Replies   []DiscussionReply
	Reactions []ReactionGroup
}

// Discussion represents a GitHub Discussion with all its data.
type Discussion struct {
	Title     string
	URL       string
	Author    User
	CreatedAt time.Time
	Status    ResourceStatus
	Category  string
	Body      string
	Replies   []DiscussionReply
}
