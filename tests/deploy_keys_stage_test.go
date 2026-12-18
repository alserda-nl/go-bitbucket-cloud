package e2e

import (
	"fmt"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type deployKeyStage struct {
	stage

	client *client.Client

	repository models.Repository
	// sent is the public key the first add sent, without a comment.
	sent  string
	first *models.DeployKey
	last  *models.DeployKey
	read  *models.DeployKey
	keys  []models.DeployKey
	err   error
}

func newDeployKeyStage(t *testing.T) (*deployKeyStage, *deployKeyStage, *deployKeyStage) {
	s := &deployKeyStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *deployKeyStage) and() *deployKeyStage { return s }

func (s *deployKeyStage) a_repository() *deployKeyStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *deployKeyStage) the_text_is_added_as_a_key(text string) *deployKeyStage {
	s.last, s.err = s.client.Deployments.CreateDeployKey(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeployKeyRequest{
		Key:   text,
		Label: "ci",
	})
	if s.first == nil {
		s.first = s.last
	}

	return s
}

func (s *deployKeyStage) a_key_is_added_with_the_comment(comment string) *deployKeyStage {
	s.sent = fakebitbucket.NewEd25519Key()
	return s.the_text_is_added_as_a_key(fmt.Sprintf("%s %s", s.sent, comment))
}

func (s *deployKeyStage) the_same_key_is_added_with_the_comment(comment string) *deployKeyStage {
	return s.the_text_is_added_as_a_key(fmt.Sprintf("%s %s", s.sent, comment))
}

func (s *deployKeyStage) another_key_is_added() *deployKeyStage {
	return s.the_text_is_added_as_a_key(fakebitbucket.NewEd25519Key())
}

func (s *deployKeyStage) an_rsa_key_of_n_bits_is_added(bits int) *deployKeyStage {
	return s.the_text_is_added_as_a_key(fakebitbucket.NewRSAKey(bits))
}

func (s *deployKeyStage) the_key_is_read() *deployKeyStage {
	s.require.NotNil(s.first, "the key's add")
	s.read, s.err = s.client.Deployments.GetDeployKey(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.first.ID)
	return s
}

func (s *deployKeyStage) the_key_is_deleted() *deployKeyStage {
	s.require.NotNil(s.first, "the key's add")
	s.err = s.client.Deployments.DeleteDeployKey(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.first.ID)
	return s
}

func (s *deployKeyStage) the_keys_are_listed() *deployKeyStage {
	s.keys, s.err = s.client.Deployments.ListDeployKeys(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *deployKeyStage) the_key_is_read_without_its_comment(comment string) *deployKeyStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.sent, s.read.Key)
	s.assert.Equal(comment, s.read.Comment)
	s.assert.Equal("ci", s.read.Label)
	s.assert.Equal(s.repository.FullName, s.read.Repository.FullName)
	return s
}

func (s *deployKeyStage) the_newest_key_is_listed_first() *deployKeyStage {
	s.require.NoError(s.err)
	s.require.Len(s.keys, 2)
	s.assert.Equal(s.last.ID, s.keys[0].ID)
	s.assert.Equal(s.first.ID, s.keys[1].ID)
	return s
}

func (s *deployKeyStage) the_key_was_added() *deployKeyStage {
	s.require.NoError(s.err)
	s.assert.Equal("deploy_key", s.last.Type)
	return s
}

func (s *deployKeyStage) the_key_is_not_found() *deployKeyStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *deployKeyStage) the_call_is_refused_with(status int) *deployKeyStage {
	s.checkRefusedWith(s.err, status)
	return s
}
