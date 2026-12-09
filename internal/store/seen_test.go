package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSeenRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seen.json")

	s, err := LoadSeen(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Len() != 0 || !s.Fresh() {
		t.Fatalf("missing file: got %d ids, fresh=%v; want 0, true", s.Len(), s.Fresh())
	}

	s.Add("1")
	s.Add("2")
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if s.Fresh() {
		t.Error("still fresh after Save")
	}

	s2, err := LoadSeen(path)
	if err != nil {
		t.Fatal(err)
	}
	if s2.Fresh() || s2.Len() != 2 || !s2.Has("1") || !s2.Has("2") || s2.Has("3") {
		t.Fatalf("reloaded set is wrong: fresh=%v ids=%v", s2.Fresh(), s2.ids)
	}
}

func TestSeenClearIsNotFresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seen.json")
	s, _ := LoadSeen(path)
	s.Add("1")
	s.Clear()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	s2, err := LoadSeen(path)
	if err != nil {
		t.Fatal(err)
	}
	if s2.Len() != 0 || s2.Fresh() {
		t.Fatalf("after Clear+Save: got %d ids, fresh=%v; want 0, false", s2.Len(), s2.Fresh())
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")

	s, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.SearchURL != "" {
		t.Fatalf("missing file: got %q", s.SearchURL)
	}

	s.SearchURL = "https://www.bazaraki.com/ajax-items-list/?rubric=3529"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	s2, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if s2.SearchURL != s.SearchURL {
		t.Fatalf("got %q, want %q", s2.SearchURL, s.SearchURL)
	}

	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}
}
