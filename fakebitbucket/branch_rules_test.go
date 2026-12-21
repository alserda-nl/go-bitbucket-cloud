package fakebitbucket_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The branching model's and the branch restrictions' paths in the repository seededSource makes.
const (
	modelSettings = "/2.0/repositories/acme/website/branching-model/settings"
	restrictions  = "/2.0/repositories/acme/website/branch-restrictions"
)

// The permissions-config of the repository seededSource makes and of its project.
const (
	websitePermissions    = "/2.0/repositories/acme/website/permissions-config"
	webProjectPermissions = "/2.0/workspaces/acme/projects/WEB/permissions-config"
)

// seededGroup seeds a group in repository's workspace and returns it.
func seededGroup(fake *fakebitbucket.Server, repository models.Repository) models.Group {
	return fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(repository.Workspace)))
}

// grantGroup gives group permission through the permissions-config at address.
func grantGroup(t *testing.T, fake *fakebitbucket.Server, address string, group models.Group, permission string) {
	t.Helper()

	granted := sendBody(t, fake, http.MethodPut, fmt.Sprintf("%s/groups/%s", address, group.Slug), fmt.Sprintf(`{"permission": %q}`, permission))
	require.Equal(t, http.StatusOK, granted.status)
}

// groupSlugs returns the slugs of the groups a restriction's answer excepts.
func groupSlugs(t *testing.T, restriction map[string]any) []string {
	t.Helper()

	var answer struct {
		Groups []models.Group `json:"groups"`
	}
	encoded, err := json.Marshal(restriction)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(encoded, &answer))

	slugs := make([]string, 0, len(answer.Groups))
	for _, group := range answer.Groups {
		slugs = append(slugs, group.Slug)
	}

	return slugs
}

// commitStatus returns the status of a commit of a file to branch through the API.
func commitStatus(t *testing.T, fake *fakebitbucket.Server, branch string) int {
	t.Helper()

	return sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", fmt.Sprintf("branch=%s&%%2Fa.txt=a", branch), formHeader()).status
}

func TestServer_AppliesAPushRestrictionToTheBranchesOfItsBranchType(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SeedCommit(repository, models.CommitFiles{Branch: "develop", Files: map[string]string{"a.txt": "a"}})
	for _, branchType := range []string{"feature", "development", "production"} {
		fake.SeedBranchRestriction(repository, fakebitbucket.NewBranchRestriction(fakebitbucket.BranchRestriction.WithBranchType(branchType)))
	}

	// The development branch is the main branch, and production is off.
	assert.Equal(t, http.StatusBadRequest, commitStatus(t, fake, "feature/login"), "a feature branch")
	assert.Equal(t, http.StatusCreated, commitStatus(t, fake, "bugfix/login"), "a bugfix branch")
	assert.Equal(t, http.StatusBadRequest, commitStatus(t, fake, repository.MainBranch.Name), "the main branch")
	assert.Equal(t, http.StatusCreated, commitStatus(t, fake, "develop"), "develop before the model names it")

	model := sendBody(t, fake, http.MethodPut, modelSettings,
		`{"development": {"name": "develop", "use_mainbranch": false}, "production": {"enabled": true, "use_mainbranch": true}}`)
	require.Equal(t, http.StatusOK, model.status)

	assert.Equal(t, http.StatusBadRequest, commitStatus(t, fake, "develop"), "develop as the development branch")
	assert.Equal(t, http.StatusBadRequest, commitStatus(t, fake, repository.MainBranch.Name), "the main branch as the production branch")
}

func TestServer_KeepsAModelsDisabledBranchAndAGoneBranchAsSent(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SeedCommit(repository, models.CommitFiles{Branch: "develop", Files: map[string]string{"a.txt": "a"}})

	model := sendBody(t, fake, http.MethodPut, modelSettings,
		`{"development": {"name": "develop", "use_mainbranch": false}, "production": {"enabled": false, "name": "nothing-here", "use_mainbranch": false}, "branch_types": [{"kind": "release", "enabled": false, "prefix": ""}]}`)
	require.Equal(t, http.StatusOK, model.status)
	require.Equal(t, http.StatusNoContent, send(t, fake, http.MethodDelete, "/2.0/repositories/acme/website/refs/branches/develop").status)

	read := send(t, fake, http.MethodGet, modelSettings).body

	assert.Equal(t, map[string]any{"is_valid": false, "name": "develop", "use_mainbranch": false}, read["development"])
	assert.Equal(t, map[string]any{"enabled": false, "is_valid": false, "name": "nothing-here", "use_mainbranch": false}, read["production"])
	assert.Contains(t, read["branch_types"], map[string]any{"enabled": false, "kind": "release", "prefix": ""})
}

