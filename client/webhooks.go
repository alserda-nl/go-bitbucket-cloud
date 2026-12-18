package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// hooksLargestPage is the largest page the webhooks lists take: Bitbucket refuses 101 with 400
// "Invalid pagelen" in a workspace's.
const hooksLargestPage = 100

// WebhooksArea holds the calls of the Webhooks group of Atlassian's API reference. An API token
// needs the scope read:webhook:bitbucket to read.
type WebhooksArea struct {
	// client sends the calls.
	client *Client
}

// ListWorkspaceHooks returns a workspace's webhooks in Bitbucket's order, which it does not document:
// all of them unless a ListOption says otherwise.
// Atlassian's API reference lists this call in the Workspaces group too.
func (a *WebhooksArea) ListWorkspaceHooks(ctx context.Context, workspace string, opts ...ListOption) ([]models.WebhookSubscription, error) {
	return list[models.WebhookSubscription](ctx, a.client, apiPath("workspaces", workspace, "hooks"), hooksLargestPage, opts)
}

// CreateRepositoryHook creates a webhook in a repository and answers it, each event once in Bitbucket's
// own order. The same URL and events twice make two webhooks. An API token needs the scopes
// read:webhook:bitbucket and write:webhook:bitbucket.
func (a *WebhooksArea) CreateRepositoryHook(ctx context.Context, workspace, repoSlug string, hook models.WebhookSubscriptionRequest) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodPost, repositoryHooks(workspace, repoSlug), hook)
}

// GetRepositoryHook reads a repository's webhook by its UUID in braces. One that is not there fails with
// an error matching ErrNotFound. An API token needs the scope read:webhook:bitbucket.
func (a *WebhooksArea) GetRepositoryHook(ctx context.Context, workspace, repoSlug, hookUUID string) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodGet, append(repositoryHooks(workspace, repoSlug), hookUUID), nil)
}

// UpdateRepositoryHook replaces a repository's webhook with hook. An API token needs the scopes
// read:webhook:bitbucket and write:webhook:bitbucket.
func (a *WebhooksArea) UpdateRepositoryHook(ctx context.Context, workspace, repoSlug, hookUUID string, hook models.WebhookSubscriptionRequest) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodPut, append(repositoryHooks(workspace, repoSlug), hookUUID), hook)
}

// DeleteRepositoryHook deletes a repository's webhook. One that is not there fails with an error
// matching ErrNotFound. An API token needs the scope delete:webhook:bitbucket.
func (a *WebhooksArea) DeleteRepositoryHook(ctx context.Context, workspace, repoSlug, hookUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(repositoryHooks(workspace, repoSlug), hookUUID), nil, nil, nil)
}

// ListRepositoryHooks returns a repository's webhooks in Bitbucket's order, which it does not document
// and which follows their UUIDs: all of them unless a ListOption says otherwise. An API token needs the
// scope read:webhook:bitbucket.
func (a *WebhooksArea) ListRepositoryHooks(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.WebhookSubscription, error) {
	return list[models.WebhookSubscription](ctx, a.client, repositoryHooks(workspace, repoSlug), hooksLargestPage, opts)
}

// repositoryHooks is the path of a repository's webhooks.
func repositoryHooks(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "hooks")
}
