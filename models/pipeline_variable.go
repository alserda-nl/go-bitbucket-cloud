package models

// The values of PipelineVariable.Scope.
const (
	// VariableScopeAccount is a workspace's variable: Bitbucket calls the workspace an account here.
	VariableScopeAccount = "ACCOUNT"
	// VariableScopeRepository is a repository's variable.
	VariableScopeRepository = "REPOSITORY"
)

// PipelineVariable is a variable that Bitbucket Pipelines gives a build: a workspace's, a
// repository's or a deployment environment's. A pipeline sees all three, and for one key a
// deployment environment's wins over a repository's, which wins over a workspace's.
type PipelineVariable struct {
	// AccountUUID is the UUID of the variable's workspace, only in a deployment variable's create answer.
	AccountUUID UUID `json:"accountUuid"`
	// EnvironmentUUID is the UUID of the variable's environment, only in a deployment variable's create answer.
	EnvironmentUUID UUID `json:"environmentUuid"`
	// Key is the variable's name in a build: letters, digits and underscores, not starting with a digit.
	// It is case-sensitive, so FOO and foo are two variables.
	Key string `json:"key"`
	// RepositoryUUID is the UUID of the variable's repository, only in a deployment variable's create answer.
	RepositoryUUID UUID `json:"repositoryUuid"`
	// Scope is VariableScopeAccount or VariableScopeRepository; a deployment variable has none.
	Scope string `json:"scope"`
	// Secured is true when Bitbucket hides the value: it is left out of every answer and masked in
	// build logs.
	Secured bool `json:"secured"`
	// System is left out of Bitbucket's specification and false in every recorded answer; a workspace's
	// and a repository's variable have it.
	System bool `json:"system"`
	// Type is "pipeline_variable"; a deployment variable's create answer has none.
	Type string `json:"type"`
	// UUID is the variable's UUID, which never changes, not even with its key.
	UUID UUID `json:"uuid"`
	// Value is the variable's value, empty while it is secured.
	Value string `json:"value"`
}

// PipelineVariableRequest is what a create or an update of a pipeline variable sends. Every field is
// sent, Secured false included, as a create without it fails. Bitbucket never answers a secured
// value, so an update is given the value again.
type PipelineVariableRequest struct {
	// Key is the variable's name; an update with another key renames the variable.
	Key string `json:"key"`
	// Value is the variable's value. A create refuses an empty one; an update takes it.
	Value string `json:"value"`
	// Secured hides the value from every answer and from build logs once true. An update can turn it
	// either way.
	Secured bool `json:"secured"`
}
