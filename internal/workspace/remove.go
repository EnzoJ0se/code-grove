package workspace

import (
	"context"
	"os"
	"path/filepath"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

type RemoveWorkspaceAction string

const (
	RemoveWorkspaceActionRemove        RemoveWorkspaceAction = "remove"
	RemoveWorkspaceActionBlockedDirty  RemoveWorkspaceAction = "blocked-dirty"
	RemoveWorkspaceActionSkipNotLinked RemoveWorkspaceAction = "skip-not-linked-worktree"
	RemoveWorkspaceActionError         RemoveWorkspaceAction = "error"
)

type RemoveWorkspacePlanItem struct {
	Project ProjectInfo           `json:"project"`
	Action  RemoveWorkspaceAction `json:"action"`
	Error   string                `json:"error,omitempty"`
}

type RemoveWorkspacePlan struct {
	Workspace Workspace                 `json:"workspace"`
	Projects  []RemoveWorkspacePlanItem `json:"projects"`
	Leftovers []string                  `json:"leftovers"`
}

type RemoveWorkspaceResult struct {
	Plan             RemoveWorkspacePlan `json:"plan"`
	RemovedWorktrees int                 `json:"removedWorktrees"`
	Skipped          int                 `json:"skipped"`
	Failed           int                 `json:"failed"`
	RemovedWorkspace bool                `json:"removedWorkspace"`
	DeletedLeftovers bool                `json:"deletedLeftovers"`
	Remaining        []string            `json:"remaining,omitempty"`
}

func BuildRemoveWorkspacePlan(ctx context.Context, cfg config.Config, git gitclient.Client, ws Workspace) (RemoveWorkspacePlan, error) {
	if err := ValidateWorkspaceTarget(cfg.WorkspacesRoot, ws, cfg.Safety.OnlyRemoveDirectChildren); err != nil {
		return RemoveWorkspacePlan{}, err
	}
	meta, _, err := metadata.Read(ws.Path)
	if err != nil {
		return RemoveWorkspacePlan{}, err
	}
	projects, leftovers, err := InspectProjectChildren(ctx, git, ws.Path, meta)
	if err != nil {
		return RemoveWorkspacePlan{}, err
	}
	plan := RemoveWorkspacePlan{Workspace: ws, Leftovers: leftovers, Projects: make([]RemoveWorkspacePlanItem, 0, len(projects))}
	for _, project := range projects {
		item := RemoveWorkspacePlanItem{Project: project}
		switch {
		case project.Error != "":
			item.Action = RemoveWorkspaceActionError
			item.Error = project.Error
		case !project.IsLinkedWorktree:
			item.Action = RemoveWorkspaceActionSkipNotLinked
		case cfg.Safety.BlockRemoveWithDirtyProjects && project.Dirty:
			item.Action = RemoveWorkspaceActionBlockedDirty
		default:
			item.Action = RemoveWorkspaceActionRemove
		}
		plan.Projects = append(plan.Projects, item)
	}
	return plan, nil
}

func ExecuteRemoveWorkspacePlan(ctx context.Context, git gitclient.Client, plan RemoveWorkspacePlan, deleteLeftovers bool) RemoveWorkspaceResult {
	result := RemoveWorkspaceResult{Plan: plan}
	for _, item := range plan.Projects {
		if item.Action != RemoveWorkspaceActionRemove {
			result.Skipped++
			continue
		}
		if err := validateDirectChildPath(plan.Workspace.Path, item.Project.Path); err != nil {
			result.Failed++
			continue
		}
		if err := git.RemoveWorktree(ctx, item.Project.Source, item.Project.Path); err != nil {
			result.Failed++
			continue
		}
		result.RemovedWorktrees++
	}
	if result.Failed > 0 {
		return result
	}
	if err := os.RemoveAll(filepath.Join(plan.Workspace.Path, ".workspace")); err != nil {
		result.Failed++
		return result
	}
	if deleteLeftovers {
		for _, path := range plan.Leftovers {
			if err := validateWithinWorkspace(plan.Workspace.Path, path); err != nil {
				result.Failed++
				continue
			}
			if err := os.RemoveAll(path); err != nil {
				result.Failed++
			}
		}
		result.DeletedLeftovers = result.Failed == 0 && len(plan.Leftovers) > 0
	}
	if result.Failed > 0 {
		return result
	}
	if err := os.Remove(plan.Workspace.Path); err == nil {
		result.RemovedWorkspace = true
		return result
	}
	remaining, err := listRemaining(plan.Workspace.Path)
	if err != nil {
		result.Failed++
		return result
	}
	result.Remaining = remaining
	return result
}

func validateWithinWorkspace(workspacePath, path string) error {
	workspaceAbs, err := filepath.Abs(workspacePath)
	if err != nil {
		return err
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if !isWithinOrEqual(workspaceAbs, pathAbs) || workspaceAbs == pathAbs {
		return &PathError{Path: path, Message: "path must be inside workspace"}
	}
	return nil
}

func listRemaining(workspacePath string) ([]string, error) {
	entries, err := os.ReadDir(workspacePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	remaining := make([]string, 0, len(entries))
	for _, entry := range entries {
		remaining = append(remaining, filepath.Join(workspacePath, entry.Name()))
	}
	return remaining, nil
}
