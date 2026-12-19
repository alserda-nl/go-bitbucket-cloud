package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type runnerStage struct {
	stage

	client *client.Client

	created *models.PipelineRunner
	read    *models.PipelineRunner
	err     error
}

func newRunnerStage(t *testing.T) (*runnerStage, *runnerStage, *runnerStage) {
	s := &runnerStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *runnerStage) and() *runnerStage { return s }

func (s *runnerStage) a_workspace() *runnerStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	return s
}

func (s *runnerStage) a_runner_is_created(name string, labels ...string) *runnerStage {
	s.created, s.err = s.client.Pipelines.CreateWorkspaceRunner(s.t.Context(), s.workspace.Slug, models.PipelineRunnerRequest{
		Name:   name,
		Labels: labels,
	})
	return s
}

func (s *runnerStage) the_runner_is_read() *runnerStage {
	s.read, s.err = s.client.Pipelines.GetWorkspaceRunner(s.t.Context(), s.workspace.Slug, s.created.UUID)
	return s
}

func (s *runnerStage) the_runner_is_updated(name string, labels ...string) *runnerStage {
	_, s.err = s.client.Pipelines.UpdateWorkspaceRunner(s.t.Context(), s.workspace.Slug, s.created.UUID, models.PipelineRunnerRequest{
		Name:   name,
		Labels: labels,
	})
	// A read chained after the update sets err again, so the update's own is checked here.
	s.require.NoError(s.err)
	return s
}

func (s *runnerStage) the_runner_is_deleted() *runnerStage {
	s.err = s.client.Pipelines.DeleteWorkspaceRunner(s.t.Context(), s.workspace.Slug, s.created.UUID)
	return s
}

func (s *runnerStage) the_runner_is_answered_with_its_secret() *runnerStage {
	s.require.NoError(s.err)
	s.assert.NotEmpty(s.created.OAuthClient.Secret)
	s.assert.NotEmpty(s.created.OAuthClient.ID)
	return s
}

func (s *runnerStage) the_runner_is_read_without_its_secret() *runnerStage {
	s.require.NoError(s.err)
	s.assert.Empty(s.read.OAuthClient.Secret)
	s.assert.Equal(s.created.OAuthClient.ID, s.read.OAuthClient.ID)
	return s
}

func (s *runnerStage) the_runner_is_read_with(name string, labels ...string) *runnerStage {
	s.require.NoError(s.err)
	s.assert.Equal(name, s.read.Name)
	s.assert.ElementsMatch(labels, s.read.Labels)
	return s
}

func (s *runnerStage) the_runner_is_not_found() *runnerStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *runnerStage) the_call_is_refused_with(status int, message string) *runnerStage {
	s.checkRefusedWith(s.err, status)

	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(message, apiErr.Message)
	return s
}
