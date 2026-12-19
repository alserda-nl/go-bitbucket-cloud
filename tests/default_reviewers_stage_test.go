package e2e

import (
	"fmt"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// unknownAccount is a UUID no account in the fake has.
const unknownAccount = "{11111111-2222-4333-8444-555555555555}"

type defaultReviewersStage struct {
	stage

	client *client.Client

	project          models.Project
	repository       models.Repository
	member           models.Account
	reviewer         *models.Account
	reviewers        []models.Account
	projectReviewers []models.DefaultReviewer
	err              error
}

func newDefaultReviewersStage(t *testing.T) (*defaultReviewersStage, *defaultReviewersStage, *defaultReviewersStage) {
	s := &defaultReviewersStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *defaultReviewersStage) and() *defaultReviewersStage { return s }

func (s *defaultReviewersStage) a_repository() *defaultReviewersStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *defaultReviewersStage) a_project() *defaultReviewersStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.project = seedProject(s.fake, s.workspace, "WEB")
	return s
}

func (s *defaultReviewersStage) a_member() *defaultReviewersStage {
	s.member = s.fake.SeedWorkspaceMember(s.workspace, fakebitbucket.NewAccount())
	return s
}

func (s *defaultReviewersStage) a_member_of_another_workspace() *defaultReviewersStage {
	s.member = s.fake.SeedWorkspaceMember(seedWorkspace(s.fake, "other"), fakebitbucket.NewAccount())
	return s
}

func (s *defaultReviewersStage) the_member_can_read_the_repository() *defaultReviewersStage {
	s.fake.GrantRepositoryAccess(s.repository, s.member)
	return s
}

func (s *defaultReviewersStage) the_member_loses_access_to_the_repository() *defaultReviewersStage {
	s.fake.RevokeRepositoryAccess(s.repository, s.member)
	return s
}

func (s *defaultReviewersStage) the_login_account_is_added_as_a_default_reviewer() *defaultReviewersStage {
	return s.added(fakebitbucket.User().UUID)
}

func (s *defaultReviewersStage) the_member_is_added_as_a_default_reviewer() *defaultReviewersStage {
	return s.added(s.member.UUID)
}

func (s *defaultReviewersStage) the_workspace_is_added_as_a_default_reviewer() *defaultReviewersStage {
	return s.added(s.workspace.UUID)
}

func (s *defaultReviewersStage) an_account_that_does_not_exist_is_added_as_a_default_reviewer() *defaultReviewersStage {
	return s.added(unknownAccount)
}

func (s *defaultReviewersStage) added(user string) *defaultReviewersStage {
	s.reviewer, s.err = s.client.PullRequests.AddDefaultReviewer(s.t.Context(), s.workspace.Slug, s.repository.Slug, user)
	return s
}

func (s *defaultReviewersStage) the_login_account_is_read_as_a_default_reviewer() *defaultReviewersStage {
	s.reviewer, s.err = s.client.PullRequests.GetDefaultReviewer(s.t.Context(), s.workspace.Slug, s.repository.Slug, fakebitbucket.User().UUID)
	return s
}

func (s *defaultReviewersStage) the_member_is_read_as_a_default_reviewer() *defaultReviewersStage {
	s.reviewer, s.err = s.client.PullRequests.GetDefaultReviewer(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.member.UUID)
	return s
}

func (s *defaultReviewersStage) the_login_account_is_removed_as_a_default_reviewer() *defaultReviewersStage {
	s.err = s.client.PullRequests.RemoveDefaultReviewer(s.t.Context(), s.workspace.Slug, s.repository.Slug, fakebitbucket.User().UUID)
	return s
}

func (s *defaultReviewersStage) an_account_that_does_not_exist_is_removed_as_a_default_reviewer() *defaultReviewersStage {
	s.err = s.client.PullRequests.RemoveDefaultReviewer(s.t.Context(), s.workspace.Slug, s.repository.Slug, unknownAccount)
	return s
}

func (s *defaultReviewersStage) the_default_reviewers_are_listed() *defaultReviewersStage {
	return s.the_default_reviewers_of_the_repository_are_listed(s.repository.Slug)
}

func (s *defaultReviewersStage) the_default_reviewers_of_the_repository_are_listed(slug string) *defaultReviewersStage {
	s.reviewers, s.err = s.client.PullRequests.ListDefaultReviewers(s.t.Context(), s.workspace.Slug, slug)
	return s
}

