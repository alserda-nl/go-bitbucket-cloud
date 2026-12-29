package e2e

import (
	"net/http"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestGroups_AGroupIsCreatedReadUpdatedRenamedAndDeleted(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace()

	when.a_group_is_created("developers")

	then.the_group_is_answered_as("developers", "developers").
		and().the_group_has_no_email_forwarding_setting_yet().
		and().the_group_has_no_members()

	when.the_group_is_updated("developers", "developers", true).
		and().the_group_is_read("developers")

	then.email_forwarding_is_disabled(true)

	// A new name gives the group a new slug, and its old slug names no group.
	when.the_group_is_updated("developers", "maintainers", false)

	then.the_group_is_answered_as("maintainers", "maintainers").
		and().email_forwarding_is_disabled(false)

	when.the_group_is_read("developers")

	then.it_is_not_found()

	// A deleted group is not found, by a read or by a second delete.
	when.the_group_is_deleted("maintainers").
		and().the_group_is_read("maintainers")

	then.it_is_not_found()

	when.the_group_is_deleted("maintainers")

	then.it_is_not_found()
}

func TestGroups_AGroupsDefaultPermissionIsItsPermission(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace().
		and().a_group("developers").
		and().a_group_with_the_default_permission("maintainers", models.PermissionWrite)

	when.the_group_is_read("maintainers")

	then.the_group_reaches_new_repositories_with(models.PermissionWrite)

	when.the_group_is_read("developers")

	then.the_group_reaches_no_new_repository()
}

func TestGroups_AMemberIsAddedListedAndRemoved(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace().
		and().a_member().
		and().a_group("developers")

	// A UUID without braces names no member.
	when.the_member_is_added_by_its_uuid_without_braces_to("developers")

	then.it_is_not_found()

	when.the_member_is_added_to("developers")

	then.the_member_is_answered()

	when.the_members_of_the_group_are_listed("developers")

	then.the_members_are_the_member()

	when.the_groups_are_listed()

	then.the_group_is_listed_with_the_member("developers")

	// Bitbucket refuses to add a member twice.
	when.the_member_is_added_to("developers")

	then.the_call_is_refused_with(http.StatusConflict)

	when.the_member_is_removed_from("developers").
		and().the_members_of_the_group_are_listed("developers")

	then.no_member_is_listed()

	// Removing an account that is no member succeeds.
	when.the_member_is_removed_from("developers")

	then.the_call_succeeds()
}

func TestGroups_AMemberIsAddedByAccountID(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace().
		and().a_member().
		and().a_group("developers")

	when.the_member_is_added_by_account_id_to("developers").
		and().the_members_of_the_group_are_listed("developers")

	then.the_members_are_the_member()
}

// readOfNoGroup is the error of a read of a group that is not there.
const readOfNoGroup = "bitbucket: GET /1.0/groups/acme/nosuchgroup: 400 Bad Request: group: No group matches the given query " +
	"(group: No group matches the given query)"

func TestGroups_EveryCallForAGroupThatIsNotThereIsNotFound(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace().
		and().a_member()

	// Bitbucket answers a read with 400 and the other calls with 404, some in text.
	when.every_call_is_made_for_the_group("nosuchgroup")

	then.every_call_is_not_found().
		and().the_read_fails_with_bitbuckets_400(readOfNoGroup)
}

func TestGroups_TheGroupsOfAWorkspaceThatIsNotThereAreNotFound(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace()

	when.the_groups_of_a_workspace_that_is_not_there_are_listed()

	then.it_is_not_found()

	when.a_group_of_a_workspace_that_is_not_there_is_read()

	then.it_is_not_found()
}

// readOnlyCreate is the error of a group's create in a workspace administered at admin.atlassian.com.
const readOnlyCreate = "bitbucket: the workspace's groups are managed in Atlassian Administration (admin.atlassian.com), " +
	"and Bitbucket's 1.0 API takes no writes to them: POST /1.0/groups/acme: 405 Method Not Allowed: Not allowed"

// readOnlyDelete is the error of a group's delete there, whose 405 Bitbucket answers in JSON.
const readOnlyDelete = "bitbucket: the workspace's groups are managed in Atlassian Administration (admin.atlassian.com), " +
	"and Bitbucket's 1.0 API takes no writes to them: DELETE /1.0/groups/acme/developers: 405 Method Not Allowed"

func TestGroups_AWorkspaceAdministeredAtAtlassianTakesNoWrites(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace_administered_at_atlassian().
		and().a_member().
		and().a_group("developers")

	when.every_write_is_made_to_the_group("developers")

	then.every_write_is_refused_as_read_only().
		and().the_create_fails_saying(readOnlyCreate).
		and().the_delete_fails_saying(readOnlyDelete)

	// The reads still answer.
	when.the_group_is_read("developers")

	then.the_group_is_answered_as("developers", "developers")
}

func TestGroups_ANameAnotherGroupHasIsRefused(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace()

	when.a_group_is_created("developers").
		and().a_group_is_created("developers")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refusal_names_the_field("name", "A group with that name already exists.")
}

func TestGroups_AWorkspaceIsNamedByItsUUID(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace().
		and().a_group("developers").
		and().a_group("maintainers")

	when.the_groups_are_listed_by_the_workspaces_uuid()

	then.the_groups_listed_are("developers", "maintainers")
}

func TestGroups_ARenameIsSentAgainAfterA429Only(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace()

	when.a_group_is_created("developers").
		and().bitbucket_answers_the_next_request_with(502).
		and().the_group_is_updated("developers", "maintainers", false)

	then.the_call_is_refused_with(502).
		and().the_update_was_sent_once_to("/1.0/groups/acme/developers")

	// The rename goes through once Bitbucket answers 429 instead.
	when.bitbucket_answers_the_next_request_with(429).
		and().the_group_is_updated("developers", "maintainers", false)

	then.the_group_is_answered_as("maintainers", "maintainers")
}

func TestGroups_AnUpdateThatKeepsItsSlugIsSentAgainAfterA5xx(t *testing.T) {
	given, when, then := newGroupsStage(t)

	given.a_workspace()

	when.a_group_is_created("developers").
		and().bitbucket_answers_the_next_request_with(502).
		and().the_group_is_updated("developers", "developers", true)

	then.the_group_is_answered_as("developers", "developers").
		and().email_forwarding_is_disabled(true)
}
