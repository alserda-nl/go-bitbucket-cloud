package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestBranchRestriction_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.BranchRestriction](t, "branch-restriction.json"), "json.Unmarshal of branch-restriction.json into a models.BranchRestriction should keep every field")
}

// TestBranchRestriction_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so
// a field whose JSON tag names a neighbour's key fails.
func TestBranchRestriction_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"branch_match_kind": "branching_model",
		"branch_type": "production",
		"groups": [{"slug": "developers"}],
		"id": 42,
		"kind": "require_approvals_to_merge",
		"links": {"self": {"href": "https://self"}},
		"pattern": "release/*",
		"pipelines_source_branches": ["develop"],
		"type": "branchrestriction",
		"users": [{"uuid": "{user}"}],
		"value": 2
	}`
	expected := models.BranchRestriction{
		BranchMatchKind:         models.BranchMatchKindBranchingModel,
		BranchType:              "production",
		Groups:                  []models.Group{{Slug: "developers"}},
		ID:                      42,
		Kind:                    "require_approvals_to_merge",
		Links:                   models.SelfLinks{Self: models.Link{Href: "https://self"}},
		Pattern:                 "release/*",
		PipelinesSourceBranches: []string{"develop"},
		Type:                    "branchrestriction",
		Users:                   []models.Account{{UUID: "{user}"}},
		Value:                   new(2),
	}

	var actual models.BranchRestriction
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a branch restriction from its own key")
}

func TestBranchRestrictionRequest_SendsEveryListSoAnUpdateEmptiesWhatItLeavesOut(t *testing.T) {
	cases := []struct {
		name        string
		restriction models.BranchRestrictionRequest
		expected    string
	}{
		{
			name: "nil lists go as empty ones",
			restriction: models.BranchRestrictionRequest{
				BranchMatchKind: models.BranchMatchKindGlob,
				Kind:            "push",
				Pattern:         "main",
			},
			expected: `{"branch_match_kind": "glob", "groups": [], "kind": "push", "pattern": "main", "pipelines_source_branches": [], "users": [], "value": null}`,
		},
		{
			name: "a branch type goes without a pattern's value",
			restriction: models.BranchRestrictionRequest{
				BranchMatchKind:         models.BranchMatchKindBranchingModel,
				BranchType:              "production",
				Groups:                  []models.GroupSlug{{Slug: "developers"}},
				Kind:                    "push",
				PipelinesSourceBranches: []string{"develop"},
				Users:                   []models.AccountUUID{{UUID: "{user}"}},
			},
			expected: `{"branch_match_kind": "branching_model", "branch_type": "production", "groups": [{"slug": "developers"}], "kind": "push", "pattern": "", "pipelines_source_branches": ["develop"], "users": [{"uuid": "{user}"}], "value": null}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.restriction)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(actual), "json.Marshal(%+v)", testCase.restriction)
		})
	}
}
