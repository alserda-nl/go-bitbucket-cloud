package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

func TestDefaultReviewers_AReviewerIsAddedListedReadAndRemoved(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_repository()

	when.the_login_account_is_added_as_a_default_reviewer()

	then.the_answer_is(fakebitbucket.User())

	when.the_login_account_is_added_as_a_default_reviewer().
		and().the_default_reviewers_are_listed()

	then.the_reviewers_are(fakebitbucket.User())

	when.the_login_account_is_read_as_a_default_reviewer()

	then.the_answer_is(fakebitbucket.User())

	when.the_login_account_is_removed_as_a_default_reviewer().
		and().the_default_reviewers_are_listed()

	then.the_reviewers_are()

	when.the_login_account_is_read_as_a_default_reviewer()

	then.the_reviewer_is_not_found()

	// Removing one who is no longer a reviewer succeeds, as Bitbucket answers it.
	when.the_login_account_is_removed_as_a_default_reviewer()

	then.the_call_succeeds()
}

func TestDefaultReviewers_AMemberWhoCannotReadTheRepositoryIsRefused(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_repository().
		and().a_member()

	when.the_member_is_added_as_a_default_reviewer()

	then.the_call_is_refused_with(400).
		and().the_refusal_names_the_member()
}

func TestDefaultReviewers_AReviewerWhoLosesAccessIsLeftOutOfTheListUntilItReturns(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_repository().
		and().a_member().
		and().the_member_can_read_the_repository()

	when.the_member_is_added_as_a_default_reviewer().
		and().the_member_loses_access_to_the_repository().
		and().the_default_reviewers_are_listed()

	then.the_reviewers_are()

	when.the_member_is_read_as_a_default_reviewer()

	then.the_answer_is_the_member()

	when.the_member_is_added_as_a_default_reviewer()

	then.the_call_is_refused_with(400)

	when.the_member_can_read_the_repository().
		and().the_default_reviewers_are_listed()

	then.the_reviewers_are_the_member()
}

func TestDefaultReviewers_AnAccountThatDoesNotExistIsNotFound(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_repository()

	when.an_account_that_does_not_exist_is_added_as_a_default_reviewer()

	then.the_reviewer_is_not_found().
		and().the_refusal_says("No user with username {11111111-2222-4333-8444-555555555555}.")

	when.an_account_that_does_not_exist_is_removed_as_a_default_reviewer()

	then.the_reviewer_is_not_found()
}

func TestDefaultReviewers_AWorkspaceIsRefused(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_repository()

	when.the_workspace_is_added_as_a_default_reviewer()

	then.the_call_is_refused_with(400).
		and().the_refusal_says("A team cannot be added as a default reviewer")
}

func TestDefaultReviewers_TheReviewersOfARepositoryThatIsNotThereAreNotFound(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_repository()

	when.the_default_reviewers_of_the_repository_are_listed("nope")

	then.the_reviewer_is_not_found()
}

func TestProjectDefaultReviewers_AReviewerIsAddedListedReadAndRemoved(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_project()

	when.the_login_account_is_added_as_a_project_default_reviewer()

	then.the_answer_is(fakebitbucket.User())

	when.the_login_account_is_added_as_a_project_default_reviewer().
		and().the_project_default_reviewers_are_listed()

	then.the_project_reviewers_are(fakebitbucket.User())

	when.the_login_account_is_read_as_a_project_default_reviewer()

	then.the_answer_is(fakebitbucket.User())

	when.the_login_account_is_removed_as_a_project_default_reviewer().
		and().the_project_default_reviewers_are_listed()

	then.the_project_reviewers_are()
}

func TestProjectDefaultReviewers_AMemberWithoutAnyAccessIsKept(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_project().
		and().a_member()

	when.the_member_is_added_as_a_project_default_reviewer().
		and().the_project_default_reviewers_are_listed()

	then.the_project_reviewers_are_the_member()
}

func TestProjectDefaultReviewers_AUserWhoIsNotAReviewerIsRefusedWith400(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_project()

	when.the_login_account_is_read_as_a_project_default_reviewer()

	then.the_call_is_refused_with(400).
		and().the_refusal_says("The given user does not exist as a reviewer for the given project")

	when.the_login_account_is_removed_as_a_project_default_reviewer()

	then.the_call_is_refused_with(400)
}

func TestProjectDefaultReviewers_AUserWhoIsNotAMemberIsRefused(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_project().
		and().a_member_of_another_workspace()

	when.the_member_is_added_as_a_project_default_reviewer()

	then.the_call_is_refused_with(400).
		and().the_refusal_says("User is not a member of the workspace")
}

func TestProjectDefaultReviewers_AnAccountThatDoesNotExistIsNotFound(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_project()

	when.an_account_that_does_not_exist_is_added_as_a_project_default_reviewer()

	then.the_reviewer_is_not_found().
		and().the_refusal_says("No user with identifier {11111111-2222-4333-8444-555555555555}.")
}

func TestProjectDefaultReviewers_TheReviewersOfAProjectThatIsNotThereAreNotFound(t *testing.T) {
	given, when, then := newDefaultReviewersStage(t)

	given.a_project()

	when.the_default_reviewers_of_the_project_are_listed("NOPE")

	then.the_reviewer_is_not_found()
}
