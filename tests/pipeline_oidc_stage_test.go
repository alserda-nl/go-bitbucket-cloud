package e2e

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// oidcPath is the path of a workspace's Pipelines OpenID Connect provider, under which both calls read.
const oidcPath = "/2.0/workspaces/%s/pipelines-config/identity/oidc"

type oidcStage struct {
	stage

	client *client.Client

	configuration *models.PipelineOIDCConfiguration
	keys          *models.PipelineOIDCKeys
	err           error
}

func newOIDCStage(t *testing.T) (*oidcStage, *oidcStage, *oidcStage) {
	s := &oidcStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *oidcStage) and() *oidcStage { return s }

func (s *oidcStage) a_workspace(slug string) *oidcStage {
	s.workspace = seedWorkspace(s.fake, slug)
	return s
}

func (s *oidcStage) the_configuration_is_read(workspace string) *oidcStage {
	s.configuration, s.err = s.client.Pipelines.GetOIDCConfiguration(s.t.Context(), workspace)
	return s
}

func (s *oidcStage) the_configuration_is_read_by_the_workspaces_uuid() *oidcStage {
	return s.the_configuration_is_read(s.workspace.UUID)
}

func (s *oidcStage) the_keys_are_read(workspace string) *oidcStage {
	s.keys, s.err = s.client.Pipelines.GetOIDCKeys(s.t.Context(), workspace)
	return s
}

func (s *oidcStage) the_configuration_names_the_workspace_by_its_slug() *oidcStage {
	s.require.NoError(s.err)

	issuer := fmt.Sprintf("https://api.bitbucket.org"+oidcPath, s.workspace.Slug)
	s.assert.Equal(issuer, s.configuration.Issuer)
	s.assert.Equal(fmt.Sprintf("%s/keys.json", issuer), s.configuration.JWKSURI)
	return s
}

func (s *oidcStage) the_configuration_keeps_the_document_as_sent() *oidcStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.answerTo("/.well-known/openid-configuration"), string(s.configuration.Raw))
	return s
}

func (s *oidcStage) the_keys_hold_a_signing_key() *oidcStage {
	s.require.NoError(s.err)
	s.require.NotEmpty(s.keys.Keys)
	s.assert.Equal("sig", s.keys.Keys[0].Use)
	s.assert.Equal("RSA", s.keys.Keys[0].KeyType)
	s.assert.NotEmpty(s.keys.Keys[0].KeyID)
	return s
}

func (s *oidcStage) the_keys_keep_the_key_set_as_sent() *oidcStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.answerTo("/keys.json"), string(s.keys.Raw))
	return s
}

func (s *oidcStage) the_requests_carried_no_credential() *oidcStage {
	prefix := fmt.Sprintf(oidcPath, s.workspace.Slug)
	for _, request := range s.fake.Requests() {
		if strings.HasPrefix(request.Path, prefix) {
			s.assert.Equal(fakebitbucket.CredentialNone, request.Credential, "the credential of %s", request.Path)
		}
	}

	return s
}

func (s *oidcStage) the_read_is_not_found() *oidcStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

// answerTo returns the fake's answer to a request without a credential for the path below the
// workspace's provider, without the newline after it.
func (s *oidcStage) answerTo(below string) string {
	address := fmt.Sprintf("%s"+oidcPath+"%s", s.fake.URL, url.PathEscape(s.workspace.Slug), below)
	request, err := http.NewRequestWithContext(s.t.Context(), http.MethodGet, address, nil)
	s.require.NoError(err)

	response, err := http.DefaultClient.Do(request)
	s.require.NoError(err)
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	s.require.NoError(err)

	return string(bytes.TrimSpace(body))
}
