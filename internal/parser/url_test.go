package parser

import (
	"errors"
	"reflect"
	"testing"

	"github.com/issue2md/internal/model"
	"github.com/issue2md/pkg/cli"
)

func TestParseURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    *model.ParseResult
		wantErr error
	}{
		// ============================================================
		// T-2.1.2: Valid Issue URLs
		// ============================================================
		{
			name: "standard issue URL",
			url:  "https://github.com/microsoft/vscode/issues/123456",
			want: &model.ParseResult{
				Type:        "issue",
				Owner:       "microsoft",
				Repo:        "vscode",
				Number:      123456,
				OriginalURL: "https://github.com/microsoft/vscode/issues/123456",
			},
			wantErr: nil,
		},
		{
			name: "issue URL with minimum number",
			url:  "https://github.com/a/b/issues/1",
			want: &model.ParseResult{
				Type:        "issue",
				Owner:       "a",
				Repo:        "b",
				Number:      1,
				OriginalURL: "https://github.com/a/b/issues/1",
			},
			wantErr: nil,
		},
		{
			name: "issue URL with large number",
			url:  "https://github.com/owner/repo/issues/999999999",
			want: &model.ParseResult{
				Type:        "issue",
				Owner:       "owner",
				Repo:        "repo",
				Number:      999999999,
				OriginalURL: "https://github.com/owner/repo/issues/999999999",
			},
			wantErr: nil,
		},

		// ============================================================
		// T-2.1.3: Valid Pull Request URLs
		// ============================================================
		{
			name: "standard pull request URL",
			url:  "https://github.com/microsoft/vscode/pull/789",
			want: &model.ParseResult{
				Type:        "pull_request",
				Owner:       "microsoft",
				Repo:        "vscode",
				Number:      789,
				OriginalURL: "https://github.com/microsoft/vscode/pull/789",
			},
			wantErr: nil,
		},
		{
			name: "PR URL with large number",
			url:  "https://github.com/owner/repo/pull/12345",
			want: &model.ParseResult{
				Type:        "pull_request",
				Owner:       "owner",
				Repo:        "repo",
				Number:      12345,
				OriginalURL: "https://github.com/owner/repo/pull/12345",
			},
			wantErr: nil,
		},

		// ============================================================
		// T-2.1.4: Valid Discussion URLs
		// ============================================================
		{
			name: "standard discussion URL",
			url:  "https://github.com/org/discussions/123",
			want: &model.ParseResult{
				Type:        "discussion",
				Owner:       "org",
				Repo:        "",
				Number:      123,
				OriginalURL: "https://github.com/org/discussions/123",
			},
			wantErr: nil,
		},
		{
			name: "discussion URL with explicit repo",
			url:  "https://github.com/org/repo/discussions/456",
			want: &model.ParseResult{
				Type:        "discussion",
				Owner:       "org",
				Repo:        "repo",
				Number:      456,
				OriginalURL: "https://github.com/org/repo/discussions/456",
			},
			wantErr: nil,
		},

		// ============================================================
		// T-2.1.5: URL Variants
		// ============================================================
		{
			name: "issue URL with trailing slash",
			url:  "https://github.com/owner/repo/issues/123/",
			want: &model.ParseResult{
				Type:        "issue",
				Owner:       "owner",
				Repo:        "repo",
				Number:      123,
				OriginalURL: "https://github.com/owner/repo/issues/123/",
			},
			wantErr: nil,
		},
		{
			name: "PR URL with query parameters",
			url:  "https://github.com/owner/repo/pull/789?ref=main",
			want: &model.ParseResult{
				Type:        "pull_request",
				Owner:       "owner",
				Repo:        "repo",
				Number:      789,
				OriginalURL: "https://github.com/owner/repo/pull/789?ref=main",
			},
			wantErr: nil,
		},
		{
			name: "issue URL with fragment",
			url:  "https://github.com/owner/repo/issues/123#issuecomment-456",
			want: &model.ParseResult{
				Type:        "issue",
				Owner:       "owner",
				Repo:        "repo",
				Number:      123,
				OriginalURL: "https://github.com/owner/repo/issues/123#issuecomment-456",
			},
			wantErr: nil,
		},
		{
			name: "discussion URL with fragment",
			url:  "https://github.com/org/discussions/123#discussion-456",
			want: &model.ParseResult{
				Type:        "discussion",
				Owner:       "org",
				Repo:        "",
				Number:      123,
				OriginalURL: "https://github.com/org/discussions/123#discussion-456",
			},
			wantErr: nil,
		},
		{
			name: "fragment-style issue URL (owner/repo#number)",
			url:  "https://github.com/microsoft/vscode#123",
			want: &model.ParseResult{
				Type:        "issue",
				Owner:       "microsoft",
				Repo:        "vscode",
				Number:      123,
				OriginalURL: "https://github.com/microsoft/vscode#123",
			},
			wantErr: nil,
		},

		// ============================================================
		// T-2.1.6: Invalid URLs
		// ============================================================
		{
			name:    "completely invalid string",
			url:     "not-a-url",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "wrong host (gitlab)",
			url:     "https://gitlab.com/owner/repo/issues/123",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "missing issue number",
			url:     "https://github.com/owner/repo/issues/",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "missing issue number (no trailing slash)",
			url:     "https://github.com/owner/repo/issues",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "non-numeric issue number",
			url:     "https://github.com/owner/repo/issues/abc",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "unsupported type: repo homepage",
			url:     "https://github.com/owner/repo",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "unsupported type: user profile",
			url:     "https://github.com/owner",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "only host, no path",
			url:     "https://github.com",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "extra path segment after number",
			url:     "https://github.com/owner/repo/issues/123/extra",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "unsupported path type: wiki",
			url:     "https://github.com/owner/repo/wiki",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "missing PR number",
			url:     "https://github.com/owner/repo/pull/",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
		{
			name:    "missing discussion number",
			url:     "https://github.com/org/discussions/",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},

		// ============================================================
		// T-2.1.7: Empty String
		// ============================================================
		{
			name:    "empty string",
			url:     "",
			want:    nil,
			wantErr: cli.ErrInvalidURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.url)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("ParseURL() error = nil, wantErr %v", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("ParseURL() unexpected error = %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseURL() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
