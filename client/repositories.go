package client

import (
	"context"
	"net/http"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// RepositoriesArea holds the calls of the Repositories group of Atlassian's API reference.
type RepositoriesArea struct {
	// client sends the calls.
	client *Client
}

// Create creates the repository repoSlug in workspace: Create(ctx, "acme", "website",
// models.RepositoryRequest{SCM: "git", IsPrivate: true, Project: &models.ProjectKey{Key: "WEB"}}).
// Bitbucket answers 200, not the 201 its specification names. Right after its project's create it
// can refuse with 400 "You can't create repositories under this project." until the project reads
// back. An API token needs the scope admin:repository:bitbucket.
func (a *RepositoriesArea) Create(ctx context.Context, workspace, repoSlug string, repository models.RepositoryRequest) (*models.Repository, error) {
	return callFor[models.Repository](ctx, a.client, http.MethodPost, apiPath("repositories", workspace, repoSlug), repository)
}

// Fork forks the repository repoSlug in workspace: Fork(ctx, "acme", "website",
// models.ForkRequest{IsPrivate: true, Name: "website fork"}). Bitbucket answers 201 with the fork, which
// can answer 404, then a 403 matching ErrNotAvailableYet, for a few seconds; Verify reads through both.
// A repository whose fork policy is no_forks refuses the fork with 400. An API token needs
// read:repository:bitbucket and write:repository:bitbucket.
func (a *RepositoriesArea) Fork(ctx context.Context, workspace, repoSlug string, fork models.ForkRequest) (*models.Repository, error) {
	return callFor[models.Repository](ctx, a.client, http.MethodPost, apiPath("repositories", workspace, repoSlug, "forks"), fork)
}

// Get reads a repository by its slug or its UUID in braces. One that is not there fails with an
// error matching ErrNotFound, and so does a private one read without a credential. An API token
// needs the scope read:repository:bitbucket.
func (a *RepositoriesArea) Get(ctx context.Context, workspace, repoSlug string) (*models.Repository, error) {
	return callFor[models.Repository](ctx, a.client, http.MethodGet, apiPath("repositories", workspace, repoSlug), nil)
}

// Update changes the repository repoSlug and answers it as it is after: a nil field keeps its value, and
// a new name moves it to the name's models.RepositorySlug; a repository at another slug takes only that
// move (see models.RepositoryUpdate.Name). At a slug the workspace does not have, Bitbucket creates a
// repository instead of answering 404. An API token needs the scope admin:repository:bitbucket.
func (a *RepositoriesArea) Update(ctx context.Context, workspace, repoSlug string, repository models.RepositoryUpdate) (*models.Repository, error) {
	// A repository addressed by its UUID in braces keeps its address when it moves.
	if repository.Name != nil && !strings.HasPrefix(repoSlug, "{") && models.RepositorySlug(*repository.Name) != repoSlug {
		ctx = withUnrepeatable(ctx)
	}

	return callFor[models.Repository](ctx, a.client, http.MethodPut, apiPath("repositories", workspace, repoSlug), repository)
}

// GetOverrideSettings reads which of its project's settings a repository follows. An API token needs
// the scope admin:repository:bitbucket, even to read.
func (a *RepositoriesArea) GetOverrideSettings(ctx context.Context, workspace, repoSlug string) (*models.OverrideSettings, error) {
	return callFor[models.OverrideSettings](ctx, a.client, http.MethodGet, apiPath("repositories", workspace, repoSlug, "override-settings"), nil)
}

// UpdateOverrideSettings changes which of its project's settings a repository follows; a nil field
// keeps its value. An API token needs the scope admin:repository:bitbucket.
func (a *RepositoriesArea) UpdateOverrideSettings(ctx context.Context, workspace, repoSlug string, settings models.OverrideSettingsUpdate) error {
	return a.client.call(ctx, http.MethodPut, apiPath("repositories", workspace, repoSlug, "override-settings"), nil, settings, nil)
}

// Delete deletes a repository, with everything in it. One that is not there fails with an error
// matching ErrNotFound. An API token needs the scope delete:repository:bitbucket.
func (a *RepositoriesArea) Delete(ctx context.Context, workspace, repoSlug string) error {
	return a.client.call(ctx, http.MethodDelete, apiPath("repositories", workspace, repoSlug), nil, nil, nil)
}
