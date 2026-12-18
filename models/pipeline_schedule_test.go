package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPipelineSchedule_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelineSchedule](t, "pipeline-schedule.json"), "json.Unmarshal of pipeline-schedule.json into a models.PipelineSchedule should keep every field")
}

// TestPipelineSchedule_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so
// a field whose JSON tag names a neighbour's key fails.
func TestPipelineSchedule_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"created_on": "2026-10-16T04:40:47Z",
		"cron_pattern": "0 0 3 29 2 ? *",
		"enabled": true,
		"target": {
			"ref_name": "main",
			"ref_type": "branch",
			"selector": {"pattern": "nightly", "type": "custom"},
			"type": "pipeline_ref_target"
		},
		"type": "pipeline_schedule",
		"updated_on": "2026-10-17T05:00:00Z",
		"uuid": "{schedule}"
	}`
	expected := models.PipelineSchedule{
		CreatedOn:   time.Date(2026, 10, 16, 4, 40, 47, 0, time.UTC),
		CronPattern: "0 0 3 29 2 ? *",
		Enabled:     true,
		Target: models.PipelineScheduleTarget{
			RefName: "main",
			RefType: "branch",
			Selector: models.PipelineSelector{
				Pattern: "nightly",
				Type:    "custom",
			},
			Type: "pipeline_ref_target",
		},
		Type:      "pipeline_schedule",
		UpdatedOn: time.Date(2026, 10, 17, 5, 0, 0, 0, time.UTC),
		UUID:      "{schedule}",
	}

	var actual models.PipelineSchedule
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a schedule from its own key")
}

func TestPipelineScheduleRequest_SendsEnabledAndTheTypesBitbucketWasSent(t *testing.T) {
	cases := []struct {
		name     string
		schedule models.PipelineScheduleRequest
		expected string
	}{
		{
			name: "a disabled schedule of a custom pipeline",
			schedule: models.PipelineScheduleRequest{
				CronPattern: "0 0 * * * ? *",
				Target: models.PipelineScheduleTarget{
					RefName: "main",
					RefType: "branch",
					Selector: models.PipelineSelector{
						Pattern: "nightly",
						Type:    "custom",
					},
				},
			},
			expected: `{
				"cron_pattern": "0 0 * * * ? *",
				"enabled": false,
				"target": {"ref_name": "main", "ref_type": "branch", "selector": {"pattern": "nightly", "type": "custom"}, "type": "pipeline_ref_target"},
				"type": "pipeline_schedule"
			}`,
		},
		{
			name: "the default pipeline goes without a pattern",
			schedule: models.PipelineScheduleRequest{
				CronPattern: "0 30 2 ? * MON *",
				Enabled:     true,
				Target: models.PipelineScheduleTarget{
					RefName:  "develop",
					RefType:  "branch",
					Selector: models.PipelineSelector{Type: "default"},
				},
			},
			expected: `{
				"cron_pattern": "0 30 2 ? * MON *",
				"enabled": true,
				"target": {"ref_name": "develop", "ref_type": "branch", "selector": {"type": "default"}, "type": "pipeline_ref_target"},
				"type": "pipeline_schedule"
			}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.schedule)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(actual), "json.Marshal(%+v)", testCase.schedule)
		})
	}
}

func TestPipelineScheduleUpdate_SendsOnlyEnabled(t *testing.T) {
	actual, err := json.Marshal(models.PipelineScheduleUpdate{Enabled: false})
	require.NoError(t, err)

	assert.JSONEq(t, `{"enabled": false}`, string(actual), "json.Marshal of a schedule's update should send enabled alone, false included")
}
