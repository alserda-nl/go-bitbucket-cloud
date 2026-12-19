package fakebitbucket_test

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

// The paths of the repository acme/website's webhooks and key pair.
const (
	hooksPath   = "/2.0/repositories/acme/website/hooks"
	keyPairPath = "/2.0/repositories/acme/website/pipelines_config/ssh/key_pair"
)

func TestServer_AnswersAWebhooksEventsSortedAndEachOnce(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPost, hooksPath, `{"url": "https://example.com/hook", "events": ["repo:updated", "pullrequest:fulfilled", "repo:push", "repo:push"]}`)

	require.Equal(t, http.StatusCreated, answer.status)
	assert.Equal(t, []any{"pullrequest:fulfilled", "repo:push", "repo:updated"}, answer.body["events"])
}

func TestServer_CreatesAWebhookWithFalseForEachFieldTheBodyLeavesOut(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPost, hooksPath, `{"url": "https://example.com/hook", "events": ["repo:push"], "secret_set": true}`)

	require.Equal(t, http.StatusCreated, answer.status)
	assert.Equal(t, false, answer.body["active"])
	assert.Equal(t, false, answer.body["skip_cert_verification"])
	assert.Equal(t, false, answer.body["history_enabled"])
	assert.Equal(t, false, answer.body["secret_set"], "a create ignores secret_set")
	assert.Empty(t, answer.body["description"])
}

func TestServer_StoresAWebhooksHistoryEnabledAsFalse(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPost, hooksPath, `{"url": "https://example.com/hook", "events": ["repo:push"], "history_enabled": true}`)

	require.Equal(t, http.StatusCreated, answer.status)
	assert.Equal(t, false, answer.body["history_enabled"])
}

func TestServer_KeepsAWebhooksSecretUntilAnUpdateSendsItEmptyOrNull(t *testing.T) {
	cases := []struct {
		name     string
		secret   string
		expected bool
	}{
		{
			name:     "an update without the secret keeps it",
			expected: true,
		},
		{
			name:   "an empty secret removes it",
			secret: `, "secret": ""`,
		},
		{
			name:   "a null secret removes it",
			secret: `, "secret": null`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, _ := seededRepositoryIn(t, "acme", "website")
			created := sendBody(t, fake, http.MethodPost, hooksPath, `{"url": "https://example.com/hook", "events": ["repo:push"], "secret": "s3cret"}`)
			require.Equal(t, true, created.body["secret_set"])
			path := fmt.Sprintf("%s/%s", hooksPath, url.PathEscape(created.body["uuid"].(string)))

			updated := sendBody(t, fake, http.MethodPut, path, fmt.Sprintf(`{"url": "https://example.com/hook", "events": ["repo:push"]%s}`, testCase.secret))
			read := send(t, fake, http.MethodGet, path)

			require.Equal(t, http.StatusOK, updated.status)
			assert.Equal(t, testCase.expected, updated.body["secret_set"])
			assert.Equal(t, testCase.expected, read.body["secret_set"])
			assert.NotContains(t, string(read.raw), "s3cret", "Bitbucket never answers a secret")
		})
	}
}

func TestServer_ReplacesAWebhooksFieldsOnAnUpdate(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")
	created := sendBody(t, fake, http.MethodPost, hooksPath, `{"url": "https://example.com/hook", "events": ["repo:push"], "active": true}`)
	path := fmt.Sprintf("%s/%s", hooksPath, url.PathEscape(created.body["uuid"].(string)))

	updated := sendBody(t, fake, http.MethodPut, path, `{"url": "https://example.com/other", "events": ["repo:updated", "pullrequest:fulfilled"], "active": false, "skip_cert_verification": true, "description": "Other"}`)
	read := send(t, fake, http.MethodGet, path)

	require.Equal(t, http.StatusOK, updated.status)
	for _, answer := range []map[string]any{updated.body, read.body} {
		assert.Equal(t, "https://example.com/other", answer["url"])
		assert.Equal(t, []any{"pullrequest:fulfilled", "repo:updated"}, answer["events"])
		assert.Equal(t, false, answer["active"])
		assert.Equal(t, true, answer["skip_cert_verification"])
		assert.Equal(t, "Other", answer["description"])
	}
}

func TestServer_RefusesAWebhookAsBitbucketDoes(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		sample string
	}{
		{
			name:   "an event it does not know",
			body:   `{"url": "https://example.com/hook", "events": ["repo:push", "repo:pushed"]}`,
			sample: "errors/hook-event-unknown.json",
		},
		{
			name:   "a workspace's event",
			body:   `{"url": "https://example.com/hook", "events": ["repo:created"]}`,
			sample: "errors/hook-event-not-for-repositories.json",
		},
		{
			name:   "no events",
			body:   `{"url": "https://example.com/hook", "events": []}`,
			sample: "errors/hook-events-none.json",
		},
		{
			name:   "the events left out",
			body:   `{"url": "https://example.com/hook"}`,
			sample: "errors/hook-events-none.json",
		},
		{
			name:   "a URL that is not a URL",
			body:   `{"url": "not a url", "events": ["repo:push"]}`,
			sample: "errors/hook-url-unparsable.json",
		},
		{
			name:   "a URL to a private address",
			body:   `{"url": "https://[fd00::1]/hook", "events": ["repo:push"]}`,
			sample: "errors/hook-url-not-public.json",
		},
		{
			name:   "a secret of 129 characters",
			body:   fmt.Sprintf(`{"url": "https://example.com/hook", "events": ["repo:push"], "secret": %q}`, strings.Repeat("s", 129)),
			sample: "errors/hook-secret-too-long.json",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, _ := seededRepositoryIn(t, "acme", "website")

			answer := sendBody(t, fake, http.MethodPost, hooksPath, testCase.body)

			assert.Equal(t, http.StatusBadRequest, answer.status)
			assert.Equal(t, recordedBody(t, testCase.sample), answer.body)
		})
	}
}

