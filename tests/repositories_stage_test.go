package e2e

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type repositoryStage struct {
	stage

	client *client.Client

	project          *models.Project
	projectUUID      models.UUID
	repository       *models.Repository
	repositoryUUID   models.UUID
	environment      *models.DeploymentEnvironment
	environments     []models.DeploymentEnvironment
	pipelines        *models.PipelinesConfig
	overrideSettings *models.OverrideSettings
	webhooks         []models.WebhookSubscription
	runners          []models.PipelineRunner
	err              error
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
		s.fake.SeedWorkspaceWebhook(s.workspace, fakebitbucket.NewWebhook())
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
	return s.a_project_with_a_description_is_created(key, "")
}

func (s *repositoryStage) a_project_with_a_description_is_created(key, description string) *repositoryStage {
	s.project, s.err = s.client.Projects.Create(s.t.Context(), s.workspace.Slug, models.ProjectRequest{
		Key:         key,
		Name:        key,
		Description: description,
		IsPrivate:   true,
	})
	s.require.NoError(s.err)

	s.projectUUID = s.project.UUID
	return s
}

func (s *repositoryStage) a_public_project_is_created(key string) *repositoryStage {
	s.project, s.err = s.client.Projects.Create(s.t.Context(), s.workspace.Slug, models.ProjectRequest{Key: key, Name: key})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_project_privacy_is_set(key string, private bool) *repositoryStage {
	s.project, s.err = s.client.Projects.Update(s.t.Context(), s.workspace.Slug, key, models.ProjectUpdate{IsPrivate: new(private)})
	return s
}

func (s *repositoryStage) bitbucket_answers_the_next_request_with(status int) *repositoryStage {
	s.fake.FailNext(status, 1)
	return s
}

func (s *repositoryStage) the_project_key_is_changed(from, to string) *repositoryStage {
	s.project, s.err = s.client.Projects.Update(s.t.Context(), s.workspace.Slug, from, models.ProjectUpdate{Key: new(to)})
	return s
}

func (s *repositoryStage) the_project_is_renamed(key, name string) *repositoryStage {
	s.project, s.err = s.client.Projects.Update(s.t.Context(), s.workspace.Slug, key, models.ProjectUpdate{Name: new(name)})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_project_description_is_cleared(key string) *repositoryStage {
	s.project, s.err = s.client.Projects.Update(s.t.Context(), s.workspace.Slug, key, models.ProjectUpdate{Description: new("")})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_project_is_read(key string) *repositoryStage {
	s.project, s.err = s.client.Projects.Get(s.t.Context(), s.workspace.Slug, key)
	return s
}

func (s *repositoryStage) a_repository_is_created_in(slug, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:       "git",
		IsPrivate: true,
		Project:   &models.ProjectKey{Key: projectKey},
	})
	s.require.NoError(s.err)

	s.repositoryUUID = s.repository.UUID
	return s
}

func (s *repositoryStage) a_repository_named_is_created_in(slug, name, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:       "git",
		IsPrivate: true,
		Project:   &models.ProjectKey{Key: projectKey},
		Name:      name,
	})
	if s.err == nil {
		s.repositoryUUID = s.repository.UUID
	}

	return s
}

func (s *repositoryStage) a_repository_with_every_field_is_created_in(slug, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:         "git",
		IsPrivate:   true,
		Project:     &models.ProjectKey{Key: projectKey},
		Description: "The website",
		Website:     "https://example.com",
		Language:    "go",
		ForkPolicy:  models.ForkPolicyNoForks,
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_repository_texts_are_cleared(slug string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{
		Description: new(""),
		Website:     new(""),
		Language:    new(""),
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_repository_starts_allowing_forks(slug string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{ForkPolicy: new(models.ForkPolicyAllowForks)})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_repository_privacy_is_set(slug string, private bool) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{IsPrivate: new(private)})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_repository_is_updated_with_its_name_and_the_description(slug, name, description string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{
		Name:        new(name),
		Description: new(description),
	})
	return s
}

func (s *repositoryStage) the_repository_is_renamed(slug, name string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{Name: new(name)})
	return s
}

