package fakebitbucket_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// variablePaths are the paths of the variables of acme, of website and of website's environment.
type variablePaths struct {
	workspace  string
	repository string
	deployment string
	// environment is the UUID of website's environment.
	environment models.UUID
}

// variablesFake returns a fake with the workspace acme, its repository website and an environment of
// it, and the paths of their variables.
func variablesFake(t *testing.T) (*fakebitbucket.Server, models.Repository, variablePaths) {
	t.Helper()

	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")
	environment := fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment())

	return fake, repository, variablePaths{
		workspace:   "/2.0/workspaces/acme/pipelines-config/variables",
		repository:  "/2.0/repositories/acme/website/pipelines_config/variables",
		deployment:  fmt.Sprintf("/2.0/repositories/acme/website/deployments_config/environments/%s/variables", url.PathEscape(environment.UUID)),
		environment: environment.UUID,
	}
}

// created creates a variable through the fake and returns the path of the new variable.
func created(t *testing.T, fake *fakebitbucket.Server, variables, body string) string {
	t.Helper()

	answer := sendBody(t, fake, http.MethodPost, variables, body)
	require.Equal(t, http.StatusCreated, answer.status, "the create answered %s", answer.raw)

	return fmt.Sprintf("%s/%s", variables, url.PathEscape(answer.body["uuid"].(string)))
}

// listed returns the variables a list answers.
func listed(t *testing.T, fake *fakebitbucket.Server, variables string) []map[string]any {
	t.Helper()

	var page struct {
		Values []map[string]any `json:"values"`
	}
	require.NoError(t, json.Unmarshal(send(t, fake, http.MethodGet, variables).raw, &page))

	return page.Values
}

func TestServer_AnswersTheVariablesInTheRecordedForms(t *testing.T) {
	fake, _, variables := variablesFake(t)
	cases := []struct {
		name   string
		answer func() answer
		sample string
	}{
		{
			name: "a workspace variable",
			answer: func() answer {
				return send(t, fake, http.MethodGet, created(t, fake, variables.workspace, `{"key": "A", "value": "a", "secured": false}`))
			},
			sample: "workspace-variable.json",
		},
		{
			name: "a repository variable",
			answer: func() answer {
				return send(t, fake, http.MethodGet, created(t, fake, variables.repository, `{"key": "A", "value": "a", "secured": false}`))
			},
			sample: "repository-variable.json",
		},
		{
			name: "a deployment variable's update",
			answer: func() answer {
				variable := created(t, fake, variables.deployment, `{"key": "A", "value": "a", "secured": false}`)
				return sendBody(t, fake, http.MethodPut, variable, `{"value": "b"}`)
			},
			sample: "deployment-variable.json",
		},
		{
			name: "a deployment variable's create",
			answer: func() answer {
				return sendBody(t, fake, http.MethodPost, variables.deployment, `{"key": "B", "value": "b", "secured": false}`)
			},
			sample: "deployment-variable-created.json",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := testCase.answer()

			var expected map[string]any
			require.NoError(t, json.Unmarshal(readSample(t, testCase.sample), &expected))

			assert.Empty(t, differentFields("", expected, actual.body), "the fake should answer the fields of %s, each with its JSON type", testCase.sample)
			assert.Len(t, actual.body, len(expected), "the fake should answer no field %s lacks", testCase.sample)
		})
	}
}

func TestServer_NeverAnswersASecuredValue(t *testing.T) {
	fake, _, variables := variablesFake(t)
	variable := created(t, fake, variables.workspace, `{"key": "SECRET", "value": "hidden", "secured": true}`)

	assert.NotContains(t, send(t, fake, http.MethodGet, variable).body, "value")
	assert.NotContains(t, listed(t, fake, variables.workspace)[0], "value")
}

func TestServer_KeepsWhatAVariableUpdateLeavesOut(t *testing.T) {
	fake, _, variables := variablesFake(t)
	variable := created(t, fake, variables.repository, `{"key": "TOKEN", "value": "first", "secured": true}`)

	answer := sendBody(t, fake, http.MethodPut, variable, `{"value": "second"}`)

	assert.Equal(t, "TOKEN", answer.body["key"])
	assert.Equal(t, true, answer.body["secured"])
}

