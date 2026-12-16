package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// environmentsLargestPage is the largest page the environments list is asked for.
const environmentsLargestPage = 100

// DeploymentsArea holds the calls of the Deployments group of Atlassian's API reference. An API token
// needs the scope read:pipeline:bitbucket to read and admin:pipeline:bitbucket to write.
type DeploymentsArea struct {
	// client sends the calls.
	client *Client
}

// CreateEnvironment creates a deployment environment in a repository. A name whose slug the
// repository has fails with 400 and the key environment.slug.unique.
func (a *DeploymentsArea) CreateEnvironment(ctx context.Context, workspace, repoSlug string, environment models.DeploymentEnvironmentRequest) (*models.DeploymentEnvironment, error) {
	return callFor[models.DeploymentEnvironment](ctx, a.client, http.MethodPost, apiPath("repositories", workspace, repoSlug, "environments"), environment)
}

// GetEnvironment reads a repository's deployment environment by its UUID in braces. One that is not
// there fails with an error matching ErrNotFound.
func (a *DeploymentsArea) GetEnvironment(ctx context.Context, workspace, repoSlug, environmentUUID string) (*models.DeploymentEnvironment, error) {
	return callFor[models.DeploymentEnvironment](ctx, a.client, http.MethodGet, apiPath("repositories", workspace, repoSlug, "environments", environmentUUID), nil)
}

// DeleteEnvironment deletes a repository's deployment environment. Its variables are still listed
// after it.
func (a *DeploymentsArea) DeleteEnvironment(ctx context.Context, workspace, repoSlug, environmentUUID string) error {
	return a.client.call(ctx, http.MethodDelete, apiPath("repositories", workspace, repoSlug, "environments", environmentUUID), nil, nil, nil)
}

// ListEnvironments returns a repository's deployment environments, the hidden ones included, by rank and
// then UUID as Bitbucket orders them: all of them unless a ListOption says otherwise. A repository holds
// at most ten.
func (a *DeploymentsArea) ListEnvironments(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.DeploymentEnvironment, error) {
	return list[models.DeploymentEnvironment](ctx, a.client, apiPath("repositories", workspace, repoSlug, "environments"), environmentsLargestPage, opts)
}

// UpdateEnvironment changes a deployment environment's name or restrictions, the only fields Bitbucket
// changes: a nil field keeps its value, a change of neither fails with 400, and a new name moves the
// environment's slug to the name's. Bitbucket answers without a body; GetEnvironment reads the result.
func (a *DeploymentsArea) UpdateEnvironment(ctx context.Context, workspace, repoSlug, environmentUUID string, change models.DeploymentEnvironmentChange) error {
	body := struct {
		Change models.DeploymentEnvironmentChange `json:"change"`
	}{Change: change}

	return a.client.call(ctx, http.MethodPost, apiPath("repositories", workspace, repoSlug, "environments", environmentUUID, "changes"), nil, body, nil)
}
