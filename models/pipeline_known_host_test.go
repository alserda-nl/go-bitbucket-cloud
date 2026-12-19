package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPipelineKnownHost_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelineKnownHost](t, "pipeline-known-host.json"), "json.Unmarshal of pipeline-known-host.json into a models.PipelineKnownHost should keep every field")
}

// TestPipelineKnownHost_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a
// field whose JSON tag names a neighbour's key fails.
func TestPipelineKnownHost_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"hostname": "git.example.com",
		"public_key": {
			"key": "AAAA",
			"key_type": "ssh-ed25519",
			"md5_fingerprint": "md5:00:01",
			"sha256_fingerprint": "SHA256:abc",
			"type": "pipeline_ssh_public_key"
		},
		"type": "pipeline_known_host",
		"uuid": "{host}"
	}`
	expected := models.PipelineKnownHost{
		Hostname: "git.example.com",
		PublicKey: models.PipelineSSHPublicKey{
			Key:               "AAAA",
			KeyType:           "ssh-ed25519",
			MD5Fingerprint:    "md5:00:01",
			SHA256Fingerprint: "SHA256:abc",
			Type:              "pipeline_ssh_public_key",
		},
		Type: "pipeline_known_host",
		UUID: "{host}",
	}

	var actual models.PipelineKnownHost
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a known host from its own key")
}

func TestPipelineKnownHostRequest_LeavesOutAnEmptyHostname(t *testing.T) {
	key := models.PipelineSSHPublicKeyRequest{
		Key:     "AAAA",
		KeyType: "ssh-ed25519",
	}

	cases := []struct {
		name     string
		host     models.PipelineKnownHostRequest
		expected string
	}{
		{
			name: "a host with a hostname",
			host: models.PipelineKnownHostRequest{
				Hostname:  "git.example.com",
				PublicKey: key,
			},
			expected: `{"hostname": "git.example.com", "public_key": {"key": "AAAA", "key_type": "ssh-ed25519"}}`,
		},
		{
			name:     "a host without one",
			host:     models.PipelineKnownHostRequest{PublicKey: key},
			expected: `{"public_key": {"key": "AAAA", "key_type": "ssh-ed25519"}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.host)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(actual), "json.Marshal(%+v)", testCase.host)
		})
	}
}
