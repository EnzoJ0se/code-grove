package metadata

import "testing"

func TestWriteRead(t *testing.T) {
	dir := t.TempDir()
	base := "main"
	want := Workspace{
		Version:        1,
		WorkspaceName:  "task_123",
		WorkBranch:     "task_123",
		BaseBranch:     &base,
		BootstrapOnAdd: true,
		CreatedAt:      "2026-08-18T12:00:00-0300",
		Projects: []Project{{
			Name:       "backend",
			Source:     "/projects/backend",
			Path:       "/workspaces/task_123/backend",
			BaseBranch: "main",
			WorkBranch: "task_123",
		}},
	}
	if err := Write(dir, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("metadata not found")
	}
	if got.WorkspaceName != want.WorkspaceName || got.Projects[0].Name != "backend" {
		t.Fatalf("unexpected metadata: %#v", got)
	}
}
