package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverFindsGitDirsWithinDepth(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "a", "b", "repo", ".git")
	outside := filepath.Join(root, "a", "b", "c", "repo", ".git")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	projects, err := Discover([]string{root}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d: %#v", len(projects), projects)
	}
	if projects[0].Name != "repo" || projects[0].Path != filepath.Dir(inside) {
		t.Fatalf("unexpected project: %#v", projects[0])
	}
}
