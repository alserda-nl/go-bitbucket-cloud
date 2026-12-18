package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestWorkspaceMembership_DecodingKeepsEveryRecordedField(t *testing.T) {
	var page struct {
		Values []json.RawMessage `json:"values"`
	}
	require.NoError(t, json.Unmarshal(readSample(t, "workspace-members.json"), &page))
	require.NotEmpty(t, page.Values, "workspace-members.json should hold a member")

	var decoded models.WorkspaceMembership
	require.NoError(t, json.Unmarshal(page.Values[0], &decoded))

	assert.Empty(t, missingFields(t, page.Values[0], &decoded), "json.Unmarshal of a member of workspace-members.json into a models.WorkspaceMembership should keep every field")
}

// TestWorkspaceMembership_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so
// a field whose JSON tag names a neighbour's key fails.
func TestWorkspaceMembership_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"links": {"self": {"href": "https://self"}},
		"type": "workspace_membership",
		"user": {"account_id": "557058:account", "display_name": "Ada Lovelace", "nickname": "ada", "type": "user", "uuid": "{user}"},
		"workspace": {"name": "Acme", "slug": "acme", "type": "workspace", "uuid": "{workspace}"}
	}`
	expected := models.WorkspaceMembership{
		Links: models.SelfLinks{Self: models.Link{Href: "https://self"}},
		Type:  "workspace_membership",
		User: models.Account{
			AccountID:   "557058:account",
			DisplayName: "Ada Lovelace",
			Nickname:    "ada",
			Type:        "user",
			UUID:        "{user}",
		},
		Workspace: models.Workspace{
			Name: "Acme",
			Slug: "acme",
			Type: "workspace",
			UUID: "{workspace}",
		},
	}

	var actual models.WorkspaceMembership
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a membership from its own key")
}
