package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestBranchingModel_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.BranchingModelSettings](t, "branching-model-settings.json"), "json.Unmarshal of branching-model-settings.json into a models.BranchingModelSettings should keep every field")
}

// TestBranchingModel_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a
// field whose JSON tag names a neighbour's key fails.
func TestBranchingModel_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"branch_types": [{"enabled": true, "kind": "feature", "prefix": "feat/"}],
		"default_branch_deletion": "true",
		"development": {"is_valid": false, "name": "develop", "use_mainbranch": false},
		"links": {"self": {"href": "https://self"}},
		"production": {"enabled": true, "is_valid": true, "name": null, "use_mainbranch": true},
		"type": "branching_model_settings"
	}`
	deletion := models.StringBool(true)
	expected := models.BranchingModelSettings{
		BranchTypes: []models.BranchType{
			{
				Enabled: true,
				Kind:    models.BranchTypeFeature,
				Prefix:  "feat/",
			},
		},
		DefaultBranchDeletion: &deletion,
		Development: models.BranchingModelBranch{
			IsValid: new(bool),
			Name:    new("develop"),
		},
		Links: models.SelfLinks{Self: models.Link{Href: "https://self"}},
		Production: models.BranchingModelBranch{
			Enabled:       new(true),
			IsValid:       new(true),
			UseMainBranch: true,
		},
		Type: "branching_model_settings",
	}

	var actual models.BranchingModelSettings
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a branching model from its own key")
}

func TestStringBool_TravelsAsTheStringTrueOrFalse(t *testing.T) {
	cases := []struct {
		name     string
		value    models.StringBool
		expected string
	}{
		{
			name:     "true is the string true",
			value:    true,
			expected: `"true"`,
		},
		{
			name:     "false is the string false",
			value:    false,
			expected: `"false"`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			encoded, err := json.Marshal(testCase.value)
			require.NoError(t, err)
			assert.Equal(t, testCase.expected, string(encoded), "json.Marshal(%v)", testCase.value)

			var actual models.StringBool
			require.NoError(t, json.Unmarshal(encoded, &actual))
			assert.Equal(t, testCase.value, actual, "json.Unmarshal(%s)", encoded)
		})
	}
}

func TestStringBool_RefusesAnythingButTheTwoStrings(t *testing.T) {
	cases := []struct {
		name     string
		document string
	}{
		{
			name:     "a JSON true",
			document: `true`,
		},
		{
			name:     "another string",
			document: `"yes"`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var actual models.StringBool

			assert.Error(t, json.Unmarshal([]byte(testCase.document), &actual), "json.Unmarshal(%s)", testCase.document)
		})
	}
}

func TestBranchingModelBranchUpdate_SendsWhatItSetsAndANullNameNextToTheMainBranch(t *testing.T) {
	cases := []struct {
		name     string
		update   models.BranchingModelBranchUpdate
		expected string
	}{
		{
			name:     "the main branch clears a stored name",
			update:   models.BranchingModelBranchUpdate{UseMainBranch: new(true)},
			expected: `{"name":null,"use_mainbranch":true}`,
		},
		{
			name: "a named branch",
			update: models.BranchingModelBranchUpdate{
				Name:          new("develop"),
				UseMainBranch: new(false),
			},
			expected: `{"name":"develop","use_mainbranch":false}`,
		},
		{
			name:     "only enabled, which keeps the branch",
			update:   models.BranchingModelBranchUpdate{Enabled: new(true)},
			expected: `{"enabled":true}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.update)

			require.NoError(t, err)
			assert.JSONEq(t, testCase.expected, string(actual))
		})
	}
}
