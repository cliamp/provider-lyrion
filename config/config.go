package config

type LyrionConfig struct {
	URL      string // e.g. "http://nas.local:9000"
	User     string
	Password string
	// ShowUnplayable includes tracks and playlists contributed by LMS server
	// plugins, which the server cannot stream to cliamp. Hidden by default.
	ShowUnplayable bool
}

// IsSet reports whether a Lyrion server URL is configured. Credentials are
// optional, so the URL alone is enough to construct a client.
func (l LyrionConfig) IsSet() bool {
	return l.URL != ""
}
