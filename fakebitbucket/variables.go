package fakebitbucket

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The page sizes of Bitbucket's three variables lists.
const (
	// variablesDefaultPage is a variables list's page size when none is asked.
	variablesDefaultPage = 10
	// variablesLargestPage is the largest page size the fake's variables lists take; Bitbucket's take it too.
	variablesLargestPage = 100000
)

// variableSample is Bitbucket's answer for a workspace's variable, which NewVariable starts from.
//
//go:embed samples/workspace-variable.json
var variableSample []byte

// The error answers of the variables endpoints.
var (
	//go:embed samples/errors/variable-not-found.json
	variableNotFoundSample []byte
	//go:embed samples/errors/variable-duplicate.json
	variableDuplicateSample []byte
	//go:embed samples/errors/variable-key-invalid.json
	variableKeyInvalidSample []byte
	//go:embed samples/errors/variable-secured-required.json
	variableSecuredRequiredSample []byte
	//go:embed samples/errors/variable-value-required.json
	variableValueRequiredSample []byte
	//go:embed samples/errors/deployment-variable-read-refused.json
	deploymentVariableReadRefusedSample []byte
	//go:embed samples/errors/environment-never-existed.json
	environmentNeverExistedSample []byte
	//go:embed samples/errors/environment-uuid-not-valid.json
	environmentUUIDNotValidSample []byte
	//go:embed samples/errors/repository-variables-not-found.json
	repositoryVariablesNotFoundSample []byte
)

// variableKey is the key form the fake takes: ASCII letters, digits and underscores, not starting
// with a digit.
var variableKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// noEnvironment is the all-zero UUID, the only environment UUID Bitbucket refuses: it checks no other
// for an environment, so a deleted environment's variables are still listed and a made-up UUID takes
// new ones.
const noEnvironment = "{00000000-0000-0000-0000-000000000000}"

// VariableOption changes a variable NewVariable makes.
type VariableOption func(*models.PipelineVariable)

// VariableOptionSet holds the options of NewVariable: fakebitbucket.Variable.WithKey("TOKEN").
type VariableOptionSet struct{}

// Variable is how a test reaches NewVariable's options: NewVariable(fakebitbucket.Variable.WithSecured(true)).
//
//nolint:gochecknoglobals // the options' namespace: fakebitbucket.Variable.WithKey
var Variable VariableOptionSet

// NewVariable returns a plain pipeline variable as Bitbucket answers a workspace's, with a key, a
// value and a UUID no other builder call returns. It stores nothing: SeedWorkspaceVariable,
// SeedRepositoryVariable and SeedDeploymentVariable put it in a fake, which answers it in the form
// of its kind.
func NewVariable(opts ...VariableOption) models.PipelineVariable {
	var variable models.PipelineVariable
	decodeSample(variableSample, &variable)

	id := nextID()
	variable.UUID = uuidFor(id)
	variable.Key = fmt.Sprintf("VARIABLE_%d", id)
	variable.Value = fmt.Sprintf("value-%d", id)

	for _, opt := range opts {
		opt(&variable)
	}

	return variable
}

// WithKey sets the variable's key.
func (VariableOptionSet) WithKey(key string) VariableOption {
	return func(v *models.PipelineVariable) { v.Key = key }
}

// WithValue sets the variable's value, which the fake keeps while it is secured but never answers.
func (VariableOptionSet) WithValue(value string) VariableOption {
	return func(v *models.PipelineVariable) { v.Value = value }
}

// WithSecured sets whether the variable is secured.
func (VariableOptionSet) WithSecured(secured bool) VariableOption {
	return func(v *models.PipelineVariable) { v.Secured = secured }
}

// WithUUID sets the variable's UUID, in braces, such as one a state file names.
func (VariableOptionSet) WithUUID(uuid models.UUID) VariableOption {
	return func(v *models.PipelineVariable) { v.UUID = uuid }
}

// variableKind is a kind of variable: a workspace's, a repository's or a deployment environment's.
type variableKind struct {
	// scope is the Scope its answers give, empty for a deployment variable's.
	scope string
}

