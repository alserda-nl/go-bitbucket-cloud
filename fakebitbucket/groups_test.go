package fakebitbucket_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

// groupsV1Path is the path of the workspace acme's groups in the 1.0 API.
const groupsV1Path = "/1.0/groups/acme"

func TestServer_AdministerAtAtlassianRefusesAWorkspaceItDoesNotHave(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("nobody"))

	assert.PanicsWithValue(t, "fakebitbucket: AdministerAtAtlassian: SeedWorkspace stored no workspace nobody", func() {
		fake.AdministerAtAtlassian(workspace)
	})
}

func TestServer_HasNoRecordedAnswerForAGroupWriteBitbucketWasNotSent(t *testing.T) {
	form := http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}
	cases := []struct {
		name   string
		method string
		path   string
		body   string
		header http.Header
	}{
		{
			name:   "a create of a name with a capital",
			method: http.MethodPost,
			path:   groupsV1Path,
			body:   "name=Developers",
			header: form,
		},
		{
			name:   "a create of a name that is another group's slug",
			method: http.MethodPost,
			path:   groupsV1Path,
			body:   "name=seeded",
			header: form,
		},
		{
			name:   "an update with an empty permission",
			method: http.MethodPut,
			path:   groupsV1Path + "/developers",
			body:   `{"name": "developers", "permission": ""}`,
		},
		{
			name:   "an update without a name",
			method: http.MethodPut,
			path:   groupsV1Path + "/developers",
			body:   `{"email_forwarding_disabled": true}`,
		},
		{
			name:   "a rename to a name with a capital",
			method: http.MethodPut,
			path:   groupsV1Path + "/developers",
			body:   `{"name": "Maintainers"}`,
		},
		{
			name:   "a rename to another group's slug",
			method: http.MethodPut,
			path:   groupsV1Path + "/developers",
			body:   `{"name": "seeded"}`,
		},
		{
			name:   "an update at a longer path that ends in a slash",
			method: http.MethodPut,
			path:   groupsV1Path + "/developers/other/",
			body:   `{"name": "developers"}`,
		},
		{
			name:   "a member add of an account that is no member of the workspace",
			method: http.MethodPut,
			path:   groupsV1Path + "/developers/members/" + url.PathEscape("{11111111-2222-4333-8444-555555555555}"),
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			workspace := seededWorkspace(fake, "acme")
			fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(workspace), fakebitbucket.Group.WithSlug("seeded")))
			fake.SeedGroup(fakebitbucket.NewGroup(
				fakebitbucket.Group.WithWorkspace(workspace),
				fakebitbucket.Group.WithName("developers"),
				fakebitbucket.Group.WithSlug("developers"),
			))

			answer := sendWithHeader(t, fake, testCase.method, testCase.path, testCase.body, testCase.header)

			assert.Equal(t, http.StatusNotImplemented, answer.status)
		})
	}
}

func TestServer_AnswersAGroupUpdateItCannotReadWith400(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(workspace), fakebitbucket.Group.WithSlug("developers")))

	answer := sendBody(t, fake, http.MethodPut, groupsV1Path+"/developers", "developers")

	assert.Equal(t, http.StatusBadRequest, answer.status)
}

func TestServer_AnswersBothRefusalsOfAPermissionWithAutoAdd(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(workspace), fakebitbucket.Group.WithSlug("developers")))

	answer := sendBody(t, fake, http.MethodPut, groupsV1Path+"/developers", `{"name": "developers", "permission": "read", "auto_add": true}`)

	require.Equal(t, http.StatusBadRequest, answer.status)
	assert.Contains(t, answer.body, "privilege")
	assert.Contains(t, answer.body, "__all__")
}

func TestServer_AnswersAGroupsEmailForwardingSettingAsNullUntilItsFirstUpdate(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	seeded := fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(workspace)))
	form := http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}

	created := sendWithHeader(t, fake, http.MethodPost, groupsV1Path, "name=developers", form)
	read := send(t, fake, http.MethodGet, fmt.Sprintf("%s/%s", groupsV1Path, seeded.Slug))

	require.Equal(t, http.StatusOK, created.status)
	require.Contains(t, created.body, "email_forwarding_disabled")
	assert.Nil(t, created.body["email_forwarding_disabled"], "a new group's setting")

	// A group SeedGroup stored stands for one Bitbucket made, whose setting was set.
	require.Equal(t, http.StatusOK, read.status)
	assert.Equal(t, false, read.body["email_forwarding_disabled"], "a seeded group's setting")
}

func TestServer_NamesAnAccountInTheFormsTheAnswersGive(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	form := http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}

	created := sendWithHeader(t, fake, http.MethodPost, groupsV1Path, "name=developers", form)
	added := send(t, fake, http.MethodPut, groupsV1Path+"/developers/members/"+url.PathEscape(fakebitbucket.User().UUID))
	read := send(t, fake, http.MethodGet, groupsV1Path+"/developers")

	owner := url.PathEscape(workspace.UUID)
	require.Equal(t, http.StatusOK, created.status)
	assert.Equal(t, fmt.Sprintf("/api/1.0/users/%s", owner), created.body["owner"].(map[string]any)["resource_uri"], "a create's owner")
	require.Equal(t, http.StatusOK, added.status)
	assert.Equal(t, fmt.Sprintf("/api/1.0/users/%s", url.PathEscape(fakebitbucket.User().UUID)), added.body["resource_uri"], "a member")
	require.Equal(t, http.StatusOK, read.status)
	assert.Equal(t, fmt.Sprintf("/1.0/users/%s", owner), read.body["owner"].(map[string]any)["resource_uri"], "a read's owner")
}
