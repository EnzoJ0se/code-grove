package app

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
	"github.com/enzojose/code-grove/internal/workspace"
)

func TestRunCreateRunsCreatingHookBeforeWorktreeAdd(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "projects", "backend")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkspacesRoot = filepath.Join(root, "workspaces")
	cfg.ProjectSearchRoots = []string{filepath.Join(root, "projects")}
	cfg.Hooks = map[string][]config.Hook{
		"workspace.creating": {{Command: "hook", Args: []string{"creating"}}},
	}
	runner := &lifecycleRunner{branches: map[string]bool{repo + ":main": true}}
	err := runCreate(context.Background(), &appState{runner: runner}, cfg, fakePrompter{}, "task-123", createOptions{projectNames: []string{"backend"}, yes: true})
	if err != nil {
		t.Fatal(err)
	}
	if !eventBefore(runner.events, "hook creating", "git worktree add") {
		t.Fatalf("expected creating hook before worktree add, events: %#v", runner.events)
	}
}

func TestRunCreateStopsWhenCreatingHookFails(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "projects", "backend")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkspacesRoot = filepath.Join(root, "workspaces")
	cfg.ProjectSearchRoots = []string{filepath.Join(root, "projects")}
	cfg.Hooks = map[string][]config.Hook{
		"workspace.creating": {{Command: "fail-hook"}},
	}
	runner := &lifecycleRunner{branches: map[string]bool{repo + ":main": true}}
	err := runCreate(context.Background(), &appState{runner: runner}, cfg, fakePrompter{}, "task-123", createOptions{projectNames: []string{"backend"}, yes: true})
	if err == nil {
		t.Fatal("expected hook failure")
	}
	if containsEvent(runner.events, "git worktree add") {
		t.Fatalf("worktree add ran after hook failure: %#v", runner.events)
	}
}

func TestRunAddRunsAddingHookBeforeWorktreeAdd(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "projects", "backend")
	workspacePath := filepath.Join(root, "workspaces", "task-123")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(workspacePath, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkspacesRoot = filepath.Join(root, "workspaces")
	cfg.ProjectSearchRoots = []string{filepath.Join(root, "projects")}
	cfg.Bootstrap.OnAdd = false
	cfg.Hooks = map[string][]config.Hook{
		"project.adding": {{Command: "hook", Args: []string{"adding", "{{ project.name }}"}}},
	}
	runner := &lifecycleRunner{branches: map[string]bool{repo + ":main": true}}
	err := runAdd(context.Background(), &appState{runner: runner}, cfg, fakePrompter{}, workspace.Workspace{Name: "task-123", Path: workspacePath}, addOptions{projectNames: []string{"backend"}, yes: true})
	if err != nil {
		t.Fatal(err)
	}
	if !eventBefore(runner.events, "hook adding backend", "git worktree add") {
		t.Fatalf("expected adding hook before worktree add, events: %#v", runner.events)
	}
}

func TestRunAddStopsWhenAddingHookFails(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "projects", "backend")
	workspacePath := filepath.Join(root, "workspaces", "task-123")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(workspacePath, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkspacesRoot = filepath.Join(root, "workspaces")
	cfg.ProjectSearchRoots = []string{filepath.Join(root, "projects")}
	cfg.Bootstrap.OnAdd = false
	cfg.Hooks = map[string][]config.Hook{
		"project.adding": {{Command: "fail-hook"}},
	}
	runner := &lifecycleRunner{branches: map[string]bool{repo + ":main": true}}
	err := runAdd(context.Background(), &appState{runner: runner}, cfg, fakePrompter{}, workspace.Workspace{Name: "task-123", Path: workspacePath}, addOptions{projectNames: []string{"backend"}, yes: true})
	if err == nil {
		t.Fatal("expected hook failure")
	}
	if containsEvent(runner.events, "git worktree add") {
		t.Fatalf("worktree add ran after hook failure: %#v", runner.events)
	}
}

func TestCreateHookContextIncludesWorkspaceFields(t *testing.T) {
	plan := workspace.CreatePlan{
		WorkspaceName: "task-123",
		WorkspacePath: "/workspaces/task-123",
		WorkBranch:    "task-123",
		Items: []workspace.CreatePlanItem{{
			BaseBranch: "main",
			Action:     workspace.CreateBranchAction,
		}},
	}
	hookCtx := createHookContext(plan)
	if hookCtx.Workspace.Name != "task-123" || hookCtx.Workspace.Path != "/workspaces/task-123" || hookCtx.Workspace.Branch != "task-123" || hookCtx.Workspace.BaseBranch != "main" {
		t.Fatalf("unexpected hook context: %#v", hookCtx)
	}
}

