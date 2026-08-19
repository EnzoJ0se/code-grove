package hooks

import (
	"testing"

	"github.com/enzojose/code-grove/internal/config"
)

func TestRenderHook(t *testing.T) {
	rendered, err := Render(config.Hook{
		Command: "echo",
		Args:    []string{"{{ workspace.name }}", "{{ project.name }}"},
		CWD:     "{{ workspace.path }}",
	}, Context{
		Workspace: WorkspaceContext{Name: "task_123", Path: "/tmp/task_123", Branch: "task_123", BaseBranch: "main"},
		Project:   ProjectContext{Name: "backend", WorkBranch: "task_123"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rendered.Args[0] != "task_123" || rendered.Args[1] != "backend" {
		t.Fatalf("unexpected args: %#v", rendered.Args)
	}
	if rendered.Env["CODEGROVE_WORK_BRANCH"] != "task_123" {
		t.Fatalf("unexpected env: %#v", rendered.Env)
	}
}
