package workspace

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

type RemoveProjectAction string

const (
	RemoveProjectActionRemove        RemoveProjectAction = "remove"
	RemoveProjectActionBlockedDirty  RemoveProjectAction = "blocked-dirty"
	RemoveProjectActionSkipNotFound  RemoveProjectAction = "skip-not-found"
	RemoveProjectActionSkipNotLinked RemoveProjectAction = "skip-not-linked-worktree"
	RemoveProjectActionError         RemoveProjectAction = "error"
)

type RemoveProjectPlanItem struct {
	Project ProjectInfo         `json:"project"`
	Action  RemoveProjectAction `json:"action"`
	Error   string              `json:"error,omitempty"`
}

type RemoveProjectPlan struct {
	Workspace Workspace               `json:"workspace"`
	Items     []RemoveProjectPlanItem `json:"items"`
}

type RemoveProjectResult struct {
	Plan            RemoveProjectPlan `json:"plan"`
	Removed         int               `json:"removed"`
	Skipped         int               `json:"skipped"`
	Failed          int               `json:"failed"`
	RemovedProjects []ProjectInfo     `json:"removedProjects"`
}

func BuildRemoveProjectPlan(ctx context.Context, cfg config.Config, git gitclient.Client, ws Workspace, names []string) (RemoveProjectPlan, error) {
	if err := ValidateWorkspaceTarget(cfg.WorkspacesRoot, ws, cfg.Safety.OnlyRemoveDirectChildren); err != nil {
		return RemoveProjectPlan{}, err
	}
	meta, _, err := metadata.Read(ws.Path)
	if err != nil {
		return RemoveProjectPlan{}, err
	}
	projects, _, err := InspectProjectChildren(ctx, git, ws.Path, meta)
	if err != nil {
		return RemoveProjectPlan{}, err
	}
	selected := projects
	if len(names) > 0 {
		selected = selectProjectInfos(projects, names)
	}
	plan := RemoveProjectPlan{Workspace: ws, Items: make([]RemoveProjectPlanItem, 0, len(selected))}
	for _, project := range selected {
		item := RemoveProjectPlanItem{Project: project}
		switch {
		case project.Name == "":
			item.Action = RemoveProjectActionSkipNotFound
		case project.Error != "":
			item.Action = RemoveProjectActionError
			item.Error = project.Error
		case !project.IsLinkedWorktree:
			item.Action = RemoveProjectActionSkipNotLinked
		case cfg.Safety.BlockRemoveWithDirtyProjects && project.Dirty:
			item.Action = RemoveProjectActionBlockedDirty
		default:
			item.Action = RemoveProjectActionRemove
		}
		plan.Items = append(plan.Items, item)
	}
	return plan, nil
}

func ExecuteRemoveProjectPlan(ctx context.Context, git gitclient.Client, plan RemoveProjectPlan) RemoveProjectResult {
	result := RemoveProjectResult{Plan: plan}
	removedNames := map[string]bool{}
	for _, item := range plan.Items {
		if item.Action != RemoveProjectActionRemove {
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
		result.Removed++
		result.RemovedProjects = append(result.RemovedProjects, item.Project)
		removedNames[item.Project.Name] = true
	}
	if len(removedNames) > 0 {
		if err := removeProjectsFromMetadata(plan.Workspace.Path, removedNames); err != nil {
			result.Failed++
		}
	}
	return result
}

func selectProjectInfos(projects []ProjectInfo, names []string) []ProjectInfo {
	byName := map[string]ProjectInfo{}
	for _, project := range projects {
		byName[project.Name] = project
	}
	selected := make([]ProjectInfo, 0, len(names))
	for _, name := range names {
		selected = append(selected, byName[name])
	}
	return selected
}

func removeProjectsFromMetadata(workspacePath string, removed map[string]bool) error {
	meta, exists, err := metadata.Read(workspacePath)
	if err != nil || !exists {
		return err
	}
	projects := meta.Projects[:0]
	for _, project := range meta.Projects {
		if !removed[project.Name] {
			projects = append(projects, project)
		}
	}
	meta.Projects = projects
	return metadata.Write(workspacePath, meta)
}

func validateDirectChildPath(parent, child string) error {
	parentAbs, err := filepath.Abs(parent)
	if err != nil {
		return err
	}
	childAbs, err := filepath.Abs(child)
	if err != nil {
		return err
	}
	if !isDirectChild(parentAbs, childAbs) {
		return fmt.Errorf("path is not a direct child of workspace: %s", child)
	}
	info, err := os.Lstat(childAbs)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to remove symlink: %s", child)
	}
	return nil
}
