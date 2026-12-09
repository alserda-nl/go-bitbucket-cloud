package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestEnvironment_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.DeploymentEnvironment](t, "environment.json"), "json.Unmarshal of environment.json into a models.Environment should keep every field")
}

// TestEnvironment_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field
// whose JSON tag names a neighbour's key fails.
func TestEnvironment_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"category": {"name": "Review"},
		"deployment_gate_enabled": true,
		"environment_lock_enabled": true,
		"environment_type": {"name": "Production", "rank": 2, "type": "deployment_environment_type"},
		"hidden": true,
		"lock": {"name": "OPEN", "type": "deployment_environment_lock_open"},
		"name": "review",
		"rank": 3,
		"restrictions": {"admin_only": true, "type": "deployment_restrictions_configuration"},
		"slug": "review-slug",
		"type": "deployment_environment",
		"uuid": "{environment}"
	}`
	expected := models.DeploymentEnvironment{
		Category:               models.DeploymentEnvironmentCategory{Name: "Review"},
		DeploymentGateEnabled:  true,
		EnvironmentLockEnabled: true,
		EnvironmentType: models.DeploymentEnvironmentType{
			Name: models.DeploymentEnvironmentTypeProduction,
			Rank: 2,
			Type: "deployment_environment_type",
		},
		Hidden: true,
		Lock: models.DeploymentEnvironmentLock{
			Name: "OPEN",
			Type: "deployment_environment_lock_open",
		},
		Name: "review",
		Rank: 3,
		Restrictions: models.DeploymentEnvironmentRestrictions{
			AdminOnly: true,
			Type:      "deployment_restrictions_configuration",
		},
		Slug: "review-slug",
		Type: "deployment_environment",
		UUID: "{environment}",
	}

	var actual models.DeploymentEnvironment
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of an environment from its own key")
}

func TestEnvironmentRequest_NamesTheTypeByItsName(t *testing.T) {
	encoded, err := json.Marshal(models.DeploymentEnvironmentRequest{
		Name:            "review",
		EnvironmentType: models.DeploymentEnvironmentTypeName{Name: models.DeploymentEnvironmentTypeTest},
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"name": "review", "environment_type": {"name": "Test"}}`, string(encoded))
}

func TestEnvironmentRequest_SendsItsRestrictions(t *testing.T) {
	encoded, err := json.Marshal(models.DeploymentEnvironmentRequest{
		Name:            "production",
		EnvironmentType: models.DeploymentEnvironmentTypeName{Name: models.DeploymentEnvironmentTypeProduction},
		Restrictions:    &models.DeploymentEnvironmentRestrictionsRequest{AdminOnly: true},
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"name": "production", "environment_type": {"name": "Production"}, "restrictions": {"admin_only": true}}`, string(encoded))
}

func TestEnvironmentChange_SendsOnlyWhatChanges(t *testing.T) {
	cases := []struct {
		name     string
		change   models.DeploymentEnvironmentChange
		expected string
	}{
		{
			name:     "a name alone renames",
			change:   models.DeploymentEnvironmentChange{Name: new("acc")},
			expected: `{"name": "acc"}`,
		},
		{
			name:     "restrictions send admin_only false too",
			change:   models.DeploymentEnvironmentChange{Restrictions: &models.DeploymentEnvironmentRestrictionsRequest{}},
			expected: `{"restrictions": {"admin_only": false}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			encoded, err := json.Marshal(testCase.change)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(encoded), "json.Marshal of %+v", testCase.change)
		})
	}
}

func TestDeploymentEnvironmentSlug_MakesTheSlugBitbucketMakesFromAName(t *testing.T) {
	cases := []struct {
		name         string
		environment  string
		expectedSlug string
	}{
		{
			name:         "capitals become lower case",
			environment:  "Test",
			expectedSlug: "test",
		},
		{
			name:         "spaces become dashes",
			environment:  "My Review App",
			expectedSlug: "my-review-app",
		},
		{
			name:         "a trailing space becomes a dash too",
			environment:  "Production ",
			expectedSlug: "production-",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := models.DeploymentEnvironmentSlug(testCase.environment)

			assert.Equal(t, testCase.expectedSlug, actual, "DeploymentEnvironmentSlug(%q)", testCase.environment)
		})
	}
}
