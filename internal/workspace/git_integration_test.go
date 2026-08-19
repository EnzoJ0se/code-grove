package workspace

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

func TestGitIntegrationCreateAndRemoveCleanWorktree(t *testing.T) {
	requireGit(t)
	ctx := context.Background()
	cfg := config.Defaults()
	cfg.WorkspacesRoot = filepath.Join(t.TempDir(), "workspaces")
	repo := createGitRepo(t, "backend")
	git := gitclient.Client{}

	createPlan, err := BuildCreatePlan(ctx, cfg, git, "task-123", []discovery.Project{{Name: "backend", Path: repo}}, "main")
	if err != nil {
		t.Fatal(err)
	}
	createResult := ExecuteCreatePlan(ctx, cfg, git, createPlan)
	if createResult.Created != 1 || createResult.Failed != 0 {
		t.Fatalf("unexpected create result: %#v", createResult)
	}
	projectPath := filepath.Join(cfg.WorkspacesRoot, "task-123", "backend")
	if !git.IsWorkTree(ctx, projectPath) {
		t.Fatal("expected created project to be a Git worktree")
	}

	removePlan, err := BuildRemoveProjectPlan(ctx, cfg, git, Workspace{Name: "task-123", Path: createPlan.WorkspacePath}, []string{"backend"})
	if err != nil {
		t.Fatal(err)
	}
	if len(removePlan.Items) != 1 || removePlan.Items[0].Action != RemoveProjectActionRemove {
		t.Fatalf("unexpected remove plan: %#v", removePlan)
	}
	removeResult := ExecuteRemoveProjectPlan(ctx, git, removePlan)
	if removeResult.Removed != 1 || removeResult.Failed != 0 {
		t.Fatalf("unexpected remove result: %#v", removeResult)
	}
	if _, err := os.Stat(projectPath); !os.IsNotExist(err) {
		t.Fatalf("expected project path to be removed, stat err: %v", err)
	}
	meta, ok, err := metadata.Read(createPlan.WorkspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || len(meta.Projects) != 0 {
		t.Fatalf("expected metadata projects to be empty: %#v", meta)
	}
}

func TestGitIntegrationDirtyWorktreeIsBlocked(t *testing.T) {
	requireGit(t)
	ctx := context.Background()
	cfg := config.Defaults()
	cfg.WorkspacesRoot = filepath.Join(t.TempDir(), "workspaces")
	repo := createGitRepo(t, "backend")
	git := gitclient.Client{}

	createPlan, err := BuildCreatePlan(ctx, cfg, git, "task-123", []discovery.Project{{Name: "backend", Path: repo}}, "main")
	if err != nil {
		t.Fatal(err)
	}
	createResult := ExecuteCreatePlan(ctx, cfg, git, createPlan)
	if createResult.Created != 1 || createResult.Failed != 0 {
		t.Fatalf("unexpected create result: %#v", createResult)
	}
	projectPath := filepath.Join(cfg.WorkspacesRoot, "task-123", "backend")
	if err := os.WriteFile(filepath.Join(projectPath, "dirty.txt"), []byte("dirty"), 0o644); err != nil {
		t.Fatal(err)
	}

	removePlan, err := BuildRemoveProjectPlan(ctx, cfg, git, Workspace{Name: "task-123", Path: createPlan.WorkspacePath}, []string{"backend"})
	if err != nil {
		t.Fatal(err)
	}
	if len(removePlan.Items) != 1 || removePlan.Items[0].Action != RemoveProjectActionBlockedDirty {
		t.Fatalf("unexpected remove plan: %#v", removePlan)
	}
}

func TestGitIntegrationNormalCloneIsLeftover(t *testing.T) {
	requireGit(t)
	ctx := context.Background()
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	if err := os.MkdirAll(workspacePath, 0o755); err != nil {
		t.Fatal(err)
	}
	clonePath := filepath.Join(workspacePath, "clone")
	initGitRepo(t, clonePath)

	plan, err := BuildRemoveWorkspacePlan(ctx, cfg, gitclient.Client{}, Workspace{Name: "task-123", Path: workspacePath})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Leftovers) != 1 || plan.Leftovers[0] != clonePath {
		t.Fatalf("expected clone as leftover, got %#v", plan.Leftovers)
	}
	if len(plan.Projects) != 1 || plan.Projects[0].Action != RemoveWorkspaceActionSkipNotLinked {
		t.Fatalf("unexpected projects: %#v", plan.Projects)
	}
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
}

func createGitRepo(t *testing.T, name string) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), name)
	initGitRepo(t, repo)
	return repo
}

func initGitRepo(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, path, "init", "-b", "main")
	runGit(t, path, "config", "user.email", "test@example.com")
	runGit(t, path, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(path, "README.md"), []byte("test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, path, "add", "README.md")
	runGit(t, path, "commit", "-m", "initial")
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}
