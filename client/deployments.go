package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The largest pages the Deployments lists are asked for.
const (
	// environmentsLargestPage is the largest page the environments list is asked for.
	environmentsLargestPage = 100
	// deployKeysLargestPage is the largest page the deploy keys list is asked for.
	deployKeysLargestPage = 100
)

// DeploymentsArea holds the calls of the Deployments group of Atlassian's API reference. For the
// environments an API token needs the scope read:pipeline:bitbucket to read and admin:pipeline:bitbucket
// to write.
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
// at most ten on the Free plan.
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

// CreateDeployKey adds a deploy key to a repository and answers it with the key's comment apart. A key
// the repository holds, with or without a comment, fails with 400. An API token needs the scopes
// admin:repository:bitbucket and write:ssh-key:bitbucket.
func (a *DeploymentsArea) CreateDeployKey(ctx context.Context, workspace, repoSlug string, key models.DeployKeyRequest) (*models.DeployKey, error) {
	return callFor[models.DeployKey](ctx, a.client, http.MethodPost, deployKeys(workspace, repoSlug), key)
}

// GetDeployKey reads a repository's deploy key by its number. One that is not there fails with an
// error matching ErrNotFound. An API token needs the scope admin:repository:bitbucket.
func (a *DeploymentsArea) GetDeployKey(ctx context.Context, workspace, repoSlug string, id int) (*models.DeployKey, error) {
	return callFor[models.DeployKey](ctx, a.client, http.MethodGet, deployKey(workspace, repoSlug, id), nil)
}

// DeleteDeployKey deletes a repository's deploy key. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scopes admin:repository:bitbucket and delete:ssh-key:bitbucket.
func (a *DeploymentsArea) DeleteDeployKey(ctx context.Context, workspace, repoSlug string, id int) error {
	return a.client.call(ctx, http.MethodDelete, deployKey(workspace, repoSlug, id), nil, nil, nil)
}

// ListDeployKeys returns a repository's deploy keys: all of them unless a ListOption says otherwise. An
// API token needs the scope admin:repository:bitbucket.
func (a *DeploymentsArea) ListDeployKeys(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.DeployKey, error) {
	return list[models.DeployKey](ctx, a.client, deployKeys(workspace, repoSlug), deployKeysLargestPage, opts)
}

// deployKeys is the path of a repository's deploy keys.
func deployKeys(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "deploy-keys")
}

// deployKey is the path of one deploy key.
func deployKey(workspace, repoSlug string, id int) []string {
	return append(deployKeys(workspace, repoSlug), strconv.Itoa(id))
}
