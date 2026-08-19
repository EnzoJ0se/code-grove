package hooks

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/run"
)

type Context struct {
	Workspace WorkspaceContext
	Project   ProjectContext
}

type WorkspaceContext struct {
	Name       string
	Path       string
	Branch     string
	BaseBranch string
}

type ProjectContext struct {
	Name       string
	Path       string
	Source     string
	BaseBranch string
	WorkBranch string
}

type RenderedHook struct {
	Command string
	Args    []string
	CWD     string
	Env     map[string]string
}

func Run(ctx context.Context, runner run.Runner, cfg config.Config, event string, hookCtx Context, dryRun bool) ([]RenderedHook, error) {
	hooks := cfg.Hooks[event]
	rendered := make([]RenderedHook, 0, len(hooks))
	for _, hook := range hooks {
		if hook.Enabled != nil && !*hook.Enabled {
			continue
		}
		rh, err := Render(hook, hookCtx)
		if err != nil {
			return rendered, err
		}
		rendered = append(rendered, rh)
		if dryRun {
			continue
		}

		runCtx := ctx
		cancel := func() {}
		if hook.Timeout != "" {
			duration, err := time.ParseDuration(hook.Timeout)
			if err != nil {
				return rendered, err
			}
			runCtx, cancel = context.WithTimeout(ctx, duration)
		}
		err = withEnv(rh.Env, func() error {
			return runner.Run(runCtx, rh.CWD, rh.Command, rh.Args...)
		})
		cancel()
		if err != nil && !hook.ContinueOnError {
			return rendered, err
		}
	}
	return rendered, nil
}

func Render(hook config.Hook, hookCtx Context) (RenderedHook, error) {
	command, err := config.ExpandPath(renderString(hook.Command, hookCtx))
	if err != nil {
		return RenderedHook{}, err
	}
	args := make([]string, len(hook.Args))
	for i, arg := range hook.Args {
		args[i] = renderString(arg, hookCtx)
	}
	cwd := renderString(hook.CWD, hookCtx)
	if cwd != "" {
		cwd, err = config.ExpandPath(cwd)
		if err != nil {
			return RenderedHook{}, err
		}
	}
	env := defaultEnv(hookCtx)
	for key, value := range hook.Env {
		env[key] = renderString(value, hookCtx)
	}
	return RenderedHook{Command: command, Args: args, CWD: cwd, Env: env}, nil
}

func renderString(input string, hookCtx Context) string {
	replacements := map[string]string{
		"{{ workspace.name }}":       hookCtx.Workspace.Name,
		"{{ workspace.path }}":       hookCtx.Workspace.Path,
		"{{ workspace.branch }}":     hookCtx.Workspace.Branch,
		"{{ workspace.baseBranch }}": hookCtx.Workspace.BaseBranch,
		"{{ project.name }}":         hookCtx.Project.Name,
		"{{ project.path }}":         hookCtx.Project.Path,
		"{{ project.source }}":       hookCtx.Project.Source,
		"{{ project.baseBranch }}":   hookCtx.Project.BaseBranch,
		"{{ project.workBranch }}":   hookCtx.Project.WorkBranch,
	}
	out := input
	for from, to := range replacements {
		out = strings.ReplaceAll(out, from, to)
	}
	return out
}

func defaultEnv(hookCtx Context) map[string]string {
	return map[string]string{
		"CODEGROVE_WORKSPACE_NAME": hookCtx.Workspace.Name,
		"CODEGROVE_WORKSPACE_PATH": hookCtx.Workspace.Path,
		"CODEGROVE_PROJECT_NAME":   hookCtx.Project.Name,
		"CODEGROVE_PROJECT_PATH":   hookCtx.Project.Path,
		"CODEGROVE_PROJECT_SOURCE": hookCtx.Project.Source,
		"CODEGROVE_BASE_BRANCH":    firstNonEmpty(hookCtx.Project.BaseBranch, hookCtx.Workspace.BaseBranch),
		"CODEGROVE_WORK_BRANCH":    firstNonEmpty(hookCtx.Project.WorkBranch, hookCtx.Workspace.Branch),
	}
}

func withEnv(env map[string]string, fn func() error) error {
	previous := map[string]*string{}
	for key, value := range env {
		if old, ok := os.LookupEnv(key); ok {
			oldCopy := old
			previous[key] = &oldCopy
		} else {
			previous[key] = nil
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	defer func() {
		for key, value := range previous {
			if value == nil {
				_ = os.Unsetenv(key)
			} else {
				_ = os.Setenv(key, *value)
			}
		}
	}()
	return fn()
}

func Format(rendered RenderedHook) string {
	parts := append([]string{rendered.Command}, rendered.Args...)
	if rendered.CWD != "" {
		return fmt.Sprintf("(cd %s) %s", rendered.CWD, strings.Join(parts, " "))
	}
	return strings.Join(parts, " ")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