func (s *repositoryStage) the_repository_is_renamed_by_its_uuid(name string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, s.repositoryUUID, models.RepositoryUpdate{Name: new(name)})
	return s
}

func (s *repositoryStage) the_repository_is_moved_to_the_project(slug, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{Project: &models.ProjectKey{Key: projectKey}})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_repository_description_is_changed(slug, description string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{Description: new(description)})
	return s
}

func (s *repositoryStage) pipelines_are_switched_on() *repositoryStage {
	s.switchPipelines(true)
	return s
}

func (s *repositoryStage) pipelines_are_switched_off() *repositoryStage {
	s.switchPipelines(false)
	return s
}

func (s *repositoryStage) the_pipelines_setting_is_read() *repositoryStage {
	s.pipelines, s.err = s.client.Pipelines.GetConfig(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *repositoryStage) the_repository_stops_following_its_projects_branching_model() *repositoryStage {
	s.err = s.client.Repositories.UpdateOverrideSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.OverrideSettingsUpdate{BranchingModel: new(false)})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_override_settings_are_read() *repositoryStage {
	s.overrideSettings, s.err = s.client.Repositories.GetOverrideSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug)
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

func (s *repositoryStage) a_public_repository_without_public_forks_is_created_in(slug, projectKey string) *repositoryStage {
	s.repository, s.err = s.client.Repositories.Create(s.t.Context(), s.workspace.Slug, slug, models.RepositoryRequest{
		SCM:        "git",
		Project:    &models.ProjectKey{Key: projectKey},
		ForkPolicy: models.ForkPolicyNoPublicForks,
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
	s.environment, s.err = s.createTestEnvironment(name)
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) an_eleventh_environment_is_created() *repositoryStage {
	s.environment, s.err = s.createTestEnvironment("one-too-many")
	return s
}

// createTestEnvironment sends the create of an environment of the Test type.
func (s *repositoryStage) createTestEnvironment(name string) (*models.DeploymentEnvironment, error) {
	return s.client.Deployments.CreateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeploymentEnvironmentRequest{
		Name:            name,
		EnvironmentType: models.DeploymentEnvironmentTypeName{Name: models.DeploymentEnvironmentTypeTest},
	})
}

func (s *repositoryStage) an_environment_only_admins_may_deploy_to_is_created(name string) *repositoryStage {
	s.environment, s.err = s.client.Deployments.CreateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeploymentEnvironmentRequest{
		Name:            name,
		EnvironmentType: models.DeploymentEnvironmentTypeName{Name: models.DeploymentEnvironmentTypeProduction},
		Restrictions:    &models.DeploymentEnvironmentRestrictionsRequest{AdminOnly: true},
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) an_environment_every_member_may_deploy_to_is_created(name string) *repositoryStage {
	s.environment, s.err = s.client.Deployments.CreateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeploymentEnvironmentRequest{
		Name:            name,
		EnvironmentType: models.DeploymentEnvironmentTypeName{Name: models.DeploymentEnvironmentTypeTest},
		Restrictions:    &models.DeploymentEnvironmentRestrictionsRequest{AdminOnly: false},
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) n_environments_are_created(count int) *repositoryStage {
	for number := range count {
		s.an_environment_is_created(fmt.Sprintf("review-%02d", number))
	}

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

func (s *repositoryStage) the_environment_is_renamed(name string) *repositoryStage {
	s.err = s.client.Deployments.UpdateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID, models.DeploymentEnvironmentChange{Name: new(name)})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) only_admins_may_deploy_to_the_environment() *repositoryStage {
	s.err = s.client.Deployments.UpdateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID, models.DeploymentEnvironmentChange{
		Restrictions: &models.DeploymentEnvironmentRestrictionsRequest{AdminOnly: true},
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) every_member_may_deploy_to_the_environment() *repositoryStage {
	s.err = s.client.Deployments.UpdateEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID, models.DeploymentEnvironmentChange{
		Restrictions: &models.DeploymentEnvironmentRestrictionsRequest{AdminOnly: false},
	})
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_environments_are_listed() *repositoryStage {
	s.environments, s.err = s.client.Deployments.ListEnvironments(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	s.require.NoError(s.err)
	return s
}

func (s *repositoryStage) the_listed_environment_is_deleted(name string) *repositoryStage {
	index := slices.IndexFunc(s.environments, func(e models.DeploymentEnvironment) bool { return e.Name == name })
	s.require.GreaterOrEqual(index, 0, "the list has no environment named %s", name)

	s.require.NoError(s.client.Deployments.DeleteEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environments[index].UUID))
	return s
}

func (s *repositoryStage) the_environment_is_deleted() *repositoryStage {
	s.require.NoError(s.client.Deployments.DeleteEnvironment(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.environment.UUID))
	return s
}

func (s *repositoryStage) the_webhooks_and_runners_are_listed() *repositoryStage {
	s.webhooks, s.err = s.client.Webhooks.ListWorkspaceWebhooks(s.t.Context(), s.workspace.Slug)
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

func (s *repositoryStage) git_clones_it_from_the_slug(slug string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.ElementsMatch([]models.CloneLink{
		{Href: "https://bitbucket.org/" + s.workspace.Slug + "/" + slug + ".git", Name: "https"},
		{Href: "git@ssh.bitbucket.org:" + s.workspace.Slug + "/" + slug + ".git", Name: "ssh"},
	}, s.repository.Links.Clone)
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

func (s *repositoryStage) the_environment_has_the_name_and_category(name, category string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(name, s.environment.Name)
	s.assert.Equal(category, s.environment.Category.Name)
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

func (s *repositoryStage) the_project_kept_its_uuid_under_the_key(key string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(key, s.project.Key)
	s.assert.Equal(s.projectUUID, s.project.UUID)
	return s
}

func (s *repositoryStage) the_project_links_name_the_key(key string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.True(strings.HasSuffix(s.project.Links.Self.Href, "/projects/"+key), s.project.Links.Self.Href)
	s.assert.True(strings.HasSuffix(s.project.Links.HTML.Href, "/projects/"+key), s.project.Links.HTML.Href)
	return s
}

func (s *repositoryStage) the_project_is_private() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.True(s.project.IsPrivate)
	return s
}

func (s *repositoryStage) the_project_is_public() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.False(s.project.IsPrivate)
	return s
}

func (s *repositoryStage) the_update_was_sent_once_to(path string) *repositoryStage {
	s.assert.Len(s.requestsOf(http.MethodPut, path), 1)
	return s
}

func (s *repositoryStage) the_project_is_not_found() *repositoryStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *repositoryStage) the_project_has_the_name_and_description(name, description string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(name, s.project.Name)
	s.assert.Equal(description, s.project.Description)
	return s
}

func (s *repositoryStage) the_repository_kept_its_uuid_at_the_slug(slug string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(slug, s.repository.Slug)
	s.assert.Equal(s.repositoryUUID, s.repository.UUID)

	read, err := s.client.Repositories.Get(s.t.Context(), s.workspace.Slug, slug)
	s.require.NoError(err)
	s.assert.Equal(s.repositoryUUID, read.UUID)
	return s
}

func (s *repositoryStage) the_repository_has_the_full_name(fullName string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(fullName, s.repository.FullName)
	return s
}

func (s *repositoryStage) the_repository_kept_every_field_but_the_description(description string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(description, s.repository.Description)
	s.assert.Equal("https://example.com", s.repository.Website)
	s.assert.Equal("go", s.repository.Language)
	s.assert.Equal(models.ForkPolicyNoForks, s.repository.ForkPolicy)
	s.assert.True(s.repository.IsPrivate)
	return s
}

func (s *repositoryStage) the_repository_texts_are_empty() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Empty(s.repository.Description)
	s.assert.Empty(s.repository.Website)
	s.assert.Empty(s.repository.Language)
	return s
}

func (s *repositoryStage) the_repository_allows_forks() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(models.ForkPolicyAllowForks, s.repository.ForkPolicy)
	return s
}

func (s *repositoryStage) the_repository_is_private() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.True(s.repository.IsPrivate)
	return s
}

func (s *repositoryStage) the_repository_is_public() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.False(s.repository.IsPrivate)
	return s
}

func (s *repositoryStage) the_repository_has_the_description(description string) *repositoryStage {
	s.require.NoError(s.err)
	s.assert.Equal(description, s.repository.Description)
	return s
}

func (s *repositoryStage) the_pipelines_setting_is_not_found() *repositoryStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *repositoryStage) pipelines_are_on() *repositoryStage {
	s.checkPipelines(true)
	return s
}

