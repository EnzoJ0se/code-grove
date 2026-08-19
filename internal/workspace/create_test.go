package workspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

func TestSanitizeNameReplacesSlash(t *testing.T) {
	got := SanitizeName("Task/ABC 123")
	if got != "task-abc-123" {
		t.Fatalf("SanitizeName() = %q", got)
	}
}

func TestBuildCreatePlan(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	runner := &fakeRunner{localBranches: map[string]bool{
		"/repo/backend:main": true,
	}}
	plan, err := BuildCreatePlan(context.Background(), cfg, gitclient.Client{Runner: runner}, "Task/123", []discovery.Project{{
		Name: "backend",
		Path: "/repo/backend",
	}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if plan.WorkspaceName != "task-123" {
		t.Fatalf("unexpected workspace name: %s", plan.WorkspaceName)
	}
	if len(plan.Items) != 1 {
		t.Fatalf("expected one item, got %d", len(plan.Items))
	}
	item := plan.Items[0]
	if item.Action != CreateBranchAction || item.BaseBranch != "main" || item.WorkBranch != "task-123" {
		t.Fatalf("unexpected plan item: %#v", item)
	}
}

func TestBuildCreatePlanRejectsDotNames(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	for _, name := range []string{".", ".."} {
		if _, err := BuildCreatePlan(context.Background(), cfg, gitclient.Client{Runner: &fakeRunner{}}, name, nil, ""); err == nil {
			t.Fatalf("expected %q to be rejected", name)
		}
	}
}

func TestExecuteCreatePlanWritesMetadata(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	runner := &fakeRunner{localBranches: map[string]bool{
		"/repo/backend:main": true,
	}}
	plan := CreatePlan{
		WorkspaceName: "task-123",
		WorkspacePath: filepath.Join(cfg.WorkspacesRoot, "task-123"),
		WorkBranch:    "task-123",
		Items: []CreatePlanItem{{
			Project:     discovery.Project{Name: "backend", Path: "/repo/backend"},
			BaseBranch:  "main",
			WorkBranch:  "task-123",
			Action:      CreateBranchAction,
			Destination: filepath.Join(cfg.WorkspacesRoot, "task-123", "backend"),
		}},
	}
	result := ExecuteCreatePlan(context.Background(), cfg, gitclient.Client{Runner: runner}, plan)
	if result.Created != 1 || result.Failed != 0 || result.Skipped != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	wantAdd := []string{"git", "worktree", "add", "-b", "task-123", filepath.Join(cfg.WorkspacesRoot, "task-123", "backend"), "main"}
	if !reflect.DeepEqual(runner.commands[0], wantAdd) {
		t.Fatalf("unexpected command: %#v", runner.commands[0])
	}
	meta, ok, err := metadata.Read(plan.WorkspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("metadata not written")
	}
	if meta.WorkspaceName != "task-123" || len(meta.Projects) != 1 || meta.Projects[0].Name != "backend" {
		t.Fatalf("unexpected metadata: %#v", meta)
	}
	content, err := os.ReadFile(filepath.Join(plan.WorkspacePath, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), ".workspace/config.json") {
		t.Fatalf("unexpected agents file content: %s", content)
	}
	if !strings.Contains(string(content), "Descoberta De Skills") {
		t.Fatalf("agents file does not include skill discovery guidance: %s", content)
	}
}

func TestExecuteCreatePlanDoesNotOverwriteMetadata(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkspacesRoot = t.TempDir()
	workspacePath := filepath.Join(cfg.WorkspacesRoot, "task-123")
	base := "develop"
	original := metadata.Workspace{
		Version:        1,
		WorkspaceName:  "existing",
		WorkBranch:     "existing",
		BaseBranch:     &base,
		BootstrapOnAdd: false,
		CreatedAt:      "2026-08-18T12:00:00-0300",
	}
	if err := metadata.Write(workspacePath, original); err != nil {
		t.Fatal(err)
	}
	plan := CreatePlan{
		WorkspaceName: "task-123",
		WorkspacePath: workspacePath,
		WorkBranch:    "task-123",
	}
	result := ExecuteCreatePlan(context.Background(), cfg, gitclient.Client{Runner: &fakeRunner{}}, plan)
	if result.Failed != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	got, ok, err := metadata.Read(workspacePath)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("metadata not found")
	}
	if got.WorkspaceName != original.WorkspaceName || got.WorkBranch != original.WorkBranch {
		t.Fatalf("metadata was overwritten: %#v", got)
	}
}

type fakeRunner struct {
	localBranches  map[string]bool
	remoteBranches map[string]bool
	worktrees      map[string]bool
	dirty          map[string]bool
	commonDirs     map[string]string
	commands       [][]string
}

func (f *fakeRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	if name == "git" && len(args) >= 4 && args[0] == "show-ref" {
		branch := args[len(args)-1]
		branch = branch[len("refs/heads/"):]
		if f.localBranches[dir+":"+branch] {
			return nil
		}
		return errors.New("branch not found")
	}
	if name == "git" && len(args) >= 5 && args[0] == "ls-remote" {
		branch := args[len(args)-1]
		if f.remoteBranches[dir+":"+branch] {
			return nil
		}
		return errors.New("remote branch not found")
	}
	f.commands = append(f.commands, append([]string{name}, args...))
	if name == "git" && len(args) == 3 && args[0] == "worktree" && args[1] == "remove" {
		return os.RemoveAll(args[2])
	}
	return nil
}

func (f *fakeRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	if name == "git" && len(args) == 2 && args[0] == "status" && args[1] == "--porcelain" {
		if f.dirty[dir] {
			return []byte(" M file.go"), nil
		}
		return []byte(""), nil
	}
	if name == "git" && len(args) == 2 && args[0] == "rev-parse" && args[1] == "--is-inside-work-tree" {
		if f.worktrees[dir] {
			return []byte("true"), nil
		}
		return nil, errors.New("not a worktree")
	}
	if name == "git" && len(args) == 2 && args[0] == "rev-parse" && args[1] == "--path-format=absolute" {
		return nil, errors.New("not implemented")
	}
	if name == "git" && len(args) == 2 && args[0] == "rev-parse" && args[1] == "--git-common-dir" {
		if commonDir := f.commonDirs[dir]; commonDir != "" {
			return []byte(commonDir), nil
		}
		return nil, errors.New("common dir not found")
	}
	if name == "git" && len(args) == 3 && args[0] == "rev-parse" && args[1] == "--path-format=absolute" && args[2] == "--git-common-dir" {
		if commonDir := f.commonDirs[dir]; commonDir != "" {
			return []byte(commonDir), nil
		}
		return nil, errors.New("common dir not found")
	}
	return nil, errors.New("not implemented")
}
