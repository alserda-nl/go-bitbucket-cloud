package fakebitbucket_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The paths of the default reviewers of the repository and the project reviewersFixture seeds.
const (
	repositoryReviewers = "/2.0/repositories/acme/website/default-reviewers"
	projectReviewers    = "/2.0/workspaces/acme/projects/WEB/default-reviewers"
)

// reviewersFixture is a fake with the workspace acme, its project WEB, its repository website and a
// member.
type reviewersFixture struct {
	fake       *fakebitbucket.Server
	workspace  models.Workspace
	repository models.Repository
	member     models.Account
}

func newReviewersFixture(t *testing.T) reviewersFixture {
	t.Helper()

	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))

	return reviewersFixture{
		fake:       fake,
		workspace:  workspace,
		repository: seededRepository(fake, workspace, project, "website"),
		member:     fake.SeedWorkspaceMember(workspace, fakebitbucket.NewAccount()),
	}
}

// reviewerPath returns the path of the reviewer with user, a UUID or an account ID, under reviewers.
func reviewerPath(reviewers, user string) string {
	return fmt.Sprintf("%s/%s", reviewers, url.PathEscape(user))
}

// recordedPage reads one of the recorded lists in samples.
func recordedPage(t *testing.T, name string) map[string]any {
	t.Helper()

	var page map[string]any
	require.NoError(t, json.Unmarshal(readSample(t, name), &page))

	return page
}

func TestServer_AnswersARepositorysDefaultReviewersWithASizeOnlyWhileItHasNone(t *testing.T) {
	f := newReviewersFixture(t)

	empty := send(t, f.fake, http.MethodGet, repositoryReviewers)
	require.Equal(t, http.StatusOK, empty.status)
	assert.Equal(t, map[string]any{"page": 1.0, "pagelen": 10.0, "size": 0.0, "values": []any{}}, empty.body)

	send(t, f.fake, http.MethodPut, reviewerPath(repositoryReviewers, fakebitbucket.User().UUID))
	listed := send(t, f.fake, http.MethodGet, repositoryReviewers)
	sample := recordedPage(t, "default-reviewers.json")

	assert.Empty(t, differentFields("list", sample, listed.body))
	assert.Empty(t, differentFields("reviewer", sample["values"].([]any)[0], listed.body["values"].([]any)[0]))
}

func TestServer_AnswersAProjectsDefaultReviewersAsBitbucketDoes(t *testing.T) {
	f := newReviewersFixture(t)

	send(t, f.fake, http.MethodPut, reviewerPath(projectReviewers, fakebitbucket.User().UUID))
	listed := send(t, f.fake, http.MethodGet, projectReviewers)
	sample := recordedPage(t, "project-default-reviewers.json")

	require.Equal(t, http.StatusOK, listed.status)
	assert.Empty(t, differentFields("list", sample, listed.body))
	assert.Empty(t, differentFields("entry", sample["values"].([]any)[0], listed.body["values"].([]any)[0]))
}

func TestServer_KeepsADefaultReviewerWhoCannotReadTheRepositoryButLeavesThemOutOfTheList(t *testing.T) {
	f := newReviewersFixture(t)
	f.fake.GrantRepositoryAccess(f.repository, f.member)
	require.Equal(t, http.StatusOK, send(t, f.fake, http.MethodPut, reviewerPath(repositoryReviewers, f.member.UUID)).status)

	f.fake.RevokeRepositoryAccess(f.repository, f.member)
	listed := send(t, f.fake, http.MethodGet, repositoryReviewers)
	read := send(t, f.fake, http.MethodGet, reviewerPath(repositoryReviewers, f.member.UUID))

	// The list has no size, as the repository still has the reviewer.
	assert.Equal(t, map[string]any{"page": 1.0, "pagelen": 10.0, "values": []any{}}, listed.body)
	assert.Equal(t, http.StatusOK, read.status)
	assert.Equal(t, f.member.UUID, read.body["uuid"])
}

func TestServer_FindsADefaultReviewerByAccountIDOrByUUIDInAnyCase(t *testing.T) {
	f := newReviewersFixture(t)
	f.fake.GrantRepositoryAccess(f.repository, f.member)

	added := send(t, f.fake, http.MethodPut, reviewerPath(repositoryReviewers, f.member.AccountID))
	read := send(t, f.fake, http.MethodGet, reviewerPath(repositoryReviewers, strings.ToUpper(f.member.UUID)))
	addedToTheProject := send(t, f.fake, http.MethodPut, reviewerPath(projectReviewers, fakebitbucket.User().AccountID))

	assert.Equal(t, f.member.UUID, added.body["uuid"])
	assert.Equal(t, f.member.UUID, read.body["uuid"])
	assert.Equal(t, fakebitbucket.User().UUID, addedToTheProject.body["uuid"])
}