func TestServer_EmptiesAVariableAnUpdateMakesPlainWithoutAValue(t *testing.T) {
	fake, _, variables := variablesFake(t)
	for _, path := range []string{variables.workspace, variables.repository, variables.deployment} {
		variable := created(t, fake, path, `{"key": "SECRET", "value": "hidden", "secured": true}`)

		answer := sendBody(t, fake, http.MethodPut, variable, `{"secured": false}`)

		assert.Empty(t, answer.body["value"], path)
	}
}

func TestServer_RefusesTheReadOfOneDeploymentVariable(t *testing.T) {
	fake, _, variables := variablesFake(t)
	variable := created(t, fake, variables.deployment, `{"key": "TOKEN", "value": "x", "secured": false}`)

	answer := send(t, fake, http.MethodGet, variable)

	assert.Equal(t, http.StatusForbidden, answer.status)
	assert.Equal(t, "This resource does not support authentication using the provided token", errorMessage(answer.body))
}

func TestServer_ChecksNoEnvironmentButTheAllZeroUUID(t *testing.T) {
	fake, _, _ := variablesFake(t)
	madeUp := "/2.0/repositories/acme/website/deployments_config/environments/%7B11111111-2222-4333-8444-555555555555%7D/variables"
	allZero := "/2.0/repositories/acme/website/deployments_config/environments/%7B00000000-0000-0000-0000-000000000000%7D/variables"

	created(t, fake, madeUp, `{"key": "TOKEN", "value": "x", "secured": false}`)

	assert.Equal(t, http.StatusBadRequest, send(t, fake, http.MethodGet, allZero).status)
	assert.Equal(t, http.StatusNotFound, sendBody(t, fake, http.MethodPost, allZero, `{"key": "TOKEN", "value": "x", "secured": false}`).status)
}

func TestServer_ADeletedEnvironmentKeepsItsVariables(t *testing.T) {
	fake, _, variables := variablesFake(t)
	created(t, fake, variables.deployment, `{"key": "KEPT", "value": "x", "secured": false}`)
	environment := fmt.Sprintf("/2.0/repositories/acme/website/environments/%s", url.PathEscape(variables.environment))

	require.Equal(t, http.StatusNoContent, send(t, fake, http.MethodDelete, environment).status)

	assert.Len(t, listed(t, fake, variables.deployment), 1)
}

func TestServer_HidesARepositorysVariablesForTheRequestsAsked(t *testing.T) {
	fake, repository, variables := variablesFake(t)
	fake.HideRepositoryVariables(repository, 3)

	assert.Equal(t, http.StatusNotFound, send(t, fake, http.MethodGet, variables.repository).status)
	assert.Equal(t, http.StatusNotFound, sendBody(t, fake, http.MethodPost, variables.repository, `{"key": "A", "value": "a", "secured": false}`).status)
	assert.Equal(t, http.StatusNotFound, send(t, fake, http.MethodGet, variables.repository+"/%7B11111111-2222-4333-8444-555555555555%7D").status)

	created(t, fake, variables.repository, `{"key": "A", "value": "a", "secured": false}`)
}

func TestServer_RefusesAVariableBodyItCannotRead(t *testing.T) {
	fake, _, variables := variablesFake(t)

	answer := sendBody(t, fake, http.MethodPost, variables.workspace, `not JSON`)

	assert.Equal(t, http.StatusBadRequest, answer.status)
}

func TestServer_SeedsVariablesOfEveryKind(t *testing.T) {
	fake, repository, variables := variablesFake(t)
	environment := variables.environment

	fake.SeedRepositoryVariable(repository, fakebitbucket.NewVariable(fakebitbucket.Variable.WithKey("REPOSITORY")))
	fake.SeedDeploymentVariable(repository, environment, fakebitbucket.NewVariable(fakebitbucket.Variable.WithKey("DEPLOYMENT")))

	assert.Equal(t, "REPOSITORY", listed(t, fake, variables.repository)[0]["key"])
	assert.Equal(t, "DEPLOYMENT", listed(t, fake, variables.deployment)[0]["key"])
}