func TestServer_RefusesADevelopmentBranchNamedNextToTheMainBranch(t *testing.T) {
	cases := []struct {
		name   string
		update string
	}{
		{
			name:   "both sent",
			update: `{"development": {"name": "develop", "use_mainbranch": true}}`,
		},
		{
			name:   "the stored name, which an update leaving it out keeps",
			update: `{"development": {"use_mainbranch": true}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			repository := seededSource(t, fake)
			fake.SeedCommit(repository, models.CommitFiles{Branch: "develop", Files: map[string]string{"a.txt": "a"}})
			named := sendBody(t, fake, http.MethodPut, modelSettings, `{"development": {"name": "develop", "use_mainbranch": false}}`)
			require.Equal(t, http.StatusOK, named.status)

			refused := sendBody(t, fake, http.MethodPut, modelSettings, testCase.update)

			// The recorded answer, with this branch's name.
			expected := recordedBody(t, "errors/development-branch-next-to-main-branch.json")
			withBranchName(expected, "development.name", "'master'", "'develop'")

			assert.Equal(t, http.StatusBadRequest, refused.status)
			assert.Equal(t, expected, refused.body)
		})
	}
}

func TestServer_ClearsADevelopmentBranchNameSentAsNullNextToTheMainBranch(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SeedCommit(repository, models.CommitFiles{Branch: "develop", Files: map[string]string{"a.txt": "a"}})
	named := sendBody(t, fake, http.MethodPut, modelSettings, `{"development": {"name": "develop", "use_mainbranch": false}}`)
	require.Equal(t, http.StatusOK, named.status)

	cleared := sendBody(t, fake, http.MethodPut, modelSettings, `{"development": {"name": null, "use_mainbranch": true}}`)

	require.Equal(t, http.StatusOK, cleared.status)
	assert.Equal(t, map[string]any{"is_valid": true, "name": nil, "use_mainbranch": true}, cleared.body["development"])
}

func TestServer_NamesTheModelBranchThatDoesNotExist(t *testing.T) {
	cases := []struct {
		name     string
		stored   string
		update   string
		sample   string
		field    string
		recorded string
	}{
		{
			name:     "development",
			update:   `{"development": {"name": "nothing-here", "use_mainbranch": false}}`,
			sample:   "errors/development-branch-not-found.json",
			field:    "development.name",
			recorded: "'develop'",
		},
		{
			name:     "production, enabled with the name it was given while off",
			stored:   `{"production": {"enabled": false, "name": "nothing-here", "use_mainbranch": false}}`,
			update:   `{"production": {"enabled": true}}`,
			sample:   "errors/production-branch-not-found.json",
			field:    "production.name",
			recorded: "'release'",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			seededSource(t, fake)
			if testCase.stored != "" {
				require.Equal(t, http.StatusOK, sendBody(t, fake, http.MethodPut, modelSettings, testCase.stored).status)
			}

			refused := sendBody(t, fake, http.MethodPut, modelSettings, testCase.update)

			// The recorded answer, with this branch's name.
			expected := recordedBody(t, testCase.sample)
			withBranchName(expected, testCase.field, testCase.recorded, "'nothing-here'")

			assert.Equal(t, http.StatusBadRequest, refused.status)
			assert.Equal(t, expected, refused.body)
		})
	}
}

// withBranchName replaces the recorded branch name in a refusal's message for field.
func withBranchName(refusal map[string]any, field, recorded, name string) {
	refused, _ := refusal["error"].(map[string]any)
	fields, _ := refused["fields"].(map[string]any)
	message, _ := fields[field].(string)
	fields[field] = strings.Replace(message, recorded, name, 1)
}

func TestServer_NamesTheRestrictionADuplicateCollidesWith(t *testing.T) {
	cases := []struct {
		name  string
		match string
		kept  string
	}{
		{
			name:  "by pattern",
			match: `"pattern": "main"`,
			kept:  "pattern (main)",
		},
		{
			name:  "by branch type",
			match: `"branch_match_kind": "branching_model", "branch_type": "production"`,
			kept:  "branch type (production)",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			seededSource(t, fake)
			body := fmt.Sprintf(`{"kind": "delete", %s}`, testCase.match)
			first := sendBody(t, fake, http.MethodPost, restrictions, body)
			require.Equal(t, http.StatusCreated, first.status)

			second := sendBody(t, fake, http.MethodPost, restrictions, body)

			// The recorded answer, with the match and the id of this restriction.
			expected := recordedBody(t, "errors/branch-restriction-exists.json")
			recorded, _ := expected["error"].(map[string]any)
			message, _ := recorded["message"].(string)
			message = strings.Replace(message, "pattern (main)", testCase.kept, 1)
			recorded["message"] = regexp.MustCompile(`id=[0-9]+`).ReplaceAllString(message, fmt.Sprintf("id=%.0f", first.body["id"]))

			assert.Equal(t, http.StatusConflict, second.status)
			assert.Equal(t, expected, second.body)
		})
	}
}

func TestServer_TakesARestrictionThatDiffersFromTheOthersInItsKindOrMatch(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)
	first := sendBody(t, fake, http.MethodPost, restrictions, `{"kind": "delete", "pattern": "main"}`)
	require.Equal(t, http.StatusCreated, first.status)

	// Each case adds to the ones before it.
	cases := []struct {
		name string
		body string
	}{
		{
			name: "another kind",
			body: `{"kind": "force", "pattern": "main"}`,
		},
		{
			name: "another pattern",
			body: `{"kind": "delete", "pattern": "stable"}`,
		},
		{
			name: "a branch type",
			body: `{"kind": "delete", "branch_match_kind": "branching_model", "branch_type": "production"}`,
		},
		{
			name: "another branch type",
			body: `{"kind": "delete", "branch_match_kind": "branching_model", "branch_type": "development"}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, http.StatusCreated, sendBody(t, fake, http.MethodPost, restrictions, testCase.body).status)
		})
	}

	// An update that keeps the restriction's own match collides with nothing.
	updated := sendBody(t, fake, http.MethodPut, fmt.Sprintf("%s/%.0f", restrictions, first.body["id"]), `{"kind": "delete", "pattern": "main"}`)
	assert.Equal(t, http.StatusOK, updated.status)
}

