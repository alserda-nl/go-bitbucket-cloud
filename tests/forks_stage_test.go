package e2e

import (
	"context"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type forkStage struct {
	stage

	client *client.Client

	parent models.Repository
	fork   *models.Repository
	// created is the fork as its create answered it, which a failed read leaves in place.
	created *models.Repository
	err     error
}

func newForkStage(t *testing.T) (*forkStage, *forkStage, *forkStage) {
	s := &forkStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *forkStage) and() *forkStage { return s }

func (s *forkStage) a_repository_with_the_description(slug, description string) *forkStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.parent = seedRepository(s.fake, s.workspace, slug)

	_, err := s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, slug, models.RepositoryUpdate{Description: &description})
	s.require.NoError(err)

	return s
}

func (s *forkStage) the_repository_has_the_website_language_and_fork_policy(website, language, forkPolicy string) *forkStage {
	_, err := s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, s.parent.Slug, models.RepositoryUpdate{
		Website:    &website,
		Language:   &language,
		ForkPolicy: &forkPolicy,
	})
	s.require.NoError(err)

	return s
}

func (s *forkStage) the_repository_forbids_forks() *forkStage {
	_, err := s.client.Repositories.Update(s.t.Context(), s.workspace.Slug, s.parent.Slug, models.RepositoryUpdate{ForkPolicy: new(models.ForkPolicyNoForks)})
	s.require.NoError(err)

	return s
}

func (s *forkStage) another_workspace_with_the_project(slug, projectKey string) *forkStage {
	seedProject(s.fake, seedWorkspace(s.fake, slug), projectKey)
	return s
}

func (s *forkStage) new_forks_are_not_available_for(requests int) *forkStage {
	s.fake.DelayNewForks(requests)
	return s
}

func (s *forkStage) the_repository_is_forked_with(fork models.ForkRequest) *forkStage {
	s.fork, s.err = s.client.Repositories.Fork(s.t.Context(), s.workspace.Slug, s.parent.Slug, fork)
	s.created = s.fork

	return s
}

func (s *forkStage) the_repository_is_forked_as(name string) *forkStage {
	return s.the_repository_is_forked_with(models.ForkRequest{
		IsPrivate: true,
		Name:      name,
	})
}

func (s *forkStage) the_repository_is_forked_without_a_name() *forkStage {
	return s.the_repository_is_forked_with(models.ForkRequest{IsPrivate: true})
}

func (s *forkStage) the_repository_is_forked_publicly_as(name string) *forkStage {
	return s.the_repository_is_forked_with(models.ForkRequest{Name: name})
}

func (s *forkStage) the_repository_is_forked_into(workspace, projectKey, name string) *forkStage {
	return s.the_repository_is_forked_with(models.ForkRequest{
		IsPrivate: true,
		Name:      name,
		Project:   &models.ProjectKey{Key: projectKey},
		Workspace: &models.WorkspaceSlug{Slug: workspace},
	})
}

func (s *forkStage) the_repository_is_forked_from(slug string) *forkStage {
	s.fork, s.err = s.client.Repositories.Fork(s.t.Context(), s.workspace.Slug, slug, models.ForkRequest{
		IsPrivate: true,
		Name:      "website fork",
	})

	return s
}

func (s *forkStage) the_fork_is_read() *forkStage {
	s.require.NoError(s.err, "the fork")
	s.fork, s.err = s.client.Repositories.Get(s.t.Context(), s.workspace.Slug, s.fork.Slug)

	return s
}

func (s *forkStage) the_fork_is_read_through_verify() *forkStage {
	s.err = client.Verify(s.t.Context(), func(ctx context.Context) (bool, error) {
		read, err := s.client.Repositories.Get(ctx, s.workspace.Slug, s.created.UUID)
		if err != nil {
			return false, err
		}

		s.fork = read

		return true, nil
	}, client.WithInterval(0))

	return s
}

func (s *forkStage) the_fork_is_at(slug string) *forkStage {
	s.require.NoError(s.err)
	s.assert.Equal(slug, s.fork.Slug)
	return s
}

func (s *forkStage) the_fork_names_its_parent() *forkStage {
	s.require.NoError(s.err)
	s.require.NotNil(s.fork.Parent, "the fork's parent")
	s.assert.Equal(s.parent.UUID, s.fork.Parent.UUID)
	s.assert.Equal(s.parent.FullName, s.fork.Parent.FullName)
	return s
}

func (s *forkStage) the_fork_has_the_description(description string) *forkStage {
	s.require.NoError(s.err)
	s.assert.Equal(description, s.fork.Description)
	return s
}

func (s *forkStage) the_fork_has_the_language_and_fork_policy(language, forkPolicy string) *forkStage {
	s.require.NoError(s.err)
	s.assert.Equal(language, s.fork.Language)
	s.assert.Equal(forkPolicy, s.fork.ForkPolicy)
	return s
}

func (s *forkStage) the_fork_has_no_website() *forkStage {
	s.require.NoError(s.err)
	s.assert.Empty(s.fork.Website)
	return s
}

func (s *forkStage) the_fork_follows_neither_of_its_projects_settings() *forkStage {
	s.require.NoError(s.err)
	s.assert.False(s.fork.OverrideSettings.BranchingModel, "the fork follows its project's branching model")
	s.assert.False(s.fork.OverrideSettings.DefaultMergeStrategy, "the fork follows its project's merge strategy")
	return s
}

func (s *forkStage) the_fork_is_in(workspace, projectKey string) *forkStage {
	s.require.NoError(s.err)
	s.assert.Equal(workspace, s.fork.Workspace.Slug)
	s.assert.Equal(projectKey, s.fork.Project.Key)
	return s
}

func (s *forkStage) the_fork_is_not_available_yet() *forkStage {
	s.assert.ErrorIs(s.err, client.ErrNotAvailableYet)
	return s
}

func (s *forkStage) the_parent_is_not_found() *forkStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *forkStage) the_call_is_refused_with(status int) *forkStage {
	s.checkRefusedWith(s.err, status)
	return s
}
