package e2e

import (
	"errors"
	"fmt"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type sourceStage struct {
	stage

	client *client.Client

	repository models.Repository
	hash       string
	file       *models.File
	branch     *models.Branch
	commits    []models.Commit
	err        error
}

func newSourceStage(t *testing.T) (*sourceStage, *sourceStage, *sourceStage) {
	s := &sourceStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *sourceStage) and() *sourceStage { return s }

func (s *sourceStage) a_repository() *sourceStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = s.fake.SeedRepository(fakebitbucket.NewRepository(
		fakebitbucket.Repository.WithWorkspace(s.workspace),
		fakebitbucket.Repository.WithProject(seedProject(s.fake, s.workspace, "WEB")),
		fakebitbucket.Repository.WithSlug("website"),
	))
	return s
}

func (s *sourceStage) a_commit_of(path, content string) *sourceStage {
	return s.a_commit_on_the_branch_of("", path, content)
}

func (s *sourceStage) a_commit_on_the_branch_of(branch, path, content string) *sourceStage {
	s.hash = s.fake.SeedCommit(s.repository, models.CommitFiles{Branch: branch, Files: map[string]string{path: content}})
	return s
}

func (s *sourceStage) a_restriction_on(kind, pattern string) *sourceStage {
	s.fake.SeedBranchRestriction(s.repository, fakebitbucket.NewBranchRestriction(
		fakebitbucket.BranchRestriction.WithKind(kind),
		fakebitbucket.BranchRestriction.WithPattern(pattern),
	))
	return s
}

func (s *sourceStage) the_file_is_committed(path, content string) *sourceStage {
	return s.the_file_is_committed_to_the_branch("", path, content)
}

func (s *sourceStage) the_file_is_committed_to_the_branch(branch, path, content string) *sourceStage {
	s.hash, s.err = s.client.Source.CommitFiles(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.CommitFiles{
		Branch:  branch,
		Files:   map[string]string{path: content},
		Message: "Change " + path,
	})
	return s
}

func (s *sourceStage) the_file_is_read_on_the_main_branch(path string) *sourceStage {
	return s.the_file_is_read_on(s.repository.MainBranch.Name, path)
}

func (s *sourceStage) the_file_is_read_on(revision, path string) *sourceStage {
	s.file, s.err = s.client.Source.GetFile(s.t.Context(), s.workspace.Slug, s.repository.Slug, revision, path, "")
	return s
}

func (s *sourceStage) the_file_is_read_with_the_tag_of(path, content string) *sourceStage {
	s.file, s.err = s.client.Source.GetFile(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.repository.MainBranch.Name, path, models.FileETag([]byte(content)))
	return s
}

func (s *sourceStage) the_file_is_read_at_the_commit(path string) *sourceStage {
	return s.the_file_is_read_on(s.hash, path)
}

func (s *sourceStage) a_branch_is_created_at_the_main_branch(name string) *sourceStage {
	s.branch, s.err = s.client.Refs.CreateBranch(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.BranchRequest{
		Name:   name,
		Target: models.BranchTarget{Hash: s.repository.MainBranch.Name},
	})
	return s
}

func (s *sourceStage) the_branch_is_read(name string) *sourceStage {
	s.branch, s.err = s.client.Refs.GetBranch(s.t.Context(), s.workspace.Slug, s.repository.Slug, name)
	return s
}

func (s *sourceStage) the_branch_is_deleted(name string) *sourceStage {
	s.err = s.client.Refs.DeleteBranch(s.t.Context(), s.workspace.Slug, s.repository.Slug, name)
	return s
}

func (s *sourceStage) the_main_branch_is_deleted() *sourceStage {
	return s.the_branch_is_deleted(s.repository.MainBranch.Name)
}

func (s *sourceStage) the_commits_the_main_branch_lacks_are_listed(branch string) *sourceStage {
	s.commits, s.err = s.client.Commits.List(s.t.Context(), s.workspace.Slug, s.repository.Slug, branch, []string{s.repository.MainBranch.Name})
	return s
}

func (s *sourceStage) the_commit_has_a_hash() *sourceStage {
	s.require.NoError(s.err)
	s.assert.Len(s.hash, 40, "a commit's hash")
	return s
}

func (s *sourceStage) the_file_holds(content string) *sourceStage {
	s.require.NoError(s.err)
	s.assert.Equal(content, string(s.file.Content))
	s.assert.Equal(models.FileETag([]byte(content)), s.file.ETag)
	s.assert.False(s.file.NotModified)
	return s
}

func (s *sourceStage) the_file_holds_at_the_commit(content string) *sourceStage {
	s.require.NoError(s.err)
	s.assert.Equal(content, string(s.file.Content))
	s.assert.Equal(fmt.Sprintf(`"cset:1:%s"`, s.hash), s.file.ETag)
	return s
}

func (s *sourceStage) the_file_is_not_modified() *sourceStage {
	s.require.NoError(s.err)
	s.assert.True(s.file.NotModified)
	s.assert.Nil(s.file.Content)
	return s
}

func (s *sourceStage) the_read_is_refused_before_it_is_sent() *sourceStage {
	s.assert.ErrorIs(s.err, client.ErrInvalidOption)
	s.checkRequestCount(fmt.Sprintf("/2.0/repositories/acme/website/src/%s/%s", "feature/login", "login.txt"), 0)
	return s
}

func (s *sourceStage) it_is_not_found() *sourceStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *sourceStage) the_call_is_refused_with(status int) *sourceStage {
	var apiErr *client.APIError
	s.require.True(errors.As(s.err, &apiErr), "the call should fail with an *client.APIError, got %v", s.err)
	s.assert.Equal(status, apiErr.StatusCode)
	return s
}

func (s *sourceStage) the_branch_is_at_the_last_commit() *sourceStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.hash, s.branch.Target.Hash)
	return s
}

func (s *sourceStage) n_commits_are_missing(count int) *sourceStage {
	s.require.NoError(s.err)
	s.assert.Len(s.commits, count, "the commits the main branch lacks")
	return s
}