func (s *repositoryStage) pipelines_are_off() *repositoryStage {
	s.checkPipelines(false)
	return s
}

func (s *repositoryStage) the_repository_follows_only_its_projects_default_merge_strategy() *repositoryStage {
	s.assert.Equal(models.OverrideSettings{DefaultMergeStrategy: true}, *s.overrideSettings)
	return s
}

func (s *repositoryStage) the_environments_are_the_hidden_defaults() *repositoryStage {
	type environment struct {
		name, slug, environmentType string
		hidden                      bool
		rank                        int64
	}

	actual := make([]environment, 0, len(s.environments))
	for _, e := range s.environments {
		actual = append(actual, environment{
			name:            e.Name,
			slug:            e.Slug,
			environmentType: e.EnvironmentType.Name,
			hidden:          e.Hidden,
			rank:            e.Rank,
		})
	}

	s.assert.Equal([]environment{
		{
			name:            "Test",
			slug:            "test",
			environmentType: models.DeploymentEnvironmentTypeTest,
			hidden:          true,
			rank:            0,
		},
		{
			name:            "Staging",
			slug:            "staging",
			environmentType: models.DeploymentEnvironmentTypeStaging,
			hidden:          true,
			rank:            1,
		},
		{
			name:            "Production",
			slug:            "production",
			environmentType: models.DeploymentEnvironmentTypeProduction,
			hidden:          true,
			rank:            2,
		},
	}, actual)
	return s
}

