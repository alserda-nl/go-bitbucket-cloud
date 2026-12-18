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

	read    *models.Workspace
	members []models.WorkspaceMembership
	err     error
}

func newWorkspaceStage(t *testing.T) (*workspaceStage, *workspaceStage, *workspaceStage) {
	s := &workspaceStage{
		stage: newStage(t),
		login: apiToken(),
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

func (s *workspaceStage) the_workspace_is_read(identifier string) *workspaceStage {
	s.read, s.err = newClient(s.t, s.fake, s.login).Workspaces.Get(s.t.Context(), identifier)
	return s
}

func (s *workspaceStage) the_members_are_listed() *workspaceStage {
	s.members, s.err = newClient(s.t, s.fake, s.login).Workspaces.ListMembers(s.t.Context(), s.workspace.Slug)
	return s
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
