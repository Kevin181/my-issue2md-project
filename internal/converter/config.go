package converter

// Config defines the configuration options for Markdown generation.
type Config struct {
	EnableReactions bool // Include reactions statistics
	EnableUserLinks bool // Render usernames as GitHub links
	MaxComments     int  // Maximum number of comments (for very long discussions)
}