func TestServer_RefusesAWebhookUpdateWithoutEvents(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	hook := fake.SeedRepositoryWebhook(repository, fakebitbucket.NewRepositoryWebhook())

	answer := sendBody(t, fake, http.MethodPut, fmt.Sprintf("%s/%s", hooksPath, url.PathEscape(hook.UUID)), `{"url": "https://example.com/hook"}`)

	assert.Equal(t, http.StatusBadRequest, answer.status)
	assert.Equal(t, recordedBody(t, "errors/hook-events-none.json"), answer.body)
}

func TestServer_NamesTheWorkspaceEventAWebhookIsRefusedFor(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPost, hooksPath, `{"url": "https://example.com/hook", "events": ["repo:push", "repo:deleted"]}`)

	fields := answer.body["error"].(map[string]any)["fields"]
	assert.Equal(t, map[string]any{"events": []any{`"repo:deleted" is not a valid hook event`}}, fields)
}

func TestServer_TakesAWebhooksSecretOf128CharactersAndAnHTTPURL(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPost, hooksPath, fmt.Sprintf(`{"url": "http://example.com/hook", "events": ["repo:push"], "secret": %q}`, strings.Repeat("s", 128)))

	assert.Equal(t, http.StatusCreated, answer.status)
}

func TestServer_AnswersAWebhookURLItHasNoRecordedAnswerForWith501(t *testing.T) {
	cases := []struct {
		name string
		url  string
	}{
		{
			name: "no URL",
			url:  "",
		},
		{
			name: "a scheme that is not HTTP",
			url:  "ftp://example.com/hook",
		},
		{
			name: "a loopback address",
			url:  "https://127.0.0.1/hook",
		},
		{
			name: "an address for documentation",
			url:  "https://203.0.113.10/hook",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, _ := seededRepositoryIn(t, "acme", "website")

			answer := sendBody(t, fake, http.MethodPost, hooksPath, fmt.Sprintf(`{"url": %q, "events": ["repo:push"]}`, testCase.url))

			assert.Equal(t, http.StatusNotImplemented, answer.status)
		})
	}
}

func TestServer_ListsARepositorysWebhooksInTheOrderOfTheirUUIDs(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	for _, uuid := range []string{"{b0000000-0000-4000-8000-000000000000}", "{a0000000-0000-4000-8000-000000000000}"} {
		hook := fakebitbucket.NewRepositoryWebhook()
		hook.UUID = uuid
		fake.SeedRepositoryWebhook(repository, hook)
	}

	answer := send(t, fake, http.MethodGet, hooksPath)

	require.Equal(t, http.StatusOK, answer.status)
	listed := answer.body["values"].([]any)
	require.Len(t, listed, 2)
	assert.Equal(t, "{a0000000-0000-4000-8000-000000000000}", listed[0].(map[string]any)["uuid"])
	assert.Equal(t, "{b0000000-0000-4000-8000-000000000000}", listed[1].(map[string]any)["uuid"])
	assert.NotContains(t, answer.body, "size", "Bitbucket leaves the size out of this list")
}

func TestServer_AnswersASeededWebhookAsTheRepositorysWithoutASecret(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	hook := fakebitbucket.NewRepositoryWebhook()
	hook.SecretSet = true
	seeded := fake.SeedRepositoryWebhook(repository, hook)

	answer := send(t, fake, http.MethodGet, fmt.Sprintf("%s/%s", hooksPath, url.PathEscape(seeded.UUID)))

	require.Equal(t, http.StatusOK, answer.status)
	assert.Equal(t, false, answer.body["secret_set"])
	assert.Equal(t, "acme/website", answer.body["subject"].(map[string]any)["full_name"])
}

func TestServer_NamesAWebhookItDoesNotHaveWithoutBraces(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	read := send(t, fake, http.MethodGet, fmt.Sprintf("%s/%%7B11111111-2222-4333-8444-555555555555%%7D", hooksPath))
	deleted := send(t, fake, http.MethodDelete, fmt.Sprintf("%s/%%7B11111111-2222-4333-8444-555555555555%%7D", hooksPath))

	assert.Equal(t, http.StatusNotFound, read.status)
	assert.Equal(t, "11111111-2222-4333-8444-555555555555 is not a valid hook", errorMessage(read.body))
	assert.Equal(t, http.StatusNotFound, deleted.status)
}

