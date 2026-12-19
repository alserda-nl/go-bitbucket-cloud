package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type keyPairStage struct {
	stage

	client *client.Client

	repository models.Repository
	sent       models.PipelineSSHKeyPairRequest
	read       *models.PipelineSSHKeyPair
	err        error
}

func newKeyPairStage(t *testing.T) (*keyPairStage, *keyPairStage, *keyPairStage) {
	s := &keyPairStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *keyPairStage) and() *keyPairStage { return s }

func (s *keyPairStage) a_repository() *keyPairStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *keyPairStage) the_pair_is_put(pair models.PipelineSSHKeyPairRequest) *keyPairStage {
	s.sent = pair
	_, s.err = s.client.Pipelines.PutSSHKeyPair(s.t.Context(), s.workspace.Slug, s.repository.Slug, pair)
	return s
}

func (s *keyPairStage) a_pair_is_put() *keyPairStage {
	return s.the_pair_is_put(fakebitbucket.NewSSHKeyPair())
}

func (s *keyPairStage) a_pair_is_put_with_the_public_key_ending_in(ending string) *keyPairStage {
	pair := fakebitbucket.NewSSHKeyPair()
	pair.PublicKey += ending

	return s.the_pair_is_put(pair)
}

func (s *keyPairStage) a_pair_without_its_private_key_is_put() *keyPairStage {
	pair := fakebitbucket.NewSSHKeyPair()
	pair.PrivateKey = ""

	return s.the_pair_is_put(pair)
}

func (s *keyPairStage) the_pair_is_read() *keyPairStage {
	s.read, s.err = s.client.Pipelines.GetSSHKeyPair(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *keyPairStage) the_pair_is_deleted() *keyPairStage {
	s.err = s.client.Pipelines.DeleteSSHKeyPair(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *keyPairStage) the_public_key_is_read_as_sent() *keyPairStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.sent.PublicKey, s.read.PublicKey)
	s.assert.Equal("pipeline_ssh_key_pair", s.read.Type)
	return s
}

func (s *keyPairStage) the_pair_is_not_found() *keyPairStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *keyPairStage) the_call_is_refused_with(status int) *keyPairStage {
	s.checkRefusedWith(s.err, status)
	return s
}
