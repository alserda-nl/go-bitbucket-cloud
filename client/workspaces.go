package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The largest pages the Workspaces lists take: Bitbucket refuses 101 with 400 "Invalid pagelen".
const (
	// projectsLargestPage is the largest page the projects list takes.
	projectsLargestPage = 100
	// membersLargestPage is the largest page the members list takes.
	membersLargestPage = 100
)

// membersFilterLimit is the most addresses the members list filters by; Bitbucket refuses 91 with 400.
const membersFilterLimit = 90

// WorkspacesArea holds the calls of the Workspaces group of Atlassian's API reference.
type WorkspacesArea struct {
	// client sends the calls.
	client *Client
}

// Get reads a workspace by its slug in any case, Get(ctx, "acme"), or by its UUID in braces. A
// workspace that is not there fails with an error matching ErrNotFound. An API token needs the
// scope read:workspace:bitbucket, though Bitbucket answers without a credential too, for a private
// workspace as well.
func (a *WorkspacesArea) Get(ctx context.Context, workspace string) (*models.Workspace, error) {
	return callFor[models.Workspace](ctx, a.client, http.MethodGet, apiPath("workspaces", workspace), nil)
}

// ListProjects returns a workspace's projects, newest first as Bitbucket orders them: all of them,
// in pages of 100, unless a ListOption says otherwise. An API token needs the scope
// read:project:bitbucket; without a credential the list leaves out every private project.
// Atlassian's API reference lists this call in the Workspaces group only.
func (a *WorkspacesArea) ListProjects(ctx context.Context, workspace string, opts ...ListOption) ([]models.Project, error) {
	return list[models.Project](ctx, a.client, apiPath("workspaces", workspace, "projects"), projectsLargestPage, opts)
}

// ListMembers returns a workspace's members: all of them, in pages of 100, unless a ListOption says
// otherwise. An API token needs the scope read:workspace:bitbucket.
func (a *WorkspacesArea) ListMembers(ctx context.Context, workspace string, opts ...ListOption) ([]models.WorkspaceMembership, error) {
	return list[models.WorkspaceMembership](ctx, a.client, apiPath("workspaces", workspace, "members"), membersLargestPage, opts)
}

// ListMembersByEmail returns the members whose address is one of emails, in any case, each with
// User.Email as the account has it. It takes 1 to 90 addresses and fails with ErrInvalidOption otherwise.
// Atlassian documents the filter for workspace administrators, integrations and workspace access tokens;
// an API token needs the scope read:workspace:bitbucket.
func (a *WorkspacesArea) ListMembersByEmail(ctx context.Context, workspace string, emails []string, opts ...ListOption) ([]models.WorkspaceMembership, error) {
	if len(emails) < 1 || len(emails) > membersFilterLimit {
		return nil, fmt.Errorf("%w: a members filter of %d addresses is outside 1 to %d", ErrInvalidOption, len(emails), membersFilterLimit)
	}

	quoted := make([]string, 0, len(emails))
	for _, email := range emails {
		quoted = append(quoted, filterString(email))
	}

	filter := url.Values{
		"fields": {"+values.user.email"},
		"q":      {fmt.Sprintf("user.email IN (%s)", strings.Join(quoted, ","))},
	}
	opts = append([]ListOption{withQuery(filter)}, opts...)

	return list[models.WorkspaceMembership](ctx, a.client, apiPath("workspaces", workspace, "members"), membersLargestPage, opts)
}

// filterString writes text as a string of Bitbucket's filter language: in double quotes, with a
// backslash before each double quote and backslash.
func filterString(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}
