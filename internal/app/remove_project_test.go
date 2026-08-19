package app

import (
	"testing"

	"github.com/enzojose/code-grove/internal/workspace"
)

func TestHasBlockedRemoveProjectItemsAllowsNotFoundSkips(t *testing.T) {
	plan := workspace.RemoveProjectPlan{Items: []workspace.RemoveProjectPlanItem{
		{Project: workspace.ProjectInfo{Name: "backend"}, Action: workspace.RemoveProjectActionRemove},
		{Action: workspace.RemoveProjectActionSkipNotFound},
	}}
	if hasBlockedRemoveProjectItems(plan) {
		t.Fatal("expected skip-not-found to be non-blocking")
	}
}

func TestHasBlockedRemoveProjectItemsBlocksUnsafeSkips(t *testing.T) {
	plan := workspace.RemoveProjectPlan{Items: []workspace.RemoveProjectPlanItem{
		{Project: workspace.ProjectInfo{Name: "clone"}, Action: workspace.RemoveProjectActionSkipNotLinked},
	}}
	if !hasBlockedRemoveProjectItems(plan) {
		t.Fatal("expected not-linked worktree skip to block")
	}
}
