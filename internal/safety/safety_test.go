package safety

import (
	"path/filepath"
	"testing"
)

func TestValidateWorkspaceName(t *testing.T) {
	for _, name := range []string{"", ".", "..", "a/b"} {
		if err := ValidateWorkspaceName(name); err == nil {
			t.Fatalf("expected invalid name: %q", name)
		}
	}
	if err := ValidateWorkspaceName("task_123"); err != nil {
		t.Fatal(err)
	}
}

func TestIsDirectChild(t *testing.T) {
	root := filepath.Join("tmp", "workspaces")
	if !IsDirectChild(root, filepath.Join(root, "task_123")) {
		t.Fatal("expected direct child")
	}
	if IsDirectChild(root, filepath.Join(root, "task_123", "backend")) {
		t.Fatal("nested path must not be a direct child")
	}
	if IsDirectChild(root, filepath.Join("tmp", "other")) {
		t.Fatal("outside path must not be a direct child")
	}
}
