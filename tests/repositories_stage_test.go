package e2e

import (
	"errors"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type repositoryStage struct {
	stage

	client *client.Client

	repository  *models.Repository
	environment *models.DeploymentEnvironment
	webhooks    []models.WebhookSubscription
	runners     []models.PipelineRunner
	err         error
}

func newRepositoryStage(t *testing.T) (*repositoryStage, *repositoryStage, *repositoryStage) {
	s := &repositoryStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *repositoryStage) and() *repositoryStage { return s }

func (s *repositoryStage) a_workspace() *repositoryStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	return s
}

func (s *repositoryStage) n_webhooks(count int) *repositoryStage {
	for range count {
		s.fake.SeedWorkspaceHook(s.workspace, fakebitbucket.NewWebhook())
	}

	return s
}

func (s *repositoryStage) n_runners(count int) *repositoryStage {
	for range count {
		s.fake.SeedWorkspaceRunner(s.workspace, fakebitbucket.NewRunner())
	}

	return s
}

func (s *repositoryStage) a_project_is_created(key string) *repositoryStage {
	_, err := s.client.Projects.Create(s.t.Context(), s.workspace.Slug, models.ProjectRequest{
		Key:       key,
		Name:      key,
		IsPrivate: true,
	})
	s.require.NoError(err)
	return s
}

func (s *repositoryStage) a_repository_is_created_in(slug, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:       "git",
		IsPrivate: true,
		Project:   &models.ProjectKey{Key: projectKey},
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) a_repository_is_created_without_a_project(slug string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:       "git",
		IsPrivate: true,
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) a_public_repository_is_created_in(slug, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:     "git",
		Project: &models.ProjectKey{Key: projectKey},
	})
	return s
}

func (s *repositoryStage) the_repository_is_read(slug string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Get(s.t.Context(), s.workspace.Slug, slug)
	return s
}

func (s *repositoryStage) the_repository_is_deleted(slug string) *repositoryStage {
	s.require.NoError(s.client.Repositories.Delete(s.t.Context(), s.workspace.Slug, slug))
	return s
}

func (s *repositoryStage) the_project_is_deleted(key string) *repositoryStage {
	s.err = s.client.Projects.Delete(s.t.Context(), s.workspace.Slug, key)
	return s
}

func (s *repositoryStage) an_environment_is_created(name string) *repositoryStage {
	s.environment, s.err = s.client.Deployments.CreateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeploymentEnvironmentRequest{
		Name:            name,
		EnvironmentType: models.DeploymentEnvironmentTypeName{Name: models.DeploymentEnvironmentTypeTest},
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_environment_is_read() *repositoryStage {
	uuid := s.environment.UUID
	s.environment, s.err = s.client.Deployments.GetEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, uuid)
	// A failed read answers nil; keep the UUID for the steps after it.
	if s.environment == nil {
		s.environment = &models.DeploymentEnvironment{UUID: uuid}
	}

	return s
}

func (s *repositoryStage) the_environment_is_deleted() *repositoryStage {
	s.require.NoError(s.client.Deployments.DeleteEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID))
	return s
}

func (s *repositoryStage) the_webhooks_and_runners_are_listed() *repositoryStage {
	s.webhooks, s.err = s.client.Webhooks.ListWorkspaceHooks(s.t.Context(), s.workspace.Slug)
	s.require.NoError(s.err)

	s.runners, s.err = s.client.Pipelines.ListWorkspaceRunners(s.t.Context(), s.workspace.Slug)
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_repository_is_in_the_project(key string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(key, s.repository.Project.Key)
	s.assert.Equal(s.workspace.UUID, s.repository.Workspace.UUID)
	return s
}

func (s *repositoryStage) the_repository_is_not_found() *repositoryStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *repositoryStage) the_delete_succeeded() *repositoryStage {
	s.assert.NoError(s.err)
	return s
}

func (s *repositoryStage) the_call_is_refused_with(status int) *repositoryStage {
	var apiErr *client.APIError
	s.require.True(errors.As(s.err, &apiErr), "the call should fail with an *client.APIError, got %v", s.err)
	s.assert.Equal(status, apiErr.StatusCode)
	return s
}

func (s *repositoryStage) the_environment_has_the_slug(slug string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(slug, s.environment.Slug)
	return s
}

func (s *repositoryStage) the_environment_is_not_found() *repositoryStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *repositoryStage) the_lists_hold_n_webhooks_and_n_runners(webhooks, runners int) *repositoryStage {
	s.assert.Len(s.webhooks, webhooks)
	s.assert.Len(s.runners, runners)
	return s
}

func (s *repositoryStage) the_webhooks_list_took_n_requests(count int) *repositoryStage {
	s.checkRequestCount("/2.0/workspaces/acme/hooks", count)
	return s
}

func (s *repositoryStage) the_runners_list_took_n_requests(count int) *repositoryStage {
	s.checkRequestCount("/2.0/workspaces/acme/pipelines-config/runners", count)
	return s
}
