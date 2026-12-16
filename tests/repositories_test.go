package e2e

import "testing"

func TestRepositories_ARepositoryIsCreatedInItsProjectReadAndDeleted(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_is_read("website")

	then.the_repository_is_in_the_project("WEB").
		and().git_clones_it_from_the_slug("website")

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

func TestProjects_ANewKeyRenamesTheProjectAndItsRepositoryFollows(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_project_key_is_changed("WEB", "SITE")

	then.the_project_kept_its_uuid_under_the_key("SITE").
		and().the_project_links_name_the_key("SITE")

	// The old key is not found any more.
	when.the_project_is_read("WEB")

	then.the_project_is_not_found()

	// The repository is in the project under its new key.
	when.the_repository_is_read("website")

	then.the_repository_is_in_the_project("SITE")
}

func TestProjects_AnUpdateChangesOnlyWhatItSends(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_with_a_description_is_created("WEB", "The website's repositories").
		and().the_project_is_renamed("WEB", "Website").
		and().the_project_is_read("WEB")

	then.the_project_has_the_name_and_description("Website", "The website's repositories")

	// An empty description is sent, and clears the description.
	when.the_project_description_is_cleared("WEB").
		and().the_project_is_read("WEB")

	then.the_project_has_the_name_and_description("Website", "")
}

func TestProjects_AProjectTurnsPrivateAndPublicUnlessItHoldsAPublicRepository(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_public_project_is_created("WEB").
		and().the_project_privacy_is_set("WEB", true)

	then.the_project_is_private()

	when.the_project_privacy_is_set("WEB", false)

	then.the_project_is_public()

	// With a public repository in it, the project stays public.
	when.a_public_repository_is_created_in("website", "WEB").
		and().the_project_privacy_is_set("WEB", true)

	then.the_call_is_refused_with(400)

	when.the_project_is_read("WEB")

	then.the_project_is_public()
}

func TestRepositories_AnUpdateChangesOnlyWhatItSends(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_with_every_field_is_created_in("website", "WEB").
		and().the_repository_description_is_changed("website", "The new website").
		and().the_repository_is_read("website")

	then.the_repository_kept_every_field_but_the_description("The new website")

	// Empty texts are sent, and clear the description, the website and the language.
	when.the_repository_texts_are_cleared("website").
		and().the_repository_is_read("website")

	then.the_repository_texts_are_empty()

	// A new fork policy replaces the one the create set.
	when.the_repository_starts_allowing_forks("website").
		and().the_repository_is_read("website")

	then.the_repository_allows_forks()
}

func TestRepositories_ARepositoryTurnsPublicAndPrivateAgain(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_public_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_privacy_is_set("website", false)

	then.the_repository_is_public()

	when.the_repository_privacy_is_set("website", true)

	then.the_repository_is_private()
}

func TestRepositories_APublicRepositoryMustAllowPublicForks(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_public_project_is_created("WEB").
		and().a_public_repository_without_public_forks_is_created_in("website", "WEB")

	then.the_call_is_refused_with(400)
}

func TestRepositories_AnUpdateThatSendsTheUnchangedNameChangesTheRest(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_is_updated_with_its_name_and_the_description("website", "website", "The website")

	then.the_repository_kept_its_uuid_at_the_slug("website").
		and().the_repository_has_the_description("The website")
}

func TestProjects_AKeyChangeIsSentAgainAfterA429Only(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().bitbucket_answers_the_next_request_with(502).
		and().the_project_key_is_changed("WEB", "SITE")

	then.the_call_is_refused_with(502).
		and().the_update_was_sent_once_to("/2.0/workspaces/acme/projects/WEB")

	// The key change goes through once Bitbucket answers 429 instead.
	when.bitbucket_answers_the_next_request_with(429).
		and().the_project_key_is_changed("WEB", "SITE")

	then.the_project_kept_its_uuid_under_the_key("SITE")
}

func TestRepositories_ARenameBySlugIsSentAgainAfterA429Only(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().bitbucket_answers_the_next_request_with(502).
		and().the_repository_is_renamed("website", "My Site")

	then.the_call_is_refused_with(502).
		and().the_update_was_sent_once_to("/2.0/repositories/acme/website")

	// The rename goes through once Bitbucket answers 429 instead.
	when.bitbucket_answers_the_next_request_with(429).
		and().the_repository_is_renamed("website", "My Site")

	then.the_repository_kept_its_uuid_at_the_slug("my-site")
}

func TestRepositories_AnUpdateThatKeepsItsAddressIsSentAgainAfterA5xx(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().bitbucket_answers_the_next_request_with(502).
		and().the_repository_description_is_changed("website", "The website")

	then.the_repository_has_the_description("The website")

	// Addressed by its UUID, the repository keeps its address when the rename moves it.
	when.bitbucket_answers_the_next_request_with(502).
		and().the_repository_is_renamed_by_its_uuid("My Site")

	then.the_repository_kept_its_uuid_at_the_slug("my-site")
}

func TestRepositories_ANewNameMovesTheRepositoryToTheNamesSlug(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_is_renamed("website", "My Site")

	then.the_repository_kept_its_uuid_at_the_slug("my-site").
		and().the_repository_has_the_full_name("acme/my-site").
		and().git_clones_it_from_the_slug("my-site")

	// The old slug is not found any more.
	when.the_repository_is_read("website")

	then.the_repository_is_not_found()
}

func TestRepositories_ARepositoryAtAnotherSlugTakesNothingButAMoveToANewName(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	// The name My Site makes the slug my-site, not website.
	when.a_project_is_created("WEB").
		and().a_repository_named_is_created_in("website", "My Site", "WEB").
		and().the_repository_is_renamed("website", "My Site")

	then.the_call_is_refused_with(400)

	// Without the name the update is refused too.
	when.the_repository_description_is_changed("website", "The website")

	then.the_call_is_refused_with(400)

	// So is a name that makes the slug it has.
	when.the_repository_is_renamed("website", "Website")

	then.the_call_is_refused_with(400)

	// A name of a free slug moves it there.
	when.the_repository_is_renamed("website", "Our Site")

	then.the_repository_kept_its_uuid_at_the_slug("our-site")
}

func TestRepositories_ANameWhoseSlugAnotherRepositoryHasIsRefused(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("web-site", "WEB").
		and().a_repository_named_is_created_in("website", "Web Site", "WEB")

	then.the_call_is_refused_with(400)
}

func TestRepositories_PipelinesAreNotFoundUntilSwitchedOnOrOff(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_pipelines_setting_is_read()

	then.the_pipelines_setting_is_not_found()

	// Switched on, the setting reads on.
	when.pipelines_are_switched_on().
		and().the_pipelines_setting_is_read()

	then.pipelines_are_on()

	// Switched off, it reads off.
	when.pipelines_are_switched_off().
		and().the_pipelines_setting_is_read()

	then.pipelines_are_off()
}

func TestRepositories_ChangingOneOverrideSettingKeepsTheOther(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_stops_following_its_projects_branching_model().
		and().the_override_settings_are_read()

	then.the_repository_follows_only_its_projects_default_merge_strategy()
}

func TestEnvironments_SwitchingPipelinesOnMakesTheHiddenDefaults(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().pipelines_are_switched_on().
		and().the_environments_are_listed()

	then.the_environments_are_the_hidden_defaults()
}

func TestEnvironments_ARepositoryWithAnEnvironmentGetsNoDefaults(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().an_environment_is_created("acceptance").
		and().pipelines_are_switched_on().
		and().the_environments_are_listed()

	then.the_environments_are_named("acceptance")
}

func TestEnvironments_ARenameKeepsTheRestrictions(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().an_environment_is_created("acceptance").
		and().only_admins_may_deploy_to_the_environment().
		and().the_environment_is_renamed("acc").
		and().the_environment_is_read()

	then.the_environment_has_the_slug("acc").
		and().the_environment_has_the_name_and_category("acc", "Acc").
		and().the_environment_is_for_admins_only()
}

func TestEnvironments_ANewNameOfTheSameSlugIsTaken(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().an_environment_is_created("acceptance").
		and().the_environment_is_renamed("Acceptance").
		and().the_environment_is_read()

	then.the_environment_has_the_slug("acceptance").
		and().the_environment_has_the_name_and_category("Acceptance", "Acceptance")
}

func TestEnvironments_TheAdminOnlyRestrictionIsLiftedByFalse(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().an_environment_only_admins_may_deploy_to_is_created("production").
		and().every_member_may_deploy_to_the_environment().
		and().the_environment_is_read()

	then.every_member_may_deploy_to_it()

	// A create that sends admin_only false leaves the environment open to every member too.
	when.an_environment_every_member_may_deploy_to_is_created("review").
		and().the_environment_is_read()

	then.every_member_may_deploy_to_it()
}

func TestEnvironments_ACreateSetsTheRestrictions(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().an_environment_only_admins_may_deploy_to_is_created("production").
		and().the_environment_is_read()

	then.the_environment_has_the_slug("production").
		and().the_environment_is_for_admins_only()
}

func TestEnvironments_TheListAsksForTheLargestPageOnce(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().n_environments_are_created(10).
		and().the_environments_are_listed()

	then.the_list_holds_n_environments(10).
		and().the_environments_list_took_one_request_for_a_page_of("100")
}

func TestEnvironments_ARepositoryHoldsAtMostTenEnvironments(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().n_environments_are_created(10).
		and().an_eleventh_environment_is_created()

	then.the_call_is_refused_with(400)
}

func TestEnvironments_PipelinesSwitchedOffAndOnBringNoDeletedDefaultBack(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().pipelines_are_switched_on().
		and().the_environments_are_listed().
		and().the_listed_environment_is_deleted("Test").
		and().pipelines_are_switched_off().
		and().pipelines_are_switched_on().
		and().the_environments_are_listed()

	then.the_environments_are_named("Staging", "Production")
}

func TestEnvironments_PipelinesSwitchedOffFirstMakeNoEnvironmentsUntilSwitchedOn(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_repository_is_created_in("website", "WEB").
		and().pipelines_are_switched_off().
		and().the_environments_are_listed()

	then.the_environments_are_named()

	// Switched on after that, the pipelines bring the hidden defaults.
	when.pipelines_are_switched_on().
		and().the_environments_are_listed()

	then.the_environments_are_the_hidden_defaults()
}

func TestRepositories_AProjectKeyMovesTheRepository(t *testing.T) {
	given, when, then := newRepositoryStage(t)

	given.a_workspace()

	when.a_project_is_created("WEB").
		and().a_project_is_created("DOCS").
		and().a_repository_is_created_in("website", "WEB").
		and().the_repository_is_moved_to_the_project("website", "DOCS").
		and().the_repository_is_read("website")

	then.the_repository_is_in_the_project("DOCS")
}
