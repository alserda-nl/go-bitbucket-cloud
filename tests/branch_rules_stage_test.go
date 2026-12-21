package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type branchRulesStage struct {
	stage

	client *client.Client

	project          models.Project
	repository       models.Repository
	settings         *models.BranchingModelSettings
	overrideSettings *models.OverrideSettings
	group            models.Group
	restriction      *models.BranchRestriction
	restrictions     []models.BranchRestriction
	err              error
}

func newBranchRulesStage(t *testing.T) (*branchRulesStage, *branchRulesStage, *branchRulesStage) {
	s := &branchRulesStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *branchRulesStage) and() *branchRulesStage { return s }

func (s *branchRulesStage) a_repository_with_the_branch(branch string) *branchRulesStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	s.fake.SeedCommit(s.repository, models.CommitFiles{Files: map[string]string{"README.md": "# Website\n"}})
	s.fake.SeedCommit(s.repository, models.CommitFiles{Branch: branch, Files: map[string]string{"CHANGELOG.md": "# Changes\n"}})
	return s
}

func (s *branchRulesStage) a_group() *branchRulesStage {
	s.group = s.fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(s.workspace)))
	return s
}

func (s *branchRulesStage) a_project(key string) *branchRulesStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.project = seedProject(s.fake, s.workspace, key)
	return s
}

func (s *branchRulesStage) a_repository_in_the_project() *branchRulesStage {
	s.repository = s.fake.SeedRepository(fakebitbucket.NewRepository(
		fakebitbucket.Repository.WithWorkspace(s.workspace),
		fakebitbucket.Repository.WithProject(s.project),
		fakebitbucket.Repository.WithSlug("website"),
	))
	return s
}

func (s *branchRulesStage) the_projects_branching_model_is_read() *branchRulesStage {
	return s.the_branching_model_of_the_project_is_read(s.project.Key)
}

func (s *branchRulesStage) the_branching_model_of_the_project_is_read(key string) *branchRulesStage {
	s.settings, s.err = s.client.BranchingModel.GetProjectSettings(s.t.Context(), s.workspace.Slug, key)
	return s
}

func (s *branchRulesStage) the_projects_development_branch_is_set(branch string) *branchRulesStage {
	return s.the_projects_development_branch_is_updated(&branch, false)
}

func (s *branchRulesStage) the_projects_development_branch_is_named_next_to_the_main_branch(branch string) *branchRulesStage {
	return s.the_projects_development_branch_is_updated(&branch, true)
}

func (s *branchRulesStage) the_projects_development_branch_is_updated(name *string, useMainBranch bool) *branchRulesStage {
	s.settings, s.err = s.client.BranchingModel.UpdateProjectSettings(s.t.Context(), s.workspace.Slug, s.project.Key, models.BranchingModelSettingsUpdate{
		Development: &models.BranchingModelBranchUpdate{
			Name:          name,
			UseMainBranch: &useMainBranch,
		},
	})
	return s
}

func (s *branchRulesStage) the_branching_model_is_read() *branchRulesStage {
	s.settings, s.err = s.client.BranchingModel.GetSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *branchRulesStage) the_feature_prefix_and_the_development_branch_are_set(prefix, branch string) *branchRulesStage {
	s.settings, s.err = s.client.BranchingModel.UpdateSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.BranchingModelSettingsUpdate{
		BranchTypes: []models.BranchType{
			{
				Enabled: true,
				Kind:    models.BranchTypeFeature,
				Prefix:  prefix,
			},
		},
		Development: &models.BranchingModelBranchUpdate{
			Name:          &branch,
			UseMainBranch: new(false),
		},
	})
	return s
}

func (s *branchRulesStage) the_production_branch_is_enabled_on(branch string) *branchRulesStage {
	s.settings, s.err = s.client.BranchingModel.UpdateSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.BranchingModelSettingsUpdate{
		Production: &models.BranchingModelBranchUpdate{
			Enabled:       new(true),
			Name:          &branch,
			UseMainBranch: new(false),
		},
	})
	return s
}