func TestServer_SeedMethodsRefuseWhatTheFakeDoesNotHave(t *testing.T) {
	fake := fakebitbucket.New(t)
	unknown := fakebitbucket.NewRepository(fakebitbucket.Repository.WithWorkspace(fakebitbucket.NewWorkspace()))

	assert.Panics(t, func() { fake.SeedWorkspaceVariable(fakebitbucket.NewWorkspace(), fakebitbucket.NewVariable()) })
	assert.Panics(t, func() { fake.SeedRepositoryVariable(unknown, fakebitbucket.NewVariable()) })
	assert.Panics(t, func() { fake.SeedRepository(unknown) })
	assert.Panics(t, func() { fake.SeedWorkspaceWebhook(fakebitbucket.NewWorkspace(), fakebitbucket.NewWebhook()) })
	assert.Panics(t, func() { fake.SeedWorkspaceRunner(fakebitbucket.NewWorkspace(), fakebitbucket.NewRunner()) })
}

func TestServer_RefusesAnUpdateToAKeyItDoesNotTake(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected int
	}{
		{
			name:     "a key the workspace has",
			body:     `{"key": "TAKEN"}`,
			expected: http.StatusConflict,
		},
		{
			name:     "a key Bitbucket refuses",
			body:     `{"key": "A-DASH"}`,
			expected: http.StatusBadRequest,
		},
		{
			name:     "a body it cannot read",
			body:     `not JSON`,
			expected: http.StatusBadRequest,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, _, variables := variablesFake(t)
			created(t, fake, variables.workspace, `{"key": "TAKEN", "value": "x", "secured": false}`)
			variable := created(t, fake, variables.workspace, `{"key": "OTHER", "value": "x", "secured": false}`)

			assert.Equal(t, testCase.expected, sendBody(t, fake, http.MethodPut, variable, testCase.body).status)
		})
	}
}

func TestServer_LeavesANewVariableOutOfTheListsAsked(t *testing.T) {
	// A read by UUID answers it at once, while the list leaves it out for the lists asked.
	fake, _, variables := variablesFake(t)
	fake.HideNewVariables(2)
	variable := created(t, fake, variables.workspace, `{"key": "NEW", "value": "x", "secured": false}`)

	assert.Equal(t, http.StatusOK, send(t, fake, http.MethodGet, variable).status)
	assert.Empty(t, listed(t, fake, variables.workspace))
	assert.Empty(t, listed(t, fake, variables.workspace))
	assert.Len(t, listed(t, fake, variables.workspace), 1)
}

func TestServer_ListsTenVariablesAPageWhenNoneIsAsked(t *testing.T) {
	fake, _, variables := variablesFake(t)
	for i := range 12 {
		created(t, fake, variables.workspace, fmt.Sprintf(`{"key": "KEY_%d", "value": "x", "secured": false}`, i))
	}

	answer := send(t, fake, http.MethodGet, variables.workspace)

	assert.Len(t, answer.body["values"], 10)
	assert.Contains(t, answer.body, "next")
}

func TestServer_HidesAStoredVariableFromTheListsAsked(t *testing.T) {
	fake, repository, variables := variablesFake(t)
	environment := variables.environment
	variable := fake.SeedDeploymentVariable(repository, environment, fakebitbucket.NewVariable())

	fake.HideVariable(variable, 1)

	assert.Empty(t, listed(t, fake, variables.deployment))
	assert.Len(t, listed(t, fake, variables.deployment), 1)
}

func TestServer_HideVariableRefusesAVariableItDoesNotHave(t *testing.T) {
	fake, _, variables := variablesFake(t)
	created(t, fake, variables.workspace, `{"key": "OTHER", "value": "x", "secured": false}`)

	assert.Panics(t, func() { fake.HideVariable(fakebitbucket.NewVariable(), 1) })
}

func TestServer_RecordsTheBodyAWriteSent(t *testing.T) {
	fake, _, variables := variablesFake(t)
	body := `{"key": "TOKEN", "value": "x", "secured": true}`

	created(t, fake, variables.workspace, body)

	requests := fake.Requests()
	assert.JSONEq(t, body, string(requests[len(requests)-1].Body))
}
