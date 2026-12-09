package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPipelinesConfig_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelinesConfig](t, "pipelines-config.json"), "json.Unmarshal of pipelines-config.json into a models.PipelinesConfig should keep every field")
}

func TestPipelinesConfigRequest_SendsFalseToo(t *testing.T) {
	encoded, err := json.Marshal(models.PipelinesConfigRequest{})
	require.NoError(t, err)

	assert.JSONEq(t, `{"enabled": false}`, string(encoded))
}
