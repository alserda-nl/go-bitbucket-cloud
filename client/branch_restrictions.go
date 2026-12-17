package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// branchRestrictionsLargestPage is the largest page the branch restrictions list is asked for.
const branchRestrictionsLargestPage = 100

// BranchRestrictionsArea holds the calls of the Branch restrictions group of Atlassian's API reference.
type BranchRestrictionsArea struct {
	// client sends the calls.
	client *Client
}

// Create creates a branch restriction. One of the same kind on the same pattern or branch type fails
// with 409, whose message names the restriction's id, and a user Bitbucket does not know with 404.
// An API token needs the scope admin:repository:bitbucket.
func (a *BranchRestrictionsArea) Create(ctx context.Context, workspace, repoSlug string, restriction models.BranchRestrictionRequest) (*models.BranchRestriction, error) {
	return callFor[models.BranchRestriction](ctx, a.client, http.MethodPost, branchRestrictions(workspace, repoSlug), restriction)
}

// Get reads a branch restriction by its id. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope admin:repository:bitbucket.
func (a *BranchRestrictionsArea) Get(ctx context.Context, workspace, repoSlug string, id int) (*models.BranchRestriction, error) {
	return callFor[models.BranchRestriction](ctx, a.client, http.MethodGet, branchRestriction(workspace, repoSlug, id), nil)
}

// Update sets a branch restriction to restriction and answers it as it is after. An API token needs
// the scope admin:repository:bitbucket.
func (a *BranchRestrictionsArea) Update(ctx context.Context, workspace, repoSlug string, id int, restriction models.BranchRestrictionRequest) (*models.BranchRestriction, error) {
	return callFor[models.BranchRestriction](ctx, a.client, http.MethodPut, branchRestriction(workspace, repoSlug, id), restriction)
}

// Delete deletes a branch restriction. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope admin:repository:bitbucket.
func (a *BranchRestrictionsArea) Delete(ctx context.Context, workspace, repoSlug string, id int) error {
	return a.client.call(ctx, http.MethodDelete, branchRestriction(workspace, repoSlug, id), nil, nil, nil)
}

// List returns a repository's branch restrictions. An API token needs the scope
// admin:repository:bitbucket.
func (a *BranchRestrictionsArea) List(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.BranchRestriction, error) {
	return list[models.BranchRestriction](ctx, a.client, branchRestrictions(workspace, repoSlug), branchRestrictionsLargestPage, opts)
}

// branchRestrictions returns the path of a repository's branch restrictions.
func branchRestrictions(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "branch-restrictions")
}

// branchRestriction returns the path of one branch restriction.
func branchRestriction(workspace, repoSlug string, id int) []string {
	return append(branchRestrictions(workspace, repoSlug), strconv.Itoa(id))
}
