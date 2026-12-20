package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type runnerStage struct {
	stage

	client *client.Client

	project    models.Project
	repository models.Repository
	created    *models.PipelineRunner
	read       *models.PipelineRunner
	listed     []models.PipelineRunner
	err        error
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

// a_repository stores a repository with slug, which the repository steps then use.
func (s *runnerStage) a_repository(slug string) *runnerStage {
	s.repository = s.storeRepository(slug)
	return s
}

// another_repository stores a repository with slug that the repository steps leave alone.
func (s *runnerStage) another_repository(slug string) *runnerStage {
	s.storeRepository(slug)
	return s
}

// storeRepository stores a repository with slug in the workspace's project WEB, which the first call makes.
func (s *runnerStage) storeRepository(slug string) models.Repository {
	if s.project.Key == "" {
		s.project = seedProject(s.fake, s.workspace, "WEB")
	}

	return s.fake.SeedRepository(fakebitbucket.NewRepository(
		fakebitbucket.Repository.WithWorkspace(s.workspace),
		fakebitbucket.Repository.WithProject(s.project),
		fakebitbucket.Repository.WithSlug(slug),
	))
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

// a_repository_runner_is_created creates a runner in the repository a_repository stored last.
func (s *runnerStage) a_repository_runner_is_created(name string, labels ...string) *runnerStage {
	s.created, s.err = s.client.Pipelines.CreateRepositoryRunner(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.PipelineRunnerRequest{
		Name:   name,
		Labels: labels,
	})
	s.require.NoError(s.err)
	return s
}

func (s *runnerStage) the_repository_runner_is_read() *runnerStage {
	return s.the_runner_is_read_through(s.repository.Slug)
}

func (s *runnerStage) the_runner_is_read_through(repoSlug string) *runnerStage {
	s.read, s.err = s.client.Pipelines.GetRepositoryRunner(s.t.Context(), s.workspace.Slug, repoSlug, s.created.UUID)
	return s
}

func (s *runnerStage) the_repository_runner_is_updated(name string, labels ...string) *runnerStage {
	_, s.err = s.client.Pipelines.UpdateRepositoryRunner(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.created.UUID, models.PipelineRunnerRequest{
		Name:   name,
		Labels: labels,
	})
	// A read chained after the update sets err again, so the update's own is checked here.
	s.require.NoError(s.err)
	return s
}

func (s *runnerStage) the_repository_runner_is_deleted() *runnerStage {
	s.err = s.client.Pipelines.DeleteRepositoryRunner(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.created.UUID)
	return s
}

func (s *runnerStage) the_repository_is_deleted() *runnerStage {
	s.require.NoError(s.client.Repositories.Delete(s.t.Context(), s.workspace.Slug, s.repository.Slug))
	return s
}

func (s *runnerStage) the_workspace_runners_are_listed() *runnerStage {
	s.listed, s.err = s.client.Pipelines.ListWorkspaceRunners(s.t.Context(), s.workspace.Slug)
	return s
}

func (s *runnerStage) the_repository_runners_are_listed() *runnerStage {
	return s.the_runners_are_listed_through(s.repository.Slug)
}

func (s *runnerStage) the_runners_are_listed_through(repoSlug string) *runnerStage {
	s.listed, s.err = s.client.Pipelines.ListRepositoryRunners(s.t.Context(), s.workspace.Slug, repoSlug)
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

func (s *runnerStage) the_runners_listed_are(names ...string) *runnerStage {
	s.require.NoError(s.err)

	listed := make([]string, 0, len(s.listed))
	for _, runner := range s.listed {
		listed = append(listed, runner.Name)
	}
	s.assert.Equal(names, listed)
	return s
}

func (s *runnerStage) no_runner_is_listed() *runnerStage {
	s.require.NoError(s.err)
	s.assert.Empty(s.listed)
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
