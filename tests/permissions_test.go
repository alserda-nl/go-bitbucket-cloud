package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPermissions_AUserPermissionOnARepositoryIsGrantedChangedReadAndDeleted(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_member()

	when.the_members_repository_permission_is_read()

	then.the_member_holds(models.PermissionNone)

	when.the_member_is_granted_on_the_repository(models.PermissionRead)

	then.the_member_holds(models.PermissionRead).
		and().the_user_permission_is_of_type("repository_user_permission")

	when.the_member_is_granted_on_the_repository(models.PermissionAdmin).
		and().the_members_repository_permission_is_read_by_account_id()

	then.the_member_holds(models.PermissionAdmin)

	when.the_members_repository_permission_is_deleted().
		and().the_members_repository_permission_is_read()

	then.the_member_holds(models.PermissionNone)

	// Deleting a permission that is not there succeeds, as Bitbucket answers it.
	when.the_members_repository_permission_is_deleted()

	then.the_call_succeeds()
}

func TestPermissions_AUserPermissionLetsTheUserReadTheRepository(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_member()

	when.the_member_is_granted_on_the_repository(models.PermissionRead).
		and().the_member_is_added_as_a_default_reviewer()

	then.the_call_succeeds()
}

func TestPermissions_NoneAndAUserWhoIsNotAMemberAreRefused(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_member().
		and().a_member_of_another_workspace()

	when.the_member_is_granted_on_the_repository(models.PermissionNone)

	then.the_call_is_refused_with(400).
		and().the_refusal_says("none is not a valid permission")

	when.the_member_is_granted_on_the_repository("READ")

	then.the_call_is_refused_with(400).
		and().the_refusal_says("READ is not a valid permission")

	when.the_member_of_another_workspace_is_granted_on_the_repository(models.PermissionRead)

	then.the_call_is_refused_with(400).
		and().the_refusal_says("Unable to add this user. The user must be a member of the workspace.")

	when.the_member_of_another_workspaces_repository_permission_is_read()

	then.the_permission_is(models.PermissionNone)
}

func TestPermissions_AnAccountThatDoesNotExistIsNotFound(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository()

	when.an_account_that_does_not_exist_is_granted_on_the_repository()

	then.it_is_not_found().
		and().the_refusal_says(`No user with username "{11111111-2222-4333-8444-555555555555}".`)

	when.the_repository_permission_of_an_account_that_does_not_exist_is_deleted()

	then.it_is_not_found()
}

func TestPermissions_AGroupPermissionOnARepositoryIsGrantedChangedAndDeleted(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_group()

	when.the_groups_repository_permission_is_read()

	then.the_group_holds(models.PermissionNone)

	when.the_group_is_granted_on_the_repository(models.PermissionWrite)

	then.the_group_holds(models.PermissionWrite).
		and().the_group_permission_is_of_type("repository_group_permission")

	when.the_groups_repository_permission_is_deleted().
		and().the_groups_repository_permission_is_read()

	then.the_group_holds(models.PermissionNone)
}

func TestPermissions_AGroupIsNamedByItsUUID(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_group()

	when.the_group_named_by_its_name_is_granted_on_the_repository()

	then.the_call_is_refused_with(400).
		and().the_refusal_says("developers is not a valid UUID, remember to use the uuid as the group slug.")

	when.a_group_that_does_not_exist_is_granted_on_the_repository()

	then.it_is_not_found().
		and().the_refusal_says("No group matches the given query")
}

func TestPermissions_AMissingRepositoryIsNotFound(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_member().
		and().a_group()

	when.the_members_permission_on_a_missing_repository_is_read()

	then.it_is_not_found()

	when.the_groups_permission_on_a_missing_repository_is_read()

	then.it_is_not_found()
}

func TestPermissions_ARepositorysCreatorHoldsAdmin(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_project()

	when.a_repository_is_created().
		and().the_login_accounts_repository_permission_is_read()

	then.the_permission_is(models.PermissionAdmin)

	when.the_login_accounts_repository_permission_is_deleted().
		and().the_login_accounts_repository_permission_is_read()

	then.the_permission_is(models.PermissionNone)
}

func TestPermissions_AProjectsCreatorHoldsAdmin(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_workspace()

	when.a_project_is_created().
		and().the_login_accounts_project_permission_is_read()

	then.the_permission_is(models.PermissionAdmin)

	when.the_login_accounts_project_permission_is_deleted().
		and().the_login_accounts_project_permission_is_read()

	then.the_permission_is(models.PermissionNone)
}

func TestPermissions_ANewRepositoryHasAGroupsDefaultPermission(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_project().
		and().a_group_with_the_default_permission(models.PermissionWrite)

	when.a_repository_is_created().
		and().the_groups_repository_permission_is_read()

	then.the_group_holds(models.PermissionWrite).
		and().the_groups_default_permission_is(models.PermissionWrite)

	// The repository's permission changes without the group's default.
	when.the_group_is_granted_on_the_repository(models.PermissionRead)

	then.the_group_holds(models.PermissionRead).
		and().the_groups_default_permission_is(models.PermissionWrite)
}

func TestPermissions_AGroupsDefaultPermissionReachesNoExistingRepository(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_repository().
		and().a_group_with_the_default_permission(models.PermissionWrite)

	when.the_groups_repository_permission_is_read()

	then.the_group_holds(models.PermissionNone).
		and().the_groups_default_permission_is(models.PermissionWrite)
}

func TestPermissions_AGroupsDefaultPermissionReachesNoProject(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_workspace().
		and().a_group_with_the_default_permission(models.PermissionWrite)

	when.a_project_is_created().
		and().the_groups_project_permission_is_read()

	then.the_group_holds(models.PermissionNone).
		and().the_groups_default_permission_is(models.PermissionWrite)
}

func TestPermissions_AUserPermissionOnAProjectTakesCreateRepo(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_project().
		and().a_member()

	when.the_member_is_granted_on_the_project(models.PermissionCreateRepo)

	then.the_member_holds(models.PermissionCreateRepo).
		and().the_user_permission_is_of_type("project_user_permission")

	when.the_members_project_permission_is_deleted().
		and().the_members_project_permission_is_read()

	then.the_member_holds(models.PermissionNone)

	when.the_member_is_granted_on_the_project("create_repo")

	then.the_call_is_refused_with(400).
		and().the_refusal_says("create_repo is not a valid permission")
}

func TestPermissions_AGroupPermissionOnAProjectIsGrantedAndDeleted(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_project().
		and().a_group()

	when.the_group_is_granted_on_the_project(models.PermissionCreateRepo)

	then.the_group_holds(models.PermissionCreateRepo).
		and().the_group_permission_is_of_type("project_group_permission")

	when.the_groups_project_permission_is_deleted().
		and().the_groups_project_permission_is_read()

	then.the_group_holds(models.PermissionNone)
}

func TestPermissions_AMissingProjectIsNotFound(t *testing.T) {
	given, when, then := newPermissionsStage(t)

	given.a_project().
		and().a_member().
		and().a_group()

	when.the_members_permission_on_a_missing_project_is_granted()

	then.it_is_not_found()

	when.the_groups_permission_on_a_missing_project_is_deleted()

	then.it_is_not_found()
}
