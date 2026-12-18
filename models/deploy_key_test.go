package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestDeployKey_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.DeployKey](t, "deploy-key.json"), "json.Unmarshal of deploy-key.json into a models.DeployKey should keep every field")
}

// TestDeployKey_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field
// whose JSON tag names a neighbour's key fails.
func TestDeployKey_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"comment": "the comment",
		"created_on": "2026-10-19T17:37:41Z",
		"id": 42,
		"key": "ssh-ed25519 AAAA",
		"label": "the label",
		"last_used": "2026-10-20T08:00:00Z",
		"links": {"self": {"href": "https://self"}},
		"repository": {"full_name": "acme/website", "name": "website", "type": "repository", "uuid": "{repository}"},
		"type": "deploy_key"
	}`
	expected := models.DeployKey{
		Comment:   "the comment",
		CreatedOn: time.Date(2026, 10, 19, 17, 37, 41, 0, time.UTC),
		ID:        42,
		Key:       "ssh-ed25519 AAAA",
		Label:     "the label",
		LastUsed:  json.RawMessage(`"2026-10-20T08:00:00Z"`),
		Links:     models.SelfLinks{Self: models.Link{Href: "https://self"}},
		Repository: models.Repository{
			FullName: "acme/website",
			Name:     "website",
			Type:     "repository",
			UUID:     "{repository}",
		},
		Type: "deploy_key",
	}

	var actual models.DeployKey
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a deploy key from its own key")
}

func TestDeployKeyRequest_LeavesOutAnEmptyLabel(t *testing.T) {
	cases := []struct {
		name     string
		key      models.DeployKeyRequest
		expected string
	}{
		{
			name: "a key with a label",
			key: models.DeployKeyRequest{
				Key:   "ssh-ed25519 AAAA ci@example.com",
				Label: "ci",
			},
			expected: `{"key": "ssh-ed25519 AAAA ci@example.com", "label": "ci"}`,
		},
		{
			name:     "a key without one",
			key:      models.DeployKeyRequest{Key: "ssh-ed25519 AAAA"},
			expected: `{"key": "ssh-ed25519 AAAA"}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.key)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(actual), "json.Marshal(%+v)", testCase.key)
		})
	}
}
