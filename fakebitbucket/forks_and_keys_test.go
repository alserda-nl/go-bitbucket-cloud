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

func TestServer_AnswersAForkItHasNoRecordedAnswerForWith501(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")
	guarded := sendBody(t, fake, http.MethodPut, "/2.0/repositories/acme/website", `{"fork_policy": "no_public_forks"}`)
	require.Equal(t, http.StatusOK, guarded.status)

	cases := []struct {
		name string
		fork string
	}{
		{
			name: "a public fork of a repository without public forks",
			fork: `{"name": "public fork", "is_private": false}`,
		},
		{
			name: "a fork into a workspace the fake does not have",
			fork: `{"name": "website fork", "is_private": true, "workspace": {"slug": "nosuchworkspace"}}`,
		},
		{
			name: "a fork into a project the workspace does not have",
			fork: `{"name": "website fork", "is_private": true, "project": {"key": "NOSUCHPROJECT"}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/forks", testCase.fork)

			assert.Equal(t, http.StatusNotImplemented, answer.status, "POST forks %s", testCase.fork)
		})
	}
}

func TestServer_DelaysANewForksReadsAndUpdatesForTheRequestsAsked(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")
	fake.DelayNewForks(2)
	fork := "/2.0/repositories/acme/website-fork"

	forked := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/forks", `{"name": "website fork", "is_private": true}`)
	require.Equal(t, http.StatusCreated, forked.status)

	read := send(t, fake, http.MethodGet, fork)
	assert.Equal(t, http.StatusForbidden, read.status)
	assert.Contains(t, string(read.raw), "Repository currently not available.")

	updated := sendBody(t, fake, http.MethodPut, fork, `{"description": "A fork"}`)
	assert.Equal(t, http.StatusForbidden, updated.status)

	assert.Equal(t, http.StatusOK, send(t, fake, http.MethodGet, fork).status)
}

func TestServer_AnswersAKnownHostItHasNoRecordedAnswerForWith501(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	host := fake.SeedKnownHost(repository, fakebitbucket.NewKnownHost())
	knownHosts := "/2.0/repositories/acme/website/pipelines_config/ssh/known_hosts"
	hostPath := fmt.Sprintf("%s/%s", knownHosts, url.PathEscape(host.UUID))

	cases := []struct {
		name   string
		method string
		path   string
		host   string
	}{
		{
			name:   "a create with an empty hostname",
			method: http.MethodPost,
			path:   knownHosts,
			host:   fmt.Sprintf(`{"hostname": "", "public_key": {"key": %q, "key_type": "ssh-ed25519"}}`, host.PublicKey.Key),
		},
		{
			name:   "a create without a key",
			method: http.MethodPost,
			path:   knownHosts,
			host:   `{"hostname": "git.example.com", "public_key": {"key_type": "ssh-ed25519"}}`,
		},
		{
			name:   "an update of a host the repository does not have",
			method: http.MethodPut,
			path:   fmt.Sprintf("%s/%s", knownHosts, url.PathEscape("{11111111-2222-4333-8444-555555555555}")),
			host:   fmt.Sprintf(`{"hostname": "git.example.com", "public_key": {"key": %q, "key_type": "ssh-ed25519"}}`, host.PublicKey.Key),
		},
		{
			name:   "an update a create refuses",
			method: http.MethodPut,
			path:   hostPath,
			host:   fmt.Sprintf(`{"hostname": "github.com", "public_key": {"key": %q, "key_type": "ssh-ed25519"}}`, host.PublicKey.Key),
		},
		{
			name:   "an update a create has no recorded answer for",
			method: http.MethodPut,
			path:   hostPath,
			host:   `{"hostname": "git.example.com", "public_key": {"key_type": "ssh-ed25519"}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, testCase.method, testCase.path, testCase.host)

			assert.Equal(t, http.StatusNotImplemented, answer.status, "%s %s", testCase.method, testCase.host)
		})
	}

	read := send(t, fake, http.MethodGet, hostPath)

	assert.Equal(t, host.Hostname, read.body["hostname"], "an update the fake has no answer for changes nothing")
}