func TestServer_RefusesDefaultReviewersWithBitbucketsRecordedAnswers(t *testing.T) {
	f := newReviewersFixture(t)
	outsider := f.fake.SeedWorkspaceMember(seededWorkspace(f.fake, "other"), fakebitbucket.NewAccount())
	const unknown = "{11111111-2222-4333-8444-555555555555}"
	self := fakebitbucket.User().UUID

	cases := []struct {
		name    string
		method  string
		path    string
		status  int
		sample  string
		message string
	}{
		{
			name:   "a repository's read of a user who is not a reviewer",
			method: http.MethodGet,
			path:   reviewerPath(repositoryReviewers, self),
			status: http.StatusNotFound,
			sample: "errors/default-reviewer-not-found.json",
		},
		{
			name:    "a repository's add of a member who cannot read it",
			method:  http.MethodPut,
			path:    reviewerPath(repositoryReviewers, f.member.UUID),
			status:  http.StatusBadRequest,
			sample:  "errors/default-reviewer-without-access.json",
			message: fmt.Sprintf("%s cannot be added as a default reviewer because they do not have access to this repository", f.member.DisplayName),
		},
		{
			name:   "a repository's add of a workspace",
			method: http.MethodPut,
			path:   reviewerPath(repositoryReviewers, f.workspace.UUID),
			status: http.StatusBadRequest,
			sample: "errors/default-reviewer-team.json",
		},
		{
			name:    "a repository's add of an account that does not exist",
			method:  http.MethodPut,
			path:    reviewerPath(repositoryReviewers, unknown),
			status:  http.StatusNotFound,
			sample:  "errors/default-reviewer-no-user.json",
			message: fmt.Sprintf("No user with username %s.", unknown),
		},
		{
			name:    "a repository's remove of an account that does not exist",
			method:  http.MethodDelete,
			path:    reviewerPath(repositoryReviewers, unknown),
			status:  http.StatusNotFound,
			sample:  "errors/default-reviewer-no-user.json",
			message: fmt.Sprintf("No user with username %s.", unknown),
		},
		{
			name:   "a project's read of a user who is not a reviewer",
			method: http.MethodGet,
			path:   reviewerPath(projectReviewers, self),
			status: http.StatusBadRequest,
			sample: "errors/project-default-reviewer-not-found.json",
		},
		{
			name:   "a project's remove of a user who is not a reviewer",
			method: http.MethodDelete,
			path:   reviewerPath(projectReviewers, self),
			status: http.StatusBadRequest,
			sample: "errors/project-default-reviewer-not-found.json",
		},
		{
			name:   "a project's add of a user who is not a member of its workspace",
			method: http.MethodPut,
			path:   reviewerPath(projectReviewers, outsider.UUID),
			status: http.StatusBadRequest,
			sample: "errors/project-default-reviewer-not-a-member.json",
		},
		{
			name:    "a project's read of an account that does not exist",
			method:  http.MethodGet,
			path:    reviewerPath(projectReviewers, unknown),
			status:  http.StatusNotFound,
			sample:  "errors/project-default-reviewer-no-user.json",
			message: fmt.Sprintf("No user with identifier %s.", unknown),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expected := recordedBody(t, tc.sample)
			if tc.message != "" {
				expected["error"].(map[string]any)["message"] = tc.message
			}

			actual := send(t, f.fake, tc.method, tc.path)

			assert.Equal(t, tc.status, actual.status)
			assert.Equal(t, expected, actual.body)
		})
	}
}

func TestGrantRepositoryAccess_TakesASecondGrantAsTheFirst(t *testing.T) {
	f := newReviewersFixture(t)
	f.fake.GrantRepositoryAccess(f.repository, f.member)
	f.fake.GrantRepositoryAccess(f.repository, f.member)

	f.fake.RevokeRepositoryAccess(f.repository, f.member)
	added := send(t, f.fake, http.MethodPut, reviewerPath(repositoryReviewers, f.member.UUID))

	assert.Equal(t, http.StatusBadRequest, added.status, "one revoke should take back two grants")
}

func TestGrantRepositoryAccess_PanicsForAnAccountThatIsNotAMember(t *testing.T) {
	f := newReviewersFixture(t)
	outsider := fakebitbucket.NewAccount()

	assert.PanicsWithValue(t, fmt.Sprintf("fakebitbucket: GrantRepositoryAccess: %s is not a member of acme", outsider.DisplayName), func() {
		f.fake.GrantRepositoryAccess(f.repository, outsider)
	})
}
