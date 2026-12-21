package e2e

import "testing"

func TestBranchingModel_ARepositoryFollowsItsProjectsModelUntilItsOwnIsSet(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop")

	when.the_branching_model_is_read()

	then.the_model_is_the_projects()

	// An update changes only what it names, and the repository stops following its project.
	when.the_feature_prefix_and_the_development_branch_are_set("feat/", "develop")

	then.the_model_has_the_feature_prefix_and_the_development_branch("feat/", "develop")

	when.the_override_settings_are_read()

	then.the_repository_follows_its_own_model()
}

func TestBranchingModel_AnEnabledBranchThatDoesNotExistIsRefused(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop")

	when.the_production_branch_is_enabled_on("nothing-here")

	then.the_call_is_refused_with(400)
}

func TestBranchingModel_PullRequestsCanDeleteTheirBranchByDefault(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop")

	when.pull_requests_delete_their_branch_by_default().
		and().the_branching_model_is_read()

	then.pull_requests_delete_their_branch()
}

func TestProjectBranchingModel_ANewProjectHasBitbucketsDefaultModel(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_project("WEB")

	when.the_projects_branching_model_is_read()

	then.the_model_is_the_projects()
}

func TestProjectBranchingModel_TakesADevelopmentBranchNoRepositoryHas(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_project("WEB")

	when.the_projects_development_branch_is_set("develop")

	then.the_development_branch_is("develop")

	when.the_projects_branching_model_is_read()

	then.the_development_branch_is("develop")
}

func TestProjectBranchingModel_ARepositoryThatFollowsItsProjectReadsTheProjectsModel(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_project("WEB").
		and().a_repository_in_the_project()

	when.the_projects_development_branch_is_set("develop").
		and().the_branching_model_is_read()

	then.the_development_branch_is("develop")
}

func TestProjectBranchingModel_ABranchNamedNextToTheMainBranchIsRefused(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_project("WEB")

	when.the_projects_development_branch_is_named_next_to_the_main_branch("develop")

	then.the_call_is_refused_with(400).
		and().the_refused_field_is("development.name", "Trying to update development branch to track 'develop' and main branch at the same time.")
}

func TestProjectBranchingModel_TheModelOfAProjectThatIsNotThereIsNotFound(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_project("WEB")

	when.the_branching_model_of_the_project_is_read("NOPE")

	then.the_model_is_not_found()
}

func TestBranchRestrictions_ARestrictionIsCreatedChangedListedAndDeleted(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop")

	when.a_push_restriction_excepting_the_fakes_account_is_created("main").
		and().the_restriction_is_read()

	then.the_restriction_excepts_the_fakes_account()

	// An update that leaves the users out empties them.
	when.the_restriction_is_moved_to_the_production_branch_type()

	then.the_restriction_matches_the_production_branch_type_and_excepts_nobody()

	when.a_restriction_of_the_kind_is_created("delete", "release/*").
		and().the_restrictions_are_listed()

	then.n_restrictions_are_listed(2)

	// Deleted, the restriction is not found any more.
	when.the_restriction_is_deleted().
		and().the_restriction_is_read()

	then.the_restriction_is_not_found()
}

func TestBranchRestrictions_AGroupIsExceptedWhileItMayWriteToTheRepository(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop").
		and().a_group()

	when.a_merge_restriction_excepting_the_group_is_created()

	then.the_call_is_refused_with(400)

	// With write access, the group is excepted.
	when.the_group_is_given_write_access().
		and().a_merge_restriction_excepting_the_group_is_created()

	then.the_restriction_excepts_the_group()

	// Without its permission on the repository, the group drops out of the restriction.
	when.the_groups_permission_is_deleted().
		and().the_restriction_is_read()

	then.the_restriction_excepts_no_group()
}

func TestBranchRestrictions_TheSameKindOnTheSamePatternIsRefused(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop")

	when.a_restriction_of_the_kind_is_created("delete", "main").
		and().a_restriction_of_the_kind_is_created("delete", "main")

	then.the_call_is_refused_with(409)
}

func TestBranchRestrictions_AnUnknownUserAndAPremiumKindAreRefused(t *testing.T) {
	given, when, then := newBranchRulesStage(t)

	given.a_repository_with_the_branch("develop")

	when.a_push_restriction_excepting_an_unknown_user_is_created()

	then.the_call_is_refused_with(404)

	// The fake's workspace is on the Free plan.
	when.a_restriction_of_the_kind_is_created("enforce_merge_checks", "main")

	then.the_call_is_refused_with(400)
}
