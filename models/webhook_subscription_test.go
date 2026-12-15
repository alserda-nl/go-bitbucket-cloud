package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestWebhook_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.WebhookSubscription](t, "webhook.json"), "json.Unmarshal of webhook.json into a models.Webhook should keep every field")
}

// TestWebhook_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, so a field
// whose JSON tag names a neighbour's key fails.
func TestWebhook_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"active": true,
		"created_at": "2026-10-19T17:32:44Z",
		"description": "the description",
		"events": ["repo:push"],
		"history_enabled": true,
		"links": {"self": {"href": "self"}},
		"read_only": true,
		"secret_set": true,
		"skip_cert_verification": true,
		"source": null,
		"subject": {
			"full_name": "acme/website",
			"links": {"avatar": {"href": "subject avatar"}, "html": {"href": "subject html"}, "self": {"href": "subject self"}},
			"name": "the subject",
			"slug": "the-slug",
			"type": "repository",
			"uuid": "{subject}"
		},
		"type": "webhook_subscription",
		"url": "https://example.com/hook",
		"uuid": "{webhook}"
	}`
	expected := models.WebhookSubscription{
		Active:         true,
		CreatedAt:      time.Date(2026, 10, 19, 17, 32, 44, 0, time.UTC),
		Description:    "the description",
		Events:         []string{"repo:push"},
		HistoryEnabled: true,
		Links:          models.WebhookSubscriptionLinks{Self: models.Link{Href: "self"}},
		ReadOnly:       true,
		SecretSet:      true,
		Source:         json.RawMessage("null"),
		Subject: models.WebhookSubscriptionSubject{
			FullName: "acme/website",
			Links: models.AccountLinks{
				Avatar: models.Link{Href: "subject avatar"},
				HTML:   models.Link{Href: "subject html"},
				Self:   models.Link{Href: "subject self"},
			},
			Name: "the subject",
			Slug: "the-slug",
			Type: "repository",
			UUID: "{subject}",
		},
		SkipCertVerification: true,
		Type:                 "webhook_subscription",
		URL:                  "https://example.com/hook",
		UUID:                 "{webhook}",
	}

	var actual models.WebhookSubscription
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a webhook from its own key")
}
