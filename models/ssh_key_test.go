package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestSSHKey_DecodingKeepsEveryRecordedField(t *testing.T) {
	cases := []struct {
		name   string
		sample string
	}{
		{
			name:   "a key that never expires",
			sample: "ssh-key.json",
		},
		{
			name:   "a key that expires",
			sample: "ssh-key-expiring.json",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Empty(t, fieldsLostDecoding[models.SSHKey](t, testCase.sample), "json.Unmarshal of %s into a models.SSHKey should keep every field", testCase.sample)
		})
	}
}

// TestSSHKey_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field
// whose JSON tag names a neighbour's key fails.
func TestSSHKey_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"comment": "the comment",
		"created_on": "2026-10-19T17:37:41.919375Z",
		"expires_on": "2027-01-31T10:34:56Z",
		"fingerprint": "the fingerprint",
		"key": "ssh-ed25519 AAAA",
		"label": "the label",
		"last_used": "2026-10-20T08:00:00Z",
		"links": {"self": {"href": "https://self"}},
		"owner": {"display_name": "Jane Doe", "type": "user", "uuid": "{owner}"},
		"type": "ssh_key",
		"uuid": "{key}"
	}`
	expiresOn := time.Date(2027, 1, 31, 10, 34, 56, 0, time.UTC)
	lastUsed := time.Date(2026, 10, 20, 8, 0, 0, 0, time.UTC)
	expected := models.SSHKey{
		Comment:     "the comment",
		CreatedOn:   time.Date(2026, 10, 19, 17, 37, 41, 919375000, time.UTC),
		ExpiresOn:   &expiresOn,
		Fingerprint: "the fingerprint",
		Key:         "ssh-ed25519 AAAA",
		Label:       "the label",
		LastUsed:    &lastUsed,
		Links:       models.SelfLinks{Self: models.Link{Href: "https://self"}},
		Owner: models.Account{
			DisplayName: "Jane Doe",
			Type:        "user",
			UUID:        "{owner}",
		},
		Type: "ssh_key",
		UUID: "{key}",
	}

	var actual models.SSHKey
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of an SSH key from its own key")
}

func TestSSHKey_DecodesAKeyThatNeverExpiredOrWasUsed(t *testing.T) {
	var actual models.SSHKey
	require.NoError(t, json.Unmarshal([]byte(`{"expires_on": null, "last_used": null}`), &actual))

	assert.Nil(t, actual.ExpiresOn, "json.Unmarshal should read a null expires_on as nil")
	assert.Nil(t, actual.LastUsed, "json.Unmarshal should read a null last_used as nil")
}

func TestSSHKeyRequest_LeavesOutAnEmptyLabelAndNoExpiry(t *testing.T) {
	expiresOn := time.Date(2027, 1, 31, 12, 34, 56, 789000000, time.FixedZone("", 2*60*60))

	cases := []struct {
		name     string
		key      models.SSHKeyRequest
		expected string
	}{
		{
			name: "a key with a label and an expiry",
			key: models.SSHKeyRequest{
				ExpiresOn: &expiresOn,
				Key:       "ssh-ed25519 AAAA ci@example.com",
				Label:     "ci",
			},
			expected: `{"expires_on": "2027-01-31T12:34:56.789+02:00", "key": "ssh-ed25519 AAAA ci@example.com", "label": "ci"}`,
		},
		{
			name:     "a key without either",
			key:      models.SSHKeyRequest{Key: "ssh-ed25519 AAAA"},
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

func TestSSHKeyUpdate_SendsTheLabelAlone(t *testing.T) {
	cases := []struct {
		name     string
		update   models.SSHKeyUpdate
		expected string
	}{
		{
			name:     "a new label",
			update:   models.SSHKeyUpdate{Label: "deploy"},
			expected: `{"label": "deploy"}`,
		},
		{
			name:     "an empty label",
			update:   models.SSHKeyUpdate{},
			expected: `{"label": ""}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.update)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(actual), "json.Marshal(%+v)", testCase.update)
		})
	}
}
