package store

// Settings holds what the user changed through the bot. They override
// the environment configuration.
type Settings struct {
	path string

	// SearchURL is the search with the user's filters; empty means use
	// the configured one.
	SearchURL string `json:"search_url,omitempty"`
}

// LoadSettings reads settings from path. A missing file yields empty
// settings.
func LoadSettings(path string) (*Settings, error) {
	s := &Settings{path: path}
	if _, err := readJSON(path, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Settings) Save() error {
	return writeJSON(s.path, s)
}
