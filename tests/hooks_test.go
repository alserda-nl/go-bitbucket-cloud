package e2e

import (
	"net/http"
	"strings"
	"testing"
)

func TestRepositoryHooks_AHookIsCreatedReadUpdatedListedAndDeleted(t *testing.T) {
	given, when, then := newHookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_events("repo:updated", "pullrequest:fulfilled", "repo:push").
		and().the_hook_is_read()

	then.the_hook_is_read_as_created_with_its_events_sorted("pullrequest:fulfilled", "repo:push", "repo:updated")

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

func TestRepositoryHooks_AnUpdateWithoutTheSecretKeepsItAndAnEmptyOneRemovesIt(t *testing.T) {
	given, when, then := newHookStage(t)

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

func TestRepositoryHooks_AnEventBitbucketDoesNotKnowIsRefusedWithoutItsName(t *testing.T) {
	given, when, then := newHookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_events("repo:push", "repo:pushed")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refusal_says("Not a valid hook")
}

func TestRepositoryHooks_AWorkspaceEventIsRefusedByName(t *testing.T) {
	given, when, then := newHookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_events("repo:created")

	then.the_call_is_refused_with(http.StatusBadRequest).
		and().the_refused_field_is("events", `"repo:created" is not a valid hook event`)
}

func TestRepositoryHooks_ASecretOver128CharactersIsRefused(t *testing.T) {
	given, when, then := newHookStage(t)

	given.a_repository()

	when.a_hook_is_created_with_the_secret(strings.Repeat("s", 129))

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.a_hook_is_created_with_the_secret(strings.Repeat("s", 128))

	then.the_hook_was_created()
}
