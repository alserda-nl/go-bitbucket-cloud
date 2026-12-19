package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// defaultReviewersLargestPage is the largest page the default reviewer lists of repositories and
// projects take: Bitbucket refuses 101 with 400 "Invalid pagelen".
const defaultReviewersLargestPage = 100

// PullRequestsArea holds the calls of the Pullrequests group of Atlassian's API reference.
type PullRequestsArea struct {
	// client sends the calls.
	client *Client
}

// ListDefaultReviewers returns a repository's own default reviewers, without its project's: all of them
// unless a ListOption says otherwise. Bitbucket leaves out a reviewer who cannot read the repository,
// while it keeps them. An API token needs the scope read:pullrequest:bitbucket.
func (a *PullRequestsArea) ListDefaultReviewers(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.Account, error) {
	return list[models.Account](ctx, a.client, defaultReviewers(workspace, repoSlug), defaultReviewersLargestPage, opts)
}

// GetDefaultReviewer reads a repository's default reviewer by UUID in braces or account ID, also one the
// list leaves out. A user who is not a reviewer fails with an error matching ErrNotFound. An API token
// needs the scope read:pullrequest:bitbucket.
func (a *PullRequestsArea) GetDefaultReviewer(ctx context.Context, workspace, repoSlug, targetUsername string) (*models.Account, error) {
	return callFor[models.Account](ctx, a.client, http.MethodGet, append(defaultReviewers(workspace, repoSlug), targetUsername), nil)
}

// AddDefaultReviewer makes a user a repository's default reviewer and answers the user; a second add
// changes nothing. Bitbucket refuses a user who cannot read the repository with 400. An API token needs
// the scope admin:repository:bitbucket.
func (a *PullRequestsArea) AddDefaultReviewer(ctx context.Context, workspace, repoSlug, targetUsername string) (*models.Account, error) {
	return callFor[models.Account](ctx, a.client, http.MethodPut, append(defaultReviewers(workspace, repoSlug), targetUsername), nil)
}

// RemoveDefaultReviewer removes a repository's default reviewer. Removing a user who is not one
// succeeds; an account that does not exist fails with an error matching ErrNotFound. An API token needs
// the scope admin:repository:bitbucket.
func (a *PullRequestsArea) RemoveDefaultReviewer(ctx context.Context, workspace, repoSlug, targetUsername string) error {
	return a.client.call(ctx, http.MethodDelete, append(defaultReviewers(workspace, repoSlug), targetUsername), nil, nil, nil)
}

// defaultReviewers returns the path of a repository's default reviewers.
func defaultReviewers(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "default-reviewers")
}