func TestRunProjectAddingHooksRunsForExecutableItemsOnly(t *testing.T) {
	runner := &hookFakeRunner{}
	cfg := config.Defaults()
	cfg.Hooks = map[string][]config.Hook{
		"project.adding": {{Command: "hook", Args: []string{"{{ project.name }}", "{{ project.path }}", "{{ project.source }}"}}},
	}
	plan := workspace.AddPlan{
		WorkspaceName: "task-123",
		WorkspacePath: "/workspaces/task-123",
		WorkBranch:    "task-123",
		Items: []workspace.AddPlanItem{
			{
				Project:     discovery.Project{Name: "backend", Path: "/repo/backend"},
				BaseBranch:  "main",
				WorkBranch:  "task-123",
				Destination: "/workspaces/task-123/backend",
				Action:      workspace.AddCreateBranchAction,
			},
			{
				Project:     discovery.Project{Name: "frontend", Path: "/repo/frontend"},
				Destination: "/workspaces/task-123/frontend",
				Action:      workspace.AddSkipDestExistsAction,
			},
		},
	}
	if err := runProjectAddingHooks(context.Background(), &appState{runner: runner}, cfg, plan); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"hook", "backend", "/workspaces/task-123/backend", "/repo/backend"}}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %#v, want %#v", runner.commands, want)
	}
}

func TestRunProjectAddingHooksStopsOnFailure(t *testing.T) {
	runner := &hookFakeRunner{fail: true}
	cfg := config.Defaults()
	cfg.Hooks = map[string][]config.Hook{
		"project.adding": {{Command: "hook"}},
	}
	plan := workspace.AddPlan{Items: []workspace.AddPlanItem{{Action: workspace.AddCreateBranchAction}}}
	if err := runProjectAddingHooks(context.Background(), &appState{runner: runner}, cfg, plan); err == nil {
		t.Fatal("expected hook failure")
	}
	if len(runner.commands) != 1 {
		t.Fatalf("expected one hook command, got %#v", runner.commands)
	}
}

func TestIsExecutableAddAction(t *testing.T) {
	for _, action := range []workspace.AddAction{workspace.AddCreateBranchAction, workspace.AddReuseBranchAction} {
		if !isExecutableAddAction(action) {
			t.Fatalf("expected %s to be executable", action)
		}
	}
	for _, action := range []workspace.AddAction{workspace.AddSkipNoBaseAction, workspace.AddSkipDestExistsAction, workspace.AddSkipBranchExistsAction, workspace.AddSkipBranchMissingAction} {
		if isExecutableAddAction(action) {
			t.Fatalf("expected %s to be skipped", action)
		}
	}
}

type hookFakeRunner struct {
	commands [][]string
	fail     bool
}

type lifecycleRunner struct {
	branches map[string]bool
	events   []string
}

func (r *lifecycleRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	if name == "git" && len(args) >= 4 && args[0] == "show-ref" {
		branch := strings.TrimPrefix(args[len(args)-1], "refs/heads/")
		if r.branches[dir+":"+branch] {
			return nil
		}
		return errors.New("branch not found")
	}
	if name == "git" && len(args) >= 5 && args[0] == "ls-remote" {
		return errors.New("remote branch not found")
	}
	if name == "fail-hook" {
		r.events = append(r.events, "fail-hook")
		return errors.New("hook failed")
	}
	if name == "hook" {
		r.events = append(r.events, strings.Join(append([]string{name}, args...), " "))
		return nil
	}
	if name == "git" && len(args) >= 2 && args[0] == "worktree" && args[1] == "add" {
		r.events = append(r.events, "git worktree add")
	}
	return nil
}

func (r *lifecycleRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	return nil, errors.New("not implemented")
}

func eventBefore(events []string, first string, second string) bool {
	firstIndex := -1
	secondIndex := -1
	for i, event := range events {
		if event == first && firstIndex == -1 {
			firstIndex = i
		}
		if event == second && secondIndex == -1 {
			secondIndex = i
		}
	}
	return firstIndex >= 0 && secondIndex >= 0 && firstIndex < secondIndex
}

func containsEvent(events []string, target string) bool {
	for _, event := range events {
		if event == target {
			return true
		}
	}
	return false
}

func (f *hookFakeRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	f.commands = append(f.commands, append([]string{name}, args...))
	if f.fail {
		return errors.New("hook failed")
	}
	return nil
}

func (f *hookFakeRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	return nil, errors.New("not implemented")
}
