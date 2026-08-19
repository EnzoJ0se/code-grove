package bootstrap

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/run"
)

type When struct {
	Files        []string
	MissingFiles []string
}

type Options struct {
	Only   []string
	DryRun bool
}

type Project struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Source string `json:"source"`
}

type CopyAction struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type CommandAction struct {
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Status  string   `json:"status"`
	Error   string   `json:"error,omitempty"`
}

type ProjectResult struct {
	Project  Project         `json:"project"`
	Copies   []CopyAction    `json:"copies"`
	Commands []CommandAction `json:"commands"`
	Failures int             `json:"failures"`
}

type Result struct {
	WorkspacePath string          `json:"workspacePath"`
	DryRun        bool            `json:"dryRun"`
	Projects      []ProjectResult `json:"projects"`
	CopiedItems   int             `json:"copiedItems"`
	CommandsRun   int             `json:"commandsRun"`
	Failures      int             `json:"failures"`
}

func Matches(projectDir string, when When) bool {
	for _, file := range when.Files {
		if _, err := os.Stat(filepath.Join(projectDir, file)); err != nil {
			return false
		}
	}
	for _, file := range when.MissingFiles {
		if _, err := os.Stat(filepath.Join(projectDir, file)); err == nil {
			return false
		}
	}
	return true
}

func Run(ctx context.Context, cfg config.Config, runner run.Runner, git gitclient.Client, workspacePath string, options Options) (Result, error) {
	projects, err := DiscoverProjects(ctx, git, workspacePath, options.Only)
	if err != nil {
		return Result{}, err
	}
	result := Result{WorkspacePath: workspacePath, DryRun: options.DryRun, Projects: make([]ProjectResult, 0, len(projects))}
	for _, project := range projects {
		projectResult := RunProject(ctx, cfg, runner, project, options.DryRun)
		result.CopiedItems += countCopied(projectResult.Copies)
		result.CommandsRun += countRan(projectResult.Commands)
		result.Failures += projectResult.Failures
		result.Projects = append(result.Projects, projectResult)
	}
	return result, nil
}

func DiscoverProjects(ctx context.Context, git gitclient.Client, workspacePath string, only []string) ([]Project, error) {
	entries, err := os.ReadDir(workspacePath)
	if err != nil {
		return nil, err
	}
	onlySet := map[string]bool{}
	for _, name := range only {
		onlySet[name] = true
	}
	projects := []Project{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if len(onlySet) > 0 && !onlySet[name] {
			continue
		}
		path := filepath.Join(workspacePath, name)
		if !git.IsWorkTree(ctx, path) {
			continue
		}
		source, err := git.BaseProjectDir(ctx, path)
		if err != nil {
			return nil, err
		}
		projects = append(projects, Project{Name: name, Path: path, Source: source})
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].Name < projects[j].Name })
	return projects, nil
}

func RunProject(ctx context.Context, cfg config.Config, runner run.Runner, project Project, dryRun bool) ProjectResult {
	result := ProjectResult{Project: project}
	for _, rule := range cfg.CopyRules {
		action := applyCopyRule(project, rule, dryRun)
		if action.Status != "missing-source" {
			result.Copies = append(result.Copies, action)
		}
		if action.Status == "failed" {
			result.Failures++
		}
	}
	for _, command := range cfg.BootstrapCommands {
		when := When{Files: command.When.Files, MissingFiles: command.When.MissingFiles}
		if !Matches(project.Path, when) {
			continue
		}
		action := CommandAction{Name: command.Name, Command: command.Command, Args: command.Args}
		if dryRun {
			action.Status = "dry-run"
			result.Commands = append(result.Commands, action)
			continue
		}
		if err := runner.Run(ctx, project.Path, command.Command, command.Args...); err != nil {
			action.Status = "failed"
			action.Error = err.Error()
			result.Failures++
		} else {
			action.Status = "ran"
		}
		result.Commands = append(result.Commands, action)
	}
	return result
}

func applyCopyRule(project Project, rule config.CopyRule, dryRun bool) CopyAction {
	fromRel, err := cleanCopyRulePath(rule.From, "from")
	if err != nil {
		return CopyAction{From: rule.From, To: rule.To, Status: "failed", Error: err.Error()}
	}
	toRel, err := cleanCopyRulePath(rule.To, "to")
	if err != nil {
		return CopyAction{From: rule.From, To: rule.To, Status: "failed", Error: err.Error()}
	}
	from := filepath.Join(project.Source, fromRel)
	to := filepath.Join(project.Path, toRel)
	action := CopyAction{From: from, To: to}
	if !isInsideDir(project.Source, from) || !isInsideDir(project.Path, to) {
		action.Status = "failed"
		action.Error = "copy rule path escapes project directory"
		return action
	}
	if _, err := os.Stat(from); err != nil {
		action.Status = "missing-source"
		return action
	}
	if _, err := os.Stat(to); err == nil {
		action.Status = "exists"
		return action
	}
	if dryRun {
		action.Status = "dry-run"
		return action
	}
	if err := copyPath(from, to); err != nil {
		action.Status = "failed"
		action.Error = err.Error()
		return action
	}
	action.Status = "copied"
	return action
}

func cleanCopyRulePath(path string, field string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("copy rule %s path is required", field)
	}
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("copy rule %s path must be relative: %s", field, path)
	}
	for _, segment := range strings.Split(filepath.ToSlash(path), "/") {
		if segment == ".." {
			return "", fmt.Errorf("copy rule %s path must not contain '..': %s", field, path)
		}
	}
	cleaned := filepath.Clean(path)
	if cleaned == "." {
		return "", fmt.Errorf("copy rule %s path must not be current directory", field)
	}
	return cleaned, nil
}

func isInsideDir(root string, path string) bool {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(rootAbs), filepath.Clean(pathAbs))
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func copyPath(from, to string) error {
	info, err := os.Lstat(from)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to copy symlink: %s", from)
	}
	if info.IsDir() {
		return copyDir(from, to)
	}
	return copyFile(from, to, info.Mode())
}

func copyDir(from, to string) error {
	return filepath.WalkDir(from, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to copy symlink: %s", path)
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target, info.Mode())
	})
}

func copyFile(from, to string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func countCopied(actions []CopyAction) int {
	count := 0
	for _, action := range actions {
		if action.Status == "copied" || action.Status == "dry-run" {
			count++
		}
	}
	return count
}

func countRan(actions []CommandAction) int {
	count := 0
	for _, action := range actions {
		if action.Status == "ran" || action.Status == "dry-run" {
			count++
		}
	}
	return count
}

func FormatCommand(action CommandAction) string {
	return strings.Join(append([]string{action.Command}, action.Args...), " ")
}