func TestServer_RefusesARestrictionAsBitbucketDoes(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		sample string
	}{
		{
			name:   "a pipelines source branch that is not a branch name",
			body:   `{"kind": "push", "pattern": "main", "pipelines_source_branches": ["main", "release/*"]}`,
			sample: "errors/branch-restriction-source-branch-invalid.json",
		},
		{
			name:   "an empty pipelines source branch",
			body:   `{"kind": "push", "pattern": "p-empty", "pipelines_source_branches": [""]}`,
			sample: "errors/branch-restriction-source-branch-empty.json",
		},
		{
			name:   "pipelines source branches on a kind other than push",
			body:   `{"kind": "delete", "pattern": "p-delete", "pipelines_source_branches": ["main"]}`,
			sample: "errors/branch-restriction-source-branches-on-another-kind.json",
		},
		{
			name:   "a kind Bitbucket does not have",
			body:   `{"kind": "require_signed_commits", "pattern": "p-unknown"}`,
			sample: "errors/branch-restriction-unknown-kind.json",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			seededSource(t, fake)

			refused := sendBody(t, fake, http.MethodPost, restrictions, testCase.body)

			assert.Equal(t, http.StatusBadRequest, refused.status)
			assert.Equal(t, recordedBody(t, testCase.sample), refused.body)
		})
	}
}

