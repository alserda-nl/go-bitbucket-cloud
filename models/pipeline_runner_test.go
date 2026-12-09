package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestRunner_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelineRunner](t, "runner.json"), "json.Unmarshal of runner.json into a models.Runner should keep every field")
}

// TestRunner_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, the create
// answer's secret included, so a field whose JSON tag names a neighbour's key fails.
func TestRunner_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"created_on": "2026-10-25T21:19:35Z",
		"labels": ["self.hosted", "linux", "custom"],
		"name": "the name",
		"oauth_client": {"audience": "the audience", "id": "the id", "secret": "the secret", "token_endpoint": "the endpoint"},
		"state": {"cordoned": true, "status": "ONLINE", "updated_on": "2026-10-26T08:00:00Z", "version": {"version": "6.1.2"}},
		"updated_on": "2026-10-27T09:00:00Z",
		"uuid": "{runner}"
	}`
	expected := models.PipelineRunner{
		CreatedOn: time.Date(2026, 10, 25, 21, 19, 35, 0, time.UTC),
		Labels:    []string{"self.hosted", "linux", "custom"},
		Name:      "the name",
		OAuthClient: models.PipelineRunnerOAuthClient{
			Audience:      "the audience",
			ID:            "the id",
			Secret:        "the secret",
			TokenEndpoint: "the endpoint",
		},
		State: models.PipelineRunnerState{
			Cordoned:  true,
			Status:    "ONLINE",
			UpdatedOn: time.Date(2026, 10, 26, 8, 0, 0, 0, time.UTC),
			Version:   &models.PipelineRunnerVersion{Version: "6.1.2"},
		},
		UpdatedOn: time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC),
		UUID:      "{runner}",
	}

	var actual models.PipelineRunner
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a runner from its own key")
}
