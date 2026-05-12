package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/issue2md/internal/model"
	"github.com/issue2md/pkg/cli"
)

// Client defines the GitHub client interface for fetching issues, PRs, and discussions.
type Client interface {
	FetchIssue(ctx context.Context, owner, repo string, number int) (*model.IssueData, error)
	FetchPullRequest(ctx context.Context, owner, repo string, number int) (*model.IssueData, error)
	FetchDiscussion(ctx context.Context, owner string, number int) (*model.IssueData, error)
}

// githubClient implements the Client interface.
type githubClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient creates a new GitHub client.
func NewClient(baseURL, token string) Client {
	return &githubClient{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		token:      token,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// FetchIssue fetches an issue by owner, repo, and number.
func (c *githubClient) FetchIssue(ctx context.Context, owner, repo string, number int) (*model.IssueData, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/issues/%d", c.baseURL, owner, repo, number)

	req, err := newRequest(http.MethodGet, url, c.token)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch issue: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, fmt.Errorf("issue #%d not found in %s/%s: %w", number, owner, repo, cli.ErrResourceNotFound)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		return nil, fmt.Errorf("unauthorized access to %s/%s: %w", owner, repo, cli.ErrUnauthorized)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub API error (HTTP %d)", resp.StatusCode)
	}

	var issue issueResponse
	if err := decodeJSON(resp, &issue); err != nil {
		return nil, err
	}

	comments, err := c.fetchComments(ctx, owner, repo, number)
	if err != nil {
		return nil, err
	}

	return convertIssueResponse(&issue, comments), nil
}

// FetchPullRequest fetches a pull request by owner, repo, and number.
func (c *githubClient) FetchPullRequest(ctx context.Context, owner, repo string, number int) (*model.IssueData, error) {
	return nil, fmt.Errorf("not implemented")
}

// FetchDiscussion fetches a discussion by owner and number.
func (c *githubClient) FetchDiscussion(ctx context.Context, owner string, number int) (*model.IssueData, error) {
	return nil, fmt.Errorf("not implemented")
}

// fetchComments fetches comments for an issue.
func (c *githubClient) fetchComments(ctx context.Context, owner, repo string, number int) ([]model.Comment, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/issues/%d/comments", c.baseURL, owner, repo, number)

	req, err := newRequest(http.MethodGet, url, c.token)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch comments: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("failed to fetch comments (HTTP %d)", resp.StatusCode)
	}

	var comments []commentResponse
	if err := decodeJSON(resp, &comments); err != nil {
		return nil, err
	}

	result := make([]model.Comment, len(comments))
	for i, c := range comments {
		result[i] = convertComment(c)
	}
	return result, nil
}

func convertIssueResponse(ir *issueResponse, comments []model.Comment) *model.IssueData {
	return &model.IssueData{
		Type:      "issue",
		Number:    ir.Number,
		Title:     ir.Title,
		Body:      ir.Body,
		URL:       ir.HTMLURL,
		Author:    convertUser(ir.User),
		CreatedAt: ir.CreatedAt,
		UpdatedAt: ir.UpdatedAt,
		State:     ir.State,
		Labels:    convertLabels(ir.Labels),
		Comments:  comments,
		Reactions: convertReactions(ir.Reactions),
	}
}

func convertUser(u userResp) model.User {
	return model.User{
		Login:     u.Login,
		AvatarURL: u.AvatarURL,
		Type:      u.Type,
	}
}

func convertLabels(labels []labelResp) []model.Label {
	result := make([]model.Label, len(labels))
	for i, l := range labels {
		result[i] = model.Label{Name: l.Name, Color: l.Color}
	}
	return result
}

func convertComment(c commentResponse) model.Comment {
	return model.Comment{
		ID:        int64(c.ID),
		Author:    convertUser(c.User),
		Body:      c.Body,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		Reactions: convertReactions(c.Reactions),
	}
}

func convertReactions(r reactionsResp) model.Reactions {
	return model.Reactions{
		ThumbsUp:   r.PlusOne,
		ThumbsDown: r.MinusOne,
		Laugh:      r.Laugh,
		Hooray:     r.Hooray,
		Confused:   r.Confused,
		Heart:      r.Heart,
		Rocket:     r.Rocket,
		Eyes:       r.Eyes,
	}
}
