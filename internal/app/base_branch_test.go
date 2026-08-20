package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/metadata"
	"github.com/enzojose/code-grove/internal/workspace"
)

func TestResolveCreateBaseOverrideCustom(t *testing.T) {
	branch, err := resolveCreateBaseOverride(context.Background(), config.Defaults(), fakePrompter{selectValue: "custom", inputValue: "develop"}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if branch != "develop" {
		t.Fatalf("branch = %q, want develop", branch)
	}
}

func TestResolveCreateBaseOverrideAutoDetect(t *testing.T) {
	branch, err := resolveCreateBaseOverride(context.Background(), config.Defaults(), fakePrompter{selectValue: "auto"}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if branch != "" {
		t.Fatalf("branch = %q, want empty auto-detect", branch)
	}
}

func TestResolveCreateBaseOverrideCancel(t *testing.T) {
	_, err := resolveCreateBaseOverride(context.Background(), config.Defaults(), fakePrompter{selectValue: "cancel"}, "", true)
	if !errors.Is(err, interactive.ErrCancelled) {
		t.Fatalf("expected ErrCancelled, got %v", err)
	}
}

func TestResolveAddPlanOptionsWorkspaceBase(t *testing.T) {
	cfg := config.Defaults()
	workspacePath := t.TempDir()
	base := "main"
	if err := metadata.Write(workspacePath, metadata.Workspace{BaseBranch: &base}); err != nil {
		t.Fatal(err)
	}
	options, err := resolveAddPlanOptions(context.Background(), cfg, fakePrompter{selectValue: "workspace"}, workspace.Workspace{Name: filepath.Base(workspacePath), Path: workspacePath}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if options.Mode != workspace.AddBaseBranchWorkspace || options.BaseBranch != "" {
		t.Fatalf("unexpected options: %#v", options)
	}
}

func TestResolveAddPlanOptionsAutoDetect(t *testing.T) {
	options, err := resolveAddPlanOptions(context.Background(), config.Defaults(), fakePrompter{selectValue: "auto"}, workspace.Workspace{Name: "task", Path: t.TempDir()}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if options.Mode != workspace.AddBaseBranchAutoDetect || options.BaseBranch != "" {
		t.Fatalf("unexpected options: %#v", options)
	}
}

func TestResolveAddPlanOptionsCustom(t *testing.T) {
	options, err := resolveAddPlanOptions(context.Background(), config.Defaults(), fakePrompter{selectValue: "custom", inputValue: "release"}, workspace.Workspace{Name: "task", Path: t.TempDir()}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if options.Mode != workspace.AddBaseBranchCustom || options.BaseBranch != "release" {
		t.Fatalf("unexpected options: %#v", options)
	}
}

func TestResolveAddPlanOptionsBaseOverrideSkipsPrompt(t *testing.T) {
	options, err := resolveAddPlanOptions(context.Background(), config.Defaults(), fakePrompter{selectValue: "auto"}, workspace.Workspace{Name: "task", Path: t.TempDir()}, "hotfix", true)
	if err != nil {
		t.Fatal(err)
	}
	if options.Mode != workspace.AddBaseBranchCustom || options.BaseBranch != "hotfix" {
		t.Fatalf("unexpected options: %#v", options)
	}
}