func TestServer_AnswersSSHKeysItHasNoRecordedAnswerForWith501(t *testing.T) {
	fake := fakebitbucket.New(t)
	member := fake.SeedWorkspaceMember(seededWorkspace(fake, "acme"), fakebitbucket.NewAccount())
	key := fake.SeedSSHKey(fakebitbucket.NewSSHKey())
	self := url.PathEscape(fakebitbucket.User().UUID)
	sshKeys := fmt.Sprintf("/2.0/users/%s/ssh-keys", self)
	keyPath := fmt.Sprintf("%s/%s", sshKeys, url.PathEscape(key.UUID))

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "a member's keys",
			method: http.MethodGet,
			path:   fmt.Sprintf("/2.0/users/%s/ssh-keys", url.PathEscape(member.UUID)),
		},
		{
			name:   "an account the fake does not know",
			method: http.MethodGet,
			path:   "/2.0/users/nobody/ssh-keys",
		},
		{
			name:   "a key the fake cannot read",
			method: http.MethodPost,
			path:   sshKeys,
			body:   `{"key": "not a key"}`,
		},
		{
			name:   "an expiry that is neither a date-time nor a date",
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": %q, "expires_on": "next year"}`, fakebitbucket.NewEd25519Key()),
		},
		{
			name:   "an expiry finer than a microsecond",
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": %q, "expires_on": "2099-01-01T00:00:00.0000001Z"}`, fakebitbucket.NewEd25519Key()),
		},
		{
			name:   "an update with a label and a comment",
			method: http.MethodPut,
			path:   keyPath,
			body:   `{"label": "ci", "comment": "ci@example.com"}`,
		},
		{
			name:   "an update without a label, a comment or an expiry",
			method: http.MethodPut,
			path:   keyPath,
			body:   `{}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, testCase.method, testCase.path, testCase.body)

			assert.Equal(t, http.StatusNotImplemented, answer.status, "%s %s %s", testCase.method, testCase.path, testCase.body)
		})
	}

	anonymous := sendAnonymously(t, fake, http.MethodGet, sshKeys)

	assert.Equal(t, http.StatusNotImplemented, anonymous.status, "an account's keys without a credential")
}

func TestServer_KeepsAnSSHKeyThatACommentOrANullExpiryUpdates(t *testing.T) {
	fake := fakebitbucket.New(t)
	key := fakebitbucket.NewSSHKey()
	key.Comment = "ci@example.com"
	fake.SeedSSHKey(key)
	keyPath := fmt.Sprintf("/2.0/users/%s/ssh-keys/%s", url.PathEscape(fakebitbucket.User().UUID), url.PathEscape(key.UUID))

	for _, update := range []string{`{"comment": "deploy@example.com"}`, `{"expires_on": null}`} {
		answer := sendBody(t, fake, http.MethodPut, keyPath, update)

		require.Equal(t, http.StatusOK, answer.status, "PUT %s", update)
		assert.Equal(t, "ci@example.com", answer.body["comment"], "PUT %s", update)
		assert.Equal(t, key.Label, answer.body["label"], "PUT %s", update)
		assert.Nil(t, answer.body["expires_on"], "PUT %s", update)
	}
}

func TestServer_TakesAnSSHKeyExpiryThatIsADateAsItsMidnightInUTC(t *testing.T) {
	fake := fakebitbucket.New(t)
	sshKeys := fmt.Sprintf("/2.0/users/%s/ssh-keys", url.PathEscape(fakebitbucket.User().UUID))

	answer := sendBody(t, fake, http.MethodPost, sshKeys, fmt.Sprintf(`{"key": %q, "expires_on": "2099-02-28"}`, fakebitbucket.NewEd25519Key()))

	require.Equal(t, http.StatusCreated, answer.status)
	assert.Equal(t, "2099-02-28T00:00:00Z", answer.body["expires_on"])
}
