package fakebitbucket_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

func TestServer_SeedGroupRefusesAWorkspaceItDoesNotHave(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("nobody"))

	assert.PanicsWithValue(t, "fakebitbucket: SeedGroup: SeedWorkspace stored no workspace nobody", func() {
		fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(workspace)))
	})
}

func TestServer_RefusesAPermissionWriteItHasNoRecordedAnswerFor(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected int
	}{
		{
			name:     "a body that is not JSON",
			body:     "read",
			expected: http.StatusBadRequest,
		},
		{
			name:     "a body with another key",
			body:     `{"permission": "read", "group": {"slug": "developers"}}`,
			expected: http.StatusNotImplemented,
		},
		{
			name:     "a permission that is not a string",
			body:     `{"permission": 1}`,
			expected: http.StatusNotImplemented,
		},
		{
			name:     "create-repo on a repository",
			body:     `{"permission": "create-repo"}`,
			expected: http.StatusNotImplemented,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, _ := seededRepositoryIn(t, "acme", "website")
			path := fmt.Sprintf("/2.0/repositories/acme/website/permissions-config/users/%s", fakebitbucket.User().AccountID)

			answer := sendBody(t, fake, http.MethodPut, path, testCase.body)

			assert.Equal(t, testCase.expected, answer.status)
		})
	}
}

func TestServer_FindsAGroupByItsUUIDWithBracesAndInCapitals(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	slug := "0b9e1b2d-6b4c-4c5f-9f4e-1a2b3c4d5e6f"
	fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(repository.Workspace), fakebitbucket.Group.WithSlug(slug)))
	path := fmt.Sprintf("/2.0/repositories/acme/website/permissions-config/groups/%s", url.PathEscape(fmt.Sprintf("{%s}", strings.ToUpper(slug))))

	answer := sendBody(t, fake, http.MethodPut, path, `{"permission": "read"}`)

	assert.Equal(t, http.StatusOK, answer.status)

	group, _ := answer.body["group"].(map[string]any)
	assert.Equal(t, slug, group["slug"])
	assert.Equal(t, fmt.Sprintf("acme:%s", slug), group["full_slug"])
}