func (s *repositoryStage) the_environments_are_named(names ...string) *repositoryStage {
	actual := make([]string, 0, len(s.environments))
	for _, e := range s.environments {
		actual = append(actual, e.Name)
	}

	s.assert.ElementsMatch(names, actual)
	return s
}

func (s *repositoryStage) the_environment_is_for_admins_only() *repositoryStage {
	s.assert.True(s.environment.Restrictions.AdminOnly)
	return s
}

func (s *repositoryStage) every_member_may_deploy_to_it() *repositoryStage {
	s.require.NoError(s.err)
	s.assert.False(s.environment.Restrictions.AdminOnly)
	return s
}

func (s *repositoryStage) the_list_holds_n_environments(count int) *repositoryStage {
	s.assert.Len(s.environments, count)
	return s
}

func (s *repositoryStage) the_environments_list_took_one_request_for_a_page_of(pageSize string) *repositoryStage {
	lists := s.requestsOf(http.MethodGet, "/2.0/repositories/acme/website/environments")
	s.require.Len(lists, 1)
	s.assert.Equal(pageSize, lists[0].Query.Get("pagelen"))
	return s
}

// requestsOf returns the requests with method the fake got for path.
func (s *repositoryStage) requestsOf(method, path string) []fakebitbucket.Request {
	return slices.DeleteFunc(requestsTo(s.fake, path), func(request fakebitbucket.Request) bool {
		return request.Method != method
	})
}

// switchPipelines switches the repository's pipelines on or off.
func (s *repositoryStage) switchPipelines(on bool) {
	s.pipelines, s.err = s.client.Pipelines.UpdateConfig(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.PipelinesConfigRequest{Enabled: on})
	s.require.NoError(s.err)
}

// checkPipelines checks that the pipelines setting read on or off, for the repository.
func (s *repositoryStage) checkPipelines(on bool) {
	s.require.NoError(s.err)
	s.assert.Equal(on, s.pipelines.Enabled)
	s.assert.Equal(s.repositoryUUID, s.pipelines.Repository.UUID)
}
