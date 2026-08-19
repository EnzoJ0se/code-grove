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
	path := filepath.Join(t.TempDir(), "missing.yaml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WorkspacesRoot == "~/Development/workspaces" {
		t.Fatal("WorkspacesRoot was not expanded")
	}
	if cfg.Git.BranchNameTemplate != "{{ workspace.name }}" {
		t.Fatalf("unexpected branch template: %s", cfg.Git.BranchNameTemplate)
	}
	if cfg.ConfigDir != filepath.Dir(path) {
		t.Fatalf("ConfigDir = %q, want %q", cfg.ConfigDir, filepath.Dir(path))
	}
	if !cfg.WorkspaceHarness.AgentsFile.Enabled || !cfg.WorkspaceHarness.AgentsFile.UseCustom || cfg.WorkspaceHarness.AgentsFile.Path != "AGENTS.md" || cfg.WorkspaceHarness.AgentsFile.Overwrite {
		t.Fatalf("unexpected agents file defaults: %#v", cfg.WorkspaceHarness.AgentsFile)
	}
}

func TestLoadWorkspaceHarnessOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := []byte(`workspaceHarness:
  agentsFile:
    enabled: false
    useCustom: false
    path: .workspace/AGENTS.md
    overwrite: true
`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	agentsFile := cfg.WorkspaceHarness.AgentsFile
	if agentsFile.Enabled || agentsFile.UseCustom || agentsFile.Path != ".workspace/AGENTS.md" || !agentsFile.Overwrite {
		t.Fatalf("unexpected agents file config: %#v", agentsFile)
	}
}