// The three kinds of variable.
//
//nolint:gochecknoglobals // fixed descriptions of Bitbucket's three variables endpoints
var (
	workspaceKind  = variableKind{scope: models.VariableScopeAccount}
	repositoryKind = variableKind{scope: models.VariableScopeRepository}
	deploymentKind = variableKind{}
)

// variables are the variables of one workspace, repository or deployment environment, oldest first,
// as Bitbucket lists them.
type variables struct {
	// stored are the variables, each changed in place by an update.
	stored []*storedVariable
}

// storedVariable is a variable as the fake keeps it.
type storedVariable struct {
	// variable is the variable as the last write left it.
	variable models.PipelineVariable
	// hiddenLists counts the lists of its parent that still leave it out.
	hiddenLists int
}

// add stores a new variable, which stays out of the next hiddenLists lists of its parent.
func (v *variables) add(variable models.PipelineVariable, hiddenLists int) {
	v.stored = append(v.stored, &storedVariable{variable: variable, hiddenLists: hiddenLists})
}

// find returns the variable with uuid, braces included, in any case, or nil.
func (v *variables) find(uuid string) *storedVariable {
	for _, entry := range v.stored {
		if strings.EqualFold(entry.variable.UUID, uuid) {
			return entry
		}
	}

	return nil
}

// keyTaken reports whether a variable other than except has key, case-sensitive as Bitbucket's keys are.
func (v *variables) keyTaken(key string, except *storedVariable) bool {
	return slices.ContainsFunc(v.stored, func(entry *storedVariable) bool {
		return entry != except && entry.variable.Key == key
	})
}

// remove deletes entry.
func (v *variables) remove(entry *storedVariable) {
	v.stored = slices.DeleteFunc(v.stored, func(other *storedVariable) bool {
		return other == entry
	})
}

// listed returns the variables a list answers, and spends one of the lists each hidden variable
// stays out of.
func (v *variables) listed() []models.PipelineVariable {
	var listed []models.PipelineVariable
	for _, entry := range v.stored {
		if entry.hiddenLists > 0 {
			entry.hiddenLists--
			continue
		}

		listed = append(listed, entry.variable)
	}

	return listed
}

// HideVariable keeps a stored variable out of its parent's next lists, as many as lists, as Bitbucket's
// lists can leave out for a few seconds a variable an earlier list showed. It panics for a variable the
// fake does not have.
func (s *Server) HideVariable(variable models.PipelineVariable, lists int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, stored := range s.allVariables() {
		if found := stored.find(variable.UUID); found != nil {
			found.hiddenLists = lists
			return
		}
	}

	panic(fmt.Sprintf("fakebitbucket: HideVariable: the fake has no variable %s", variable.UUID))
}

// allVariables returns every workspace's, repository's and environment's variables; s.mu is held.
func (s *Server) allVariables() []*variables {
	var all []*variables
	for _, stored := range s.workspaceVariables {
		all = append(all, stored)
	}
	for _, repositories := range s.repositories {
		for _, repository := range repositories {
			all = append(all, &repository.variables)
			for _, environment := range repository.deploymentVariables {
				all = append(all, environment)
			}
		}
	}

	return all
}

// HideNewVariables keeps every variable created from now on out of its parent's list for that many
// lists, as Bitbucket's lists can leave out a variable for a few seconds after its create, while a read
// of it by its UUID answers it at once.
func (s *Server) HideNewVariables(lists int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.newVariablesHiddenLists = lists
}