func TestServer_RefusesARestrictionsValueAsBitbucketDoes(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	restriction := fake.SeedBranchRestriction(repository, fakebitbucket.NewBranchRestriction(fakebitbucket.BranchRestriction.WithPattern("frozen")))
	restrictionPath := fmt.Sprintf("%s/%d", restrictions, restriction.ID)

	cases := []struct {
		name            string
		method          string
		path            string
		body            string
		expectedMessage string
	}{
		{
			name:            "a kind that takes a value, without one",
			method:          http.MethodPost,
			path:            restrictions,
			body:            `{"kind": "require_approvals_to_merge", "pattern": "main", "value": null}`,
			expectedMessage: "kind require_approvals_to_merge requires value",
		},
		{
			name:            "a value on a kind that takes none",
			method:          http.MethodPost,
			path:            restrictions,
			body:            `{"kind": "delete", "pattern": "main", "value": 1}`,
			expectedMessage: "kind delete can't accept non-null value",
		},
		{
			name:            "a change that gives a push restriction a value",
			method:          http.MethodPut,
			path:            restrictionPath,
			body:            `{"value": 3}`,
			expectedMessage: "kind push can't accept non-null value",
		},
		{
			name:            "a value as a string",
			method:          http.MethodPost,
			path:            restrictions,
			body:            `{"kind": "require_approvals_to_merge", "pattern": "main", "value": "2"}`,
			expectedMessage: "malformed value",
		},
		{
			name:            "a value as a fraction",
			method:          http.MethodPost,
			path:            restrictions,
			body:            `{"kind": "require_approvals_to_merge", "pattern": "main", "value": 1.5}`,
			expectedMessage: "malformed value",
		},
		{
			name:            "a value below its kind's range",
			method:          http.MethodPost,
			path:            restrictions,
			body:            `{"kind": "require_approvals_to_merge", "pattern": "main", "value": 0}`,
			expectedMessage: "value out of range: 0",
		},
		{
			name:            "a value above its kind's range",
			method:          http.MethodPost,
			path:            restrictions,
			body:            `{"kind": "require_commits_behind", "pattern": "main", "value": 251}`,
			expectedMessage: "value out of range: 251",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			refused := sendBody(t, fake, testCase.method, testCase.path, testCase.body)

			assert.Equal(t, http.StatusBadRequest, refused.status)
			assert.Equal(t, map[string]any{"error": map[string]any{"message": testCase.expectedMessage}, "type": "error"}, refused.body)
		})
	}

	// None of the refused changes changed the restriction.
	assert.Nil(t, send(t, fake, http.MethodGet, restrictionPath).body["value"])
}

func TestServer_TakesEveryPipelinesSourceBranchGitTakes(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)
	branches := []any{"HEAD", "release/1.0", "does-not-exist"}

	created := sendBody(t, fake, http.MethodPost, restrictions,
		`{"kind": "push", "pattern": "main", "pipelines_source_branches": ["HEAD", "release/1.0", "does-not-exist"]}`)

	require.Equal(t, http.StatusCreated, created.status)
	assert.Equal(t, branches, created.body["pipelines_source_branches"])
}

func TestServer_NamesTheFirstPipelinesSourceBranchItRefuses(t *testing.T) {
	cases := []struct {
		name   string
		branch string
	}{
		{
			name:   "a space",
			branch: "with space",
		},
		{
			name:   "two dots",
			branch: "release..1",
		},
		{
			name:   "a leading dash",
			branch: "-release",
		},
		{
			name:   "a trailing slash",
			branch: "release/",
		},
		{
			name:   "two slashes",
			branch: "release//1",
		},
		{
			name:   "a part starting with a dot",
			branch: "release/.1",
		},
		{
			name:   "a part ending in .lock",
			branch: "release.lock",
		},
		{
			name:   "a backslash",
			branch: `release\1`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			seededSource(t, fake)
			body, err := json.Marshal(map[string]any{
				"kind":                      "push",
				"pattern":                   "main",
				"pipelines_source_branches": []string{"main", testCase.branch},
			})
			require.NoError(t, err)

			refused := sendBody(t, fake, http.MethodPost, restrictions, string(body))

			// The recorded answer, with this branch.
			expected := recordedBody(t, "errors/branch-restriction-source-branch-invalid.json")
			withBranchName(expected, "pipelines_source_branches.1", "'release/*'", fmt.Sprintf("'%s'", testCase.branch))

			assert.Equal(t, http.StatusBadRequest, refused.status)
			assert.Equal(t, expected, refused.body)
		})
	}
}

func TestServer_ListsTheNewestRestrictionFirst(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)
	older := sendBody(t, fake, http.MethodPost, restrictions, `{"kind": "delete", "pattern": "main"}`)
	newer := sendBody(t, fake, http.MethodPost, restrictions, `{"kind": "force", "pattern": "main"}`)

	listed := send(t, fake, http.MethodGet, restrictions)

	values, _ := listed.body["values"].([]any)
	require.Len(t, values, 2)
	assert.Equal(t, newer.body["id"], values[0].(map[string]any)["id"])
	assert.Equal(t, older.body["id"], values[1].(map[string]any)["id"])
}

func TestServer_KeepsEachSourceBranchUserAndGroupOnce(t *testing.T) {
	fake := fakebitbucket.New(t)
	group := seededGroup(fake, seededSource(t, fake))
	grantGroup(t, fake, websitePermissions, group, models.PermissionWrite)
	user := fakebitbucket.User().UUID

	created := sendBody(t, fake, http.MethodPost, restrictions, fmt.Sprintf(
		`{"kind": "push", "pattern": " main ", "pipelines_source_branches": ["develop", "develop"], "users": [{"uuid": %q}, {"uuid": %q}], "groups": [{"slug": %q}, {"slug": %q}]}`,
		user, user, group.Slug, group.Slug,
	))

	require.Equal(t, http.StatusCreated, created.status)
	assert.Equal(t, "main", created.body["pattern"])
	assert.Equal(t, []any{"develop"}, created.body["pipelines_source_branches"])
	assert.Len(t, created.body["users"], 1)
	assert.Equal(t, []string{group.Slug}, groupSlugs(t, created.body))
}

