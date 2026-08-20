package workspace

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
)

func TestExecutePullBasesPlanPullsCleanProjects(t *testing.T) {
	runner := &pullBasesRunner{worktrees: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 1 || result.Skipped != 0 || result.Failed != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	want := [][]string{{"/repo/backend", "git", "pull", "--ff-only", "--prune"}}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %#v, want %#v", runner.commands, want)
	}
}

func TestExecutePullBasesPlanSkipsDirtyProjects(t *testing.T) {
	runner := &pullBasesRunner{worktrees: map[string]bool{"/repo/backend": true}, dirty: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 0 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(runner.commands) != 0 {
		t.Fatalf("pull should not run for dirty project: %#v", runner.commands)
	}
	if result.Items[0].Detail != "dirty worktree" {
		t.Fatalf("unexpected detail: %#v", result.Items[0])
	}
}

func TestExecutePullBasesPlanContinuesAfterFailure(t *testing.T) {
	runner := &pullBasesRunner{worktrees: map[string]bool{"/repo/backend": true, "/repo/frontend": true}, failPull: map[string]string{"/repo/backend": "fatal: Not possible to fast-forward"}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}, {Name: "frontend", Path: "/repo/frontend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 1 || result.Skipped != 0 || result.Failed != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(runner.commands) != 2 {
		t.Fatalf("expected both pulls to be attempted, got %#v", runner.commands)
	}
	if result.Items[0].Detail == "exit status 1" || result.Items[0].Detail == "not fast-forward" {
		t.Fatalf("expected useful git error detail, got %#v", result.Items[0])
	}
}

func TestExecutePullBasesPlanFailsWorktreeCheckErrors(t *testing.T) {
	runner := &pullBasesRunner{worktreeErrors: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 0 || result.Skipped != 0 || result.Failed != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.Items[0].Status != PullBasesStatusFailed || result.Items[0].Detail == "not a Git worktree" {
		t.Fatalf("expected failed worktree check, got %#v", result.Items[0])
	}
}

func TestExecutePullBasesPlanSkipsFalseWorktree(t *testing.T) {
	runner := &pullBasesRunner{worktreeFalse: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 0 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.Items[0].Detail != "not a Git worktree" {
		t.Fatalf("unexpected detail: %#v", result.Items[0])
	}
}

type pullBasesRunner struct {
	worktrees      map[string]bool
	worktreeErrors map[string]bool
	worktreeFalse  map[string]bool
	dirty          map[string]bool
	failPull       map[string]string
	commands       [][]string
}

func (r *pullBasesRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	return nil
}

func (r *pullBasesRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	if name == "git" && len(args) == 2 && args[0] == "rev-parse" && args[1] == "--is-inside-work-tree" {
		if r.worktreeErrors[dir] {
			return []byte("fatal: not a git repository"), errors.New("exit status 128")
		}
		if r.worktreeFalse[dir] {
			return []byte("false"), nil
		}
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
		if message := r.failPull[dir]; message != "" {
			return []byte(message), errors.New("exit status 1")
		}
		return []byte("Already up to date."), nil
	}
	return nil, errors.New("not implemented")
}
