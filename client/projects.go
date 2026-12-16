package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// ProjectsArea holds the calls of the Projects group of Atlassian's API reference.
type ProjectsArea struct {
	// client sends the calls.
	client *Client
}

// Get reads the project with projectKey in workspace: Get(ctx, "acme", "ABC"). The key is
// case-sensitive, and an API token needs the scope read:project:bitbucket. A project that is not
// there fails with an error matching ErrNotFound, and so does a private one read without a
// credential.
func (a *ProjectsArea) Get(ctx context.Context, workspace, projectKey string) (*models.Project, error) {
	return callFor[models.Project](ctx, a.client, http.MethodGet, apiPath("workspaces", workspace, "projects", projectKey), nil)
}

// Create creates a project in workspace: Create(ctx, "acme", models.ProjectRequest{Key: "WEB",
// Name: "Website", IsPrivate: true}). Bitbucket can answer the new project's reads with 404 for a
// while, and refuse a repository in it until then. An API token needs the scope admin:project:bitbucket.
func (a *ProjectsArea) Create(ctx context.Context, workspace string, project models.ProjectRequest) (*models.Project, error) {
	return callFor[models.Project](ctx, a.client, http.MethodPost, apiPath("workspaces", workspace, "projects"), project)
}

// Update changes the project with the key projectKey and answers it as it is after: a nil field keeps
// its value, and a new Key renames the project, whose old key then answers 404. At a key the workspace
// does not have, Bitbucket creates a project instead of answering 404, or refuses a body with a Key
// with 400. An API token needs the scope admin:project:bitbucket.
func (a *ProjectsArea) Update(ctx context.Context, workspace, projectKey string, project models.ProjectUpdate) (*models.Project, error) {
	if project.Key != nil && *project.Key != projectKey {
		ctx = withUnrepeatable(ctx)
	}

	return callFor[models.Project](ctx, a.client, http.MethodPut, apiPath("workspaces", workspace, "projects", projectKey), project)
}

// Delete deletes a project, which must hold no repository: Bitbucket refuses one that does with 403.
// An API token needs the scope admin:project:bitbucket.
func (a *ProjectsArea) Delete(ctx context.Context, workspace, projectKey string) error {
	return a.client.call(ctx, http.MethodDelete, apiPath("workspaces", workspace, "projects", projectKey), nil, nil, nil)
}