func TestServer_ExceptsAGroupWithWriteOrAdminAccessToTheRepository(t *testing.T) {
	cases := []struct {
		name        string
		permissions string
		permission  string
	}{
		{
			name:        "write on the repository",
			permissions: websitePermissions,
			permission:  models.PermissionWrite,
		},
		{
			name:        "admin on the repository",
			permissions: websitePermissions,
			permission:  models.PermissionAdmin,
		},
		{
			name:        "write on the project",
			permissions: webProjectPermissions,
			permission:  models.PermissionWrite,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			group := seededGroup(fake, seededSource(t, fake))
			grantGroup(t, fake, testCase.permissions, group, testCase.permission)

			// Bitbucket ignores the owner a group is sent with.
			created := sendBody(t, fake, http.MethodPost, restrictions,
				fmt.Sprintf(`{"kind": "restrict_merges", "pattern": "main", "groups": [{"owner": {"username": "nobody"}, "slug": %q}]}`, group.Slug))

			require.Equal(t, http.StatusCreated, created.status)
			assert.Equal(t, []string{group.Slug}, groupSlugs(t, created.body))
		})
	}
}

func TestServer_RefusesARestrictionsGroupWithoutWriteAccessToTheRepository(t *testing.T) {
	cases := []struct {
		name        string
		permissions string
		permission  string
	}{
		{
			name: "no access",
		},
		{
			name:        "read on the repository",
			permissions: websitePermissions,
			permission:  models.PermissionRead,
		},
		{
			name:        "read on the project",
			permissions: webProjectPermissions,
			permission:  models.PermissionRead,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			group := seededGroup(fake, seededSource(t, fake))
			if testCase.permissions != "" {
				grantGroup(t, fake, testCase.permissions, group, testCase.permission)
			}

			refused := sendBody(t, fake, http.MethodPost, restrictions, fmt.Sprintf(`{"kind": "push", "pattern": "main", "groups": [{"slug": %q}]}`, group.Slug))

			expected := recordedBody(t, "errors/branch-restriction-group-without-access.json")
			expected["error"] = map[string]any{
				"message": fmt.Sprintf("%s needs to have write or admin access to the repository before you can add them to this branch restriction.", group.Name),
			}
			assert.Equal(t, http.StatusBadRequest, refused.status)
			assert.Equal(t, expected, refused.body)
		})
	}
}

func TestServer_RefusesARestrictionsGroupInARepositoryWithoutAStoredProject(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := fake.SeedWorkspace(fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("acme")))
	repository := fake.SeedRepository(fakebitbucket.NewRepository(
		fakebitbucket.Repository.WithWorkspace(workspace),
		fakebitbucket.Repository.WithSlug("website"),
	))
	group := seededGroup(fake, repository)

	refused := sendBody(t, fake, http.MethodPost, restrictions, fmt.Sprintf(`{"kind": "push", "pattern": "main", "groups": [{"slug": %q}]}`, group.Slug))

	assert.Equal(t, http.StatusBadRequest, refused.status)
}

func TestServer_RefusesARestrictionsGroupThatDoesNotExist(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)

	refused := sendBody(t, fake, http.MethodPost, restrictions, `{"kind": "push", "pattern": "main", "groups": [{"slug": "no-such-group"}]}`)

	assert.Equal(t, http.StatusBadRequest, refused.status)
	assert.Equal(t, recordedBody(t, "errors/branch-restriction-group-not-found.json"), refused.body)
}

func TestServer_SetsARestrictionsGroupsToWhatAChangeSends(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	group := seededGroup(fake, repository)
	grantGroup(t, fake, websitePermissions, group, models.PermissionWrite)
	restriction := fake.SeedBranchRestriction(repository, fakebitbucket.NewBranchRestriction(fakebitbucket.BranchRestriction.WithGroups(group)))
	path := fmt.Sprintf("%s/%d", restrictions, restriction.ID)

	read := send(t, fake, http.MethodGet, path).body
	kept := sendBody(t, fake, http.MethodPut, path, fmt.Sprintf(`{"groups": [{"slug": %q}]}`, group.Slug)).body
	emptied := sendBody(t, fake, http.MethodPut, path, `{"pattern": "release"}`).body

	assert.Equal(t, []string{group.Slug}, groupSlugs(t, read))
	assert.Equal(t, []string{group.Slug}, groupSlugs(t, kept))
	assert.Empty(t, groupSlugs(t, emptied))
}

