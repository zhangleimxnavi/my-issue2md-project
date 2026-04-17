package converter

import (
	"fmt"
	"io"
	"strings"
)

// writeFrontmatter writes a YAML frontmatter block to w.
// The data map must contain: title, url, author, created_at, status, type, labels.
// Optional: category (only written if non-empty).
func writeFrontmatter(w io.Writer, data map[string]any) error {
	fmt.Fprintf(w, "---\n")
	fmt.Fprintf(w, "title: %s\n", yamlQuote(data["title"].(string)))
	fmt.Fprintf(w, "url: %s\n", data["url"])
	fmt.Fprintf(w, "author: %s\n", data["author"])
	fmt.Fprintf(w, "created_at: %s\n", data["created_at"])
	fmt.Fprintf(w, "status: %s\n", data["status"])
	fmt.Fprintf(w, "type: %s\n", data["type"])

	if cat, ok := data["category"]; ok && cat != "" {
		fmt.Fprintf(w, "category: %s\n", cat)
	}

	labels := data["labels"].([]string)
	if len(labels) == 0 {
		fmt.Fprintf(w, "labels: []\n")
	} else {
		fmt.Fprintf(w, "labels:\n")
		for _, l := range labels {
			fmt.Fprintf(w, "  - %s\n", l)
		}
	}

	fmt.Fprintf(w, "---\n")
	return nil
}

// yamlQuote wraps a string in double quotes if it contains YAML-special characters.
func yamlQuote(s string) string {
	if strings.ContainsAny(s, `":'{}[],&*?|>-!%@#\\`) || strings.Contains(s, "\n") {
		escaped := strings.ReplaceAll(s, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		return `"` + escaped + `"`
	}
	return s
}
