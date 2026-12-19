package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// BranchingModelArea holds the calls of the Branching model group of Atlassian's API reference.
type BranchingModelArea struct {
	// client sends the calls.
	client *Client
}

// GetSettings reads a repository's branching model: its project's while the repository follows its
// project's model. An API token needs the scope admin:repository:bitbucket, even to read.
func (a *BranchingModelArea) GetSettings(ctx context.Context, workspace, repoSlug string) (*models.BranchingModelSettings, error) {
	return callFor[models.BranchingModelSettings](ctx, a.client, http.MethodGet, branchingModelSettings(workspace, repoSlug), nil)
}

// UpdateSettings changes a repository's branching model and answers it as it is after; a repository
// that follows its project's model stops following it. An API token needs the scope
// admin:repository:bitbucket.
func (a *BranchingModelArea) UpdateSettings(ctx context.Context, workspace, repoSlug string, settings models.BranchingModelSettingsUpdate) (*models.BranchingModelSettings, error) {
	return callFor[models.BranchingModelSettings](ctx, a.client, http.MethodPut, branchingModelSettings(workspace, repoSlug), settings)
}

// GetProjectSettings reads a project's branching model, which its repositories follow until they set
// their own. A project that is not there fails with an error matching ErrNotFound. An API token needs
// the scope admin:project:bitbucket, even to read.
func (a *BranchingModelArea) GetProjectSettings(ctx context.Context, workspace, projectKey string) (*models.BranchingModelSettings, error) {
	return callFor[models.BranchingModelSettings](ctx, a.client, http.MethodGet, projectBranchingModelSettings(workspace, projectKey), nil)
}

// UpdateProjectSettings changes a project's branching model and answers it as it is after; a branch
// it names need not exist in any repository. An API token needs the scope admin:project:bitbucket.
func (a *BranchingModelArea) UpdateProjectSettings(ctx context.Context, workspace, projectKey string, settings models.BranchingModelSettingsUpdate) (*models.BranchingModelSettings, error) {
	return callFor[models.BranchingModelSettings](ctx, a.client, http.MethodPut, projectBranchingModelSettings(workspace, projectKey), settings)
}

// branchingModelSettings returns the path of a repository's branching model settings.
func branchingModelSettings(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "branching-model", "settings")
}

// projectBranchingModelSettings returns the path of a project's branching model settings.
func projectBranchingModelSettings(workspace, projectKey string) []string {
	return apiPath("workspaces", workspace, "projects", projectKey, "branching-model", "settings")
}
