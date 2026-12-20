package e2e

import (
	"net/http"
	"testing"
)

func TestWorkspaceRunners_ARunnerIsCreatedReadUpdatedAndDeleted(t *testing.T) {
	given, when, then := newRunnerStage(t)

	given.a_workspace()

	when.a_runner_is_created("build", "self.hosted", "linux", "build")

	then.the_runner_is_answered_with_its_secret()

	when.the_runner_is_read()

	then.the_runner_is_read_without_its_secret().
		and().the_runner_is_read_with("build", "self.hosted", "linux", "build")

	// Bitbucket can answer an update with the runner as it was; a read shows the change.
	when.the_runner_is_updated("renamed", "self.hosted", "linux", "other").
		and().the_runner_is_read()

	then.the_runner_is_read_with("renamed", "self.hosted", "linux", "other")

	// A deleted runner is not found, by a read or by a second delete.
	when.the_runner_is_deleted().
		and().the_runner_is_read()

	then.the_runner_is_not_found()

	when.the_runner_is_deleted()

	then.the_runner_is_not_found()
}

func TestWorkspaceRunners_ARunnerGetsSelfHostedAndLinuxWhenItLacksThem(t *testing.T) {
	given, when, then := newRunnerStage(t)

	given.a_workspace()

	when.a_runner_is_created("build", "build").
		and().the_runner_is_read()

	then.the_runner_is_read_with("build", "build", "self.hosted", "linux")
}

func TestWorkspaceRunners_ARefusalCarriesTheRunnerServicesMessage(t *testing.T) {
	given, when, then := newRunnerStage(t)

	given.a_workspace()

	when.a_runner_is_created("build", "self.hosted", "linux", "windows")

	then.the_call_is_refused_with(http.StatusBadRequest, "Only one platform label must be provided.")
}

func TestRepositoryRunners_ARunnerIsCreatedReadUpdatedAndDeleted(t *testing.T) {
	given, when, then := newRunnerStage(t)

	given.a_workspace().
		and().a_repository("website")

	when.a_repository_runner_is_created("build", "self.hosted", "linux", "build")

	then.the_runner_is_answered_with_its_secret()

	when.the_repository_runner_is_read()

	then.the_runner_is_read_without_its_secret().
		and().the_runner_is_read_with("build", "self.hosted", "linux", "build")

	// Bitbucket can answer an update with the runner as it was; a read shows the change.
	when.the_repository_runner_is_updated("renamed", "self.hosted", "linux", "other").
		and().the_repository_runner_is_read()

	then.the_runner_is_read_with("renamed", "self.hosted", "linux", "other")

	// A deleted runner is not found, by a read or by a second delete.
	when.the_repository_runner_is_deleted().
		and().the_repository_runner_is_read()

	then.the_runner_is_not_found()

	when.the_repository_runner_is_deleted()

	then.the_runner_is_not_found()
}

func TestRepositoryRunners_ARepositorysRunnerIsNeitherTheWorkspacesNorAnotherRepositorys(t *testing.T) {
	given, when, then := newRunnerStage(t)

	given.a_workspace().
		and().a_repository("website").
		and().another_repository("docs")

	when.a_repository_runner_is_created("build").
		and().the_repository_runners_are_listed()

	then.the_runners_listed_are("build")

	// The workspace's runner path and list do not see it.
	when.the_runner_is_read()

	then.the_runner_is_not_found()

	when.the_workspace_runners_are_listed()

	then.no_runner_is_listed()

	// Nor does another repository's.
	when.the_runner_is_read_through("docs")

	then.the_runner_is_not_found()

	when.the_runners_are_listed_through("docs")

	then.no_runner_is_listed()
}

func TestRepositoryRunners_DeletingTheRepositoryDeletesItsRunners(t *testing.T) {
	given, when, then := newRunnerStage(t)

	given.a_workspace().
		and().a_repository("website")

	when.a_repository_runner_is_created("build").
		and().the_repository_is_deleted().
		and().the_runner_is_read_through("website")

	then.the_runner_is_not_found()

	// A new repository of the same slug starts without runners.
	given.a_repository("website")

	when.the_repository_runner_is_read()

	then.the_runner_is_not_found()

	when.the_repository_runners_are_listed()

	then.no_runner_is_listed()
}
