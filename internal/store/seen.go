// Package store keeps the bot state in JSON files.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Seen is the set of ad IDs that were already sent.
type Seen struct {
	path  string
	ids   map[string]struct{}
	fresh bool
}

// LoadSeen reads the set from path. A missing file yields an empty,
// fresh set.
func LoadSeen(path string) (*Seen, error) {
	s := &Seen{path: path, ids: make(map[string]struct{})}

	found, err := readJSON(path, &s.ids)
	if err != nil {
		return nil, err
	}
	s.fresh = !found
	return s, nil
}

// Fresh reports whether the set was never saved: the bot is starting
// for the first time.
func (s *Seen) Fresh() bool {
	return s.fresh
}

func (s *Seen) Has(id string) bool {
	_, ok := s.ids[id]
	return ok
}

func (s *Seen) Add(id string) {
	s.ids[id] = struct{}{}
}

func (s *Seen) Len() int {
	return len(s.ids)
}

// Clear forgets all IDs, so every current ad counts as new. Unlike a
// fresh set, a cleared one does not trigger the first-run behaviour.
func (s *Seen) Clear() {
	s.ids = make(map[string]struct{})
	s.fresh = false
}

func (s *Seen) Save() error {
	if err := writeJSON(s.path, s.ids); err != nil {
		return err
	}
	s.fresh = false
	return nil
}

// readJSON decodes path into v. It reports false, without error, when
// the file is missing or empty.
func readJSON(path string, v any) (bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(data) == 0) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return false, fmt.Errorf("decode %s: %w", path, err)
	}
	return true, nil
}

// writeJSON writes v to path atomically: a crash mid-write leaves the
// old file.
func writeJSON(path string, v any) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	if err := json.NewEncoder(tmp).Encode(v); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
