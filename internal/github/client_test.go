package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/issue2md/internal/model"
	"github.com/issue2md/pkg/cli"
)

// mockGitHubServer returns an httptest.Server that responds to GitHub API requests.
// The handlers map keys are URL path prefixes (e.g. "/repos/owner/repo/issues/123").
func mockGitHubServer(handlers map[string]http.HandlerFunc) *httptest.Server {
	mux := http.NewServeMux()
	for path, handler := range handlers {
		mux.HandleFunc(path, handler)
	}
	return httptest.NewServer(mux)
}

// standardIssueJSON returns a realistic GitHub Issue API JSON response.
const standardIssueJSON = `{
	"number": 123,
	"title": "Test Issue Title",
	"body": "This is the issue body.",
	"state": "open",
	"html_url": "https://github.com/owner/repo/issues/123",
	"user": {
		"login": "octocat",
		"avatar_url": "https://avatars.githubusercontent.com/u/583231?v=4",
		"type": "User"
	},
	"labels": [
		{"name": "bug", "color": "fc2929"},
		{"name": "enhancement", "color": "84b6eb"}
	],
	"created_at": "2024-01-15T10:30:00Z",
	"updated_at": "2024-01-16T14:45:00Z",
	"reactions": {
		"+1": 5,
		"-1": 1,
		"laugh": 2,
		"hooray": 1,
		"confused": 0,
		"heart": 3,
		"rocket": 0,
		"eyes": 0,
		"total_count": 12
	}
}`

// standardCommentsJSON returns a realistic GitHub Issue Comments API JSON response.
const standardCommentsJSON = `[
	{
		"id": 456,
		"body": "This is the first comment.",
		"user": {
			"login": "commenter1",
			"avatar_url": "https://avatars.githubusercontent.com/u/1?v=4",
			"type": "User"
		},
		"created_at": "2024-01-15T12:00:00Z",
		"updated_at": "2024-01-15T12:00:00Z",
		"reactions": {
			"+1": 2,
			"-1": 0,
			"laugh": 0,
			"hooray": 0,
			"confused": 0,
			"heart": 1,
			"rocket": 3,
			"eyes": 0,
			"total_count": 6
		}
	},
	{
		"id": 457,
		"body": "Second comment with no reactions.",
		"user": {
			"login": "commenter2",
			"avatar_url": "https://avatars.githubusercontent.com/u/2?v=4",
			"type": "Bot"
		},
		"created_at": "2024-01-16T08:15:00Z",
		"updated_at": "2024-01-16T09:00:00Z",
		"reactions": {
			"+1": 0,
			"-1": 0,
			"laugh": 0,
			"hooray": 0,
			"confused": 0,
			"heart": 0,
			"rocket": 0,
			"eyes": 0,
			"total_count": 0
		}
	}
]`

func TestFetchIssue(t *testing.T) {
	// Expected timestamps
	createdAt, _ := time.Parse(time.RFC3339, "2024-01-15T10:30:00Z")
	updatedAt, _ := time.Parse(time.RFC3339, "2024-01-16T14:45:00Z")
	comment1Time, _ := time.Parse(time.RFC3339, "2024-01-15T12:00:00Z")
	comment2Created, _ := time.Parse(time.RFC3339, "2024-01-16T08:15:00Z")
	comment2Updated, _ := time.Parse(time.RFC3339, "2024-01-16T09:00:00Z")

	// Expected full IssueData
	expectedIssueData := &model.IssueData{
		Type:   "issue",
		Number: 123,
		Title:  "Test Issue Title",
		Body:   "This is the issue body.",
		URL:    "https://github.com/owner/repo/issues/123",
		Author: model.User{
			Login:     "octocat",
			AvatarURL: "https://avatars.githubusercontent.com/u/583231?v=4",
			Type:      "User",
		},
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		State:     "open",
		Labels: []model.Label{
			{Name: "bug", Color: "fc2929"},
			{Name: "enhancement", Color: "84b6eb"},
		},
		Reactions: model.Reactions{
			ThumbsUp:   5,
			ThumbsDown: 1,
			Laugh:      2,
			Hooray:     1,
			Confused:   0,
			Heart:      3,
			Rocket:     0,
			Eyes:       0,
		},
		Comments: []model.Comment{
			{
				ID: 456,
				Author: model.User{
					Login:     "commenter1",
					AvatarURL: "https://avatars.githubusercontent.com/u/1?v=4",
					Type:      "User",
				},
				Body:      "This is the first comment.",
				CreatedAt: comment1Time,
				UpdatedAt: comment1Time,
				IsAnswer:  false,
				Reactions: model.Reactions{
					ThumbsUp: 2,
					Heart:    1,
					Rocket:   3,
				},
			},
			{
				ID: 457,
				Author: model.User{
					Login:     "commenter2",
					AvatarURL: "https://avatars.githubusercontent.com/u/2?v=4",
					Type:      "Bot",
				},
				Body:      "Second comment with no reactions.",
				CreatedAt: comment2Created,
				UpdatedAt: comment2Updated,
				IsAnswer:  false,
				Reactions: model.Reactions{},
			},
		},
	}

	tests := []struct {
		name    string
		handlers map[string]http.HandlerFunc
		token   string
		owner   string
		repo    string
		number  int
		want    *model.IssueData
		wantErr error
	}{
		{
			name: "successful issue fetch with comments and reactions",
			handlers: map[string]http.HandlerFunc{
				"/repos/owner/repo/issues/123": func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("Authorization") != "token test-token" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(standardIssueJSON))
				},
				"/repos/owner/repo/issues/123/comments": func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(standardCommentsJSON))
				},
			},
			token:   "test-token",
			owner:   "owner",
			repo:    "repo",
			number:  123,
			want:    expectedIssueData,
			wantErr: nil,
		},
		{
			name: "issue not found (404)",
			handlers: map[string]http.HandlerFunc{
				"/repos/owner/repo/issues/999": func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNotFound)
					w.Write([]byte(`{"message": "Not Found"}`))
				},
			},
			token:   "test-token",
			owner:   "owner",
			repo:    "repo",
			number:  999,
			want:    nil,
			wantErr: cli.ErrResourceNotFound,
		},
		{
			name: "unauthorized (401)",
			handlers: map[string]http.HandlerFunc{
				"/repos/owner/repo/issues/123": func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusUnauthorized)
					w.Write([]byte(`{"message": "Bad credentials"}`))
				},
			},
			token:   "invalid-token",
			owner:   "owner",
			repo:    "repo",
			number:  123,
			want:    nil,
			wantErr: cli.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := mockGitHubServer(tt.handlers)
			defer server.Close()

			client := NewClient(server.URL, tt.token)
			ctx := context.Background()

			got, err := client.FetchIssue(ctx, tt.owner, tt.repo, tt.number)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("FetchIssue() error = nil, wantErr %v", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("FetchIssue() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("FetchIssue() unexpected error = %v", err)
			}

			assertIssueDataEqual(t, got, tt.want)
		})
	}
}

