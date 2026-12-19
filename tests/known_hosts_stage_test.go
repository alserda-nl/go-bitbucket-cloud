package e2e

import (
	"crypto/md5" //nolint:gosec // Bitbucket answers a known host's MD5 fingerprint, which the test computes
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// bitbucketOrgEd25519Key is bitbucket.org's published ed25519 host key.
const bitbucketOrgEd25519Key = "AAAAC3NzaC1lZDI1NTE5AAAAIIazEu89wgQZ4bqs3d63QSMzYVa0MuJ2e2gKTKqu+UUO"

type knownHostStage struct {
	stage

	client *client.Client

	repository models.Repository
	// sent is the request of the first add.
	sent  models.PipelineKnownHostRequest
	first *models.PipelineKnownHost
	last  *models.PipelineKnownHost
	read  *models.PipelineKnownHost
	hosts []models.PipelineKnownHost
	err   error
}

func newKnownHostStage(t *testing.T) (*knownHostStage, *knownHostStage, *knownHostStage) {
	s := &knownHostStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *knownHostStage) and() *knownHostStage { return s }

func (s *knownHostStage) a_repository() *knownHostStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *knownHostStage) a_host_is_added_with_the_key(hostname, key string) *knownHostStage {
	host := models.PipelineKnownHostRequest{
		Hostname: hostname,
		PublicKey: models.PipelineSSHPublicKeyRequest{
			Key:     key,
			KeyType: "ssh-ed25519",
		},
	}

	s.last, s.err = s.client.Pipelines.CreateKnownHost(s.t.Context(), s.workspace.Slug, s.repository.Slug, host)
	if s.first == nil && s.err == nil {
		s.first, s.sent = s.last, host
	}

	return s
}

func (s *knownHostStage) a_host_is_added(hostname string) *knownHostStage {
	return s.a_host_is_added_with_the_key(hostname, base64Of(fakebitbucket.NewEd25519Key()))
}

func (s *knownHostStage) another_host_is_added(hostname string) *knownHostStage {
	return s.a_host_is_added(hostname)
}

func (s *knownHostStage) the_same_host_is_added_again() *knownHostStage {
	s.require.NotNil(s.first, "the host's add")
	return s.a_host_is_added_with_the_key(s.sent.Hostname, s.sent.PublicKey.Key)
}

func (s *knownHostStage) the_host_is_changed_to(hostname string) *knownHostStage {
	s.require.NotNil(s.first, "the host's add")
	s.sent.Hostname = hostname
	s.sent.PublicKey.Key = base64Of(fakebitbucket.NewEd25519Key())
	s.last, s.err = s.client.Pipelines.UpdateKnownHost(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.first.UUID, s.sent)

	return s
}

func (s *knownHostStage) the_host_is_read() *knownHostStage {
	s.require.NotNil(s.first, "the host's add")
	s.read, s.err = s.client.Pipelines.GetKnownHost(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.first.UUID)
	return s
}

func (s *knownHostStage) the_host_is_deleted() *knownHostStage {
	s.require.NotNil(s.first, "the host's add")
	s.err = s.client.Pipelines.DeleteKnownHost(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.first.UUID)
	return s
}

func (s *knownHostStage) the_hosts_are_listed() *knownHostStage {
	s.hosts, s.err = s.client.Pipelines.ListKnownHosts(s.t.Context(), s.workspace.Slug, s.repository.Slug)
	return s
}

func (s *knownHostStage) the_host_is_read_with_its_key_and_fingerprints(hostname string) *knownHostStage {
	s.require.NoError(s.err)
	s.assert.Equal(hostname, s.read.Hostname)
	s.assert.Equal(s.sent.PublicKey.Key, s.read.PublicKey.Key)
	s.assert.Equal("ssh-ed25519", s.read.PublicKey.KeyType)

	blob, err := base64.StdEncoding.DecodeString(s.sent.PublicKey.Key)
	s.require.NoError(err)

	md5Sum, sha256Sum := md5.Sum(blob), sha256.Sum256(blob) //nolint:gosec // the fingerprint Bitbucket answers
	pairs := make([]string, 0, len(md5Sum))
	for _, b := range md5Sum {
		pairs = append(pairs, fmt.Sprintf("%02x", b))
	}

	s.assert.Equal(fmt.Sprintf("md5:%s", strings.Join(pairs, ":")), s.read.PublicKey.MD5Fingerprint)
	s.assert.Equal(fmt.Sprintf("SHA256:%s", base64.RawStdEncoding.EncodeToString(sha256Sum[:])), s.read.PublicKey.SHA256Fingerprint)
	return s
}

func (s *knownHostStage) the_oldest_host_is_listed_first(hostname string) *knownHostStage {
	s.require.NoError(s.err)
	s.require.Len(s.hosts, 2)
	s.assert.Equal(s.first.UUID, s.hosts[0].UUID)
	s.assert.Equal(hostname, s.hosts[0].Hostname)
	s.assert.Equal(s.last.UUID, s.hosts[1].UUID)
	return s
}

func (s *knownHostStage) the_host_was_added() *knownHostStage {
	s.require.NoError(s.err)
	s.assert.Equal("pipeline_known_host", s.last.Type)
	return s
}

func (s *knownHostStage) the_host_is_not_found() *knownHostStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *knownHostStage) the_call_is_refused_with(status int) *knownHostStage {
	s.checkRefusedWith(s.err, status)
	return s
}

// base64Of returns the base64 of an OpenSSH public key, "ssh-ed25519 AAAA...", which a known host takes.
func base64Of(key string) string {
	_, encoded, _ := strings.Cut(key, " ")
	return encoded
}