func TestServer_AnswersAnUpdateOfAWebhookItDoesNotHaveWith501(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPut, fmt.Sprintf("%s/%%7Bnobody%%7D", hooksPath), `{"url": "https://example.com/hook", "events": ["repo:push"]}`)

	assert.Equal(t, http.StatusNotImplemented, answer.status)
}

func TestServer_ReplacesAKeyPairAndKeepsItsPublicKeyAsSent(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")
	first := fakebitbucket.NewSSHKeyPair()
	second := fakebitbucket.NewSSHKeyPair()
	second.PublicKey = fmt.Sprintf("%s ci@example.com\n", second.PublicKey)

	put := sendBody(t, fake, http.MethodPut, keyPairPath, keyPairBody(t, first.PrivateKey, first.PublicKey))
	replaced := sendBody(t, fake, http.MethodPut, keyPairPath, keyPairBody(t, second.PrivateKey, second.PublicKey))
	read := send(t, fake, http.MethodGet, keyPairPath)

	require.Equal(t, http.StatusOK, put.status)
	assert.Equal(t, first.PublicKey, put.body["public_key"])
	require.Equal(t, http.StatusOK, replaced.status)
	assert.Equal(t, second.PublicKey, read.body["public_key"])
	assert.Equal(t, "pipeline_ssh_key_pair", read.body["type"])
	assert.NotContains(t, string(read.raw), "PRIVATE KEY", "Bitbucket never answers the private key")
}

func TestServer_RefusesAKeyPairAsBitbucketDoes(t *testing.T) {
	pair := fakebitbucket.NewSSHKeyPair()

	cases := []struct {
		name           string
		body           string
		expectedStatus int
		sample         string
	}{
		{
			name:           "a public key alone",
			body:           fmt.Sprintf(`{"public_key": %q}`, pair.PublicKey),
			expectedStatus: http.StatusBadRequest,
			sample:         "errors/ssh-key-pair-private-key-required.json",
		},
		{
			name:           "both halves empty",
			body:           `{"private_key": "", "public_key": ""}`,
			expectedStatus: http.StatusBadRequest,
			sample:         "errors/ssh-key-pair-private-key-required.json",
		},
		{
			name:           "a private key alone",
			body:           fmt.Sprintf(`{"private_key": %q}`, pair.PrivateKey),
			expectedStatus: http.StatusInternalServerError,
			sample:         "errors/ssh-key-pair-public-key-missing.json",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, _ := seededRepositoryIn(t, "acme", "website")

			answer := sendBody(t, fake, http.MethodPut, keyPairPath, testCase.body)
			read := send(t, fake, http.MethodGet, keyPairPath)

			assert.Equal(t, testCase.expectedStatus, answer.status)
			assert.Equal(t, recordedBody(t, testCase.sample), answer.body)
			assert.Equal(t, http.StatusNotFound, read.status, "a refused pair is not stored")
		})
	}
}

func TestServer_AnswersAKeyPairWithAnEmptyPublicKeyWith501(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPut, keyPairPath, keyPairBody(t, fakebitbucket.NewSSHKeyPair().PrivateKey, ""))

	assert.Equal(t, http.StatusNotImplemented, answer.status)
}

func TestServer_NamesTheWorkspaceAndRepositoryOfAMissingKeyPair(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")

	read := send(t, fake, http.MethodGet, keyPairPath)
	deleted := send(t, fake, http.MethodDelete, keyPairPath)

	require.Equal(t, http.StatusNotFound, read.status)
	failure := read.body["error"].(map[string]any)
	expectedDetail := fmt.Sprintf("SSH key pair for account %s, repository %s does not exist.", repository.Workspace.UUID, repository.UUID)
	assert.Equal(t, expectedDetail, failure["detail"])
	assert.Equal(t, map[string]any{"uuid": repository.UUID}, failure["data"].(map[string]any)["arguments"])
	assert.Equal(t, read.body, deleted.body)
}

func TestNewSSHKeyPair_GivesAPrivateKeyAndItsPublicKey(t *testing.T) {
	pair := fakebitbucket.NewSSHKeyPair()

	block, rest := pem.Decode([]byte(pair.PrivateKey))
	require.NotNil(t, block)
	assert.Empty(t, rest)
	private, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	require.NoError(t, err)

	keyType, encoded, found := strings.Cut(pair.PublicKey, " ")
	require.True(t, found)
	wire, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)

	assert.Equal(t, "ssh-ed25519", keyType)
	public := private.(ed25519.PrivateKey).Public().(ed25519.PublicKey)
	assert.Equal(t, []byte(public), wire[len(wire)-ed25519.PublicKeySize:], "the public key is the private key's")
	assert.NotEqual(t, pair, fakebitbucket.NewSSHKeyPair())
}

// keyPairBody returns a key pair's put body with the two halves.
func keyPairBody(t *testing.T, privateKey, publicKey string) string {
	t.Helper()

	body, err := json.Marshal(map[string]string{
		"private_key": privateKey,
		"public_key":  publicKey,
	})
	require.NoError(t, err)

	return string(body)
}
