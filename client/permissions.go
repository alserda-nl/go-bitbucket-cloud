package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The kinds of subject an explicit permission is of, as its path names them.
const (
	permissionsOfUsers  = "users"
	permissionsOfGroups = "groups"
)

// permissionUpdate is the body of a permission's update; Bitbucket refuses any other key with 400.
type permissionUpdate struct {
	// Permission is one of the models.Permission constants but models.PermissionNone.
	Permission string `json:"permission"`
}

// GetUserPermission reads a user's explicit permission on a repository, by the user's UUID in braces or
// account ID: models.PermissionNone for none, models.PermissionAdmin for its creator. An unknown account
// fails with an error matching ErrNotFound. An API token needs the scope read:repository:bitbucket.
func (a *RepositoriesArea) GetUserPermission(ctx context.Context, workspace, repoSlug, selectedUserID string) (*models.UserPermission, error) {
	return callFor[models.UserPermission](ctx, a.client, http.MethodGet, repositoryPermission(workspace, repoSlug, permissionsOfUsers, selectedUserID), nil)
}

// UpdateUserPermission gives a member of the workspace a permission on a repository, or changes it, and
// answers it. Bitbucket refuses models.PermissionNone and a user who is not a member with 400. An API
// token needs the scopes admin:repository:bitbucket and write:permission:bitbucket.
func (a *RepositoriesArea) UpdateUserPermission(ctx context.Context, workspace, repoSlug, selectedUserID, permission string) (*models.UserPermission, error) {
	path := repositoryPermission(workspace, repoSlug, permissionsOfUsers, selectedUserID)

	return callFor[models.UserPermission](ctx, a.client, http.MethodPut, path, permissionUpdate{Permission: permission})
}

// DeleteUserPermission removes a user's explicit permission on a repository, and succeeds for a user
// without one. An API token needs the scopes admin:repository:bitbucket and delete:permission:bitbucket.
func (a *RepositoriesArea) DeleteUserPermission(ctx context.Context, workspace, repoSlug, selectedUserID string) error {
	return a.client.call(ctx, http.MethodDelete, repositoryPermission(workspace, repoSlug, permissionsOfUsers, selectedUserID), nil, nil, nil)
}

// GetGroupPermission reads a group's explicit permission on a repository, the group named by its
// models.Group.Slug: models.PermissionNone for none. A group that does not exist fails with an error
// matching ErrNotFound. An API token needs the scope read:repository:bitbucket.
func (a *RepositoriesArea) GetGroupPermission(ctx context.Context, workspace, repoSlug, groupSlug string) (*models.GroupPermission, error) {
	return callFor[models.GroupPermission](ctx, a.client, http.MethodGet, repositoryPermission(workspace, repoSlug, permissionsOfGroups, groupSlug), nil)
}

// UpdateGroupPermission gives a group a permission on a repository, or changes it, and answers it.
// Bitbucket refuses models.PermissionNone with 400. An API token needs the scopes
// admin:repository:bitbucket and write:permission:bitbucket.
func (a *RepositoriesArea) UpdateGroupPermission(ctx context.Context, workspace, repoSlug, groupSlug, permission string) (*models.GroupPermission, error) {
	path := repositoryPermission(workspace, repoSlug, permissionsOfGroups, groupSlug)

	return callFor[models.GroupPermission](ctx, a.client, http.MethodPut, path, permissionUpdate{Permission: permission})
}

// DeleteGroupPermission removes a group's explicit permission on a repository, and succeeds for a group
// without one. An API token needs the scopes admin:repository:bitbucket and delete:permission:bitbucket.
func (a *RepositoriesArea) DeleteGroupPermission(ctx context.Context, workspace, repoSlug, groupSlug string) error {
	return a.client.call(ctx, http.MethodDelete, repositoryPermission(workspace, repoSlug, permissionsOfGroups, groupSlug), nil, nil, nil)
}

// GetUserPermission reads a user's explicit permission on a project, as RepositoriesArea's does; a
// project's creator holds models.PermissionAdmin. An API token needs the scope read:project:bitbucket.
func (a *ProjectsArea) GetUserPermission(ctx context.Context, workspace, projectKey, selectedUserID string) (*models.UserPermission, error) {
	return callFor[models.UserPermission](ctx, a.client, http.MethodGet, projectPermission(workspace, projectKey, permissionsOfUsers, selectedUserID), nil)
}

// UpdateUserPermission gives a member of the workspace a permission on a project,
// models.PermissionCreateRepo among them, as RepositoriesArea's does. An API token needs the scopes
// admin:project:bitbucket and write:permission:bitbucket.
func (a *ProjectsArea) UpdateUserPermission(ctx context.Context, workspace, projectKey, selectedUserID, permission string) (*models.UserPermission, error) {
	path := projectPermission(workspace, projectKey, permissionsOfUsers, selectedUserID)

	return callFor[models.UserPermission](ctx, a.client, http.MethodPut, path, permissionUpdate{Permission: permission})
}

// DeleteUserPermission removes a user's explicit permission on a project, as RepositoriesArea's does. An
// API token needs the scopes admin:project:bitbucket and delete:permission:bitbucket.
func (a *ProjectsArea) DeleteUserPermission(ctx context.Context, workspace, projectKey, selectedUserID string) error {
	return a.client.call(ctx, http.MethodDelete, projectPermission(workspace, projectKey, permissionsOfUsers, selectedUserID), nil, nil, nil)
}

// GetGroupPermission reads a group's explicit permission on a project, as RepositoriesArea's does. An
// API token needs the scope read:project:bitbucket.
func (a *ProjectsArea) GetGroupPermission(ctx context.Context, workspace, projectKey, groupSlug string) (*models.GroupPermission, error) {
	return callFor[models.GroupPermission](ctx, a.client, http.MethodGet, projectPermission(workspace, projectKey, permissionsOfGroups, groupSlug), nil)
}

// UpdateGroupPermission gives a group a permission on a project, models.PermissionCreateRepo among them,
// as RepositoriesArea's does. An API token needs the scopes admin:project:bitbucket and
// write:permission:bitbucket.
func (a *ProjectsArea) UpdateGroupPermission(ctx context.Context, workspace, projectKey, groupSlug, permission string) (*models.GroupPermission, error) {
	path := projectPermission(workspace, projectKey, permissionsOfGroups, groupSlug)

	return callFor[models.GroupPermission](ctx, a.client, http.MethodPut, path, permissionUpdate{Permission: permission})
}

// DeleteGroupPermission removes a group's explicit permission on a project, as RepositoriesArea's does.
// An API token needs the scopes admin:project:bitbucket and delete:permission:bitbucket.
func (a *ProjectsArea) DeleteGroupPermission(ctx context.Context, workspace, projectKey, groupSlug string) error {
	return a.client.call(ctx, http.MethodDelete, projectPermission(workspace, projectKey, permissionsOfGroups, groupSlug), nil, nil, nil)
}

// repositoryPermission returns the path of a user's or a group's explicit permission on a repository.
func repositoryPermission(workspace, repoSlug, kind, subject string) []string {
	return apiPath("repositories", workspace, repoSlug, "permissions-config", kind, subject)
}

// projectPermission returns the path of a user's or a group's explicit permission on a project.
func projectPermission(workspace, projectKey, kind, subject string) []string {
	return apiPath("workspaces", workspace, "projects", projectKey, "permissions-config", kind, subject)
}
