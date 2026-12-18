package e2e

import (
	"fmt"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type workspaceStage struct {
	stage

	login client.Credential

	read *models.Workspace
	// seeded holds the members a_member_with_the_address seeded, by their address.
	seeded  map[string]models.Account
	members []models.WorkspaceMembership
	err     error
}

func newWorkspaceStage(t *testing.T) (*workspaceStage, *workspaceStage, *workspaceStage) {
	s := &workspaceStage{
		stage:  newStage(t),
		login:  apiToken(),
		seeded: map[string]models.Account{},
	}

	return s, s, s
}

func (s *workspaceStage) and() *workspaceStage { return s }

func (s *workspaceStage) a_private_workspace(slug string) *workspaceStage {
	s.workspace = seedWorkspace(s.fake, slug)
	return s
}

func (s *workspaceStage) the_client_logs_in_with(credential client.Credential) *workspaceStage {
	s.login = credential
	return s
}

func (s *workspaceStage) n_members_besides_the_fakes_account(count int) *workspaceStage {
	for range count {
		s.fake.SeedWorkspaceMember(s.workspace, fakebitbucket.NewAccount())
	}

	return s
}

func (s *workspaceStage) a_member_with_the_address(email string) *workspaceStage {
	account := fakebitbucket.NewAccount()
	account.Email = email
	s.seeded[email] = s.fake.SeedWorkspaceMember(s.workspace, account)
	return s
}

func (s *workspaceStage) the_workspace_is_read(identifier string) *workspaceStage {
	s.read, s.err = newClient(s.t, s.fake, s.login).Workspaces.Get(s.t.Context(), identifier)
	return s
}

func (s *workspaceStage) the_members_are_listed() *workspaceStage {
	s.members, s.err = newClient(s.t, s.fake, s.login).Workspaces.ListMembers(s.t.Context(), s.workspace.Slug)
	return s
}

func (s *workspaceStage) the_members_are_listed_by(emails ...string) *workspaceStage {
	s.members, s.err = newClient(s.t, s.fake, s.login).Workspaces.ListMembersByEmail(s.t.Context(), s.workspace.Slug, emails)
	return s
}

func (s *workspaceStage) the_members_are_listed_by_the_fakes_address() *workspaceStage {
	return s.the_members_are_listed_by(fakebitbucket.Email)
}

func (s *workspaceStage) the_workspace_is_read_by_its_uuid() *workspaceStage {
	return s.the_workspace_is_read(s.workspace.UUID)
}

func (s *workspaceStage) the_workspace_is_returned() *workspaceStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.workspace.UUID, s.read.UUID)
	s.assert.Equal(s.workspace.Slug, s.read.Slug)
	s.assert.True(s.read.IsPrivate)
	return s
}

func (s *workspaceStage) the_workspace_is_not_found() *workspaceStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *workspaceStage) n_members_are_listed(count int) *workspaceStage {
	s.require.NoError(s.err)
	s.require.Len(s.members, count)
	s.assert.Equal(fakebitbucket.User().UUID, s.members[0].User.UUID)
	s.assert.Equal(s.workspace.UUID, s.members[0].Workspace.UUID)
	return s
}

func (s *workspaceStage) the_list_took_n_pages(count int) *workspaceStage {
	s.checkRequestCount(fmt.Sprintf("/2.0/workspaces/%s/members", s.workspace.Slug), count)
	return s
}

func (s *workspaceStage) only_the_member_with_the_address_is_listed(email string) *workspaceStage {
	s.require.NoError(s.err)
	s.require.Len(s.members, 1)
	s.assert.Equal(s.seeded[email].UUID, s.members[0].User.UUID)
	s.assert.Equal(email, s.members[0].User.Email)
	return s
}

func (s *workspaceStage) only_the_fakes_account_is_listed() *workspaceStage {
	s.require.NoError(s.err)
	s.require.Len(s.members, 1)
	s.assert.Equal(fakebitbucket.User().UUID, s.members[0].User.UUID)
	s.assert.Equal(fakebitbucket.Email, s.members[0].User.Email)
	return s
}

func (s *workspaceStage) the_filter_is_refused_before_any_request() *workspaceStage {
	s.assert.ErrorIs(s.err, client.ErrInvalidOption)
	s.checkRequestCount(fmt.Sprintf("/2.0/workspaces/%s/members", s.workspace.Slug), 0)
	return s
}

// addresses returns count addresses no member has.
func addresses(count int) []string {
	emails := make([]string, 0, count)
	for i := range count {
		emails = append(emails, fmt.Sprintf("nobody-%d@example.org", i))
	}

	return emails
}
