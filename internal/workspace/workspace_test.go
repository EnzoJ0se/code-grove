package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveAcceptsDirectChildWorkspace(t *testing.T) {
	root := t.TempDir()
	workspacePath := filepath.Join(root, "task-123")
	if err := os.MkdirAll(workspacePath, 0o755); err != nil {
		t.Fatal(err)
	}
	ws, err := Resolve(root, "task-123")
	if err != nil {
		t.Fatal(err)
	}
	if ws.Name != "task-123" || filepath.Base(ws.Path) != "task-123" {
		t.Fatalf("unexpected workspace: %#v", ws)
	}
}

func TestResolveBlocksRelativeTraversalOutsideRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(root, "../outside"); err == nil {
		t.Fatal("expected traversal outside root to be rejected")
	}
}

func TestResolveBlocksAbsolutePathOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(root, outside); err == nil {
		t.Fatal("expected absolute path outside root to be rejected")
	}
}

func TestResolveBlocksSymlinkWorkspace(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(t.TempDir(), "target")
	link := filepath.Join(root, "link")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := Resolve(root, "link"); err == nil {
		t.Fatal("expected symlink workspace to be rejected")
	}
}
