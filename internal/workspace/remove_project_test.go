package workspace

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

func TestBuildRemoveProjectPlanBlocksDirtyWorktree(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	projectPath := filepath.Join(workspacePath, "backend")
	if err := osMkdirAll(projectPath); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{
		worktrees:  map[string]bool{projectPath: true},
		dirty:      map[string]bool{projectPath: true},
		commonDirs: map[string]string{projectPath: "/repo/backend/.git"},
	}
	plan, err := BuildRemoveProjectPlan(context.Background(), cfg, gitclient.Client{Runner: runner}, Workspace{Name: "task-123", Path: workspacePath}, []string{"backend"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 1 || plan.Items[0].Action != RemoveProjectActionBlockedDirty {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

func TestExecuteRemoveProjectPlanRemovesWorktreeAndMetadata(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	projectPath := filepath.Join(workspacePath, "backend")
	if err := osMkdirAll(projectPath); err != nil {
		t.Fatal(err)
	}
	if err := metadata.Write(workspacePath, metadata.Workspace{
		Version:        1,
		WorkspaceName:  "task-123",
		WorkBranch:     "task-123",
		BootstrapOnAdd: false,
		Projects: []metadata.Project{{
			Name:       "backend",
			Source:     "/repo/backend",
			Path:       projectPath,
			BaseBranch: "main",
			WorkBranch: "task-123",
		}},
	}); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	plan := RemoveProjectPlan{Workspace: Workspace{Name: "task-123", Path: workspacePath}, Items: []RemoveProjectPlanItem{{
		Project: ProjectInfo{Name: "backend", Path: projectPath, Source: "/repo/backend", IsGit: true, IsLinkedWorktree: true},
		Action:  RemoveProjectActionRemove,
	}}}
	result := ExecuteRemoveProjectPlan(context.Background(), gitclient.Client{Runner: runner}, plan)
	if result.Removed != 1 || result.Failed != 0 || result.Skipped != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	want := []string{"git", "worktree", "remove", projectPath}
	if !reflect.DeepEqual(runner.commands[0], want) {
		t.Fatalf("unexpected command: %#v", runner.commands[0])
	}
	meta, ok, err := metadata.Read(workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || len(meta.Projects) != 0 {
		t.Fatalf("metadata was not updated: %#v", meta)
	}
}
