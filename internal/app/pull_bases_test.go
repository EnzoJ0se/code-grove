package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
)

func TestMainMenuOptionsIncludePullBases(t *testing.T) {
	found := false
	for _, option := range mainMenuOptions() {
		if option.Value == "pull-bases" && option.Label == "Pull base projects" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected pull-bases option in main menu")
	}
}

func TestRootCommandIncludesPullBases(t *testing.T) {
	cmd := NewRootCommand()
	for _, child := range cmd.Commands() {
		if child.Name() == "pull-bases" {
			return
		}
	}
	t.Fatal("expected pull-bases command")
}

func TestRunPullBasesPullsNamedProject(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "projects", "backend")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.ProjectSearchRoots = []string{filepath.Join(root, "projects")}
	runner := &appPullBasesRunner{worktrees: map[string]bool{repo: true}}

	err := runPullBases(context.Background(), &appState{runner: runner}, cfg, fakePrompter{}, pullBasesOptions{projectNames: []string{"backend"}, yes: true, jsonOut: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(runner.commands) != 1 || !strings.Contains(strings.Join(runner.commands[0], " "), "git pull --ff-only --prune") {
		t.Fatalf("unexpected commands: %#v", runner.commands)
	}
}

func TestRunPullBasesReturnsFailureWhenPullFails(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "projects", "backend")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.ProjectSearchRoots = []string{filepath.Join(root, "projects")}
	runner := &appPullBasesRunner{worktrees: map[string]bool{repo: true}, failPull: map[string]bool{repo: true}}

	err := runPullBases(context.Background(), &appState{runner: runner}, cfg, fakePrompter{}, pullBasesOptions{projectNames: []string{"backend"}, yes: true, jsonOut: true})
	if err == nil || !strings.Contains(err.Error(), "pull-bases finished with 1 failure") {
		t.Fatalf("unexpected error: %v", err)
	}
}

type appPullBasesRunner struct {
	worktrees map[string]bool
	dirty     map[string]bool
	failPull  map[string]bool
	commands  [][]string
}

func (r *appPullBasesRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	return nil
}

func (r *appPullBasesRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	if name == "git" && len(args) == 2 && args[0] == "rev-parse" && args[1] == "--is-inside-work-tree" {
		if r.worktrees[dir] {
			return []byte("true"), nil
		}
		return nil, errors.New("not a worktree")
	}
	if name == "git" && len(args) == 2 && args[0] == "status" && args[1] == "--porcelain" {
		if r.dirty[dir] {
			return []byte(" M file.go"), nil
		}
		return []byte(""), nil
	}
	if name == "git" && len(args) == 3 && args[0] == "pull" && args[1] == "--ff-only" && args[2] == "--prune" {
		r.commands = append(r.commands, append([]string{dir, name}, args...))
		if r.failPull[dir] {
			return nil, errors.New("not fast-forward")
		}
		return []byte("ok"), nil
	}
	return nil, errors.New("not implemented")
}
