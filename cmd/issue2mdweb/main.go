package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/zhangleimxnavi/issue2md/internal/converter"
	"github.com/zhangleimxnavi/issue2md/internal/github"
	"github.com/zhangleimxnavi/issue2md/internal/parser"
)

const formHTML = `<!DOCTYPE html>
<html><head><title>issue2md</title></head>
<body>
<h1>issue2md</h1>
<form method="POST" action="/convert">
<p><label>GitHub URL: <input name="url" size="60" placeholder="https://github.com/owner/repo/issues/1"></label></p>
<p><label><input type="checkbox" name="reactions" value="1"> Enable Reactions</label>
<label><input type="checkbox" name="userlinks" value="1"> Enable User Links</label></p>
<p><button type="submit">Convert</button></p>
</form>
</body></html>
`

func main() {
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, formHTML)
	})

	http.HandleFunc("/convert", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		rawURL := r.FormValue("url")
		if rawURL == "" {
			http.Error(w, "url parameter is required", http.StatusBadRequest)
			return
		}

		parsed, err := parser.Parse(rawURL)
		if err != nil {
			http.Error(w, "invalid GitHub URL: "+err.Error(), http.StatusBadRequest)
			return
		}

		token := os.Getenv("GITHUB_TOKEN")
		client := github.NewClient(token)
		ctx := r.Context()

		opts := converter.Options{
			EnableReactions: r.FormValue("reactions") == "1",
			EnableUserLinks: r.FormValue("userlinks") == "1",
		}

		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")

		switch parsed.Type {
		case github.ResourceIssue:
			issue, err := client.FetchIssue(ctx, parsed.Owner, parsed.Repo, parsed.Number)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if err := converter.ConvertIssue(w, issue, opts); err != nil {
				log.Printf("convert issue: %v", err)
			}

		case github.ResourcePullRequest:
			pr, err := client.FetchPullRequest(ctx, parsed.Owner, parsed.Repo, parsed.Number)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if err := converter.ConvertPullRequest(w, pr, opts); err != nil {
				log.Printf("convert pr: %v", err)
			}

		case github.ResourceDiscussion:
			disc, err := client.FetchDiscussion(ctx, parsed.Owner, parsed.Repo, parsed.Number)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if err := converter.ConvertDiscussion(w, disc, opts); err != nil {
				log.Printf("convert discussion: %v", err)
			}
		}
	})

	log.Printf("issue2md web server listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
