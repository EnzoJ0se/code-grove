package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPathHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ExpandPath("~/Development/workspaces")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "Development", "workspaces")
	if got != want {
		t.Fatalf("ExpandPath() = %q, want %q", got, want)
	}
}

func TestLoadMissingConfigUsesExpandedDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WorkspacesRoot == "~/Development/workspaces" {
		t.Fatal("WorkspacesRoot was not expanded")
	}
	if cfg.Git.BranchNameTemplate != "{{ workspace.name }}" {
		t.Fatalf("unexpected branch template: %s", cfg.Git.BranchNameTemplate)
	}
}
