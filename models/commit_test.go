package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// commitsPage is a page of the commits list, as commits.json holds one.
type commitsPage struct {
	// Pagelen is the page's size.
	Pagelen int `json:"pagelen"`
	// Values are the page's commits.
	Values []models.Commit `json:"values"`
}

func TestCommit_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[commitsPage](t, "commits.json"), "json.Unmarshal of commits.json into models.Commit values should keep every field")
}

// TestCommit_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field
// whose JSON tag names a neighbour's key fails.
func TestCommit_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"author": {"raw": "Someone <someone@example.com>", "type": "author", "user": {"display_name": "Someone"}},
		"date": "2026-10-25T21:19:35Z",
		"hash": "abc",
		"links": {
			"approve": {"href": "https://approve"},
			"comments": {"href": "https://comments"},
			"diff": {"href": "https://diff"},
			"html": {"href": "https://html"},
			"patch": {"href": "https://patch"},
			"self": {"href": "https://self"},
			"statuses": {"href": "https://statuses"}
		},
		"message": "the message\n",
		"parents": [{"hash": "def", "type": "commit"}],
		"rendered": {"message": {"html": "<p>rendered</p>", "markup": "markdown", "raw": "rendered\n", "type": "rendered"}},
		"repository": {"full_name": "acme/website"},
		"summary": {"html": "<p>summary</p>", "markup": "markdown", "raw": "summary\n", "type": "rendered"},
		"type": "commit"
	}`
	expected := models.Commit{
		Author: models.CommitAuthor{
			Raw:  "Someone <someone@example.com>",
			Type: "author",
			User: &models.Account{DisplayName: "Someone"},
		},
		Date: time.Date(2026, 10, 25, 21, 19, 35, 0, time.UTC),
		Hash: "abc",
		Links: models.CommitLinks{
			Approve:  models.Link{Href: "https://approve"},
			Comments: models.Link{Href: "https://comments"},
			Diff:     models.Link{Href: "https://diff"},
			HTML:     models.Link{Href: "https://html"},
			Patch:    models.Link{Href: "https://patch"},
			Self:     models.Link{Href: "https://self"},
			Statuses: models.Link{Href: "https://statuses"},
		},
		Message: "the message\n",
		Parents: []models.Commit{{Hash: "def", Type: "commit"}},
		Rendered: &models.CommitRendered{Message: models.RenderedText{
			HTML:   "<p>rendered</p>",
			Markup: "markdown",
			Raw:    "rendered\n",
			Type:   "rendered",
		}},
		Repository: &models.Repository{FullName: "acme/website"},
		Summary: &models.RenderedText{
			HTML:   "<p>summary</p>",
			Markup: "markdown",
			Raw:    "summary\n",
			Type:   "rendered",
		},
		Type: "commit",
	}

	var actual models.Commit
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a commit from its own key")
}