func (s *branchRulesStage) pull_requests_delete_their_branch_by_default() *branchRulesStage {
	deletion := models.StringBool(true)
	s.settings, s.err = s.client.BranchingModel.UpdateSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.BranchingModelSettingsUpdate{
		DefaultBranchDeletion: &deletion,
	})
	return s
}

func (s *branchRulesStage) the_override_settings_are_read() *branchRulesStage {
	s.overrideSettings, s.err = s.client.Repositories.GetOverrideSettings(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *branchRulesStage) a_restriction_is_created(restriction models.BranchRestrictionRequest) *branchRulesStage {
	s.restriction, s.err = s.client.BranchRestrictions.Create(s.t.Context(), s.workspace.Slug, s.repository.Slug, restriction)
	return s
}

func (s *branchRulesStage) a_push_restriction_excepting_the_fakes_account_is_created(pattern string) *branchRulesStage {
	return s.a_restriction_is_created(models.BranchRestrictionRequest{
		BranchMatchKind: models.BranchMatchKindGlob,
		Kind:            "push",
		Pattern:         pattern,
		Users:           []models.AccountUUID{{UUID: fakebitbucket.User().UUID}},
	})
}

func (s *branchRulesStage) a_merge_restriction_excepting_the_group_is_created() *branchRulesStage {
	return s.a_restriction_is_created(models.BranchRestrictionRequest{
		BranchMatchKind: models.BranchMatchKindGlob,
		Groups:          []models.GroupSlug{{Slug: s.group.Slug}},
		Kind:            "restrict_merges",
		Pattern:         "main",
	})
}

func (s *branchRulesStage) the_group_is_given_write_access() *branchRulesStage {
	_, s.err = s.client.Repositories.UpdateGroupPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.group.Slug, models.PermissionWrite)
	return s
}

func (s *branchRulesStage) the_groups_permission_is_deleted() *branchRulesStage {
	s.err = s.client.Repositories.DeleteGroupPermission(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.group.Slug)
	return s
}

func (s *branchRulesStage) a_restriction_of_the_kind_is_created(kind, pattern string) *branchRulesStage {
	return s.a_restriction_is_created(models.BranchRestrictionRequest{
		BranchMatchKind: models.BranchMatchKindGlob,
		Kind:            kind,
		Pattern:         pattern,
	})
}

func (s *branchRulesStage) a_push_restriction_excepting_an_unknown_user_is_created() *branchRulesStage {
	return s.a_restriction_is_created(models.BranchRestrictionRequest{
		BranchMatchKind: models.BranchMatchKindGlob,
		Kind:            "push",
		Pattern:         "main",
		Users:           []models.AccountUUID{{UUID: "{11111111-2222-4333-8444-555555555555}"}},
	})
}

func (s *branchRulesStage) the_restriction_is_moved_to_the_production_branch_type() *branchRulesStage {
	s.restriction, s.err = s.client.BranchRestrictions.Update(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.restriction.ID, models.BranchRestrictionRequest{
		BranchMatchKind: models.BranchMatchKindBranchingModel,
		BranchType:      "production",
		Kind:            s.restriction.Kind,
	})
	return s
}

func (s *branchRulesStage) the_restriction_is_read() *branchRulesStage {
	id := s.restriction.ID
	s.restriction, s.err = s.client.BranchRestrictions.Get(s.t.Context(), s.workspace.Slug, s.repository.Slug, id)
	if s.restriction == nil {
		s.restriction = &models.BranchRestriction{ID: id}
	}

	return s
}

