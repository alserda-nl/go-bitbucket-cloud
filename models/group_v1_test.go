package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestGroupV1_DecodingKeepsEveryRecordedField(t *testing.T) {
	var groups []json.RawMessage
	require.NoError(t, json.Unmarshal(readSample(t, "groups.json"), &groups))
	require.NotEmpty(t, groups, "groups.json should hold a group")

	for _, group := range groups {
		var decoded models.GroupV1
		require.NoError(t, json.Unmarshal(group, &decoded))

		assert.Empty(t, missingFields(t, group, &decoded), "json.Unmarshal of a group of groups.json into a models.GroupV1 should keep every field")
	}
}

func TestAccountV1_DecodingKeepsEveryRecordedField(t *testing.T) {
	var members []json.RawMessage
	require.NoError(t, json.Unmarshal(readSample(t, "group-members.json"), &members))
	require.NotEmpty(t, members, "group-members.json should hold a member")

	for _, member := range members {
		var decoded models.AccountV1
		require.NoError(t, json.Unmarshal(member, &decoded))

		assert.Empty(t, missingFields(t, member, &decoded), "json.Unmarshal of a member of group-members.json into a models.AccountV1 should keep every field")
	}
}

// TestGroupV1_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field whose
// JSON tag names a neighbour's key fails.
func TestGroupV1_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"auto_add": true,
		"email_forwarding_disabled": true,
		"members": [{
			"account_id": "557058:member",
			"avatar": "https://avatar/member",
			"display_name": "Ada Lovelace",
			"is_active": true,
			"is_staff": true,
			"is_team": false,
			"nickname": "ada",
			"resource_uri": "/api/1.0/users/%7Bmember%7D",
			"uuid": "{member}"
		}],
		"name": "developers",
		"owner": {
			"account_id": null,
			"avatar": "https://avatar/owner",
			"display_name": "Acme",
			"is_team": true,
			"nickname": "acme",
			"resource_uri": "/1.0/users/%7Bowner%7D",
			"uuid": "{owner}"
		},
		"permission": "write",
		"slug": "developers-slug"
	}`
	enabled := true
	permission := "write"
	expected := models.GroupV1{
		AutoAdd:                 true,
		EmailForwardingDisabled: &enabled,
		Members: []models.AccountV1{
			{
				AccountID:   "557058:member",
				Avatar:      "https://avatar/member",
				DisplayName: "Ada Lovelace",
				IsActive:    true,
				IsStaff:     true,
				Nickname:    "ada",
				ResourceURI: "/api/1.0/users/%7Bmember%7D",
				UUID:        "{member}",
			},
		},
		Name: "developers",
		Owner: models.AccountV1{
			Avatar:      "https://avatar/owner",
			DisplayName: "Acme",
			IsTeam:      true,
			Nickname:    "acme",
			ResourceURI: "/1.0/users/%7Bowner%7D",
			UUID:        "{owner}",
		},
		Permission: &permission,
		Slug:       "developers-slug",
	}

	var actual models.GroupV1
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a group from its own key")
}

func TestGroupV1Request_SendsAFalseEmailForwardingSetting(t *testing.T) {
	// Bitbucket sets a setting the body leaves out to false, so false is sent as any other value.
	encoded, err := json.Marshal(models.GroupV1Request{Name: "developers"})
	require.NoError(t, err)

	assert.JSONEq(t, `{"email_forwarding_disabled": false, "name": "developers"}`, string(encoded))
}
