package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// groupNameField is the form field a group's create sends the group's name in.
const groupNameField = "name"

// GroupsArea holds the calls of Bitbucket's 1.0 group API, the only one that manages a workspace's
// groups and members. workspace takes the workspace's slug or its UUID in braces; in a workspace
// administered at admin.atlassian.com, every write fails with ErrGroupsReadOnly.
type GroupsArea struct {
	// client sends the calls.
	client *Client
}

// List returns a workspace's groups, each with its members, in one answer: the 1.0 API has no pages.
func (a *GroupsArea) List(ctx context.Context, workspace string) ([]models.GroupV1, error) {
	groups, err := callFor[[]models.GroupV1](ctx, a.client, http.MethodGet, groupsPath(workspace), nil)
	if err != nil {
		return nil, err
	}

	return *groups, nil
}

// Get reads a group by its slug, without its members. A group that is not there fails with an error
// matching ErrNotFound, though Bitbucket answers it with 400.
func (a *GroupsArea) Get(ctx context.Context, workspace, groupSlug string) (*models.GroupV1, error) {
	group, err := callFor[models.GroupV1](ctx, a.client, http.MethodGet, groupsPath(workspace, groupSlug), nil)
	if err != nil {
		return nil, asGroupNotFound(err)
	}

	return group, nil
}

// Create creates a group, which Bitbucket answers with its slug, made from its name, and no members. It
// takes the name only, as a form: Update sets the rest. A name another group has fails with 400.
func (a *GroupsArea) Create(ctx context.Context, workspace, name string) (*models.GroupV1, error) {
	address, err := a.client.apiURL(groupsPath(workspace), nil)
	if err != nil {
		return nil, err
	}

	var group models.GroupV1
	if err := a.client.sendForm(ctx, http.MethodPost, address, url.Values{groupNameField: {name}}, &group); err != nil {
		return nil, asGroupsReadOnly(err)
	}

	return &group, nil
}

// Update replaces a group's name and email forwarding setting and answers the group with its members.
// A new name gives the group a new slug, which the answer holds; a name other than the slug is sent
// again after a 429 only. A group that is not there fails with an error matching ErrNotFound.
func (a *GroupsArea) Update(ctx context.Context, workspace, groupSlug string, group models.GroupV1Request) (*models.GroupV1, error) {
	// A name other than the slug can give the group a new slug, where a retry at the old one fails.
	if group.Name != groupSlug {
		ctx = withUnrepeatable(ctx)
	}

	updated, err := callFor[models.GroupV1](ctx, a.client, http.MethodPut, groupsPath(workspace, groupSlug), group)
	if err != nil {
		return nil, asGroupsReadOnly(err)
	}

	return updated, nil
}

// Delete deletes a group, also one with members. A group that is not there fails with an error matching
// ErrNotFound.
func (a *GroupsArea) Delete(ctx context.Context, workspace, groupSlug string) error {
	return asGroupsReadOnly(a.client.call(ctx, http.MethodDelete, groupsPath(workspace, groupSlug), nil, nil, nil))
}

// ListMembers returns a group's members in one answer. A group that is not there fails with an error
// matching ErrNotFound.
func (a *GroupsArea) ListMembers(ctx context.Context, workspace, groupSlug string) ([]models.AccountV1, error) {
	members, err := callFor[[]models.AccountV1](ctx, a.client, http.MethodGet, groupsPath(workspace, groupSlug, "members"), nil)
	if err != nil {
		return nil, err
	}

	return *members, nil
}

// AddMember adds an account to a group by its UUID in braces or its account ID and answers it. A UUID
// without braces, or a group that is not there, fails with an error matching ErrNotFound; an account in
// the group already fails with 409.
func (a *GroupsArea) AddMember(ctx context.Context, workspace, groupSlug, account string) (*models.AccountV1, error) {
	member, err := callFor[models.AccountV1](ctx, a.client, http.MethodPut, groupsPath(workspace, groupSlug, "members", account), nil)
	if err != nil {
		return nil, asGroupsReadOnly(err)
	}

	return member, nil
}

// RemoveMember removes an account from a group by its UUID in braces or its account ID. Bitbucket
// answers the same for an account that is no member; a group that is not there fails with an error
// matching ErrNotFound.
func (a *GroupsArea) RemoveMember(ctx context.Context, workspace, groupSlug, account string) error {
	return asGroupsReadOnly(a.client.call(ctx, http.MethodDelete, groupsPath(workspace, groupSlug, "members", account), nil, nil, nil))
}

// groupsPath returns the segments of a path in Bitbucket's 1.0 group API: groupsPath("acme", "devs")
// returns ["1.0", "groups", "acme", "devs"].
func groupsPath(workspace string, segments ...string) []string {
	return append([]string{"1.0", "groups", workspace}, segments...)
}

// asGroupNotFound returns err as an error that also matches ErrNotFound when it is the 400 a group's
// read gets for a group that is not there, which names the group as the field it refused.
func asGroupNotFound(err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest && len(apiErr.Fields["group"]) > 0 {
		return &groupNotFoundError{apiErr: apiErr}
	}

	return err
}

// asGroupsReadOnly returns err as an error that also matches ErrGroupsReadOnly when it is a group
// write's 405.
func asGroupsReadOnly(err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusMethodNotAllowed {
		return &groupsReadOnlyError{apiErr: apiErr}
	}

	return err
}

// groupNotFoundError is a group read's 400 for a group that is not there. It matches ErrNotFound, and
// errors.As finds the *APIError in it.
type groupNotFoundError struct {
	// apiErr is Bitbucket's 400.
	apiErr *APIError
}

// Error says what Bitbucket's 400 says.
func (e *groupNotFoundError) Error() string {
	return e.apiErr.Error()
}

// Is makes errors.Is(err, ErrNotFound) true.
func (e *groupNotFoundError) Is(target error) bool {
	return target == ErrNotFound
}

// Unwrap returns Bitbucket's 400.
func (e *groupNotFoundError) Unwrap() error {
	return e.apiErr
}

// groupsReadOnlyError is a group write's 405. It matches ErrGroupsReadOnly, and errors.As finds the
// *APIError in it.
type groupsReadOnlyError struct {
	// apiErr is Bitbucket's 405.
	apiErr *APIError
}

// Error says why before Bitbucket's answer: ErrGroupsReadOnly's text, then "POST /1.0/groups/acme: 405
// Method Not Allowed: ...".
func (e *groupsReadOnlyError) Error() string {
	return fmt.Sprintf("%s: %s", ErrGroupsReadOnly, e.apiErr.describe())
}

// Is makes errors.Is(err, ErrGroupsReadOnly) true.
func (e *groupsReadOnlyError) Is(target error) bool {
	return target == ErrGroupsReadOnly
}

// Unwrap returns Bitbucket's 405.
func (e *groupsReadOnlyError) Unwrap() error {
	return e.apiErr
}
