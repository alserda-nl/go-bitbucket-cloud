package e2e

import (
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The repository and the project the fake does not have.
const (
	missingRepository = "nosuchrepository"
	missingProject    = "NOSUCHPROJECT"
)

type permissionsStage struct {
	stage

	client *client.Client

	project         models.Project
	repository      models.Repository
	member          models.Account
	outsider        models.Account
	group           models.Group
	userPermission  *models.UserPermission
	groupPermission *models.GroupPermission
	err             error
}

func newPermissionsStage(t *testing.T) (*permissionsStage, *permissionsStage, *permissionsStage) {
	s := &permissionsStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *permissionsStage) and() *permissionsStage { return s }

func (s *permissionsStage) a_workspace() *permissionsStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	return s
}

func (s *permissionsStage) a_repository() *permissionsStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *permissionsStage) a_project() *permissionsStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.project = seedProject(s.fake, s.workspace, "WEB")
	return s
}

func (s *permissionsStage) a_member() *permissionsStage {
	s.member = s.fake.SeedWorkspaceMember(s.workspace, fakebitbucket.NewAccount())
	return s
}

func (s *permissionsStage) a_member_of_another_workspace() *permissionsStage {
	s.outsider = s.fake.SeedWorkspaceMember(seedWorkspace(s.fake, "other"), fakebitbucket.NewAccount())
	return s
}

func (s *permissionsStage) a_group() *permissionsStage {
	s.group = s.fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(s.workspace), fakebitbucket.Group.WithName("Developers")))
	return s
}

func (s *permissionsStage) a_group_with_the_default_permission(permission string) *permissionsStage {
	s.group = s.fake.SeedGroup(fakebitbucket.NewGroup(
		fakebitbucket.Group.WithWorkspace(s.workspace),
		fakebitbucket.Group.WithName("Developers"),
		fakebitbucket.Group.WithDefaultPermission(permission),
	))
	return s
}

func (s *permissionsStage) a_project_is_created() *permissionsStage {
	request := models.ProjectRequest{
		Key:       "WEB",
		Name:      "Website",
		IsPrivate: true,
	}

	project, err := s.client.Projects.Create(s.t.Context(), s.workspace.Slug, request)
	s.require.NoError(err)

	s.project = *project
	return s
}

func (s *permissionsStage) a_repository_is_created() *permissionsStage {
	request := models.RepositoryRequest{
		SCM:       "git",
		IsPrivate: true,
		Project:   &models.ProjectKey{Key: s.project.Key},
	}

	repository, err := s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, "website", request)
	s.require.NoError(err)

	s.repository = *repository
	return s
}

func (s *permissionsStage) the_members_repository_permission_is_read() *permissionsStage {
	return s.readOnTheRepository(s.repository.Slug, s.member.UUID)
}

func (s *permissionsStage) the_members_repository_permission_is_read_by_account_id() *permissionsStage {
	return s.readOnTheRepository(s.repository.Slug, s.member.AccountID)
}

func (s *permissionsStage) the_member_of_another_workspaces_repository_permission_is_read() *permissionsStage {
	return s.readOnTheRepository(s.repository.Slug, s.outsider.UUID)
}

func (s *permissionsStage) the_members_permission_on_a_missing_repository_is_read() *permissionsStage {
	return s.readOnTheRepository(missingRepository, s.member.UUID)
}

func (s *permissionsStage) readOnTheRepository(repoSlug, user string) *permissionsStage {
	s.userPermission, s.err = s.client.Repositories.GetUserPermission(s.t.Context(), s.workspace.Slug, repoSlug, user)
	return s
}

func (s *permissionsStage) the_member_is_granted_on_the_repository(permission string) *permissionsStage {
	return s.grantedOnTheRepository(s.member.UUID, permission)
}

func (s *permissionsStage) the_member_of_another_workspace_is_granted_on_the_repository(permission string) *permissionsStage {
	return s.grantedOnTheRepository(s.outsider.UUID, permission)
}

func (s *permissionsStage) an_account_that_does_not_exist_is_granted_on_the_repository() *permissionsStage {
	return s.grantedOnTheRepository(unknownAccount, models.PermissionRead)
}

func (s *permissionsStage) grantedOnTheRepository(user, permission string) *permissionsStage {
	s.userPermission, s.err = s.client.Repositories.UpdateUserPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, user, permission)
	return s
}

func (s *permissionsStage) the_members_repository_permission_is_deleted() *permissionsStage {
	s.err = s.client.Repositories.DeleteUserPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.member.UUID)
	return s
}

func (s *permissionsStage) the_repository_permission_of_an_account_that_does_not_exist_is_deleted() *permissionsStage {
	s.err = s.client.Repositories.DeleteUserPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, unknownAccount)
	return s
}

func (s *permissionsStage) the_member_is_added_as_a_default_reviewer() *permissionsStage {
	_, s.err = s.client.PullRequests.AddDefaultReviewer(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.member.UUID)
	return s
}

func (s *permissionsStage) the_groups_repository_permission_is_read() *permissionsStage {
	s.groupPermission, s.err = s.client.Repositories.GetGroupPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.group.Slug)
	return s
}

func (s *permissionsStage) the_groups_permission_on_a_missing_repository_is_read() *permissionsStage {
	s.groupPermission, s.err = s.client.Repositories.GetGroupPermission(s.t.Context(), s.workspace.Slug, missingRepository, s.group.Slug)
	return s
}

func (s *permissionsStage) the_group_is_granted_on_the_repository(permission string) *permissionsStage {
	return s.groupGrantedOnTheRepository(s.group.Slug, permission)
}

