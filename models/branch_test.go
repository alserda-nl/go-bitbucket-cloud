package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestBranch_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.Branch](t, "branch.json"), "json.Unmarshal of branch.json into a models.Branch should keep every field")
}

// TestBranch_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field
// whose JSON tag names a neighbour's key fails.
func TestBranch_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"default_merge_strategy": "squash",
		"links": {
			"commits": {"href": "https://commits"},
			"html": {"href": "https://html"},
			"pullrequest_create": {"href": "https://create"},
			"self": {"href": "https://self"}
		},
		"merge_strategies": ["merge_commit", "squash"],
		"name": "feature/login",
		"sync_strategies": ["rebase"],
		"target": {"hash": "abc", "date": "2026-10-25T21:19:35+00:00", "type": "commit"},
		"type": "branch"
	}`
	expected := models.Branch{
		DefaultMergeStrategy: "squash",
		Links: &models.BranchLinks{
			Commits:           models.Link{Href: "https://commits"},
			HTML:              models.Link{Href: "https://html"},
			PullRequestCreate: models.Link{Href: "https://create"},
			Self:              models.Link{Href: "https://self"},
		},
		MergeStrategies: []string{"merge_commit", "squash"},
		Name:            "feature/login",
		SyncStrategies:  []string{"rebase"},
		Target: &models.Commit{
			Date: time.Date(2026, 10, 25, 21, 19, 35, 0, time.UTC),
			Hash: "abc",
			Type: "commit",
		},
		Type: "branch",
	}

	var actual models.Branch
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected.Target.Date.Unix(), actual.Target.Date.Unix())
	actual.Target.Date = expected.Target.Date
	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a branch from its own key")
}

func TestBranch_AMainBranchEncodesInTheShortFormARepositoryGives(t *testing.T) {
	encoded, err := json.Marshal(models.Branch{Name: "main", Type: "branch"})
	require.NoError(t, err)

	assert.JSONEq(t, `{"name": "main", "type": "branch"}`, string(encoded))
}
