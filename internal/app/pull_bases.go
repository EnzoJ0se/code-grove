package app

import (
	"context"
	"fmt"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
)

func newPullBasesCommand(state *appState) *cobra.Command {
	options := pullBasesOptions{}
	cmd := &cobra.Command{
		Use:   "pull-bases",
		Short: "Pull selected base projects with fast-forward only",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			prompter, err := prompterForConfig(cfg)
			if err != nil {
				return err
			}
			return runPullBases(cmd.Context(), state, cfg, prompter, options)
		},
	}
	cmd.Flags().StringArrayVar(&options.projectNames, "project", nil, "pull project by name without selecting interactively")
	cmd.Flags().BoolVar(&options.yes, "yes", false, "skip confirmation")
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

type pullBasesOptions struct {
	projectNames []string
	yes          bool
	jsonOut      bool
}

func runPullBases(ctx context.Context, state *appState, cfg config.Config, prompter interactive.Prompter, options pullBasesOptions) error {
	if len(options.projectNames) == 0 {
		if options.jsonOut {
			return fmt.Errorf("--json requires --project <name> for pull-bases")
		}
		if !cfg.Interactive.Enabled {
			return fmt.Errorf("interactive mode is disabled; use --project <name>")
		}
	}
	projects, err := selectPullBaseProjects(ctx, cfg, prompter, options.projectNames)
	if err != nil {
		if handleInteractiveCancel(err) {
			return nil
		}
		return err
	}
	if len(projects) == 0 {
		return fmt.Errorf("no projects selected; select at least one project or use --project <name>")
	}
	if !options.yes && !options.jsonOut && !cfg.Interactive.Enabled {
		return fmt.Errorf("interactive mode is disabled; use --yes")
	}

	plan := workspace.BuildPullBasesPlan(projects)
	if !options.jsonOut {
		printPullBasesPlan(plan)
	}
	if !options.yes && !options.jsonOut {
		confirmed, err := prompter.Confirm(fmt.Sprintf("Pull %d base project(s)?", len(plan.Items)), false)
		if err != nil {
			return err
		}
		if !confirmed {
			printCancelled()
			return nil
		}
	}

	result := workspace.ExecutePullBasesPlan(ctx, gitclient.Client{Runner: state.runner}, plan)
	if options.jsonOut {
		if err := printJSON(result); err != nil {
			return err
		}
	} else {
		printPullBasesResult(result)
	}
	if result.Failed > 0 {
		return fmt.Errorf("pull-bases finished with %d failure(s)", result.Failed)
	}
	return nil
}

func selectPullBaseProjects(ctx context.Context, cfg config.Config, prompter interactive.Prompter, names []string) ([]discovery.Project, error) {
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
		selected, err := prompter.MultiSelect(ctx, "Select base projects to pull", options)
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

func printPullBasesPlan(plan workspace.PullBasesPlan) {
	printTitle("Pull Base Projects Plan")
	printSection("Projects")
	rows := make([][]string, 0, len(plan.Items))
	for _, item := range plan.Items {
		rows = append(rows, []string{item.Project.Name, string(item.Action), item.Project.Path})
	}
	printTable([]tableColumn{{Header: "PROJECT", Width: 24}, {Header: "ACTION", Width: 14}, {Header: "PATH"}}, rows)
}

func printPullBasesResult(result workspace.PullBasesResult) {
	printTitle("Pull Bases Complete")
	printKeyValue("Updated", result.Updated)
	printKeyValue("Skipped", result.Skipped)
	printKeyValue("Failed", result.Failed)
	printSection("Projects")
	rows := make([][]string, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, []string{item.Project.Name, string(item.Status), item.Detail})
	}
	printTable([]tableColumn{{Header: "PROJECT", Width: 24}, {Header: "STATUS", Width: 10}, {Header: "DETAIL"}}, rows)
}
