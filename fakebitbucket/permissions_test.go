package fakebitbucket_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

func TestServer_SeedGroupRefusesAWorkspaceItDoesNotHave(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("nobody"))

	assert.PanicsWithValue(t, "fakebitbucket: SeedGroup: SeedWorkspace stored no workspace nobody", func() {
		fake.SeedGroup(workspace, "Developers")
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