// SeedWorkspaceVariable stores a variable in a workspace, as if it existed in Bitbucket, and returns
// it. It panics when SeedWorkspace did not store that workspace first.
func (s *Server) SeedWorkspaceVariable(workspace models.Workspace, variable models.PipelineVariable) models.PipelineVariable {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored, found := s.findWorkspace(workspace.UUID)
	if !found {
		panic(fmt.Sprintf("fakebitbucket: SeedWorkspaceVariable: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	variables := s.workspaceVariablesOf(stored)
	variables.add(variable, 0)

	return variable
}

// SeedRepositoryVariable stores a variable in a repository, as if it existed in Bitbucket, and returns
// it. It panics when SeedRepository did not store that repository first.
func (s *Server) SeedRepositoryVariable(repository models.Repository, variable models.PipelineVariable) models.PipelineVariable {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedRepositoryVariable", repository)
	stored.variables.add(variable, 0)

	return variable
}

// SeedDeploymentVariable stores a variable in a repository's deployment environment, as if it existed
// in Bitbucket, and returns it. As in Bitbucket, the environment need not exist, only the repository:
// it panics when SeedRepository did not store that repository first.
func (s *Server) SeedDeploymentVariable(repository models.Repository, environmentUUID models.UUID, variable models.PipelineVariable) models.PipelineVariable {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedDeploymentVariable", repository)
	environment := stored.deploymentVariablesOf(environmentUUID)
	environment.add(variable, 0)

	return variable
}

// workspaceVariablesOf returns a workspace's variables, made on first use; s.mu is held.
func (s *Server) workspaceVariablesOf(workspace models.Workspace) *variables {
	if s.workspaceVariables[workspace.UUID] == nil {
		s.workspaceVariables[workspace.UUID] = &variables{}
	}

	return s.workspaceVariables[workspace.UUID]
}

// handleWorkspaceVariables serves a workspace's variables list and create.
func (s *Server) handleWorkspaceVariables(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	s.serveVariables(w, r, s.workspaceVariablesOf(workspace), workspaceKind, workspaceKind.answer)
}

// handleWorkspaceVariable serves one workspace variable's read, update and delete.
func (s *Server) handleWorkspaceVariable(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	serveVariable(w, r, s.workspaceVariablesOf(workspace), workspaceKind)
}

// handleRepositoryVariables serves a repository's variables list and create.
func (s *Server) handleRepositoryVariables(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if repository.variablesHidden() {
		writeSample(w, repositoryVariablesNotFoundSample)
		return
	}

	s.serveVariables(w, r, &repository.variables, repositoryKind, repositoryKind.answer)
}

// handleRepositoryVariable serves one repository variable's read, update and delete.
func (s *Server) handleRepositoryVariable(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if repository.variablesHidden() {
		writeSample(w, repositoryVariablesNotFoundSample)
		return
	}

	serveVariable(w, r, &repository.variables, repositoryKind)
}

// handleDeploymentVariables serves an environment's variables list and create. Only the all-zero
// UUID is refused, as Bitbucket checks no other for an environment.
func (s *Server) handleDeploymentVariables(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	environmentUUID := r.PathValue("environment_uuid")
	if environmentUUID == noEnvironment {
		if r.Method == http.MethodGet {
			writeSample(w, environmentNeverExistedSample)
		} else {
			writeSample(w, environmentUUIDNotValidSample)
		}

		return
	}

	created := func(variable models.PipelineVariable) any {
		return deploymentVariableCreated(variable, repository, environmentUUID)
	}
	s.serveVariables(w, r, repository.deploymentVariablesOf(environmentUUID), deploymentKind, created)
}

// handleDeploymentVariable serves one deployment variable's update and delete, and refuses its read
// with 403, as Bitbucket has no call that reads one: a read has to list.
func (s *Server) handleDeploymentVariable(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if r.Method == http.MethodGet {
		writeSample(w, deploymentVariableReadRefusedSample)
		return
	}

	serveVariable(w, r, repository.deploymentVariablesOf(r.PathValue("environment_uuid")), deploymentKind)
}

// serveVariables lists the variables or creates one, answering it as created gives it. A new variable
// stays out of as many lists as HideNewVariables asked.
func (s *Server) serveVariables(w http.ResponseWriter, r *http.Request, parent *variables, kind variableKind, created func(models.PipelineVariable) any) {
	if r.Method == http.MethodGet {
		listed := parent.listed()
		answers := make([]any, 0, len(listed))
		for _, variable := range listed {
			answers = append(answers, kind.answer(variable))
		}

		writePage(w, r, answers, variablesDefaultPage, variablesLargestPage)
		return
	}

	fields, ok := decodeFields(w, r)
	if !ok {
		return
	}

	switch {
	case fields.Secured == nil:
		writeSample(w, variableSecuredRequiredSample)
		return
	case fields.Value == nil || *fields.Value == "":
		writeSample(w, variableValueRequiredSample)
		return
	case fields.Key == nil || !variableKey.MatchString(*fields.Key):
		writeSample(w, variableKeyInvalidSample)
		return
	case parent.keyTaken(*fields.Key, nil):
		writeSample(w, variableDuplicateSample)
		return
	}

	variable := models.PipelineVariable{UUID: uuidFor(nextID())}
	variable.Key, variable.Value, variable.Secured = *fields.Key, *fields.Value, *fields.Secured
	parent.add(variable, s.newVariablesHiddenLists)

	writeJSON(w, http.StatusCreated, created(variable))
}

// serveVariable reads, updates or deletes the variable the path names.
func serveVariable(w http.ResponseWriter, r *http.Request, parent *variables, kind variableKind) {
	variable := parent.find(r.PathValue("variable_uuid"))
	if variable == nil {
		writeSample(w, variableNotFoundSample)
		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, kind.answer(variable.variable))
	case http.MethodDelete:
		parent.remove(variable)
		w.WriteHeader(http.StatusNoContent)
	default:
		updateVariable(w, r, parent, variable, kind)
	}
}

// updateVariable changes what an update sends and keeps what it leaves out. The fake empties a
// secured variable that an update makes plain without a value.
func updateVariable(w http.ResponseWriter, r *http.Request, parent *variables, current *storedVariable, kind variableKind) {
	fields, ok := decodeFields(w, r)
	if !ok {
		return
	}

	variable := &current.variable
	if fields.Key != nil {
		switch {
		case !variableKey.MatchString(*fields.Key):
			writeSample(w, variableKeyInvalidSample)
			return
		case parent.keyTaken(*fields.Key, current):
			writeSample(w, variableDuplicateSample)
			return
		}

		variable.Key = *fields.Key
	}
	if fields.Secured != nil {
		if variable.Secured && !*fields.Secured && fields.Value == nil {
			variable.Value = ""
		}

		variable.Secured = *fields.Secured
	}
	if fields.Value != nil {
		variable.Value = *fields.Value
	}

	writeJSON(w, http.StatusOK, kind.answer(*variable))
}

// variableFields are the fields a variable's create or update sent, nil for one it left out.
type variableFields struct {
	// Key is the key sent.
	Key *string `json:"key"`
	// Value is the value sent.
	Value *string `json:"value"`
	// Secured is secured as sent.
	Secured *bool `json:"secured"`
}

// decodeFields reads a variable's create or update, and answers 400 itself for a body that is not
// a JSON object of those fields, which the fake has no recorded answer for.
func decodeFields(w http.ResponseWriter, r *http.Request) (variableFields, bool) {
	var fields variableFields
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("fakebitbucket cannot read the variable: %v", err))
		return variableFields{}, false
	}

	return fields, true
}

// answer returns variable in the form its kind answers it, without the value while it is secured.
func (k variableKind) answer(variable models.PipelineVariable) any {
	answer := map[string]any{
		"key":     variable.Key,
		"secured": variable.Secured,
		"type":    "pipeline_variable",
		"uuid":    variable.UUID,
	}
	if k.scope != "" {
		answer["scope"] = k.scope
		answer["system"] = variable.System
	}
	if !variable.Secured {
		answer["value"] = variable.Value
	}

	return answer
}

// deploymentVariableCreated returns a new deployment variable as its create answers it: with the
// UUIDs of its workspace, repository and environment, and without a type.
func deploymentVariableCreated(variable models.PipelineVariable, repository *storedRepository, environmentUUID string) any {
	answer := map[string]any{
		"accountUuid":     repository.repository.Workspace.UUID,
		"environmentUuid": environmentUUID,
		"key":             variable.Key,
		"repositoryUuid":  repository.repository.UUID,
		"secured":         variable.Secured,
		"uuid":            variable.UUID,
	}
	if !variable.Secured {
		answer["value"] = variable.Value
	}

	return answer
}
