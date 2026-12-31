package data

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDiscoverWorkspaces(t *testing.T) {
	openCalls := 0
	open := Workspace{Id: "open", Path: "/open"}
	configErr := errors.New("config unavailable")
	schoolErr := errors.New("search failed")
	var searched []string

	snapshot, err := discoverWorkspaces(
		func() ([]Workspace, error) {
			openCalls++
			return []Workspace{open}, nil
		},
		func() ([]Workspace, error) { return nil, configErr },
		func(path string) ([]Workspace, error) {
			searched = append(searched, path)
			if filepath.Base(path) == "school" {
				return nil, schoolErr
			}
			return []Workspace{{Id: "personal"}}, nil
		},
	)

	if openCalls != 1 || !slices.Equal(snapshot.Open, []Workspace{open}) {
		t.Fatalf("open source called %d times, snapshot = %+v", openCalls, snapshot.Open)
	}
	if !slices.Equal(searched, []string{filepath.Join("dev", "personal"), filepath.Join("dev", "school")}) {
		t.Fatalf("searched %v", searched)
	}
	if len(snapshot.Sections) != 2 || snapshot.Sections[0].Title != "Open" ||
		!slices.Equal(snapshot.Sections[0].List, snapshot.Open) || snapshot.Sections[1].Title != "Personal" {
		t.Fatalf("unexpected sections: %+v", snapshot.Sections)
	}
	if !errors.Is(err, configErr) || !errors.Is(err, schoolErr) ||
		!strings.Contains(err.Error(), "Configs:") || !strings.Contains(err.Error(), "School:") {
		t.Fatalf("expected both source errors, got %v", err)
	}
}
