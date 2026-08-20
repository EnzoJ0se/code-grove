package workspace

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

func TestBuildAddPlanUsesMetadataBranchAndBase(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	base := "develop"
	if err := metadata.Write(workspacePath, metadata.Workspace{
		Version:        1,
		WorkspaceName:  "task-123",
		WorkBranch:     "task-123-custom",
		BaseBranch:     &base,
		BootstrapOnAdd: false,
		CreatedAt:      "2026-08-18T12:00:00-0300",
	}); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{localBranches: map[string]bool{
		"/repo/backend:develop": true,
	}}
	plan, err := BuildAddPlan(context.Background(), cfg, gitclient.Client{Runner: runner}, Workspace{Name: "task-123", Path: workspacePath}, []discovery.Project{{
		Name: "backend",
		Path: "/repo/backend",
	}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 1 {
		t.Fatalf("expected one item, got %d", len(plan.Items))
	}
	item := plan.Items[0]
	if item.BaseBranch != "develop" || item.WorkBranch != "task-123-custom" || item.Action != AddCreateBranchAction {
		t.Fatalf("unexpected add plan item: %#v", item)
	}
}

func TestBuildAddPlanCanIgnoreMetadataBase(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	base := "develop"
	if err := metadata.Write(workspacePath, metadata.Workspace{
		Version:        1,
		WorkspaceName:  "task-123",
		WorkBranch:     "task-123-custom",
		BaseBranch:     &base,
		BootstrapOnAdd: false,
		CreatedAt:      "2026-08-18T12:00:00-0300",
	}); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{localBranches: map[string]bool{
		"/repo/backend:main": true,
	}}
	plan, err := BuildAddPlanWithOptions(context.Background(), cfg, gitclient.Client{Runner: runner}, Workspace{Name: "task-123", Path: workspacePath}, []discovery.Project{{
		Name: "backend",
		Path: "/repo/backend",
	}}, AddPlanOptions{Mode: AddBaseBranchAutoDetect})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 1 {
		t.Fatalf("expected one item, got %d", len(plan.Items))
	}
	item := plan.Items[0]
	if item.BaseBranch != "main" || item.WorkBranch != "task-123-custom" || item.Action != AddCreateBranchAction {
		t.Fatalf("unexpected add plan item: %#v", item)
	}
}

func TestExecuteAddPlanAppendsMetadata(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	if err := metadata.Write(workspacePath, metadata.Workspace{
		Version:        1,
		WorkspaceName:  "task-123",
		WorkBranch:     "task-123",
		BootstrapOnAdd: false,
		CreatedAt:      "2026-08-18T12:00:00-0300",
		Projects: []metadata.Project{{
			Name:       "frontend",
			Source:     "/repo/frontend",
			Path:       filepath.Join(workspacePath, "frontend"),
			BaseBranch: "main",
			WorkBranch: "task-123",
		}},
	}); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{localBranches: map[string]bool{
		"/repo/backend:main": true,
	}}
	plan := AddPlan{
		WorkspaceName: "task-123",
		WorkspacePath: workspacePath,
		WorkBranch:    "task-123",
		Items: []AddPlanItem{{
			Project:     discovery.Project{Name: "backend", Path: "/repo/backend"},
			BaseBranch:  "main",
			WorkBranch:  "task-123",
			Action:      AddCreateBranchAction,
			Destination: filepath.Join(workspacePath, "backend"),
		}},
	}
	result := ExecuteAddPlan(context.Background(), cfg, gitclient.Client{Runner: runner}, plan)
	if result.Created != 1 || result.Failed != 0 || result.Skipped != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	wantAdd := []string{"git", "worktree", "add", "-b", "task-123", filepath.Join(workspacePath, "backend"), "main"}
	if !reflect.DeepEqual(runner.commands[0], wantAdd) {
		t.Fatalf("unexpected command: %#v", runner.commands[0])
	}
	meta, ok, err := metadata.Read(workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("metadata not found")
	}
	if len(meta.Projects) != 2 || meta.Projects[1].Name != "backend" {
		t.Fatalf("metadata was not appended: %#v", meta.Projects)
	}
}
