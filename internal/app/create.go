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
	options := createOptions{}
	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Create a workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			workspaceName := ""
			if len(args) == 1 {
				workspaceName = args[0]
			}
			prompter, err := prompterForConfig(cfg)
			if err != nil {
				return err
			}
			return runCreate(cmd.Context(), state, cfg, prompter, workspaceName, options)
		},
	}
	cmd.Flags().StringVar(&options.baseOverride, "base", "", "use the same base branch for selected projects")
	cmd.Flags().StringArrayVar(&options.projectNames, "project", nil, "add project by name without selecting interactively")
	cmd.Flags().BoolVar(&options.yes, "yes", false, "skip confirmation")
	cmd.Flags().BoolVar(&options.noBootstrap, "no-bootstrap", false, "disable bootstrap for this invocation")
	cmd.Flags().BoolVar(&options.openAfter, "open", false, "run workspace.opened hooks after creation")
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

type createOptions struct {
	baseOverride string
	projectNames []string
	yes          bool
	noBootstrap  bool
	openAfter    bool
	jsonOut      bool
}

func runCreate(ctx context.Context, state *appState, cfg config.Config, prompter interactive.Prompter, workspaceName string, options createOptions) error {
	var err error
	inputWorkspaceName := workspaceName
	if workspaceName == "" {
		workspaceName, err = prompter.Input("Workspace name")
		if err != nil {
			return err
		}
		inputWorkspaceName = workspaceName
	}
	workspaceName = workspace.SanitizeName(workspaceName)
	if workspaceName == "" {
		return fmt.Errorf("invalid workspace name after sanitization")
	}
	if inputWorkspaceName != "" && inputWorkspaceName != workspaceName && !options.yes && !options.jsonOut {
		printSection("Workspace Name")
		printKeyValue("Input", inputWorkspaceName)
		printKeyValue("Sanitized", workspaceName)
		confirmed, err := prompter.Confirm("Use sanitized workspace name?", true)
		if err != nil {
			return err
		}
		if !confirmed {
			printCancelled()
			return nil
		}
	}

	projects, err := selectCreateProjects(ctx, cfg, prompter, options.projectNames)
	if err != nil {
		if handleInteractiveCancel(err) {
			return nil
		}
		return err
	}
	if len(projects) == 0 {
		return fmt.Errorf("no projects selected; select at least one project or use --project <name>")
	}
	baseOverride, err := resolveCreateBaseOverride(ctx, cfg, prompter, options.baseOverride, len(options.projectNames) == 0 && !options.jsonOut)
	if err != nil {
		if handleInteractiveCancel(err) {
			return nil
		}
		return err
	}

	git := gitclient.Client{Runner: state.runner}
	plan, err := workspace.BuildCreatePlan(ctx, cfg, git, workspaceName, projects, baseOverride)
	if err != nil {
		return err
	}
	if !options.jsonOut {
		printCreatePlan(plan)
	}
	if !options.yes {
		confirmed, err := prompter.Confirm(fmt.Sprintf("Create workspace %q with %d project(s)?", plan.WorkspaceName, len(plan.Items)), false)
		if err != nil {
			return err
		}
		if !confirmed {
			printCancelled()
			return nil
		}
	}
	hookCtx := createHookContext(plan)
	if _, err := hooks.Run(ctx, state.runner, cfg, "workspace.creating", hookCtx, false); err != nil {
		return err
	}

	result := workspace.ExecuteCreatePlan(ctx, cfg, git, plan)
	if options.jsonOut {
		if err := printJSON(result); err != nil {
			return err
		}
	} else {
		printCreateResult(result)
	}
	if result.Failed > 0 {
		return fmt.Errorf("workspace creation finished with %d failure(s)", result.Failed)
	}
	if _, err := hooks.Run(ctx, state.runner, cfg, "workspace.created", hookCtx, false); err != nil {
		return err
	}
	if options.openAfter {
		if _, err := hooks.Run(ctx, state.runner, cfg, "workspace.opened", hookCtx, false); err != nil {
			return err
		}
	}
	if cfg.Bootstrap.OnCreate && !options.noBootstrap && len(result.CreatedProjects) > 0 {
		projectNames := make([]string, 0, len(result.CreatedProjects))
		for _, project := range result.CreatedProjects {
			projectNames = append(projectNames, project.Name)
		}
		if !options.jsonOut {
			printSection("Bootstrapping created projects")
		}
		if err := runBootstrap(ctx, state, cfg, workspace.Workspace{Name: plan.WorkspaceName, Path: plan.WorkspacePath}, bootstrapOptions{only: projectNames, quiet: options.jsonOut}); err != nil {
			return err
		}
	}
	return nil
}

func createHookContext(plan workspace.CreatePlan) hooks.Context {
	return hooks.Context{Workspace: hooks.WorkspaceContext{Name: plan.WorkspaceName, Path: plan.WorkspacePath, Branch: plan.WorkBranch, BaseBranch: firstPlanBaseBranch(plan)}}
}

func selectCreateProjects(ctx context.Context, cfg config.Config, prompter interactive.Prompter, names []string) ([]discovery.Project, error) {
	projects, err := discovery.Discover(cfg.ProjectSearchRoots, cfg.ProjectSearchDepth)
	if err != nil {
		return nil, err
	}
	if len(projects) == 0 {
		return nil, fmt.Errorf("no Git projects found; check projectSearchRoots in ~/.config/codegrove/config.yaml")
	}
	if len(names) == 0 {
		options := make([]interactive.Option, 0, len(projects))
		for _, project := range projects {
			options = append(options, interactive.Option{Label: projectOptionLabel(project.Name, project.Path), Value: project.Path})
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
	printTitle("Create Plan")
	printSection("Workspace")
	printKeyValue("Name", plan.WorkspaceName)
	printKeyValue("Path", plan.WorkspacePath)
	printSection("Projects")
	rows := make([][]string, 0, len(plan.Items))
	for _, item := range plan.Items {
		base := item.BaseBranch
		if base == "" {
			base = "-"
		}
		rows = append(rows, []string{item.Project.Name, base, item.WorkBranch, string(item.Action), item.Destination})
	}
	printTable([]tableColumn{{Header: "PROJECT", Width: 24}, {Header: "BASE", Width: 10}, {Header: "WORK_BRANCH", Width: 22}, {Header: "ACTION", Width: 18}, {Header: "DESTINATION"}}, rows)
}

func printCreateResult(result workspace.CreateResult) {
	printTitle("Create Complete")
	printKeyValue("Workspace", result.Plan.WorkspacePath)
	printKeyValue("Created", result.Created)
	printKeyValue("Skipped", result.Skipped)
	printKeyValue("Failed", result.Failed)
	if len(result.Errors) > 0 {
		printSection("Errors")
	}
	for _, message := range result.Errors {
		fmt.Printf("- %s\n", message)
	}
}

func firstPlanBaseBranch(plan workspace.CreatePlan) string {
	for _, item := range plan.Items {
		if item.BaseBranch != "" {
			return item.BaseBranch
		}
	}
	return ""
}
