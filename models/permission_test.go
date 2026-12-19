package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestUserPermission_DecodingKeepsEveryRecordedField(t *testing.T) {
	for _, sample := range []string{"repository-user-permission.json", "project-user-permission.json"} {
		assert.Empty(t, fieldsLostDecoding[models.UserPermission](t, sample), "json.Unmarshal of %s into a models.UserPermission should keep every field", sample)
	}
}

func TestGroupPermission_DecodingKeepsEveryRecordedField(t *testing.T) {
	for _, sample := range []string{"repository-group-permission.json", "project-group-permission.json"} {
		assert.Empty(t, fieldsLostDecoding[models.GroupPermission](t, sample), "json.Unmarshal of %s into a models.GroupPermission should keep every field", sample)
	}
}

func TestUserPermission_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"links": {"self": {"href": "https://api.bitbucket.org/2.0/workspaces/acme/projects/WEB/permissions-config/users/557058:abc"}},
		"permission": "create-repo",
		"type": "project_user_permission",
		"user": {"account_id": "557058:abc", "uuid": "{11111111-2222-4333-8444-555555555555}"}
	}`
	expected := models.UserPermission{
		Links: models.SelfLinks{
			Self: models.Link{Href: "https://api.bitbucket.org/2.0/workspaces/acme/projects/WEB/permissions-config/users/557058:abc"},
		},
		Permission: models.PermissionCreateRepo,
		Type:       "project_user_permission",
		User: models.Account{
			AccountID: "557058:abc",
			UUID:      "{11111111-2222-4333-8444-555555555555}",
		},
	}

	var actual models.UserPermission
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}

func TestGroupPermission_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"group": {
			"account_privilege": "admin",
			"default_permission": "write",
			"email_forwarding_disabled": true,
			"full_slug": "acme:developers",
			"links": {
				"html": {"href": "https://bitbucket.org/acme/workspace/settings/groups/developers"},
				"self": {"href": "https://api.bitbucket.org/1.0/groups/acme/developers"}
			},
			"name": "Developers",
			"owner": {"type": "team", "username": "acme"},
			"slug": "developers",
			"type": "group",
			"workspace": {"slug": "acme"}
		},
		"links": {"self": {"href": "https://api.bitbucket.org/2.0/repositories/acme/website/permissions-config/groups/developers"}},
		"permission": "admin",
		"type": "repository_group_permission"
	}`
	expected := models.GroupPermission{
		Group: models.Group{
			AccountPrivilege:        "admin",
			DefaultPermission:       "write",
			EmailForwardingDisabled: true,
			FullSlug:                "acme:developers",
			Links: models.GroupLinks{
				HTML: models.Link{Href: "https://bitbucket.org/acme/workspace/settings/groups/developers"},
				Self: models.Link{Href: "https://api.bitbucket.org/1.0/groups/acme/developers"},
			},
			Name: "Developers",
			Owner: models.Account{
				Type:     "team",
				Username: "acme",
			},
			Slug:      "developers",
			Type:      "group",
			Workspace: models.Workspace{Slug: "acme"},
		},
		Links: models.SelfLinks{
			Self: models.Link{Href: "https://api.bitbucket.org/2.0/repositories/acme/website/permissions-config/groups/developers"},
		},
		Permission: models.PermissionAdmin,
		Type:       "repository_group_permission",
	}

	var actual models.GroupPermission
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}