func (s *defaultReviewersStage) the_login_account_is_added_as_a_project_default_reviewer() *defaultReviewersStage {
	return s.addedToTheProject(fakebitbucket.User().UUID)
}

func (s *defaultReviewersStage) the_member_is_added_as_a_project_default_reviewer() *defaultReviewersStage {
	return s.addedToTheProject(s.member.UUID)
}

func (s *defaultReviewersStage) an_account_that_does_not_exist_is_added_as_a_project_default_reviewer() *defaultReviewersStage {
	return s.addedToTheProject(unknownAccount)
}

func (s *defaultReviewersStage) addedToTheProject(user string) *defaultReviewersStage {
	s.reviewer, s.err = s.client.Projects.AddDefaultReviewer(s.t.Context(), s.workspace.Slug, s.project.Key, user)
	return s
}

func (s *defaultReviewersStage) the_login_account_is_read_as_a_project_default_reviewer() *defaultReviewersStage {
	s.reviewer, s.err = s.client.Projects.GetDefaultReviewer(s.t.Context(), s.workspace.Slug, s.project.Key, fakebitbucket.User().UUID)
	return s
}

func (s *defaultReviewersStage) the_login_account_is_removed_as_a_project_default_reviewer() *defaultReviewersStage {
	s.err = s.client.Projects.RemoveDefaultReviewer(s.t.Context(), s.workspace.Slug, s.project.Key, fakebitbucket.User().UUID)
	return s
}

func (s *defaultReviewersStage) the_project_default_reviewers_are_listed() *defaultReviewersStage {
	return s.the_default_reviewers_of_the_project_are_listed(s.project.Key)
}

func (s *defaultReviewersStage) the_default_reviewers_of_the_project_are_listed(key string) *defaultReviewersStage {
	s.projectReviewers, s.err = s.client.Projects.ListDefaultReviewers(s.t.Context(), s.workspace.Slug, key)
	return s
}

func (s *defaultReviewersStage) the_answer_is(account models.Account) *defaultReviewersStage {
	s.require.NoError(s.err)
	s.assert.Equal(account.UUID, s.reviewer.UUID)
	s.assert.Equal(account.AccountID, s.reviewer.AccountID)
	return s
}

func (s *defaultReviewersStage) the_answer_is_the_member() *defaultReviewersStage {
	return s.the_answer_is(s.member)
}

func (s *defaultReviewersStage) the_reviewers_are(accounts ...models.Account) *defaultReviewersStage {
	s.require.NoError(s.err)
	s.assert.Equal(accountUUIDs(accounts), accountUUIDs(s.reviewers))
	return s
}

func (s *defaultReviewersStage) the_reviewers_are_the_member() *defaultReviewersStage {
	return s.the_reviewers_are(s.member)
}

func (s *defaultReviewersStage) the_project_reviewers_are(accounts ...models.Account) *defaultReviewersStage {
	s.require.NoError(s.err)

	users := make([]models.Account, 0, len(s.projectReviewers))
	for _, reviewer := range s.projectReviewers {
		s.assert.Equal("project", reviewer.ReviewerType)
		s.assert.Equal("default_reviewer", reviewer.Type)
		users = append(users, reviewer.User)
	}

	s.assert.Equal(accountUUIDs(accounts), accountUUIDs(users))
	return s
}

func (s *defaultReviewersStage) the_project_reviewers_are_the_member() *defaultReviewersStage {
	return s.the_project_reviewers_are(s.member)
}

func (s *defaultReviewersStage) the_call_succeeds() *defaultReviewersStage {
	s.assert.NoError(s.err)
	return s
}

func (s *defaultReviewersStage) the_reviewer_is_not_found() *defaultReviewersStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *defaultReviewersStage) the_call_is_refused_with(status int) *defaultReviewersStage {
	s.checkRefusedWith(s.err, status)
	return s
}

func (s *defaultReviewersStage) the_refusal_says(message string) *defaultReviewersStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(message, apiErr.Message)
	return s
}

func (s *defaultReviewersStage) the_refusal_names_the_member() *defaultReviewersStage {
	return s.the_refusal_says(fmt.Sprintf("%s cannot be added as a default reviewer because they do not have access to this repository", s.member.DisplayName))
}

// accountUUIDs returns the UUIDs of accounts, in their order; none for no accounts.
func accountUUIDs(accounts []models.Account) []models.UUID {
	uuids := make([]models.UUID, 0, len(accounts))
	for _, account := range accounts {
		uuids = append(uuids, account.UUID)
	}

	return uuids
}
