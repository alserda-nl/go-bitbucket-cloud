package client

import (
	"context"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// hooksLargestPage is the largest page the webhooks list takes: Bitbucket refuses 101 with 400
// "Invalid pagelen".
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
