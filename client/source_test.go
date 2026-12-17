package client

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// testHash is a commit's hash, made up.
const testHash = "0123456789abcdef0123456789abcdef01234567"

func TestCommitFiles_SendsEachPathWithOneLeadingSlashAndOnlyTheFieldsItHas(t *testing.T) {
	transport := &recordingTransport{responses: []*http.Response{
		stubResponse(http.StatusCreated, http.Header{"Location": {"https://api.bitbucket.org/2.0/repositories/acme/website/commit/" + testHash}}, ""),
	}}

	hash, err := newTestClient(t, transport).Source.CommitFiles(t.Context(), "acme", "website", models.CommitFiles{
		Branch: "develop",
		Files: map[string]string{
			"README.md":  "# Website",
			"/message":   "a file named like a field",
			"docs/a.txt": "a",
		},
	})
	require.NoError(t, err)

	assert.Equal(t, testHash, hash)
	form, err := url.ParseQuery(transport.bodies[0])
	require.NoError(t, err)
	assert.Equal(t, url.Values{
		"branch":      {"develop"},
		"/README.md":  {"# Website"},
		"/message":    {"a file named like a field"},
		"/docs/a.txt": {"a"},
	}, form)
	assert.Equal(t, formMediaType, transport.requests[0].Header.Get("Content-Type"))
}

func TestCommitFiles_RefusesTwoFilesAtOnePath(t *testing.T) {
	transport := &recordingTransport{}

	_, err := newTestClient(t, transport).Source.CommitFiles(t.Context(), "acme", "website", models.CommitFiles{
		Files: map[string]string{"README.md": "one", "/README.md": "two"},
	})

	assert.ErrorIs(t, err, ErrInvalidOption)
	assert.ErrorContains(t, err, `two files name the path "README.md"`)
	assert.Empty(t, transport.requests, "no call may be sent")
}

func TestCommitFiles_FailsWhenTheAnswerNamesNoCommit(t *testing.T) {
	cases := []struct {
		name     string
		location string
	}{
		{
			name:     "no Location",
			location: "",
		},
		{
			name:     "the root",
			location: "/",
		},
		{
			name:     "a repository",
			location: "https://api.bitbucket.org/2.0/repositories/acme/website",
		},
		{
			name:     "a commit without a whole hash",
			location: "https://api.bitbucket.org/2.0/repositories/acme/website/commit/abc",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			header := http.Header{"Location": {testCase.location}}
			transport := &recordingTransport{responses: []*http.Response{stubResponse(http.StatusCreated, header, "")}}

			_, err := newTestClient(t, transport).Source.CommitFiles(t.Context(), "acme", "website", models.CommitFiles{
				Files: map[string]string{"README.md": "# Website"},
			})

			assert.ErrorContains(t, err, "names no commit in Location")
		})
	}
}

func TestSourceCalls_RefuseAPathPartThatWouldAskForAnotherPath(t *testing.T) {
	transport := &recordingTransport{responses: []*http.Response{stubResponse(http.StatusOK, nil, "")}}
	client := newTestClient(t, transport)

	cases := []struct {
		name string
		call func() error
	}{
		{
			name: "a commit to a repository without a slug",
			call: func() error {
				_, err := client.Source.CommitFiles(t.Context(), "acme", "", models.CommitFiles{})
				return err
			},
		},
		{
			name: "a read of a path with a leading slash",
			call: func() error {
				_, err := client.Source.GetFile(t.Context(), "acme", "website", "main", "/README.md", "")
				return err
			},
		},
		{
			name: "a read of a path that climbs out of the repository",
			call: func() error {
				_, err := client.Source.GetFile(t.Context(), "acme", "website", "main", "../README.md", "")
				return err
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.ErrorIs(t, testCase.call(), ErrInvalidOption)
		})
	}
	assert.Empty(t, transport.requests, "no call may be sent")
}
