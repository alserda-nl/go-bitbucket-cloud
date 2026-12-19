package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPipelineSSHKeyPair_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelineSSHKeyPair](t, "pipeline-ssh-key-pair.json"), "json.Unmarshal of pipeline-ssh-key-pair.json into a models.PipelineSSHKeyPair should keep every field")
}

func TestPipelineSSHKeyPair_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{"public_key": "ssh-ed25519 AAAA ci@example.com\n", "type": "pipeline_ssh_key_pair"}`
	expected := models.PipelineSSHKeyPair{
		PublicKey: "ssh-ed25519 AAAA ci@example.com\n",
		Type:      "pipeline_ssh_key_pair",
	}

	var actual models.PipelineSSHKeyPair
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a key pair from its own key")
}

func TestPipelineSSHKeyPairRequest_SendsBothHalves(t *testing.T) {
	pair := models.PipelineSSHKeyPairRequest{
		PrivateKey: "-----BEGIN OPENSSH PRIVATE KEY-----",
		PublicKey:  "ssh-ed25519 AAAA",
	}

	actual, err := json.Marshal(pair) //nolint:gosec // the test checks that the private key is sent
	require.NoError(t, err)

	assert.JSONEq(t, `{"private_key": "-----BEGIN OPENSSH PRIVATE KEY-----", "public_key": "ssh-ed25519 AAAA"}`, string(actual), "json.Marshal of a key pair's request")
}
