package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// RefsArea holds the calls of the Refs group of Atlassian's API reference: a repository's branches.
type RefsArea struct {
	// client sends the calls.
	client *Client
}

// CreateBranch creates a branch at the commit its target names: CreateBranch(ctx, "acme", "website",
// models.BranchRequest{Name: "develop", Target: models.BranchTarget{Hash: "main"}}). A name the
// repository has, and HEAD, fail with 400 and the code BRANCH_ALREADY_EXISTS. An API token needs the
// scopes read:repository:bitbucket and write:repository:bitbucket.
func (a *RefsArea) CreateBranch(ctx context.Context, workspace, repoSlug string, branch models.BranchRequest) (*models.Branch, error) {
	return callFor[models.Branch](ctx, a.client, http.MethodPost, apiPath("repositories", workspace, repoSlug, "refs", "branches"), branch)
}

// GetBranch reads a branch by its name. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope read:repository:bitbucket.
func (a *RefsArea) GetBranch(ctx context.Context, workspace, repoSlug, name string) (*models.Branch, error) {
	return callFor[models.Branch](ctx, a.client, http.MethodGet, apiPath("repositories", workspace, repoSlug, "refs", "branches", name), nil)
}

// DeleteBranch deletes a branch. Bitbucket refuses the main branch with 400 and answers 500 for a
// branch a delete restriction protects; one that is not there fails with an error matching
// ErrNotFound. An API token needs the scope write:repository:bitbucket.
func (a *RefsArea) DeleteBranch(ctx context.Context, workspace, repoSlug, name string) error {
	return a.client.call(ctx, http.MethodDelete, apiPath("repositories", workspace, repoSlug, "refs", "branches", name), nil, nil, nil)
}
