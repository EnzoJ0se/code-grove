package workspace

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
)

func TestBuildRemoveWorkspacePlanSeparatesLeftovers(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	projectPath := filepath.Join(workspacePath, "backend")
	clonePath := filepath.Join(workspacePath, "clone")
	if err := osMkdirAll(projectPath); err != nil {
		t.Fatal(err)
	}
	if err := osMkdirAll(clonePath); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{
		worktrees: map[string]bool{projectPath: true, clonePath: true},
		commonDirs: map[string]string{
			projectPath: "/repo/backend/.git",
			clonePath:   filepath.Join(clonePath, ".git"),
		},
	}
	plan, err := BuildRemoveWorkspacePlan(context.Background(), cfg, gitclient.Client{Runner: runner}, Workspace{Name: "task-123", Path: workspacePath})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Projects) != 2 || len(plan.Leftovers) != 1 || plan.Leftovers[0] != clonePath {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

func TestExecuteRemoveWorkspacePlanKeepsWorkspaceWithLeftovers(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	projectPath := filepath.Join(workspacePath, "backend")
	leftoverPath := filepath.Join(workspacePath, "notes.txt")
	if err := osMkdirAll(projectPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(leftoverPath, []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	plan := RemoveWorkspacePlan{
		Workspace: Workspace{Name: "task-123", Path: workspacePath},
		Projects: []RemoveWorkspacePlanItem{{
			Project: ProjectInfo{Name: "backend", Path: projectPath, Source: "/repo/backend", IsGit: true, IsLinkedWorktree: true},
			Action:  RemoveWorkspaceActionRemove,
		}},
		Leftovers: []string{leftoverPath},
	}
	result := ExecuteRemoveWorkspacePlan(context.Background(), gitclient.Client{Runner: runner}, plan, false)
	if result.RemovedWorkspace || len(result.Remaining) != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestValidateWorkspaceTargetBlocksOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "task-123")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ValidateWorkspaceTarget(root, Workspace{Name: "task-123", Path: outside}, true); err == nil {
		t.Fatal("expected outside workspace to be blocked")
	}
}

func TestValidateWorkspaceTargetBlocksNestedWorkspace(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "parent", "task-123")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ValidateWorkspaceTarget(root, Workspace{Name: "task-123", Path: nested}, true); err == nil {
		t.Fatal("expected nested workspace to be blocked")
	}
}

func osMkdirAll(path string) error {
	return os.MkdirAll(path, 0o755)
}
