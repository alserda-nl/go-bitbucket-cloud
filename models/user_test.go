package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestUser_DecodingKeepsEveryRecordedField(t *testing.T) {
	for _, sample := range []string{"user.json", "user-lookup.json"} {
		assert.Empty(t, fieldsLostDecoding[models.User](t, sample), "json.Unmarshal of %s into a models.User should keep every field", sample)
	}
}

func TestUser_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"account_id": "557058:account",
		"account_status": "active",
		"created_on": "2020-06-08T08:28:16Z",
		"display_name": "Display Name",
		"has_2fa_enabled": true,
		"is_staff": true,
		"links": {
			"avatar": {"href": "avatar"}, "hooks": {"href": "hooks"}, "html": {"href": "html"},
			"repositories": {"href": "repositories"}, "self": {"href": "self"}, "snippets": {"href": "snippets"}
		},
		"location": "Amsterdam",
		"nickname": "chosen-name",
		"type": "user",
		"username": "user-name",
		"uuid": "{3f8a6b1e-0000-4000-8000-000000000001}"
	}`
	enabled := true
	location := "Amsterdam"
	expected := models.User{
		AccountID:     "557058:account",
		AccountStatus: "active",
		CreatedOn:     time.Date(2020, 6, 8, 8, 28, 16, 0, time.UTC),
		DisplayName:   "Display Name",
		Has2FAEnabled: &enabled,
		IsStaff:       true,
		Links: models.UserLinks{
			Avatar:       models.Link{Href: "avatar"},
			Hooks:        models.Link{Href: "hooks"},
			HTML:         models.Link{Href: "html"},
			Repositories: models.Link{Href: "repositories"},
			Self:         models.Link{Href: "self"},
			Snippets:     models.Link{Href: "snippets"},
		},
		Location: &location,
		Nickname: "chosen-name",
		Type:     "user",
		Username: "user-name",
		UUID:     "{3f8a6b1e-0000-4000-8000-000000000001}",
	}

	var actual models.User
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}

func TestEmail_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"email": "someone@example.com",
		"is_confirmed": true,
		"is_primary": false,
		"links": {"self": {"href": "self"}},
		"type": "email"
	}`
	expected := models.Email{
		Email:       "someone@example.com",
		IsConfirmed: true,
		IsPrimary:   false,
		Links:       models.SelfLinks{Self: models.Link{Href: "self"}},
		Type:        "email",
	}

	var actual models.Email
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}
