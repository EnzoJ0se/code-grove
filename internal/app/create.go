package app

import (
	"context"
	"fmt"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/hooks"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
)

func newCreateCommand(state *appState) *cobra.Command {
	var baseOverride string
	var projectNames []string
	var yes bool
	var noBootstrap bool
	var openAfter bool
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Create a workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			prompter := interactive.FZFPrompter{}
			workspaceName := ""
			if len(args) == 1 {
				workspaceName = args[0]
			} else {
				workspaceName, err = prompter.Input("Workspace name")
				if err != nil {
					return err
				}
			}
			workspaceName = workspace.SanitizeName(workspaceName)
			if workspaceName == "" {
				return fmt.Errorf("invalid workspace name after sanitization")
			}

			projects, err := selectCreateProjects(cmd.Context(), cfg, prompter, projectNames)
			if err != nil {
				return err
			}
			if len(projects) == 0 {
				return fmt.Errorf("no projects selected")
			}

			git := gitclient.Client{Runner: state.runner}
			plan, err := workspace.BuildCreatePlan(cmd.Context(), cfg, git, workspaceName, projects, baseOverride)
			if err != nil {
				return err
			}
			if !jsonOut {
				printCreatePlan(plan)
			}
			if !yes {
				confirmed, err := prompter.Confirm("Confirm workspace creation?", false)
				if err != nil {
					return err
				}
				if !confirmed {
					fmt.Println("Cancelled.")
					return nil
				}
			}
			result := workspace.ExecuteCreatePlan(cmd.Context(), cfg, git, plan)
			if jsonOut {
				if err := printJSON(result); err != nil {
					return err
				}
			} else {
				printCreateResult(result)
			}
			if result.Failed > 0 {
				return fmt.Errorf("workspace creation finished with %d failure(s)", result.Failed)
			}
			hookCtx := hooks.Context{Workspace: hooks.WorkspaceContext{Name: plan.WorkspaceName, Path: plan.WorkspacePath, Branch: plan.WorkBranch, BaseBranch: firstPlanBaseBranch(plan)}}
			if _, err := hooks.Run(cmd.Context(), state.runner, cfg, "workspace.created", hookCtx, false); err != nil {
				return err
			}
			if openAfter {
				if _, err := hooks.Run(cmd.Context(), state.runner, cfg, "workspace.opened", hookCtx, false); err != nil {
					return err
				}
			}
			if cfg.Bootstrap.OnCreate && !noBootstrap && len(result.CreatedProjects) > 0 {
				projectNames := make([]string, 0, len(result.CreatedProjects))
				for _, project := range result.CreatedProjects {
					projectNames = append(projectNames, project.Name)
				}
				fmt.Println("\nBootstrapping created projects...")
				if err := runBootstrap(cmd.Context(), state, cfg, workspace.Workspace{Name: plan.WorkspaceName, Path: plan.WorkspacePath}, bootstrapOptions{only: projectNames}); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&baseOverride, "base", "", "use the same base branch for selected projects")
	cmd.Flags().StringArrayVar(&projectNames, "project", nil, "add project by name without selecting interactively")
	cmd.Flags().BoolVar(&yes, "yes", false, "skip confirmation")
	cmd.Flags().BoolVar(&noBootstrap, "no-bootstrap", false, "disable bootstrap for this invocation")
	cmd.Flags().BoolVar(&openAfter, "open", false, "run workspace.opened hooks after creation")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "print result as JSON")
	return cmd
}

func selectCreateProjects(ctx context.Context, cfg config.Config, prompter interactive.Prompter, names []string) ([]discovery.Project, error) {
	projects, err := discovery.Discover(cfg.ProjectSearchRoots, cfg.ProjectSearchDepth)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		options := make([]interactive.Option, 0, len(projects))
		for _, project := range projects {
			options = append(options, interactive.Option{Label: fmt.Sprintf("%s | %s", project.Name, project.Path), Value: project.Path})
		}
		selected, err := prompter.MultiSelect(ctx, "Select projects", options)
		if err != nil {
			return nil, err
		}
		byPath := map[string]discovery.Project{}
		for _, project := range projects {
			byPath[project.Path] = project
		}
		result := make([]discovery.Project, 0, len(selected))
		for _, option := range selected {
			result = append(result, byPath[option.Value])
		}
		return result, nil
	}

	byName := map[string][]discovery.Project{}
	for _, project := range projects {
		byName[project.Name] = append(byName[project.Name], project)
	}
	result := make([]discovery.Project, 0, len(names))
	for _, name := range names {
		matches := byName[name]
		if len(matches) == 0 {
			return nil, fmt.Errorf("project not found: %s", name)
		}
		if len(matches) > 1 {
			return nil, fmt.Errorf("project name is ambiguous: %s", name)
		}
		result = append(result, matches[0])
	}
	return result, nil
}

func printCreatePlan(plan workspace.CreatePlan) {
	fmt.Printf("\nExecution plan:\n")
	fmt.Printf("Workspace: %s\n", plan.WorkspacePath)
	fmt.Printf("%-24s %-10s %-22s %-18s %s\n", "PROJECT", "BASE", "WORK_BRANCH", "ACTION", "DESTINATION")
	fmt.Printf("%-24s %-10s %-22s %-18s %s\n", "-------", "----", "-----------", "------", "-----------")
	for _, item := range plan.Items {
		base := item.BaseBranch
		if base == "" {
			base = "-"
		}
		fmt.Printf("%-24s %-10s %-22s %-18s %s\n", item.Project.Name, base, item.WorkBranch, item.Action, item.Destination)
	}
}

func printCreateResult(result workspace.CreateResult) {
	fmt.Printf("\nDone.\n")
	fmt.Printf("Workspace: %s\n", result.Plan.WorkspacePath)
	fmt.Printf("Created: %d\n", result.Created)
	fmt.Printf("Skipped: %d\n", result.Skipped)
	fmt.Printf("Failed:  %d\n", result.Failed)
}

func firstPlanBaseBranch(plan workspace.CreatePlan) string {
	for _, item := range plan.Items {
		if item.BaseBranch != "" {
			return item.BaseBranch
		}
	}
	return ""
}
