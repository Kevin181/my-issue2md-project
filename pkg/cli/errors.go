package cli

import (
	"errors"
	"fmt"
)

// Predefined error variables.
var (
	ErrInvalidURL      = errors.New("invalid GitHub URL")
	ErrTokenNotFound   = errors.New("GITHUB_TOKEN not found in environment")
	ErrResourceNotFound = errors.New("resource not found (404)")
	ErrUnauthorized    = errors.New("unauthorized (401) - check your GITHUB_TOKEN")
	ErrRateLimited     = errors.New("rate limited by GitHub API")
	ErrNetwork         = errors.New("network error")
)

// URLError represents a URL parsing error.
type URLError struct {
	RawURL string
	Reason string
}

// Error returns the error message.
func (e *URLError) Error() string {
	return fmt.Sprintf("invalid URL %q: %s", e.RawURL, e.Reason)
}

// Unwrap returns the underlying error.
func (e *URLError) Unwrap() error {
	return ErrInvalidURL
}

// APIError represents a GitHub API error.
type APIError struct {
	StatusCode int
	Message    string
}

// Error returns the error message.
func (e *APIError) Error() string {
	return fmt.Sprintf("GitHub API error (HTTP %d): %s", e.StatusCode, e.Message)
}
