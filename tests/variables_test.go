package e2e

import "testing"

func TestVariables_AWorkspaceVariableIsCreatedReadUpdatedAndDeleted(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_workspace()

	when.a_workspace_variable_is_created("TOKEN", "first", false).
		and().the_workspace_variable_is_read()

	then.the_variable_reads("TOKEN", "first", false)

	// An update can rename the variable as well as change its value.
	when.the_workspace_variable_is_updated("RENAMED", "second", false).
		and().the_workspace_variable_is_read()

	then.the_variable_reads("RENAMED", "second", false)

	// Deleted, the variable is not found any more.
	when.the_workspace_variable_is_deleted().
		and().the_workspace_variable_is_read()

	then.the_variable_is_not_found()
}

func TestVariables_ASecuredValueIsNeverAnswered(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_workspace()

	when.a_workspace_variable_is_created("SECRET", "hidden", true).
		and().the_workspace_variable_is_read()

	then.the_variable_reads("SECRET", "", true)

	// The list leaves the value out too.
	when.the_workspace_variables_are_listed()

	then.the_list_holds_n_variables(1).
		and().no_listed_variable_has_a_value()
}

func TestVariables_AKeyTheWorkspaceHasIsRefused(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_workspace().
		and().a_workspace_variable("TOKEN")

	when.a_workspace_variable_is_created("TOKEN", "again", false)

	then.the_create_fails_with(409, "variable-service.variable.duplicate")

	// Keys are case-sensitive, so the same key in lowercase is another variable.
	when.a_workspace_variable_is_created("token", "lower", false)

	then.the_variable_is_created()
}

func TestVariables_AKeyBitbucketDoesNotTakeIsRefused(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_workspace()

	when.a_workspace_variable_is_created("A-DASH", "x", false)

	then.the_create_fails_with(400, "variable-service.request.validation-error")
}

func TestVariables_ACreateWithAnEmptyValueIsRefused(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_workspace()

	when.a_workspace_variable_is_created("EMPTY", "", false)

	then.the_create_fails_with(400, "variable-service.request.validation-error")
}

func TestVariables_ARepositoryVariableIsCreatedReadUpdatedAndDeleted(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_repository()

	when.a_repository_variable_is_created("TOKEN", "first", false).
		and().the_repository_variable_is_updated("TOKEN", "second", true).
		and().the_repository_variable_is_read()

	then.the_variable_reads("TOKEN", "", true)

	// The list leaves the secured value out too.
	when.the_repository_variables_are_listed()

	then.the_list_holds_n_variables(1).
		and().no_listed_variable_has_a_value()

	// Deleted, the variable is not found any more.
	when.the_repository_variable_is_deleted().
		and().the_repository_variable_is_read()

	then.the_variable_is_not_found()
}

func TestVariables_ARepositoryCanRefuseItsFirstVariableRightAfterItsCreate(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_repository().
		and().the_repository_answers_404_to_the_next_n_variable_requests(1)

	when.a_repository_variable_is_created("TOKEN", "first", false)

	then.the_variable_is_not_found()

	// Once the repository shows, the same create makes the variable.
	when.a_repository_variable_is_created("TOKEN", "first", false)

	then.the_variable_is_created()
}

func TestVariables_ADeploymentVariableIsReadByListingItsEnvironment(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_repository().
		and().an_environment()

	when.a_deployment_variable_is_created("TOKEN", "first", false)

	then.the_create_answers_the_uuids_of_the_workspace_repository_and_environment()

	// Bitbucket has no read of one deployment variable, so the environment's list shows the update.
	when.the_deployment_variable_is_updated("TOKEN", "second", false).
		and().the_deployment_variables_are_listed()

	then.the_list_holds_n_variables(1).
		and().the_listed_variable_reads("TOKEN", "second", false)

	// Deleted, the variable is no longer listed.
	when.the_deployment_variable_is_deleted().
		and().the_deployment_variables_are_listed()

	then.the_list_holds_n_variables(0)
}

func TestVariables_ADeletedEnvironmentKeepsItsVariables(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_repository().
		and().an_environment()

	when.a_deployment_variable_is_created("KEPT", "value", false).
		and().the_environment_is_deleted().
		and().the_deployment_variables_are_listed()

	then.the_list_holds_n_variables(1)
}

func TestVariables_AListPagesThroughEveryVariable(t *testing.T) {
	given, when, then := newVariableStage(t)

	given.a_workspace().
		and().n_workspace_variables(12)

	when.the_workspace_variables_are_listed_n_a_page(10)

	then.the_list_holds_n_variables(12).
		and().the_list_took_n_requests(2)
}
