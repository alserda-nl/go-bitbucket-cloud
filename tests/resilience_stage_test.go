package e2e

import (
	"context"
	"fmt"
	"syscall"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// resilienceStage sets the client's retries and logging in GIVEN steps and builds the client in the
// WHEN step, so each scenario drives its own configuration against a fake primed with FailNext or
// DropNext.
type resilienceStage struct {
	stage

	options []client.Option

	// readKey is the key of the project the WHEN step read.
	readKey string
	project *models.Project
	err     error

	// repository is the repository a GIVEN step seeded.
	repository models.Repository
}

// objectWrite is a call that makes an object in a repository with a POST.
type objectWrite struct {
	name string
	// path is the address the call posts to, under the repository.
	path string
	send func(ctx context.Context, apiClient *client.Client, workspace string, repository models.Repository) error
}

// objectWrites are the calls that make a commit, a branch and a branch restriction.
func objectWrites() []objectWrite {
	return []objectWrite{
		{
			name: "a commit",
			path: "src",
			send: func(ctx context.Context, apiClient *client.Client, workspace string, repository models.Repository) error {
				_, err := apiClient.Source.CommitFiles(ctx, workspace, repository.Slug, models.CommitFiles{Files: map[string]string{"a.txt": "a"}})
				return err
			},
		},
		{
			name: "a branch",
			path: "refs/branches",
			send: func(ctx context.Context, apiClient *client.Client, workspace string, repository models.Repository) error {
				_, err := apiClient.Refs.CreateBranch(ctx, workspace, repository.Slug, models.BranchRequest{
					Name:   "develop",
					Target: models.BranchTarget{Hash: repository.MainBranch.Name},
				})
				return err
			},
		},
		{
			name: "a branch restriction",
			path: "branch-restrictions",
			send: func(ctx context.Context, apiClient *client.Client, workspace string, repository models.Repository) error {
				_, err := apiClient.BranchRestrictions.Create(ctx, workspace, repository.Slug, models.BranchRestrictionRequest{
					BranchMatchKind: models.BranchMatchKindGlob,
					Kind:            "delete",
					Pattern:         "main",
				})
				return err
			},
		},
	}
}

func newResilienceStage(t *testing.T) (*resilienceStage, *resilienceStage, *resilienceStage) {
	s := &resilienceStage{stage: newStage(t)}
	s.workspace = seedWorkspace(s.fake, "acme")

	return s, s, s
}

func (s *resilienceStage) and() *resilienceStage { return s }

func (s *resilienceStage) a_project(key string) *resilienceStage {
	seedProject(s.fake, s.workspace, key)
	return s
}

func (s *resilienceStage) a_repository_with_a_commit(slug string) *resilienceStage {
	s.repository = seedRepository(s.fake, s.workspace, slug)
	s.fake.SeedCommit(s.repository, models.CommitFiles{Files: map[string]string{"README.md": "# Website\n"}})
	return s
}

func (s *resilienceStage) the_client_tries_again_at_most(maxRetries int) *resilienceStage {
	s.options = append(s.options, client.WithMaxRetries(maxRetries))
	return s
}

func (s *resilienceStage) bitbucket_answers_with_status_n_times(status, times int) *resilienceStage {
	s.fake.FailNext(status, times)
	return s
}

func (s *resilienceStage) the_connection_breaks_n_times(times int) *resilienceStage {
	s.fake.DropNext(times)
	return s
}

func (s *resilienceStage) the_project_is_read(key string) *resilienceStage {
	apiClient := newClient(s.t, s.fake, apiToken(), append(s.options, client.WithLogger(s.logger()))...)

	s.readKey = key
	s.project, s.err = apiClient.Projects.Get(s.t.Context(), s.workspace.Slug, key)
	return s
}

func (s *resilienceStage) the_write_is_sent(write objectWrite) *resilienceStage {
	apiClient := newClient(s.t, s.fake, apiToken(), s.options...)

	s.err = write.send(s.t.Context(), apiClient, s.workspace.Slug, s.repository)
	return s
}

func (s *resilienceStage) the_project_is_returned(key string) *resilienceStage {
	s.require.NoError(s.err)
	s.assert.Equal(key, s.project.Key)
	return s
}

func (s *resilienceStage) bitbucket_answer_is_returned(status int) *resilienceStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(status, apiErr.StatusCode)
	return s
}

func (s *resilienceStage) the_broken_connection_is_returned() *resilienceStage {
	s.assert.ErrorIs(s.err, syscall.ECONNRESET)
	return s
}

func (s *resilienceStage) the_write_succeeded() *resilienceStage {
	s.require.NoError(s.err)
	return s
}

func (s *resilienceStage) the_write_was_sent_n_times(write objectWrite, count int) *resilienceStage {
	s.checkRequestCount(fmt.Sprintf("/2.0/repositories/%s/%s/%s", s.workspace.Slug, s.repository.Slug, write.path), count)
	return s
}

func (s *resilienceStage) the_project_was_requested_n_times(count int) *resilienceStage {
	s.checkRequestCount(projectPath(s.workspace, s.readKey), count)
	return s
}

func (s *resilienceStage) the_log_has_a_line_per_attempt(lines ...string) *resilienceStage {
	s.checkALinePerAttempt(lines)
	return s
}
