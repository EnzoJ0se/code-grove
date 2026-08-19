package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
)

func TestSafeWorkspaceFilePathRejectsUnsafePaths(t *testing.T) {
	workspacePath := t.TempDir()
	for _, path := range []string{"", ".", "../AGENTS.md", "nested/../AGENTS.md", filepath.Join(string(filepath.Separator), "tmp", "AGENTS.md")} {
		if _, err := safeWorkspaceFilePath(workspacePath, path); err == nil {
			t.Fatalf("expected path %q to be rejected", path)
		}
	}
}

func TestWriteWorkspaceAgentsFileWritesDefault(t *testing.T) {
	cfg := config.Defaults()
	cfg.ConfigDir = t.TempDir()
	workspacePath := t.TempDir()
	written, err := WriteWorkspaceAgentsFile(cfg, workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !written {
		t.Fatal("expected agents file to be written")
	}
	content, err := os.ReadFile(filepath.Join(workspacePath, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), ".workspace/config.json") {
		t.Fatalf("agents file does not point to workspace metadata: %s", content)
	}
	if !strings.Contains(string(content), ".opencode/skills/<name>/SKILL.md") {
		t.Fatalf("agents file does not include opencode skill discovery: %s", content)
	}
	if !strings.Contains(string(content), "Responda de forma direta") {
		t.Fatalf("agents file does not include communication guidance: %s", content)
	}
	if !strings.Contains(string(content), "Nao aceite premissas sem verificar") {
		t.Fatalf("agents file does not include critical thinking guidance: %s", content)
	}
}

func TestWriteWorkspaceAgentsFileDisabled(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspaceHarness.AgentsFile.Enabled = false
	workspacePath := t.TempDir()
	written, err := WriteWorkspaceAgentsFile(cfg, workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if written {
		t.Fatal("expected agents file not to be written")
	}
	if _, err := os.Stat(filepath.Join(workspacePath, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected agents file not to exist, got err: %v", err)
	}
}

func TestWriteWorkspaceAgentsFileUsesCustomFromConfigDir(t *testing.T) {
	configDir := t.TempDir()
	custom := []byte("# Custom agents\n")
	if err := os.WriteFile(filepath.Join(configDir, "AGENTS.md"), custom, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.ConfigDir = configDir
	workspacePath := t.TempDir()
	written, err := WriteWorkspaceAgentsFile(cfg, workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !written {
		t.Fatal("expected agents file to be written")
	}
	content, err := os.ReadFile(filepath.Join(workspacePath, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != string(custom) {
		t.Fatalf("content = %q, want %q", content, custom)
	}
}

func TestWriteWorkspaceAgentsFileUseCustomFalseUsesDefault(t *testing.T) {
	configDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(configDir, "AGENTS.md"), []byte("# Custom agents\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.ConfigDir = configDir
	cfg.WorkspaceHarness.AgentsFile.UseCustom = false
	workspacePath := t.TempDir()
	written, err := WriteWorkspaceAgentsFile(cfg, workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !written {
		t.Fatal("expected agents file to be written")
	}
	content, err := os.ReadFile(filepath.Join(workspacePath, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "Custom agents") {
		t.Fatalf("expected default content, got custom content: %s", content)
	}
}

func TestWriteWorkspaceAgentsFileOverwriteBehavior(t *testing.T) {
	cfg := config.Defaults()
	cfg.ConfigDir = t.TempDir()
	workspacePath := t.TempDir()
	path := filepath.Join(workspacePath, "AGENTS.md")
	if err := os.WriteFile(path, []byte("manual"), 0o644); err != nil {
		t.Fatal(err)
	}
	written, err := WriteWorkspaceAgentsFile(cfg, workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if written {
		t.Fatal("expected existing agents file to be preserved")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "manual" {
		t.Fatalf("existing content was overwritten: %q", content)
	}

	cfg.WorkspaceHarness.AgentsFile.Overwrite = true
	written, err = WriteWorkspaceAgentsFile(cfg, workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !written {
		t.Fatal("expected agents file to be overwritten")
	}
	content, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) == "manual" {
		t.Fatal("expected existing content to be overwritten")
	}
}

func TestWriteWorkspaceAgentsFileRejectsSymlinkPath(t *testing.T) {
	cfg := config.Defaults()
	cfg.ConfigDir = t.TempDir()
	cfg.WorkspaceHarness.AgentsFile.Path = filepath.Join("linked", "AGENTS.md")
	workspacePath := t.TempDir()
	target := t.TempDir()
	if err := os.Symlink(target, filepath.Join(workspacePath, "linked")); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteWorkspaceAgentsFile(cfg, workspacePath); err == nil {
		t.Fatal("expected symlink path to be rejected")
	}
}
