package e2e

import (
	"fmt"
	"testing"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type sshKeyStage struct {
	stage

	client *client.Client

	// user names the account in the calls: its UUID in braces or its account ID.
	user       string
	repository models.Repository
	// sent is the public key the first add sent, without a comment.
	sent  string
	first *models.SSHKey
	last  *models.SSHKey
	read  *models.SSHKey
	keys  []models.SSHKey
	err   error
}

func newSSHKeyStage(t *testing.T) (*sshKeyStage, *sshKeyStage, *sshKeyStage) {
	s := &sshKeyStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *sshKeyStage) and() *sshKeyStage { return s }

func (s *sshKeyStage) the_account_named_by_its_uuid() *sshKeyStage {
	s.user = fakebitbucket.User().UUID
	return s
}

func (s *sshKeyStage) the_account_named_by_its_account_id() *sshKeyStage {
	s.user = fakebitbucket.User().AccountID
	return s
}

func (s *sshKeyStage) a_repository() *sshKeyStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *sshKeyStage) a_key_is_sent(key models.SSHKeyRequest) *sshKeyStage {
	s.last, s.err = s.client.SSH.CreateKey(s.t.Context(), s.user, key)
	if s.first == nil {
		s.first = s.last
	}

	return s
}

func (s *sshKeyStage) a_key_is_added_with_the_comment(comment string) *sshKeyStage {
	s.sent = fakebitbucket.NewEd25519Key()
	return s.a_key_is_sent(models.SSHKeyRequest{
		Key:   fmt.Sprintf("%s %s", s.sent, comment),
		Label: "ci",
	})
}

func (s *sshKeyStage) the_same_key_is_added_with_the_comment(comment string) *sshKeyStage {
	return s.a_key_is_sent(models.SSHKeyRequest{Key: fmt.Sprintf("%s %s", s.sent, comment)})
}

func (s *sshKeyStage) another_key_is_added() *sshKeyStage {
	return s.a_key_is_sent(models.SSHKeyRequest{Key: fakebitbucket.NewEd25519Key()})
}

func (s *sshKeyStage) an_rsa_key_of_n_bits_is_added(bits int) *sshKeyStage {
	return s.a_key_is_sent(models.SSHKeyRequest{Key: fakebitbucket.NewRSAKey(bits)})
}

func (s *sshKeyStage) a_key_is_added_that_expires_on(expiresOn time.Time) *sshKeyStage {
	return s.a_key_is_sent(models.SSHKeyRequest{
		ExpiresOn: &expiresOn,
		Key:       fakebitbucket.NewEd25519Key(),
	})
}

func (s *sshKeyStage) a_deploy_key_is_added() *sshKeyStage {
	s.sent = fakebitbucket.NewEd25519Key()
	_, err := s.client.Deployments.CreateDeployKey(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeployKeyRequest{Key: s.sent})
	s.require.NoError(err)

	return s
}

func (s *sshKeyStage) the_deploy_key_is_added_to_the_account() *sshKeyStage {
	return s.a_key_is_sent(models.SSHKeyRequest{Key: s.sent})
}

func (s *sshKeyStage) the_key_is_added_as_a_deploy_key() *sshKeyStage {
	_, s.err = s.client.Deployments.CreateDeployKey(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.DeployKeyRequest{Key: s.sent})
	return s
}

func (s *sshKeyStage) the_key_is_relabelled(label string) *sshKeyStage {
	s.require.NotNil(s.first, "the key's add")
	s.last, s.err = s.client.SSH.UpdateKey(s.t.Context(), s.user, s.first.UUID, models.SSHKeyUpdate{Label: label})
	return s
}

func (s *sshKeyStage) the_key_is_read() *sshKeyStage {
	s.require.NotNil(s.first, "the key's add")
	s.read, s.err = s.client.SSH.GetKey(s.t.Context(), s.user, s.first.UUID)
	return s
}

func (s *sshKeyStage) the_key_is_deleted() *sshKeyStage {
	s.require.NotNil(s.first, "the key's add")
	s.err = s.client.SSH.DeleteKey(s.t.Context(), s.user, s.first.UUID)
	return s
}

func (s *sshKeyStage) the_keys_are_listed() *sshKeyStage {
	s.keys, s.err = s.client.SSH.ListKeys(s.t.Context(), s.user)
	return s
}

func (s *sshKeyStage) the_key_is_read_without_its_comment(comment string) *sshKeyStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.sent, s.read.Key)
	s.assert.Equal(comment, s.read.Comment)
	s.assert.Equal("ci", s.read.Label)
	s.assert.Equal(fakebitbucket.User().UUID, s.read.Owner.UUID)
	return s
}

func (s *sshKeyStage) the_key_has_the_label_and_no_comment(label string) *sshKeyStage {
	s.require.NoError(s.err)
	s.assert.Equal(label, s.read.Label)
	s.assert.Empty(s.read.Comment)
	return s
}

func (s *sshKeyStage) the_newest_key_is_listed_first() *sshKeyStage {
	s.require.NoError(s.err)
	s.require.Len(s.keys, 2)
	s.assert.Equal(s.last.UUID, s.keys[0].UUID)
	s.assert.Equal(s.first.UUID, s.keys[1].UUID)
	return s
}

func (s *sshKeyStage) the_key_expires_on_in_utc(expected time.Time) *sshKeyStage {
	s.require.NoError(s.err)
	s.require.NotNil(s.read.ExpiresOn, "the key's expiry")
	s.assert.True(expected.Equal(*s.read.ExpiresOn), "the expiry: want %s, got %s", expected, s.read.ExpiresOn)

	_, offset := s.read.ExpiresOn.Zone()
	s.assert.Zero(offset, "the expiry's offset from UTC")
	return s
}

func (s *sshKeyStage) the_key_was_added() *sshKeyStage {
	s.require.NoError(s.err)
	s.assert.Equal("ssh_key", s.last.Type)
	return s
}

func (s *sshKeyStage) the_key_is_not_found() *sshKeyStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *sshKeyStage) the_call_is_refused_with(status int) *sshKeyStage {
	s.checkRefusedWith(s.err, status)
	return s
}
