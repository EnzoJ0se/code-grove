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

func newAddCommand(state *appState) *cobra.Command {
	options := addOptions{}
	cmd := &cobra.Command{
		Use:   "add [workspace]",
		Short: "Add projects to a workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			ws, err := resolveWorkspaceArg(cmd.Context(), cfg, args)
			if err != nil {
				return err
			}
			prompter, err := prompterForConfig(cfg)
			if err != nil {
				return err
			}
			return runAdd(cmd.Context(), state, cfg, prompter, ws, options)
		},
	}
	cmd.Flags().StringVar(&options.baseOverride, "base", "", "use the same base branch for selected projects")
	cmd.Flags().StringArrayVar(&options.projectNames, "project", nil, "add project by name without selecting interactively")
	cmd.Flags().BoolVar(&options.yes, "yes", false, "skip confirmation")
	cmd.Flags().BoolVar(&options.noBootstrap, "no-bootstrap", false, "disable bootstrap for this invocation")
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

type addOptions struct {
	baseOverride string
	projectNames []string
	yes          bool
	noBootstrap  bool
	jsonOut      bool
}

func runAdd(ctx context.Context, state *appState, cfg config.Config, prompter interactive.Prompter, ws workspace.Workspace, options addOptions) error {
	bootstrapOnAdd, err := workspace.EffectiveBootstrapOnAdd(cfg, ws.Path)
	if err != nil {
		return err
	}
	if bootstrapOnAdd && !options.noBootstrap {
		fmt.Println("Bootstrap will run after adding selected projects.")
	}

	projects, err := selectAddProjects(ctx, cfg, prompter, ws, options.projectNames)
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		return fmt.Errorf("no projects selected")
	}

	git := gitclient.Client{Runner: state.runner}
	plan, err := workspace.BuildAddPlan(ctx, cfg, git, ws, projects, options.baseOverride)
	if err != nil {
		return err
	}
	if !options.jsonOut {
		printAddPlan(plan)
	}
	if !options.yes {
		confirmed, err := prompter.Confirm("Confirm add selected projects?", false)
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	if err := runProjectAddingHooks(ctx, state, cfg, plan); err != nil {
		return err
	}

	result := workspace.ExecuteAddPlan(ctx, cfg, git, plan)
	if options.jsonOut {
		if err := printJSON(result); err != nil {
			return err
		}
	} else {
		printAddResult(result)
	}
	if result.Failed > 0 {
		return fmt.Errorf("workspace add finished with %d failure(s)", result.Failed)
	}

	for _, project := range result.AddedProjects {
		hookCtx := hooks.Context{
			Workspace: hooks.WorkspaceContext{Name: plan.WorkspaceName, Path: plan.WorkspacePath, Branch: plan.WorkBranch, BaseBranch: firstAddPlanBaseBranch(plan)},
			Project: hooks.ProjectContext{
				Name:       project.Name,
				Path:       project.Path,
				Source:     project.Source,
				BaseBranch: project.BaseBranch,
				WorkBranch: project.WorkBranch,
			},
		}
		if _, err := hooks.Run(ctx, state.runner, cfg, "project.added", hookCtx, false); err != nil {
			return err
		}
	}
	if bootstrapOnAdd && !options.noBootstrap && len(result.AddedProjects) > 0 {
		projectNames := make([]string, 0, len(result.AddedProjects))
		for _, project := range result.AddedProjects {
			projectNames = append(projectNames, project.Name)
		}
		fmt.Println("\nBootstrapping added projects...")
		if err := runBootstrap(ctx, state, cfg, ws, bootstrapOptions{only: projectNames}); err != nil {
			return err
		}
	}
	return nil
}

func runProjectAddingHooks(ctx context.Context, state *appState, cfg config.Config, plan workspace.AddPlan) error {
	for _, item := range plan.Items {
		if !isExecutableAddAction(item.Action) {
			continue
		}
		hookCtx := hooks.Context{
			Workspace: hooks.WorkspaceContext{Name: plan.WorkspaceName, Path: plan.WorkspacePath, Branch: plan.WorkBranch, BaseBranch: firstAddPlanBaseBranch(plan)},
			Project: hooks.ProjectContext{
				Name:       item.Project.Name,
				Path:       item.Destination,
				Source:     item.Project.Path,
				BaseBranch: item.BaseBranch,
				WorkBranch: item.WorkBranch,
			},
		}
		if _, err := hooks.Run(ctx, state.runner, cfg, "project.adding", hookCtx, false); err != nil {
			return err
		}
	}
	return nil
}

func isExecutableAddAction(action workspace.AddAction) bool {
	return action == workspace.AddCreateBranchAction || action == workspace.AddReuseBranchAction
}

func selectAddProjects(ctx context.Context, cfg config.Config, prompter interactive.Prompter, ws workspace.Workspace, names []string) ([]discovery.Project, error) {
	projects, err := discovery.Discover(cfg.ProjectSearchRoots, cfg.ProjectSearchDepth)
	if err != nil {
		return nil, err
	}
	existing, err := workspace.ExistingProjectNames(ws.Path)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		options := make([]interactive.Option, 0, len(projects))
		for _, project := range projects {
			if existing[project.Name] {
				continue
			}
			options = append(options, interactive.Option{Label: fmt.Sprintf("%s | %s", project.Name, project.Path), Value: project.Path})
		}
		selected, err := prompter.MultiSelect(ctx, "Select projects to add", options)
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

func printAddPlan(plan workspace.AddPlan) {
	fmt.Printf("\nAdd plan for workspace '%s':\n", plan.WorkspaceName)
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

func printAddResult(result workspace.AddResult) {
	fmt.Printf("\nAdd complete.\n")
	fmt.Printf("Workspace: %s\n", result.Plan.WorkspacePath)
	fmt.Printf("Created: %d\n", result.Created)
	fmt.Printf("Skipped: %d\n", result.Skipped)
	fmt.Printf("Failed:  %d\n", result.Failed)
}

func firstAddPlanBaseBranch(plan workspace.AddPlan) string {
	for _, item := range plan.Items {
		if item.BaseBranch != "" {
			return item.BaseBranch
		}
	}
	return ""
}
