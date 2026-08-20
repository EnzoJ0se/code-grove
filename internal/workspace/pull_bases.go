package workspace

import (
	"context"

	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
)

type PullBasesAction string

const (
	PullBasesActionPullFFOnly PullBasesAction = "pull-ff-only"
)

type PullBasesStatus string

const (
	PullBasesStatusUpdated PullBasesStatus = "updated"
	PullBasesStatusSkipped PullBasesStatus = "skipped"
	PullBasesStatusFailed  PullBasesStatus = "failed"
)

type PullBasesPlanItem struct {
	Project discovery.Project `json:"project"`
	Action  PullBasesAction   `json:"action"`
}

type PullBasesPlan struct {
	Items []PullBasesPlanItem `json:"items"`
}

type PullBasesResultItem struct {
	Project discovery.Project `json:"project"`
	Status  PullBasesStatus   `json:"status"`
	Detail  string            `json:"detail"`
}

type PullBasesResult struct {
	Plan    PullBasesPlan         `json:"plan"`
	Updated int                   `json:"updated"`
	Skipped int                   `json:"skipped"`
	Failed  int                   `json:"failed"`
	Items   []PullBasesResultItem `json:"items"`
}

func BuildPullBasesPlan(projects []discovery.Project) PullBasesPlan {
	plan := PullBasesPlan{Items: make([]PullBasesPlanItem, 0, len(projects))}
	for _, project := range projects {
		plan.Items = append(plan.Items, PullBasesPlanItem{Project: project, Action: PullBasesActionPullFFOnly})
	}
	return plan
}

func ExecutePullBasesPlan(ctx context.Context, git gitclient.Client, plan PullBasesPlan) PullBasesResult {
	result := PullBasesResult{Plan: plan, Items: make([]PullBasesResultItem, 0, len(plan.Items))}
	for _, item := range plan.Items {
		resultItem := PullBasesResultItem{Project: item.Project}
		isWorkTree, err := git.CheckWorkTree(ctx, item.Project.Path)
		if err != nil {
			resultItem.Status = PullBasesStatusFailed
			resultItem.Detail = err.Error()
			result.Failed++
			result.Items = append(result.Items, resultItem)
			continue
		}
		if !isWorkTree {
			resultItem.Status = PullBasesStatusSkipped
			resultItem.Detail = "not a Git worktree"
			result.Skipped++
			result.Items = append(result.Items, resultItem)
			continue
		}

		dirty, err := git.IsDirty(ctx, item.Project.Path)
		if err != nil {
			resultItem.Status = PullBasesStatusFailed
			resultItem.Detail = err.Error()
			result.Failed++
			result.Items = append(result.Items, resultItem)
			continue
		}
		if dirty {
			resultItem.Status = PullBasesStatusSkipped
			resultItem.Detail = "dirty worktree"
			result.Skipped++
			result.Items = append(result.Items, resultItem)
			continue
		}

		if err := git.PullFFOnlyPrune(ctx, item.Project.Path); err != nil {
			resultItem.Status = PullBasesStatusFailed
			resultItem.Detail = err.Error()
			result.Failed++
			result.Items = append(result.Items, resultItem)
			continue
		}
		resultItem.Status = PullBasesStatusUpdated
		resultItem.Detail = "ok"
		result.Updated++
		result.Items = append(result.Items, resultItem)
	}
	return result
}