func (s *branchRulesStage) the_restrictions_are_listed() *branchRulesStage {
	s.restrictions, s.err = s.client.BranchRestrictions.List(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *branchRulesStage) the_restriction_is_deleted() *branchRulesStage {
	s.err = s.client.BranchRestrictions.Delete(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.restriction.ID)
	return s
}

func (s *branchRulesStage) the_model_is_the_projects() *branchRulesStage {
	s.require.NoError(s.err)
	s.assert.Equal(
		[]string{models.BranchTypeRelease, models.BranchTypeHotfix, models.BranchTypeFeature, models.BranchTypeBugfix},
		branchTypeKinds(s.settings.BranchTypes),
	)
	s.assert.True(s.settings.Development.UseMainBranch)
	s.assert.Nil(s.settings.Development.IsValid, "the development branch's is_valid while the repository follows its project")
	s.assert.Nil(s.settings.DefaultBranchDeletion)
	return s
}

func (s *branchRulesStage) the_model_has_the_feature_prefix_and_the_development_branch(prefix, branch string) *branchRulesStage {
	s.require.NoError(s.err)
	s.assert.Equal([]models.BranchType{
		{
			Enabled: true,
			Kind:    models.BranchTypeBugfix,
			Prefix:  "bugfix/",
		},
		{
			Enabled: true,
			Kind:    models.BranchTypeFeature,
			Prefix:  prefix,
		},
		{
			Enabled: true,
			Kind:    models.BranchTypeHotfix,
			Prefix:  "hotfix/",
		},
		{
			Enabled: true,
			Kind:    models.BranchTypeRelease,
			Prefix:  "release/",
		},
	}, s.settings.BranchTypes)
	s.assert.Equal(&branch, s.settings.Development.Name)
	s.assert.Equal(new(true), s.settings.Development.IsValid)
	return s
}

func (s *branchRulesStage) the_repository_follows_its_own_model() *branchRulesStage {
	s.require.NoError(s.err)
	s.assert.False(s.overrideSettings.BranchingModel)
	return s
}

func (s *branchRulesStage) the_development_branch_is(branch string) *branchRulesStage {
	s.require.NoError(s.err)
	s.require.NotNil(s.settings.Development.Name)
	s.assert.Equal(branch, *s.settings.Development.Name)
	s.assert.False(s.settings.Development.UseMainBranch)
	s.assert.Nil(s.settings.Development.IsValid, "a project's model says nothing of whether its branches exist")
	return s
}

func (s *branchRulesStage) the_model_is_not_found() *branchRulesStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *branchRulesStage) pull_requests_delete_their_branch() *branchRulesStage {
	s.require.NoError(s.err)
	s.require.NotNil(s.settings.DefaultBranchDeletion)
	s.assert.True(bool(*s.settings.DefaultBranchDeletion))
	return s
}

func (s *branchRulesStage) the_call_is_refused_with(status int) *branchRulesStage {
	s.checkRefusedWith(s.err, status)
	return s
}

func (s *branchRulesStage) the_refused_field_is(field, message string) *branchRulesStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(map[string][]string{field: {message}}, apiErr.Fields)
	return s
}

func (s *branchRulesStage) the_restriction_excepts_the_fakes_account() *branchRulesStage {
	s.require.NoError(s.err)
	s.require.Len(s.restriction.Users, 1)
	s.assert.Equal(fakebitbucket.User().UUID, s.restriction.Users[0].UUID)
	return s
}

func (s *branchRulesStage) the_restriction_excepts_the_group() *branchRulesStage {
	s.require.NoError(s.err)
	s.require.Len(s.restriction.Groups, 1)
	s.assert.Equal(s.group.Slug, s.restriction.Groups[0].Slug)
	s.assert.Equal(s.group.Name, s.restriction.Groups[0].Name)
	return s
}

func (s *branchRulesStage) the_restriction_excepts_no_group() *branchRulesStage {
	s.require.NoError(s.err)
	s.assert.Empty(s.restriction.Groups)
	return s
}

func (s *branchRulesStage) the_restriction_matches_the_production_branch_type_and_excepts_nobody() *branchRulesStage {
	s.require.NoError(s.err)
	s.assert.Equal(models.BranchMatchKindBranchingModel, s.restriction.BranchMatchKind)
	s.assert.Equal("production", s.restriction.BranchType)
	s.assert.Empty(s.restriction.Pattern)
	s.assert.Empty(s.restriction.Users)
	return s
}

func (s *branchRulesStage) n_restrictions_are_listed(count int) *branchRulesStage {
	s.require.NoError(s.err)
	s.assert.Len(s.restrictions, count)
	return s
}

func (s *branchRulesStage) the_restriction_is_not_found() *branchRulesStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

// branchTypeKinds returns the kinds of branchTypes, in their order.
func branchTypeKinds(branchTypes []models.BranchType) []string {
	kinds := make([]string, len(branchTypes))
	for i, branchType := range branchTypes {
		kinds[i] = branchType.Kind
	}

	return kinds
}
