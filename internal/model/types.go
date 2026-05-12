package model

import "time"

// IssueData represents the complete data fetched from GitHub for an Issue/PR/Discussion.
type IssueData struct {
	// Basic metadata
	Type      string // "issue", "pull_request", "discussion"
	Number    int    // Issue/PR/Discussion number
	Title     string // Title
	Body      string // Body content (Markdown format)
	URL       string // Original URL

	// Author information
	Author User // Author

	// Time information
	CreatedAt time.Time // Created time
	UpdatedAt time.Time // Updated time

	// State and labels
	State  string  // "open", "closed", "merged"
	Labels []Label // List of labels

	// Comment data
	Comments  []Comment // All comments (including Review Comments)
	Reactions Reactions // Reactions statistics (optional)

	// Discussion-specific fields
	IsAnswered     bool     // Whether there is an official answer
	AnswerComment  *Comment // The official answer comment
}

// User represents a GitHub user.
type User struct {
	Login     string // Username
	AvatarURL string // Avatar URL
	Type      string // "User" or "Bot"
}

// Label represents an issue label.
type Label struct {
	Name  string // Label name
	Color string // Color (hexadecimal)
}

// Comment represents a single comment.
type Comment struct {
	ID        int64     // Comment ID
	Author    User      // Author
	Body      string    // Comment content
	CreatedAt time.Time // Created time
	UpdatedAt time.Time // Updated time
	IsAnswer  bool      // Whether this is the official answer for a Discussion
	Reactions Reactions // Reactions statistics (optional)
}

// Reactions represents reactions statistics.
type Reactions struct {
	ThumbsUp   int // 👍
	ThumbsDown int // 👎
	Laugh      int // 😄
	Hooray     int // 🎉
	Confused   int // 😕
	Heart      int // ❤️
	Rocket     int // 🚀
	Eyes       int // 👀
}

// ParseResult represents the result of URL parsing.
type ParseResult struct {
	Type        string // "issue", "pull_request", "discussion"
	Owner       string // Repository owner
	Repo        string // Repository name (for Issue/PR only)
	Number      int    // Issue/PR/Discussion number
	OriginalURL string // Original URL
}
