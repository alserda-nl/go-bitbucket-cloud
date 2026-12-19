package e2e

import (
	"net/http"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
)

func TestRepositoryWebhooks_AWebhookIsCreatedReadUpdatedListedAndDeleted(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_events("repo:updated", "pullrequest:fulfilled", "repo:push").
		and().the_hook_is_read()

	then.the_hook_is_read_as_created_with_each_event_once("pullrequest:fulfilled", "repo:push", "repo:updated")

	when.the_hook_is_updated_with_the_description("Builds").
		and().the_hook_is_read()

	then.the_description_is("Builds")

	when.the_hooks_are_listed()

	then.the_hook_is_listed()

	// Deleted, the hook is not found any more, and neither is a second delete.
	when.the_hook_is_deleted().
		and().the_hook_is_read()

	then.the_hook_is_not_found()

	when.the_hook_is_deleted()

	then.the_hook_is_not_found()
}

func TestRepositoryWebhooks_AnUpdateWithoutTheSecretKeepsItAndAnEmptyOneRemovesIt(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_secret(strings.Repeat("s", 40)).
		and().the_hook_is_read()

	then.the_hook_has_a_secret(true)

	when.the_hook_is_updated_without_its_secret().
		and().the_hook_is_read()

	then.the_hook_has_a_secret(true)

	when.the_hook_is_updated_with_an_empty_secret().
		and().the_hook_is_read()

	then.the_hook_has_a_secret(false)
}

func TestRepositoryWebhooks_AnEventBitbucketDoesNotKnowIsRefusedWithoutItsName(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_events("repo:push", "repo:pushed")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refusal_says("Not a valid hook")
}

func TestRepositoryWebhooks_AWorkspaceEventIsRefusedByName(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_events("repo:created")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refused_field_is("events", `"repo:created" is not a valid hook event`)
}

func TestRepositoryWebhooks_ASecretOver128BytesIsRefused(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_repository()

	// Bitbucket counts bytes in UTF-8: 128 characters ending in an accented letter are 129.
	when.a_hook_is_created_with_the_secret(strings.Repeat("s", 127) + "é")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refused_field_is_named("secret")

	when.a_hook_is_created_with_the_secret(strings.Repeat("é", 64))

	then.the_hook_was_created()
}

func TestWorkspaceWebhooks_AWebhookIsCreatedReadUpdatedListedAndDeleted(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_workspace()

	when.a_hook_is_created_with_the_events("repo:push", "repo:created", "project:updated").
		and().the_hook_is_read()

	then.the_hook_is_read_as_created_with_each_event_once("project:updated", "repo:created", "repo:push")

	when.the_hook_is_updated_with_the_description("Builds").
		and().the_hook_is_read()

	then.the_description_is("Builds")

	when.the_hooks_are_listed()

	then.the_hook_is_listed()

	// Deleted, the hook is not found any more: not by a read, a second delete or an update.
	when.the_hook_is_deleted().
		and().the_hook_is_read()

	then.the_hook_is_not_found()

	when.the_hook_is_deleted()

	then.the_hook_is_not_found()

	when.the_hook_is_updated()

	then.the_hook_is_not_found()
}

func TestWorkspaceWebhooks_AnUpdateWithoutTheSecretKeepsItAndAnEmptyOneRemovesIt(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_workspace()

	when.a_hook_is_created_with_the_secret(strings.Repeat("s", 40)).
		and().the_hook_is_read()

	then.the_hook_has_a_secret(true)

	when.the_hook_is_updated_without_its_secret().
		and().the_hook_is_read()

	then.the_hook_has_a_secret(true)

	when.the_hook_is_updated_with_an_empty_secret().
		and().the_hook_is_read()

	then.the_hook_has_a_secret(false)
}

func TestWorkspaceWebhooks_ASecretOver128BytesIsRefusedByACreateAndAnUpdate(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_workspace()

	when.a_hook_is_created_with_the_secret(strings.Repeat("é", 65))

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refused_field_is_named("secret")

	when.a_hook_is_created_with_the_secret(strings.Repeat("é", 64))

	then.the_hook_was_created()

	// A refused update changes nothing: the hook keeps its secret.
	when.the_hook_is_updated_with_the_secret(strings.Repeat("s", 129))

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.the_hook_is_read()

	then.the_hook_has_a_secret(true)
}

func TestWorkspaceWebhooks_AnEventBitbucketDoesNotKnowIsRefusedWithoutItsName(t *testing.T) {
	given, when, then := newWebhookStage(t)

	given.a_workspace()

	when.a_hook_is_created_with_the_events("repo:push", "repo:pushed")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refusal_says("Not a valid hook")
}

func TestWebhookEvents_EachSubjectTypesEventsAreListedWithoutTheCredential(t *testing.T) {
	_, when, then := newWebhookStage(t)

	when.the_events_are_listed_for("repository")

	then.the_events_are_listed(24, "repo:push").
		and().the_requests_carried_no_credential()

	// Ten a page, the workspace's 29 events take three pages.
	when.the_events_are_listed_for("workspace", client.WithPageSize(10))

	then.the_events_are_listed(29, "repo:created").
		and().the_events_took_n_requests(3).
		and().the_requests_carried_no_credential()
}

func TestWebhookEvents_AnotherSubjectTypeIsRefused(t *testing.T) {
	_, when, then := newWebhookStage(t)

	when.the_events_are_listed_for("project")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refusal_says(`No events for "project"`)
}