func (s *permissionsStage) the_group_named_by_its_name_is_granted_on_the_repository() *permissionsStage {
	return s.groupGrantedOnTheRepository(strings.ToLower(s.group.Name), models.PermissionRead)
}

func (s *permissionsStage) a_group_that_does_not_exist_is_granted_on_the_repository() *permissionsStage {
	return s.groupGrantedOnTheRepository(strings.Trim(unknownAccount, "{}"), models.PermissionRead)
}

func (s *permissionsStage) groupGrantedOnTheRepository(groupSlug, permission string) *permissionsStage {
	s.groupPermission, s.err = s.client.Repositories.UpdateGroupPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, groupSlug, permission)
	return s
}

func (s *permissionsStage) the_groups_repository_permission_is_deleted() *permissionsStage {
	s.err = s.client.Repositories.DeleteGroupPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.group.Slug)
	return s
}

func (s *permissionsStage) the_login_accounts_repository_permission_is_read() *permissionsStage {
	return s.readOnTheRepository(s.repository.Slug, fakebitbucket.User().UUID)
}

func (s *permissionsStage) the_login_accounts_repository_permission_is_deleted() *permissionsStage {
	s.err = s.client.Repositories.DeleteUserPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, fakebitbucket.User().UUID)
	return s
}

func (s *permissionsStage) the_login_accounts_project_permission_is_read() *permissionsStage {
	s.userPermission, s.err = s.client.Projects.GetUserPermission(s.t.Context(), s.workspace.Slug, s.project.Key, fakebitbucket.User().UUID)
	return s
}

func (s *permissionsStage) the_login_accounts_project_permission_is_deleted() *permissionsStage {
	s.err = s.client.Projects.DeleteUserPermission(s.t.Context(), s.workspace.Slug, s.project.Key, fakebitbucket.User().UUID)
	return s
}

func (s *permissionsStage) the_members_project_permission_is_read() *permissionsStage {
	s.userPermission, s.err = s.client.Projects.GetUserPermission(s.t.Context(), s.workspace.Slug, s.project.Key, s.member.UUID)
	return s
}

func (s *permissionsStage) the_member_is_granted_on_the_project(permission string) *permissionsStage {
	s.userPermission, s.err = s.client.Projects.UpdateUserPermission(s.t.Context(), s.workspace.Slug, s.project.Key, s.member.UUID, permission)
	return s
}

func (s *permissionsStage) the_members_permission_on_a_missing_project_is_granted() *permissionsStage {
	s.userPermission, s.err = s.client.Projects.UpdateUserPermission(s.t.Context(), s.workspace.Slug, missingProject, s.member.UUID, models.PermissionRead)
	return s
}

func (s *permissionsStage) the_members_project_permission_is_deleted() *permissionsStage {
	s.err = s.client.Projects.DeleteUserPermission(s.t.Context(), s.workspace.Slug, s.project.Key, s.member.UUID)
	return s
}

func (s *permissionsStage) the_groups_project_permission_is_read() *permissionsStage {
	s.groupPermission, s.err = s.client.Projects.GetGroupPermission(s.t.Context(), s.workspace.Slug, s.project.Key, s.group.Slug)
	return s
}

func (s *permissionsStage) the_group_is_granted_on_the_project(permission string) *permissionsStage {
	s.groupPermission, s.err = s.client.Projects.UpdateGroupPermission(s.t.Context(), s.workspace.Slug, s.project.Key, s.group.Slug, permission)
	return s
}

func (s *permissionsStage) the_groups_project_permission_is_deleted() *permissionsStage {
	s.err = s.client.Projects.DeleteGroupPermission(s.t.Context(), s.workspace.Slug, s.project.Key, s.group.Slug)
	return s
}

func (s *permissionsStage) the_groups_permission_on_a_missing_project_is_deleted() *permissionsStage {
	s.err = s.client.Projects.DeleteGroupPermission(s.t.Context(), s.workspace.Slug, missingProject, s.group.Slug)
	return s
}

func (s *permissionsStage) the_permission_is(permission string) *permissionsStage {
	s.require.NoError(s.err)
	s.assert.Equal(permission, s.userPermission.Permission)
	return s
}

func (s *permissionsStage) the_member_holds(permission string) *permissionsStage {
	s.the_permission_is(permission)
	s.assert.Equal(s.member.UUID, s.userPermission.User.UUID)
	s.assert.Equal(s.member.AccountID, s.userPermission.User.AccountID)
	return s
}

func (s *permissionsStage) the_user_permission_is_of_type(kind string) *permissionsStage {
	s.assert.Equal(kind, s.userPermission.Type)
	return s
}

func (s *permissionsStage) the_group_holds(permission string) *permissionsStage {
	s.require.NoError(s.err)
	s.assert.Equal(permission, s.groupPermission.Permission)
	s.assert.Equal(s.group.Slug, s.groupPermission.Group.Slug)
	s.assert.Equal(s.group.Name, s.groupPermission.Group.Name)
	return s
}

func (s *permissionsStage) the_groups_default_permission_is(permission string) *permissionsStage {
	s.assert.Equal(permission, s.groupPermission.Group.DefaultPermission)
	return s
}

func (s *permissionsStage) the_group_permission_is_of_type(kind string) *permissionsStage {
	s.assert.Equal(kind, s.groupPermission.Type)
	return s
}

func (s *permissionsStage) the_call_succeeds() *permissionsStage {
	s.assert.NoError(s.err)
	return s
}

func (s *permissionsStage) it_is_not_found() *permissionsStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *permissionsStage) the_call_is_refused_with(status int) *permissionsStage {
	s.checkRefusedWith(s.err, status)
	return s
}

func (s *permissionsStage) the_refusal_says(message string) *permissionsStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(message, apiErr.Message)
	return s
}
