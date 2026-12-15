package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestRepository_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.Repository](t, "repository.json"), "json.Unmarshal of repository.json into a models.Repository should keep every field")
}

// TestRepository_EachFieldDecodesFromItsOwnKey decodes a document whose values all differ, a fork's
// parent included, so a field whose JSON tag names a neighbour's key fails.
func TestRepository_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{
		"created_on": "2026-10-14T07:44:56Z",
		"description": "the description",
		"enforced_signed_commits": null,
		"fork_policy": "no_public_forks",
		"full_name": "acme/website",
		"is_private": true,
		"language": "go",
		"links": {
			"avatar": {"href": "avatar"}, "branches": {"href": "branches"},
			"clone": [{"href": "https clone", "name": "https"}, {"href": "ssh clone", "name": "ssh"}],
			"commits": {"href": "commits"}, "downloads": {"href": "downloads"}, "forks": {"href": "forks"},
			"hooks": {"href": "hooks"}, "html": {"href": "html"}, "pullrequests": {"href": "pull requests"},
			"self": {"href": "self"}, "source": {"href": "source"}, "tags": {"href": "tags"}, "watchers": {"href": "watchers"}
		},
		"mainbranch": {"name": "main", "type": "branch"},
		"name": "Website",
		"override_settings": {"branching_model": true, "default_merge_strategy": false},
		"owner": {"display_name": "owner name", "type": "team", "username": "owner", "uuid": "{owner}"},
		"parent": {"full_name": "acme/upstream", "name": "upstream", "type": "repository", "uuid": "{parent}"},
		"project": {"key": "WEB", "name": "project name", "type": "project", "uuid": "{project}"},
		"scm": "git",
		"size": 1234,
		"slug": "website",
		"type": "repository",
		"updated_on": "2026-10-15T08:00:00Z",
		"uuid": "{repository}",
		"website": "https://example.com",
		"workspace": {"name": "workspace name", "slug": "acme", "type": "workspace", "uuid": "{workspace}"}
	}`
	expected := models.Repository{
		CreatedOn:             time.Date(2026, 10, 14, 7, 44, 56, 0, time.UTC),
		Description:           "the description",
		EnforcedSignedCommits: json.RawMessage("null"),
		ForkPolicy:            "no_public_forks",
		FullName:              "acme/website",
		IsPrivate:             true,
		Language:              "go",
		Links: models.RepositoryLinks{
			Avatar:   models.Link{Href: "avatar"},
			Branches: models.Link{Href: "branches"},
			Clone: []models.CloneLink{
				{
					Href: "https clone",
					Name: "https",
				},
				{
					Href: "ssh clone",
					Name: "ssh",
				},
			},
			Commits:      models.Link{Href: "commits"},
			Downloads:    models.Link{Href: "downloads"},
			Forks:        models.Link{Href: "forks"},
			Hooks:        models.Link{Href: "hooks"},
			HTML:         models.Link{Href: "html"},
			PullRequests: models.Link{Href: "pull requests"},
			Self:         models.Link{Href: "self"},
			Source:       models.Link{Href: "source"},
			Tags:         models.Link{Href: "tags"},
			Watchers:     models.Link{Href: "watchers"},
		},
		MainBranch: models.Branch{Name: "main", Type: "branch"},
		Name:       "Website",
		OverrideSettings: models.OverrideSettings{
			BranchingModel: true,
		},
		Owner: models.Account{
			DisplayName: "owner name",
			Type:        "team",
			Username:    "owner",
			UUID:        "{owner}",
		},
		Parent: &models.Repository{
			FullName: "acme/upstream",
			Name:     "upstream",
			Type:     "repository",
			UUID:     "{parent}",
		},
		Project: models.Project{
			Key:  "WEB",
			Name: "project name",
			Type: "project",
			UUID: "{project}",
		},
		SCM:       "git",
		Size:      1234,
		Slug:      "website",
		Type:      "repository",
		UpdatedOn: time.Date(2026, 10, 15, 8, 0, 0, 0, time.UTC),
		UUID:      "{repository}",
		Website:   "https://example.com",
		Workspace: models.Workspace{
			Name: "workspace name",
			Slug: "acme",
			Type: "workspace",
			UUID: "{workspace}",
		},
	}

	var actual models.Repository
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual, "json.Unmarshal should fill each field of a repository from its own key")
}

func TestRepositoryRequest_SendsIsPrivateAndLeavesOutAProjectItHasNot(t *testing.T) {
	// A repository created without is_private is public.
	encoded, err := json.Marshal(models.RepositoryRequest{SCM: "git"})
	require.NoError(t, err)

	assert.JSONEq(t, `{"scm": "git", "is_private": false}`, string(encoded))
}
