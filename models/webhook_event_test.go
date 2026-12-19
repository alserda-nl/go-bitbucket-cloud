package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestWebhookEvent_DecodingKeepsEveryRecordedField(t *testing.T) {
	for _, sample := range []string{"hook-events-repository.json", "hook-events-workspace.json"} {
		var page struct {
			Values []json.RawMessage `json:"values"`
		}
		require.NoError(t, json.Unmarshal(readSample(t, sample), &page))
		require.NotEmpty(t, page.Values, sample)

		for _, value := range page.Values {
			var event models.WebhookEvent
			require.NoError(t, json.Unmarshal(value, &event))

			assert.Empty(t, missingFields(t, value, &event), "json.Unmarshal of an event of %s into a models.WebhookEvent should keep every field", sample)
		}
	}
}

func TestWebhookEvent_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{"category": "Repository", "description": "Whenever a push occurs", "event": "repo:push", "label": "Push"}`
	expected := models.WebhookEvent{
		Category:    "Repository",
		Description: "Whenever a push occurs",
		Event:       "repo:push",
		Label:       "Push",
	}

	var actual models.WebhookEvent
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}
