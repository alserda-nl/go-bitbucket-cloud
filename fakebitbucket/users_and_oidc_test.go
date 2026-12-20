package fakebitbucket_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// oidcPaths returns the paths of the discovery document and the keys of a workspace's OpenID Connect
// provider.
func oidcPaths(workspace string) []string {
	provider := fmt.Sprintf("/2.0/workspaces/%s/pipelines-config/identity/oidc", workspace)

	return []string{
		fmt.Sprintf("%s/.well-known/openid-configuration", provider),
		fmt.Sprintf("%s/keys.json", provider),
	}
}

func TestServer_AnswersTheUsersRoutesWithoutACredentialWith501(t *testing.T) {
	fake := fakebitbucket.New(t)
	paths := []string{
		"/2.0/user",
		"/2.0/user/emails",
		fmt.Sprintf("/2.0/users/%s", url.PathEscape(fakebitbucket.User().UUID)),
	}

	for _, path := range paths {
		answer := sendAnonymously(t, fake, http.MethodGet, path)

		assert.Equal(t, http.StatusNotImplemented, answer.status, path)
	}
}

func TestServer_AnswersTheAddressesTenAPageAndRefusesAPageOf101(t *testing.T) {
	fake := fakebitbucket.New(t)
	for i := range 10 {
		fake.SeedEmail(models.Email{Email: fmt.Sprintf("other-%d@example.com", i)})
	}

	first := send(t, fake, http.MethodGet, "/2.0/user/emails")

	require.Equal(t, http.StatusOK, first.status)
	assert.Len(t, first.body["values"], 10)
	assert.NotEmpty(t, first.body["next"])

	refused := send(t, fake, http.MethodGet, "/2.0/user/emails?pagelen=101")

	assert.Equal(t, http.StatusBadRequest, refused.status)
}

func TestServer_RefusesTheOIDCRoutesToARequestWithACredential(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")

	for _, path := range oidcPaths("acme") {
		answer := send(t, fake, http.MethodGet, path)

		assert.Equal(t, http.StatusForbidden, answer.status, path)
		assert.Equal(t, "This resource does not support authentication using the provided token", errorMessage(answer.body), path)
	}
}

func TestServer_AnswersTheOIDCRoutesOfAWorkspaceThatIsNotThereWith404(t *testing.T) {
	fake := fakebitbucket.New(t)

	for _, path := range oidcPaths("nobody") {
		answer := sendAnonymously(t, fake, http.MethodGet, path)

		assert.Equal(t, http.StatusNotFound, answer.status, path)
		assert.Equal(t, "Resource not found", errorMessage(answer.body), path)
	}
}
