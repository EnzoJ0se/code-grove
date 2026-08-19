package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatches(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Matches(dir, When{Files: []string{"package.json"}, MissingFiles: []string{"artisan"}}) {
		t.Fatal("expected match")
	}
	if err := os.WriteFile(filepath.Join(dir, "artisan"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if Matches(dir, When{Files: []string{"package.json"}, MissingFiles: []string{"artisan"}}) {
		t.Fatal("expected missing file condition to fail")
	}
}