func TestServer_TakesAGroupOutOfTheRestrictionsWhenItsRepositoryPermissionGoes(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	leaving, staying := seededGroup(fake, repository), seededGroup(fake, repository)
	grantGroup(t, fake, websitePermissions, leaving, models.PermissionWrite)
	grantGroup(t, fake, websitePermissions, staying, models.PermissionWrite)
	alone := sendBody(t, fake, http.MethodPost, restrictions, fmt.Sprintf(`{"kind": "push", "pattern": "main", "groups": [{"slug": %q}]}`, leaving.Slug)).body
	together := sendBody(t, fake, http.MethodPost, restrictions,
		fmt.Sprintf(`{"kind": "restrict_merges", "pattern": "main", "groups": [{"slug": %q}, {"slug": %q}]}`, leaving.Slug, staying.Slug)).body

	deleted := send(t, fake, http.MethodDelete, fmt.Sprintf("%s/groups/%s", websitePermissions, leaving.Slug))

	require.Equal(t, http.StatusNoContent, deleted.status)
	assert.Empty(t, groupSlugs(t, send(t, fake, http.MethodGet, fmt.Sprintf("%s/%.0f", restrictions, alone["id"])).body))
	assert.Equal(t, []string{staying.Slug}, groupSlugs(t, send(t, fake, http.MethodGet, fmt.Sprintf("%s/%.0f", restrictions, together["id"])).body))
}

func TestServer_AnswersARestrictionsValue(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	restriction := fake.SeedBranchRestriction(repository, fakebitbucket.NewBranchRestriction(
		fakebitbucket.BranchRestriction.WithKind("require_approvals_to_merge"),
		fakebitbucket.BranchRestriction.WithValue(2),
	))
	path := fmt.Sprintf("/2.0/repositories/acme/website/branch-restrictions/%d", restriction.ID)

	read := send(t, fake, http.MethodGet, path).body
	changed := sendBody(t, fake, http.MethodPut, path, `{"value": 3, "branch_match_kind": "branching_model", "branch_type": "production"}`).body

	assert.InDelta(t, 2, read["value"], 0)
	assert.InDelta(t, 3, changed["value"], 0)
	assert.Equal(t, "", changed["pattern"])
	assert.Equal(t, "production", changed["branch_type"])
}

func TestServer_AppliesAPushRestrictionToTheWholeNamesItsPatternMatches(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)
	for _, pattern := range []string{"stable", "feature/*"} {
		created := sendBody(t, fake, http.MethodPost, restrictions, fmt.Sprintf(`{"kind": "push", "pattern": %q}`, pattern))
		require.Equal(t, http.StatusCreated, created.status)
	}

	cases := []struct {
		name     string
		branch   string
		expected int
	}{
		{
			name:     "the pattern's branch",
			branch:   "stable",
			expected: http.StatusBadRequest,
		},
		{
			name:     "a branch that ends in the pattern",
			branch:   "unstable",
			expected: http.StatusCreated,
		},
		{
			name:     "a branch that starts with the pattern",
			branch:   "stable-2",
			expected: http.StatusCreated,
		},
		{
			name:     "a branch the star matches",
			branch:   "feature/login",
			expected: http.StatusBadRequest,
		},
		{
			name:     "a branch the star matches across a slash",
			branch:   "feature/login/form",
			expected: http.StatusBadRequest,
		},
		{
			name:     "a branch that holds the glob after its start",
			branch:   "my-feature/login",
			expected: http.StatusCreated,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, commitStatus(t, fake, testCase.branch))
		})
	}
}

func TestServer_LetsThroughTheCommitOfTheAccountAPushRestrictionExcepts(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	created := sendBody(t, fake, http.MethodPost, restrictions,
		fmt.Sprintf(`{"kind": "push", "pattern": %q, "users": [{"uuid": %q}]}`, repository.MainBranch.Name, fakebitbucket.User().UUID))
	require.Equal(t, http.StatusCreated, created.status)

	assert.Equal(t, http.StatusCreated, commitStatus(t, fake, repository.MainBranch.Name))
}
