package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPipelineVariable_DecodingKeepsEveryRecordedField(t *testing.T) {
	samples := []string{
		"workspace-variable.json",
		"repository-variable.json",
		"deployment-variable.json",
		"deployment-variable-created.json",
	}

	for _, sample := range samples {
		t.Run(sample, func(t *testing.T) {
			assert.Empty(t, fieldsLostDecoding[models.PipelineVariable](t, sample), "json.Unmarshal of %s into a models.PipelineVariable should keep every field", sample)
		})
	}
}

// TestPipelineVariable_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, the
// fields of a deployment variable's create answer included, so a field whose JSON tag names a
// neighbour's key fails.
func TestPipelineVariable_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"accountUuid": "{account}",
		"environmentUuid": "{environment}",
		"key": "THE_KEY",
		"repositoryUuid": "{repository}",
		"scope": "REPOSITORY",
		"secured": true,
		"system": true,
		"type": "pipeline_variable",
		"uuid": "{variable}",
		"value": "the value"
	}`
	expected := models.PipelineVariable{
		AccountUUID:     "{account}",
		EnvironmentUUID: "{environment}",
		Key:             "THE_KEY",
		RepositoryUUID:  "{repository}",
		Scope:           models.VariableScopeRepository,
		Secured:         true,
		System:          true,
		Type:            "pipeline_variable",
		UUID:            "{variable}",
		Value:           "the value",
	}

	var actual models.PipelineVariable
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a variable from its own key")
}

func TestPipelineVariableRequest_SendsEveryField(t *testing.T) {
	// A create without secured fails, so secured false is sent too.
	encoded, err := json.Marshal(models.PipelineVariableRequest{Key: "TOKEN"})
	require.NoError(t, err)

	assert.JSONEq(t, `{"key": "TOKEN", "value": "", "secured": false}`, string(encoded))
}
