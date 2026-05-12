package parser

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/issue2md/internal/model"
	"github.com/issue2md/pkg/cli"
)

// ParseURL parses a GitHub URL and returns the parsed result.
func ParseURL(rawURL string) (*model.ParseResult, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("invalid URL %q: URL is empty: %w", rawURL, cli.ErrInvalidURL)
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", rawURL, cli.ErrInvalidURL)
	}

	if parsed.Host != "github.com" {
		return nil, fmt.Errorf("invalid URL %q: unsupported host %s: %w", rawURL, parsed.Host, cli.ErrInvalidURL)
	}

	parts, err := splitAndValidatePath(rawURL, parsed)
	if err != nil {
		return nil, err
	}

	owner := parts[0]

	// Org-level discussion: github.com/org/discussions/123
	if parts[1] == "discussions" {
		return parseOrgDiscussion(rawURL, owner, parts)
	}

	// Fragment-style URL: github.com/owner/repo#123
	if parsed.Fragment != "" && len(parts) == 2 {
		number, err := strconv.Atoi(parsed.Fragment)
		if err != nil {
			return nil, fmt.Errorf("invalid URL %q: invalid issue number in fragment %s: %w", rawURL, parsed.Fragment, cli.ErrInvalidURL)
		}
		return &model.ParseResult{
			Type:        "issue",
			Owner:       owner,
			Repo:        parts[1],
			Number:      number,
			OriginalURL: rawURL,
		}, nil
	}

	// Issue, PR, and repo-level discussion: github.com/owner/repo/type/number
	return parseResource(rawURL, owner, parts)
}

// splitAndValidatePath splits the URL path into segments and performs basic validation.
func splitAndValidatePath(rawURL string, parsed *url.URL) ([]string, error) {
	path := strings.Trim(parsed.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid URL %q: path too short: %w", rawURL, cli.ErrInvalidURL)
	}
	return parts, nil
}

// parseOrgDiscussion parses an org-level discussion URL (github.com/org/discussions/123).
func parseOrgDiscussion(rawURL, owner string, parts []string) (*model.ParseResult, error) {
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid URL %q: discussion URL must include a number: %w", rawURL, cli.ErrInvalidURL)
	}
	if len(parts) > 3 {
		return nil, fmt.Errorf("invalid URL %q: unexpected path segments after discussion number: %w", rawURL, cli.ErrInvalidURL)
	}

	number, err := strconv.Atoi(parts[2])
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: invalid discussion number %s: %w", rawURL, parts[2], cli.ErrInvalidURL)
	}

	return &model.ParseResult{
		Type:        "discussion",
		Owner:       owner,
		Repo:        "",
		Number:      number,
		OriginalURL: rawURL,
	}, nil
}

// parseResource parses an Issue, PR, or repo-level Discussion URL (github.com/owner/repo/type/number).
func parseResource(rawURL, owner string, parts []string) (*model.ParseResult, error) {
	if len(parts) < 4 {
		return nil, fmt.Errorf("invalid URL %q: must include owner/repo/type/number: %w", rawURL, cli.ErrInvalidURL)
	}
	if len(parts) > 4 {
		return nil, fmt.Errorf("invalid URL %q: unexpected path segments after number: %w", rawURL, cli.ErrInvalidURL)
	}

	repo := parts[1]
	urlType := parts[2]
	numberStr := parts[3]

	number, err := strconv.Atoi(numberStr)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: invalid number %s: %w", rawURL, numberStr, cli.ErrInvalidURL)
	}

	resultType, err := mapURLType(urlType)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", rawURL, cli.ErrInvalidURL)
	}

	return &model.ParseResult{
		Type:        resultType,
		Owner:       owner,
		Repo:        repo,
		Number:      number,
		OriginalURL: rawURL,
	}, nil
}

// mapURLType maps a URL path segment to the internal resource type.
func mapURLType(urlType string) (string, error) {
	switch urlType {
	case "issues":
		return "issue", nil
	case "pull":
		return "pull_request", nil
	case "discussions":
		return "discussion", nil
	default:
		return "", fmt.Errorf("unsupported URL type: %s", urlType)
	}
}
