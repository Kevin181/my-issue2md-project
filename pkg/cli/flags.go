package cli

// Flags stores the CLI flag values.
type Flags struct {
	EnableReactions   bool // Include reactions in output
	EnableUserLinks   bool // Render usernames as GitHub links
	URL               string // The GitHub URL to fetch
	OutputFile        string // The output file path (empty for stdout)
}

// DefaultFlags returns Flags with default values.
func DefaultFlags() *Flags {
	return &Flags{
		EnableReactions: false,
		EnableUserLinks: false,
		URL:             "",
		OutputFile:      "",
	}
}
