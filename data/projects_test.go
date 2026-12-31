package data

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDiscoverProjectDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, "dev", "personal")
	for _, name := range []string{"plain-project/nested", "repo", ".hidden"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	projects, err := discoverProjectDirs(filepath.Join("dev", "personal"))
	if err != nil || len(projects) != 2 || projects[0].Title != "plain project" || projects[1].Title != "repo" {
		t.Fatalf("projects = %v, error = %v", projects, err)
	}
	if branch := currentBranch(projects[0].Path); branch != "" {
		t.Fatalf("non-Git directory returned branch %q", branch)
	}
	if out, err := exec.Command("git", "-C", projects[1].Path, "init", "-b", "test-branch").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if branch := currentBranch(projects[1].Path); branch != "test-branch" {
		t.Fatalf("branch = %q, want test-branch", branch)
	}
}
