package github

import (
	"errors"
	"net/http"

	githubapi "github.com/google/go-github/v69/github"
)

// IsRateLimitError reports whether the error is a GitHub API rate limit (HTTP 403).
func IsRateLimitError(err error) bool {
	var ghErr *githubapi.ErrorResponse
	return errors.As(err, &ghErr) && ghErr.Response.StatusCode == http.StatusForbidden
}

// IsNotFoundError reports whether the error is a GitHub API not-found (HTTP 404).
func IsNotFoundError(err error) bool {
	var ghErr *githubapi.ErrorResponse
	return errors.As(err, &ghErr) && ghErr.Response.StatusCode == http.StatusNotFound
}
