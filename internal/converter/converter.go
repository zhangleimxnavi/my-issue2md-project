package converter

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/zhangleimxnavi/issue2md/internal/github"
)

// Options controls optional behavior of Markdown output.
type Options struct {
	EnableReactions bool
	EnableUserLinks bool
}

// ConvertIssue converts an Issue to Markdown and writes to w.
// Output = YAML frontmatter + title + body + comments.
func ConvertIssue(w io.Writer, issue *github.Issue, opts Options) error {
	if err := writeFrontmatter(w, map[string]any{
		"title":      issue.Title,
		"url":        issue.URL,
		"author":     issue.Author.Login,
		"created_at": issue.CreatedAt.Format(time.RFC3339),
		"status":     string(issue.Status),
		"type":       "issue",
		"labels":     issue.Labels,
	}); err != nil {
		return fmt.Errorf("write issue frontmatter: %w", err)
	}

	writeBody(w, issue.Title, issue.Author.Login, issue.CreatedAt, issue.Body, opts)

	if len(issue.Comments) > 0 {
		fmt.Fprintf(w, "\n---\n\n## Comments\n\n")
		renderComments(w, issue.Comments, opts)
	}

	return nil
}

// ConvertPullRequest converts a PullRequest to Markdown and writes to w.
func ConvertPullRequest(w io.Writer, pr *github.PullRequest, opts Options) error {
	if err := writeFrontmatter(w, map[string]any{
		"title":      pr.Title,
		"url":        pr.URL,
		"author":     pr.Author.Login,
		"created_at": pr.CreatedAt.Format(time.RFC3339),
		"status":     string(pr.Status),
		"type":       "pull_request",
		"labels":     pr.Labels,
	}); err != nil {
		return fmt.Errorf("write pr frontmatter: %w", err)
	}

	writeBody(w, pr.Title, pr.Author.Login, pr.CreatedAt, pr.Body, opts)

	if len(pr.ReviewComments) > 0 {
		fmt.Fprintf(w, "\n---\n\n## Review Comments\n\n")
		renderComments(w, pr.ReviewComments, opts)
	}

	return nil
}

// ConvertDiscussion converts a Discussion to Markdown and writes to w.
// Nested replies use Markdown blockquotes to preserve hierarchy.
func ConvertDiscussion(w io.Writer, d *github.Discussion, opts Options) error {
	if err := writeFrontmatter(w, map[string]any{
		"title":      d.Title,
		"url":        d.URL,
		"author":     d.Author.Login,
		"created_at": d.CreatedAt.Format(time.RFC3339),
		"status":     string(d.Status),
		"type":       "discussion",
		"category":   d.Category,
		"labels":     []string{},
	}); err != nil {
		return fmt.Errorf("write discussion frontmatter: %w", err)
	}

	writeBody(w, d.Title, d.Author.Login, d.CreatedAt, d.Body, opts)

	if len(d.Replies) > 0 {
		fmt.Fprintf(w, "\n---\n\n## Replies\n\n")
		for _, reply := range d.Replies {
			renderTopLevelReply(w, reply, opts)
		}
	}

	return nil
}

// --- shared helpers ---

func writeBody(w io.Writer, title, author string, createdAt time.Time, body string, opts Options) {
	fmt.Fprintf(w, "\n# %s\n\n", title)
	fmt.Fprintf(w, "**Posted by %s on %s**\n\n", renderUsername(author, opts), createdAt.Format("2006-01-02"))
	fmt.Fprintf(w, "%s\n", body)
}

func renderComments(w io.Writer, comments []github.Comment, opts Options) {
	for _, c := range comments {
		var markers []string
		if c.Edited {
			markers = append(markers, "*(edited)*")
		}
		if c.Hidden {
			markers = append(markers, "*(hidden)*")
		}

		markerStr := ""
		if len(markers) > 0 {
			markerStr = " " + strings.Join(markers, " ")
		}

		fmt.Fprintf(w, "### Comment by %s · %s%s\n\n",
			renderUsername(c.Author.Login, opts),
			c.CreatedAt.Format(time.RFC3339),
			markerStr,
		)
		fmt.Fprintf(w, "%s\n", c.Body)

		if opts.EnableReactions && len(c.Reactions) > 0 {
			fmt.Fprintf(w, "\n%s\n", renderReactions(c.Reactions))
		}

		fmt.Fprintf(w, "\n")
	}
}

func renderTopLevelReply(w io.Writer, reply github.DiscussionReply, opts Options) {
	answerPrefix := ""
	if reply.IsAnswer {
		answerPrefix = "[Answer] "
	}

	var markers []string
	if reply.Edited {
		markers = append(markers, "*(edited)*")
	}
	markerStr := ""
	if len(markers) > 0 {
		markerStr = " " + strings.Join(markers, " ")
	}

	fmt.Fprintf(w, "### %sComment by %s · %s%s\n\n",
		answerPrefix,
		renderUsername(reply.Author.Login, opts),
		reply.CreatedAt.Format(time.RFC3339),
		markerStr,
	)
	fmt.Fprintf(w, "%s\n", reply.Body)

	if opts.EnableReactions && len(reply.Reactions) > 0 {
		fmt.Fprintf(w, "\n%s\n", renderReactions(reply.Reactions))
	}

	if len(reply.Replies) > 0 {
		fmt.Fprintf(w, "\n")
		renderNestedReplies(w, reply.Replies, 1, opts)
	}

	fmt.Fprintf(w, "\n")
}

func renderNestedReplies(w io.Writer, replies []github.DiscussionReply, depth int, opts Options) {
	prefix := strings.Repeat("> ", depth)

	for _, r := range replies {
		fmt.Fprintf(w, "%s**%s** replied:\n", prefix, renderUsername(r.Author.Login, opts))

		lines := strings.Split(r.Body, "\n")
		for _, line := range lines {
			fmt.Fprintf(w, "%s%s\n", prefix, line)
		}

		if opts.EnableReactions && len(r.Reactions) > 0 {
			fmt.Fprintf(w, "%s%s\n", prefix, renderReactions(r.Reactions))
		}

		fmt.Fprintf(w, "%s\n", prefix)

		if len(r.Replies) > 0 {
			renderNestedReplies(w, r.Replies, depth+1, opts)
		}
	}
}

func renderUsername(login string, opts Options) string {
	if opts.EnableUserLinks {
		return fmt.Sprintf("[%s](https://github.com/%s)", login, login)
	}
	return login
}

var reactionEmojis = map[string]string{
	"THUMBS_UP":   "\U0001F44D",
	"THUMBS_DOWN": "\U0001F44E",
	"LAUGH":       "\U0001F604",
	"HOORAY":      "\U0001F389",
	"CONFUSED":    "\U0001F615",
	"HEART":       "\u2764\uFE0F",
	"ROCKET":      "\U0001F680",
	"EYES":        "\U0001F440",
}

func renderReactions(reactions []github.ReactionGroup) string {
	var parts []string
	for _, r := range reactions {
		emoji, ok := reactionEmojis[r.Content]
		if !ok {
			emoji = r.Content
		}
		parts = append(parts, fmt.Sprintf("%s x%d", emoji, r.Count))
	}
	return strings.Join(parts, " | ")
}