// assertIssueDataEqual compares two IssueData structs field by field and
// reports detailed diffs via t.Errorf.
func assertIssueDataEqual(t *testing.T, got, want *model.IssueData) {
	t.Helper()

	if got.Type != want.Type {
		t.Errorf("Type = %q, want %q", got.Type, want.Type)
	}
	if got.Number != want.Number {
		t.Errorf("Number = %d, want %d", got.Number, want.Number)
	}
	if got.Title != want.Title {
		t.Errorf("Title = %q, want %q", got.Title, want.Title)
	}
	if got.Body != want.Body {
		t.Errorf("Body = %q, want %q", got.Body, want.Body)
	}
	if got.URL != want.URL {
		t.Errorf("URL = %q, want %q", got.URL, want.URL)
	}
	if got.State != want.State {
		t.Errorf("State = %q, want %q", got.State, want.State)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, want.UpdatedAt)
	}

	// Author
	if got.Author.Login != want.Author.Login {
		t.Errorf("Author.Login = %q, want %q", got.Author.Login, want.Author.Login)
	}
	if got.Author.AvatarURL != want.Author.AvatarURL {
		t.Errorf("Author.AvatarURL = %q, want %q", got.Author.AvatarURL, want.Author.AvatarURL)
	}
	if got.Author.Type != want.Author.Type {
		t.Errorf("Author.Type = %q, want %q", got.Author.Type, want.Author.Type)
	}

	// Labels
	if len(got.Labels) != len(want.Labels) {
		t.Errorf("Labels length = %d, want %d", len(got.Labels), len(want.Labels))
	} else {
		for i := range got.Labels {
			if got.Labels[i].Name != want.Labels[i].Name {
				t.Errorf("Labels[%d].Name = %q, want %q", i, got.Labels[i].Name, want.Labels[i].Name)
			}
			if got.Labels[i].Color != want.Labels[i].Color {
				t.Errorf("Labels[%d].Color = %q, want %q", i, got.Labels[i].Color, want.Labels[i].Color)
			}
		}
	}

	// Reactions
	if got.Reactions != want.Reactions {
		t.Errorf("Reactions = %+v, want %+v", got.Reactions, want.Reactions)
	}

	// Comments
	if len(got.Comments) != len(want.Comments) {
		t.Errorf("Comments length = %d, want %d", len(got.Comments), len(want.Comments))
	} else {
		for i := range got.Comments {
			gc := got.Comments[i]
			wc := want.Comments[i]
			if gc.ID != wc.ID {
				t.Errorf("Comments[%d].ID = %d, want %d", i, gc.ID, wc.ID)
			}
			if gc.Body != wc.Body {
				t.Errorf("Comments[%d].Body = %q, want %q", i, gc.Body, wc.Body)
			}
			if gc.Author.Login != wc.Author.Login {
				t.Errorf("Comments[%d].Author.Login = %q, want %q", i, gc.Author.Login, wc.Author.Login)
			}
			if gc.Author.AvatarURL != wc.Author.AvatarURL {
				t.Errorf("Comments[%d].Author.AvatarURL = %q, want %q", i, gc.Author.AvatarURL, wc.Author.AvatarURL)
			}
			if gc.Author.Type != wc.Author.Type {
				t.Errorf("Comments[%d].Author.Type = %q, want %q", i, gc.Author.Type, wc.Author.Type)
			}
			if !gc.CreatedAt.Equal(wc.CreatedAt) {
				t.Errorf("Comments[%d].CreatedAt = %v, want %v", i, gc.CreatedAt, wc.CreatedAt)
			}
			if !gc.UpdatedAt.Equal(wc.UpdatedAt) {
				t.Errorf("Comments[%d].UpdatedAt = %v, want %v", i, gc.UpdatedAt, wc.UpdatedAt)
			}
			if gc.IsAnswer != wc.IsAnswer {
				t.Errorf("Comments[%d].IsAnswer = %v, want %v", i, gc.IsAnswer, wc.IsAnswer)
			}
			if gc.Reactions != wc.Reactions {
				t.Errorf("Comments[%d].Reactions = %+v, want %+v", i, gc.Reactions, wc.Reactions)
			}
		}
	}
}
