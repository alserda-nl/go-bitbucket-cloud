package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestDefaultReviewer_DecodingKeepsEveryRecordedField(t *testing.T) {
	var page struct {
		Values []json.RawMessage `json:"values"`
	}
	require.NoError(t, json.Unmarshal(readSample(t, "project-default-reviewers.json"), &page))
	require.NotEmpty(t, page.Values)

	for _, value := range page.Values {
		var reviewer models.DefaultReviewer
		require.NoError(t, json.Unmarshal(value, &reviewer))

		assert.Empty(t, missingFields(t, value, &reviewer), "json.Unmarshal of a project's default reviewer into a models.DefaultReviewer should keep every field")
	}
}

func TestDefaultReviewer_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{"reviewer_type": "project", "type": "default_reviewer", "user": {"display_name": "Jane", "uuid": "{11111111-2222-4333-8444-555555555555}"}}`
	expected := models.DefaultReviewer{
		ReviewerType: "project",
		Type:         "default_reviewer",
		User: models.Account{
			DisplayName: "Jane",
			UUID:        "{11111111-2222-4333-8444-555555555555}",
		},
	}

	var actual models.DefaultReviewer
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}
