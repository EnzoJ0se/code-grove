package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
)

func TestMatches(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Matches(dir, When{Files: []string{"package.json"}, MissingFiles: []string{"artisan"}}) {
		t.Fatal("expected match")
	}
	if err := os.WriteFile(filepath.Join(dir, "artisan"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if Matches(dir, When{Files: []string{"package.json"}, MissingFiles: []string{"artisan"}}) {
		t.Fatal("expected missing file condition to fail")
	}
}

func TestRunProjectCopiesAndRunsCommands(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	project := filepath.Join(root, "workspace", "project")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, ".env"), []byte("APP_ENV=test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	result := RunProject(context.Background(), config.Config{
		CopyRules: []config.CopyRule{{From: ".env", To: ".env", IfMissing: true}},
		BootstrapCommands: []config.BootstrapCommand{{
			Name:    "npm-install",
			Command: "npm",
			Args:    []string{"i"},
			When:    config.BootstrapWhen{Files: []string{"package.json"}},
		}},
	}, runner, Project{Name: "project", Path: project, Source: source}, false)
	if result.Failures != 0 {
		t.Fatalf("unexpected failures: %#v", result)
	}
	if len(result.Copies) != 1 || result.Copies[0].Status != "copied" {
		t.Fatalf("unexpected copies: %#v", result.Copies)
	}
	if _, err := os.Stat(filepath.Join(project, ".env")); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"npm", "i"}}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %#v, want %#v", runner.commands, want)
	}
}

func TestRunProjectDryRunDoesNotCopyOrRun(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	project := filepath.Join(root, "workspace", "project")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, ".env"), []byte("APP_ENV=test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	result := RunProject(context.Background(), config.Config{
		CopyRules:         []config.CopyRule{{From: ".env", To: ".env", IfMissing: true}},
		BootstrapCommands: []config.BootstrapCommand{{Name: "npm-install", Command: "npm", Args: []string{"i"}, When: config.BootstrapWhen{Files: []string{"package.json"}}}},
	}, runner, Project{Name: "project", Path: project, Source: source}, true)
	if result.Failures != 0 {
		t.Fatalf("unexpected failures: %#v", result)
	}
	if len(result.Copies) != 1 || result.Copies[0].Status != "dry-run" {
		t.Fatalf("unexpected copies: %#v", result.Copies)
	}
	if _, err := os.Stat(filepath.Join(project, ".env")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry-run copied file, err=%v", err)
	}
	if len(runner.commands) != 0 {
		t.Fatalf("dry-run ran commands: %#v", runner.commands)
	}
}

func TestRunProjectRejectsCopyRuleFromTraversal(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	project := filepath.Join(root, "workspace", "project")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	result := RunProject(context.Background(), config.Config{
		CopyRules: []config.CopyRule{{From: "../secret", To: ".env", IfMissing: true}},
	}, &fakeRunner{}, Project{Name: "project", Path: project, Source: source}, false)
	if result.Failures != 1 || len(result.Copies) != 1 || result.Copies[0].Status != "failed" {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestRunProjectRejectsCopyRuleToTraversal(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	project := filepath.Join(root, "workspace", "project")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, ".env"), []byte("APP_ENV=test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := RunProject(context.Background(), config.Config{
		CopyRules: []config.CopyRule{{From: ".env", To: "../.env", IfMissing: true}},
	}, &fakeRunner{}, Project{Name: "project", Path: project, Source: source}, false)
	if result.Failures != 1 || len(result.Copies) != 1 || result.Copies[0].Status != "failed" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "workspace", ".env")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("copy escaped project dir, err=%v", err)
	}
}

func TestDiscoverProjectsUsesGitCommonDir(t *testing.T) {
	workspace := t.TempDir()
	projectPath := filepath.Join(workspace, "backend")
	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{outputs: map[string][]byte{
		projectPath + ":git rev-parse --is-inside-work-tree":                   []byte("true"),
		projectPath + ":git rev-parse --path-format=absolute --git-common-dir": []byte("/repos/backend/.git"),
	}}
	projects, err := DiscoverProjects(context.Background(), gitClient(runner), workspace, []string{"backend"})
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Source != "/repos/backend" {
		t.Fatalf("unexpected projects: %#v", projects)
	}
}

type fakeRunner struct {
	commands [][]string
	outputs  map[string][]byte
}

func (f *fakeRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	f.commands = append(f.commands, append([]string{name}, args...))
	return nil
}

func (f *fakeRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	key := dir + ":" + strings.Join(append([]string{name}, args...), " ")
	if out, ok := f.outputs[key]; ok {
		return out, nil
	}
	return nil, errors.New("missing output")
}

func gitClient(runner *fakeRunner) gitclient.Client {
	return gitclient.Client{Runner: runner}
}
