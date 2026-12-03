package e2e

import (
	"errors"
	"fmt"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type variableStage struct {
	stage

	client      *client.Client
	repository  models.Repository
	environment models.DeploymentEnvironment

	variable *models.PipelineVariable
	read     *models.PipelineVariable
	listed   []models.PipelineVariable
	err      error
}

func newVariableStage(t *testing.T) (*variableStage, *variableStage, *variableStage) {
	s := &variableStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *variableStage) and() *variableStage { return s }

func (s *variableStage) a_workspace() *variableStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	return s
}

func (s *variableStage) a_repository() *variableStage {
	s.a_workspace()
	project := seedProject(s.fake, s.workspace, "WEB")
	s.repository = s.fake.SeedRepository(fakebitbucket.NewRepository(
		fakebitbucket.Repository.WithWorkspace(s.workspace),
		fakebitbucket.Repository.WithProject(project),
		fakebitbucket.Repository.WithSlug("website"),
	))
	return s
}

func (s *variableStage) an_environment() *variableStage {
	s.environment = s.fake.SeedEnvironment(s.repository, fakebitbucket.NewEnvironment())
	return s
}

func (s *variableStage) a_workspace_variable(key string) *variableStage {
	s.fake.SeedWorkspaceVariable(s.workspace, fakebitbucket.NewVariable(fakebitbucket.Variable.WithKey(key)))
	return s
}

func (s *variableStage) n_workspace_variables(count int) *variableStage {
	for i := range count {
		s.fake.SeedWorkspaceVariable(s.workspace, fakebitbucket.NewVariable(fakebitbucket.Variable.WithKey(fmt.Sprintf("KEY_%d", i))))
	}

	return s
}

func (s *variableStage) the_repository_answers_404_to_the_next_n_variable_requests(requests int) *variableStage {
	s.fake.HideRepositoryVariables(s.repository, requests)
	return s
}

func (s *variableStage) a_workspace_variable_is_created(key, value string, secured bool) *variableStage {
	s.variable, s.err = s.client.Pipelines.CreateWorkspaceVariable(s.t.Context(), s.workspace.Slug, request(key, value, secured))
	return s
}

func (s *variableStage) the_workspace_variable_is_read() *variableStage {
	s.read, s.err = s.client.Pipelines.GetWorkspaceVariable(s.t.Context(), s.workspace.Slug, s.variableUUID())
	return s
}

func (s *variableStage) the_workspace_variable_is_updated(key, value string, secured bool) *variableStage {
	_, s.err = s.client.Pipelines.UpdateWorkspaceVariable(s.t.Context(), s.workspace.Slug, s.variableUUID(), request(key, value, secured))
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) the_workspace_variable_is_deleted() *variableStage {
	s.require.NoError(s.client.Pipelines.DeleteWorkspaceVariable(s.t.Context(), s.workspace.Slug, s.variableUUID()))
	return s
}

func (s *variableStage) the_workspace_variables_are_listed() *variableStage {
	s.listed, s.err = s.client.Pipelines.ListWorkspaceVariables(s.t.Context(), s.workspace.Slug)
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) the_workspace_variables_are_listed_n_a_page(size int) *variableStage {
	s.listed, s.err = s.client.Pipelines.ListWorkspaceVariables(s.t.Context(), s.workspace.Slug, client.WithPageSize(size))
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) a_repository_variable_is_created(key, value string, secured bool) *variableStage {
	s.variable, s.err = s.client.Pipelines.CreateRepositoryVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, request(key, value, secured))
	return s
}

func (s *variableStage) the_repository_variable_is_read() *variableStage {
	s.read, s.err = s.client.Pipelines.GetRepositoryVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.variableUUID())
	return s
}

func (s *variableStage) the_repository_variable_is_updated(key, value string, secured bool) *variableStage {
	_, s.err = s.client.Pipelines.UpdateRepositoryVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.variableUUID(), request(key, value, secured))
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) the_repository_variable_is_deleted() *variableStage {
	s.require.NoError(s.client.Pipelines.DeleteRepositoryVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.variableUUID()))
	return s
}

func (s *variableStage) the_repository_variables_are_listed() *variableStage {
	s.listed, s.err = s.client.Pipelines.ListRepositoryVariables(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) a_deployment_variable_is_created(key, value string, secured bool) *variableStage {
	s.variable, s.err = s.client.Pipelines.CreateDeploymentVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID, request(key, value, secured))
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) the_deployment_variable_is_updated(key, value string, secured bool) *variableStage {
	_, s.err = s.client.Pipelines.UpdateDeploymentVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID, s.variableUUID(), request(key, value, secured))
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) the_deployment_variable_is_deleted() *variableStage {
	s.require.NoError(s.client.Pipelines.DeleteDeploymentVariable(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID, s.variableUUID()))
	return s
}

func (s *variableStage) the_deployment_variables_are_listed() *variableStage {
	s.listed, s.err = s.client.Pipelines.ListDeploymentVariables(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID)
	s.require.NoError(s.err)
	return s
}

func (s *variableStage) the_environment_is_deleted() *variableStage {
	s.require.NoError(s.client.Deployments.DeleteEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID))
	return s
}

func (s *variableStage) the_variable_is_created() *variableStage {
	s.require.NoError(s.err)
	s.assert.NotEmpty(s.variable.UUID)
	return s
}

func (s *variableStage) the_variable_reads(key, value string, secured bool) *variableStage {
	s.require.NoError(s.err)
	s.assert.Equal(key, s.read.Key)
	s.assert.Equal(value, s.read.Value)
	s.assert.Equal(secured, s.read.Secured)
	return s
}

func (s *variableStage) the_listed_variable_reads(key, value string, secured bool) *variableStage {
	s.assert.Equal(key, s.listed[0].Key)
	s.assert.Equal(value, s.listed[0].Value)
	s.assert.Equal(secured, s.listed[0].Secured)
	return s
}

func (s *variableStage) the_variable_is_not_found() *variableStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *variableStage) the_create_fails_with(status int, key string) *variableStage {
	var apiErr *client.APIError
	s.require.True(errors.As(s.err, &apiErr), "the create should fail with an *client.APIError, got %v", s.err)
	s.assert.Equal(status, apiErr.StatusCode)
	s.assert.Equal(key, apiErr.Key)
	return s
}

func (s *variableStage) the_create_answers_the_uuids_of_the_workspace_repository_and_environment() *variableStage {
	s.assert.Equal(s.workspace.UUID, s.variable.AccountUUID)
	s.assert.Equal(s.repository.UUID, s.variable.RepositoryUUID)
	s.assert.Equal(s.environment.UUID, s.variable.EnvironmentUUID)
	return s
}

func (s *variableStage) the_list_holds_n_variables(count int) *variableStage {
	s.assert.Len(s.listed, count)
	return s
}

func (s *variableStage) no_listed_variable_has_a_value() *variableStage {
	for _, variable := range s.listed {
		s.assert.Empty(variable.Value, "the secured variable %s should come without its value", variable.Key)
	}

	return s
}

func (s *variableStage) the_list_took_n_requests(count int) *variableStage {
	s.checkRequestCount("/2.0/workspaces/acme/pipelines-config/variables", count)
	return s
}

// variableUUID returns the created variable's UUID, which a call takes in braces.
func (s *variableStage) variableUUID() string {
	s.require.NotNil(s.variable, "no variable was created")
	return s.variable.UUID
}

// request is the body of a variable's create or update.
func request(key, value string, secured bool) models.PipelineVariableRequest {
	return models.PipelineVariableRequest{
		Key:     key,
		Value:   value,
		Secured: secured,
	}
}
