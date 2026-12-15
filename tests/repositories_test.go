package e2e

import "testing"

func TestRepositories_ARepositoryIsCreatedInItsProjectReadAndDeleted(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_is_read("website")

	then.the_repository_is_in_the_project("WEB")

	// Deleted, the repository is not found any more.
	when.the_repository_is_deleted("website").
		and().the_repository_is_read("website")

	then.the_repository_is_not_found()

	// Without its repository, the project deletes.
	when.the_project_is_deleted("WEB")

	then.the_delete_succeeded()
}

func TestRepositories_WithoutAProjectARepositoryLandsInTheOldestProject(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("OLDEST").
		and().a_project_is_created("NEWER").
		and().a_repository_is_created_without_a_project("website")

	then.the_repository_is_in_the_project("OLDEST")
}

func TestRepositories_APublicRepositoryIsRefusedInAPrivateProject(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_public_repository_is_created_in("website", "WEB")

	then.the_call_is_refused_with(400)
}

func TestProjects_AProjectThatHoldsARepositoryIsNotDeleted(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_project_is_deleted("WEB")

	then.the_call_is_refused_with(403)
}

func TestEnvironments_AnEnvironmentIsCreatedReadAndDeleted(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().an_environment_is_created("My Review App").
		and().the_environment_is_read()

	then.the_environment_has_the_slug("my-review-app")

	// Deleted, the environment is not found any more.
	when.the_environment_is_deleted().
		and().the_environment_is_read()

	then.the_environment_is_not_found()
}

func TestWorkspaces_TheWebhooksAndRunnersOfAWorkspaceAreListed(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace().
		and().n_webhooks(2).
		and().n_runners(3)

	when.the_webhooks_and_runners_are_listed()

	then.the_lists_hold_n_webhooks_and_n_runners(2, 3)
}

func TestWorkspaces_TheWebhooksAndRunnersListsAskForTheirLargestPages(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace().
		and().n_webhooks(101).
		and().n_runners(101)

	when.the_webhooks_and_runners_are_listed()

	then.the_lists_hold_n_webhooks_and_n_runners(101, 101).
		and().the_webhooks_list_took_n_requests(2).
		and().the_runners_list_took_n_requests(2)
}
