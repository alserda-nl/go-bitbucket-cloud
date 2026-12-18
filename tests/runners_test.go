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

	// Deleted, the runner is not found any more, and neither is a second delete.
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
