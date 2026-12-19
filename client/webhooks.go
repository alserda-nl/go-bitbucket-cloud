package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// hooksLargestPage is the largest page the webhooks lists and the webhook event lists take: Bitbucket
// refuses 101 with 400 "Invalid pagelen".
const hooksLargestPage = 100

// WebhooksArea holds the calls of the Webhooks group of Atlassian's API reference. An API token
// needs the scope read:webhook:bitbucket to read.
type WebhooksArea struct {
	// client sends the calls.
	client *Client
}

// ListWorkspaceWebhooks returns a workspace's webhooks in Bitbucket's order, which it does not document:
// all of them unless a ListOption says otherwise.
// Atlassian's API reference lists this call in the Workspaces group too.
func (a *WebhooksArea) ListWorkspaceWebhooks(ctx context.Context, workspace string, opts ...ListOption) ([]models.WebhookSubscription, error) {
	return list[models.WebhookSubscription](ctx, a.client, workspaceWebhooks(workspace), hooksLargestPage, opts)
}

// CreateWorkspaceWebhook creates a webhook in a workspace and answers it; it takes the events only a
// workspace's webhooks have. An API token needs the scopes read:webhook:bitbucket and
// write:webhook:bitbucket.
func (a *WebhooksArea) CreateWorkspaceWebhook(ctx context.Context, workspace string, hook models.WebhookSubscriptionRequest) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodPost, workspaceWebhooks(workspace), hook)
}

// GetWorkspaceWebhook reads a workspace's webhook by its UUID in braces. One that is not there fails with
// an error matching ErrNotFound. An API token needs the scope read:webhook:bitbucket.
func (a *WebhooksArea) GetWorkspaceWebhook(ctx context.Context, workspace, hookUUID string) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodGet, append(workspaceWebhooks(workspace), hookUUID), nil)
}

// UpdateWorkspaceWebhook replaces a workspace's webhook with hook. One that is not there fails with an
// error matching ErrNotFound. An API token needs the scopes read:webhook:bitbucket and
// write:webhook:bitbucket.
func (a *WebhooksArea) UpdateWorkspaceWebhook(ctx context.Context, workspace, hookUUID string, hook models.WebhookSubscriptionRequest) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodPut, append(workspaceWebhooks(workspace), hookUUID), hook)
}

// DeleteWorkspaceWebhook deletes a workspace's webhook. One that is not there fails with an error
// matching ErrNotFound. An API token needs the scope delete:webhook:bitbucket.
func (a *WebhooksArea) DeleteWorkspaceWebhook(ctx context.Context, workspace, hookUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(workspaceWebhooks(workspace), hookUUID), nil, nil, nil)
}

// CreateRepositoryWebhook creates a webhook in a repository and answers it, each event once in Bitbucket's
// own order. The same URL and events twice make two webhooks. An API token needs the scopes
// read:webhook:bitbucket and write:webhook:bitbucket.
func (a *WebhooksArea) CreateRepositoryWebhook(ctx context.Context, workspace, repoSlug string, hook models.WebhookSubscriptionRequest) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodPost, repositoryWebhooks(workspace, repoSlug), hook)
}

// GetRepositoryWebhook reads a repository's webhook by its UUID in braces. One that is not there fails with
// an error matching ErrNotFound. An API token needs the scope read:webhook:bitbucket.
func (a *WebhooksArea) GetRepositoryWebhook(ctx context.Context, workspace, repoSlug, hookUUID string) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodGet, append(repositoryWebhooks(workspace, repoSlug), hookUUID), nil)
}

// UpdateRepositoryWebhook replaces a repository's webhook with hook. An API token needs the scopes
// read:webhook:bitbucket and write:webhook:bitbucket.
func (a *WebhooksArea) UpdateRepositoryWebhook(ctx context.Context, workspace, repoSlug, hookUUID string, hook models.WebhookSubscriptionRequest) (*models.WebhookSubscription, error) {
	return callFor[models.WebhookSubscription](ctx, a.client, http.MethodPut, append(repositoryWebhooks(workspace, repoSlug), hookUUID), hook)
}

// DeleteRepositoryWebhook deletes a repository's webhook. One that is not there fails with an error
// matching ErrNotFound. An API token needs the scope delete:webhook:bitbucket.
func (a *WebhooksArea) DeleteRepositoryWebhook(ctx context.Context, workspace, repoSlug, hookUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(repositoryWebhooks(workspace, repoSlug), hookUUID), nil, nil, nil)
}

// ListRepositoryWebhooks returns a repository's webhooks in Bitbucket's order, which it does not document
// and which follows their UUIDs: all of them unless a ListOption says otherwise. An API token needs the
// scope read:webhook:bitbucket.
func (a *WebhooksArea) ListRepositoryWebhooks(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.WebhookSubscription, error) {
	return list[models.WebhookSubscription](ctx, a.client, repositoryWebhooks(workspace, repoSlug), hooksLargestPage, opts)
}

// ListWebhookEvents returns the events a webhook of subjectType, "repository" or "workspace", can send a
// request for: all of them unless a ListOption says otherwise. It goes without the credential, as
// Bitbucket refuses an API token on this call; another subject type fails with a 400.
func (a *WebhooksArea) ListWebhookEvents(ctx context.Context, subjectType string, opts ...ListOption) ([]models.WebhookEvent, error) {
	return list[models.WebhookEvent](withoutCredential(ctx), a.client, apiPath("hook_events", subjectType), hooksLargestPage, opts)
}

// workspaceWebhooks is the path of a workspace's webhooks.
func workspaceWebhooks(workspace string) []string {
	return apiPath("workspaces", workspace, "hooks")
}

// repositoryWebhooks is the path of a repository's webhooks.
func repositoryWebhooks(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "hooks")
}
