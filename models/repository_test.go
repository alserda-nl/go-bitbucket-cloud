package models_test

import (
	"encoding/json"
	"strings"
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
		"enforced_signed_commits": true,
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
		EnforcedSignedCommits: true,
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

func TestRepositoryRequest_SendsEveryFieldItHas(t *testing.T) {
	encoded, err := json.Marshal(models.RepositoryRequest{
		SCM:         "git",
		IsPrivate:   true,
		Project:     &models.ProjectKey{Key: "WEB"},
		Name:        "Website",
		Description: "The site",
		Website:     "https://example.com",
		Language:    "go",
		ForkPolicy:  models.ForkPolicyNoPublicForks,
		Links:       &models.AvatarLinks{Avatar: models.Link{Href: "data:image/png;base64,AAAA"}},
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"scm": "git",
		"is_private": true,
		"project": {"key": "WEB"},
		"name": "Website",
		"description": "The site",
		"website": "https://example.com",
		"language": "go",
		"fork_policy": "no_public_forks",
		"links": {"avatar": {"href": "data:image/png;base64,AAAA"}}
	}`, string(encoded))
}

func TestForkRequest_SendsIsPrivateAndOnlyTheOtherFieldsItHas(t *testing.T) {
	cases := []struct {
		name     string
		fork     models.ForkRequest
		expected string
	}{
		{
			name: "a fork into another workspace and project",
			fork: models.ForkRequest{
				IsPrivate: true,
				Name:      "website fork",
				Project:   &models.ProjectKey{Key: "WEB"},
				Workspace: &models.WorkspaceSlug{Slug: "partner"},
			},
			expected: `{"is_private": true, "name": "website fork", "project": {"key": "WEB"}, "workspace": {"slug": "partner"}}`,
		},
		{
			name:     "a fork that names nothing",
			fork:     models.ForkRequest{},
			expected: `{"is_private": false}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, err := json.Marshal(testCase.fork)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(actual), "json.Marshal(%+v)", testCase.fork)
		})
	}
}

func TestRepository_DecodesAForksParent(t *testing.T) {
	var actual models.Repository
	require.NoError(t, json.Unmarshal(readSample(t, "forked-repository.json"), &actual))

	require.NotNil(t, actual.Parent, "json.Unmarshal of forked-repository.json should read the parent")
	assert.NotEmpty(t, actual.Parent.FullName, "the parent's full name")
	assert.Empty(t, fieldsLostDecoding[models.Repository](t, "forked-repository.json"), "json.Unmarshal of forked-repository.json into a models.Repository should keep every field")
}

// TestRepository_ANullEnforcedSignedCommitsReadsAsFalse decodes the null an unset setting can answer.
func TestRepository_ANullEnforcedSignedCommitsReadsAsFalse(t *testing.T) {
	var actual models.Repository
	require.NoError(t, json.Unmarshal([]byte(`{"enforced_signed_commits": null}`), &actual))

	assert.False(t, actual.EnforcedSignedCommits, "json.Unmarshal of a null enforced_signed_commits should read as false")
}

func TestRepositoryUpdate_SendsOnlyTheFieldsItHas(t *testing.T) {
	cases := []struct {
		name     string
		update   models.RepositoryUpdate
		expected string
	}{
		{
			name:     "nothing set sends an empty object",
			update:   models.RepositoryUpdate{},
			expected: `{}`,
		},
		{
			name:     "a name alone renames",
			update:   models.RepositoryUpdate{Name: new("Website")},
			expected: `{"name": "Website"}`,
		},
		{
			name: "empty texts and false are sent",
			update: models.RepositoryUpdate{
				Description: new(""),
				Website:     new(""),
				Language:    new(""),
				IsPrivate:   new(false),
			},
			expected: `{"description": "", "website": "", "language": "", "is_private": false}`,
		},
		{
			name: "a fork policy, a project and an avatar",
			update: models.RepositoryUpdate{
				ForkPolicy: new(models.ForkPolicyNoForks),
				Project:    &models.ProjectKey{Key: "WEB"},
				Links:      &models.AvatarLinks{Avatar: models.Link{Href: "data:image/png;base64,AAAA"}},
			},
			expected: `{"fork_policy": "no_forks", "project": {"key": "WEB"}, "links": {"avatar": {"href": "data:image/png;base64,AAAA"}}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			encoded, err := json.Marshal(testCase.update)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expected, string(encoded), "json.Marshal of %+v", testCase.update)
		})
	}
}

func TestOverrideSettingsUpdate_SendsOnlyTheSettingsItHas(t *testing.T) {
	cases := []struct {
		name         string
		settings     models.OverrideSettingsUpdate
		expectedJSON string
	}{
		{
			name:         "the branching model alone",
			settings:     models.OverrideSettingsUpdate{BranchingModel: new(false)},
			expectedJSON: `{"branching_model": false}`,
		},
		{
			name:         "the default merge strategy alone",
			settings:     models.OverrideSettingsUpdate{DefaultMergeStrategy: new(true)},
			expectedJSON: `{"default_merge_strategy": true}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			encoded, err := json.Marshal(testCase.settings)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.expectedJSON, string(encoded), "json.Marshal(%+v)", testCase.settings)
		})
	}
}

func TestRepositorySlug_MakesTheSlugBitbucketMakesFromAName(t *testing.T) {
	cases := []struct {
		name         string
		repository   string
		expectedSlug string
	}{
		{
			name:         "a slug stays as it is",
			repository:   "xy-slug-a",
			expectedSlug: "xy-slug-a",
		},
		{
			name:         "capitals become lower case and spaces dashes",
			repository:   "XY Display Name",
			expectedSlug: "xy-display-name",
		},
		{
			name:         "other signs are dashes, one where several meet and none at the ends",
			repository:   "XY Mixed Case & Signs!",
			expectedSlug: "xy-mixed-case-signs",
		},
		{
			name:         "signs between letters and letters outside ASCII are dashes",
			repository:   "XY a&b c+d Ünïcode",
			expectedSlug: "xy-a-b-c-d-n-code",
		},
		{
			name:         "underscores and dots stay",
			repository:   "TFACC -- Odd_Name.v2 & Ünïcode!",
			expectedSlug: "tfacc-odd_name.v2-n-code",
		},
		{
			name:         "a name over 62 characters is cut at its last dash within them",
			repository:   "xy-segment-segment-segment-segment-segment-segment-segment-segment-segment-tail",
			expectedSlug: "xy-segment-segment-segment-segment-segment-segment-segment",
		},
		{
			name:         "a long name without a dash is cut at 62 characters",
			repository:   strings.Repeat("a", 70),
			expectedSlug: strings.Repeat("a", 62),
		},
		{
			name:         "a name of 62 characters stays whole",
			repository:   strings.Repeat("a", 62),
			expectedSlug: strings.Repeat("a", 62),
		},
		{
			name:         "a dash right after 62 characters keeps all 62",
			repository:   "xy" + strings.Repeat("-x", 40),
			expectedSlug: "xy" + strings.Repeat("-x", 30),
		},
		{
			name:         "a long name whose slug is short stays whole, as the cut is made on the slug",
			repository:   strings.Repeat("ab &&&& ", 12),
			expectedSlug: strings.TrimSuffix(strings.Repeat("ab-", 12), "-"),
		},
		{
			name:         "a sign at the start makes no dash",
			repository:   "!rr",
			expectedSlug: "rr",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := models.RepositorySlug(testCase.repository)

			assert.Equal(t, testCase.expectedSlug, actual, "RepositorySlug(%q)", testCase.repository)
		})
	}
}
