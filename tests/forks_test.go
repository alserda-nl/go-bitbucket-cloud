package e2e

import (
	"net/http"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestForks_AForkTakesItsParentsPropertiesAndTheNameItIsGiven(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site")

	when.the_repository_is_forked_as("Website Fork")

	then.the_fork_is_at("website-fork").
		and().the_fork_names_its_parent().
		and().the_fork_has_the_description("The site").
		and().the_fork_follows_neither_of_its_projects_settings()

	when.the_fork_is_read()

	then.the_fork_is_at("website-fork").
		and().the_fork_names_its_parent()
}

func TestForks_AForkTakesItsParentsForkPolicyAndLanguageButNotItsWebsite(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site").
		and().the_repository_has_the_website_language_and_fork_policy("https://example.com", "go", models.ForkPolicyNoPublicForks)

	when.the_repository_is_forked_as("Website Fork")

	then.the_fork_has_the_language_and_fork_policy("go", models.ForkPolicyNoPublicForks).
		and().the_fork_has_no_website()
}

func TestForks_ANewForkIsNotAvailableAtFirstAndVerifyReadsThroughIt(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site").
		and().new_forks_are_not_available_for(2)

	when.the_repository_is_forked_as("Website Fork").
		and().the_fork_is_read()

	then.the_fork_is_not_available_yet()

	when.the_fork_is_read_through_verify()

	then.the_fork_is_at("website-fork")
}

func TestForks_ANameTheWorkspaceHoldsIsRefused(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site")

	when.the_repository_is_forked_as("website")

	then.the_call_is_refused_with(http.StatusBadRequest)

	// Without a name the fork takes its parent's, which the workspace holds.
	when.the_repository_is_forked_without_a_name()

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestForks_APublicForkInAPrivateProjectIsRefused(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site")

	when.the_repository_is_forked_publicly_as("website fork")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestForks_ARepositoryThatForbidsForksRefusesThem(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site").
		and().the_repository_forbids_forks()

	when.the_repository_is_forked_as("website fork")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestForks_AForkGoesToTheWorkspaceAndProjectItNames(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site").
		and().another_workspace_with_the_project("partner", "PART")

	when.the_repository_is_forked_into("partner", "PART", "website")

	then.the_fork_is_in("partner", "PART").
		and().the_fork_is_at("website")
}

func TestForks_ARepositoryThatIsNotThereIsNotFound(t *testing.T) {
	given, when, then := newForkStage(t)

	given.a_repository_with_the_description("website", "The site")

	when.the_repository_is_forked_from("nosuchrepository")

	then.the_parent_is_not_found()
}
