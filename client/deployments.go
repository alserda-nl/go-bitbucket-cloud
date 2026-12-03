package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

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
