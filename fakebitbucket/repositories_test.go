package fakebitbucket_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

func TestServer_RefusesACreateBodyItCannotRead(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	seededRepository(fake, workspace, project, "website")

	for _, path := range []string{
		"/2.0/workspaces/acme/projects",
		"/2.0/repositories/acme/other",
		"/2.0/repositories/acme/website/environments",
		"/2.0/repositories/acme/website/pipelines_config/schedules",
		"/2.0/repositories/acme/website/deploy-keys",
		"/2.0/repositories/acme/website/hooks",
		"/2.0/repositories/acme/website/forks",
		"/2.0/repositories/acme/website/pipelines_config/ssh/known_hosts",
		fmt.Sprintf("/2.0/users/%s/ssh-keys", url.PathEscape(fakebitbucket.User().UUID)),
	} {
		assert.Equal(t, http.StatusBadRequest, sendBody(t, fake, http.MethodPost, path, `not JSON`).status, "POST %s", path)
	}
}

func TestServer_AnswersARepositoryCreateItHasNoRecordedAnswerForWith501(t *testing.T) {
	// The fake has no recorded answer for a project the workspace does not have, or for a workspace
	// without a project.
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")

	assert.Equal(t, http.StatusNotImplemented, sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website", `{"scm": "git", "is_private": true, "project": {"key": "NOSUCH"}}`).status)
	assert.Equal(t, http.StatusNotImplemented, sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website", `{"scm": "git", "is_private": true}`).status)
}

func TestServer_ListsARunnerWithoutTheVersionItsReadHas(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())
	require.NotNil(t, runner.State.Version, "the runner's sample has a version")

	answer := send(t, fake, http.MethodGet, "/2.0/workspaces/acme/pipelines-config/runners")

	state := answer.body["values"].([]any)[0].(map[string]any)["state"].(map[string]any)
	assert.NotContains(t, state, "version")
}

func TestServer_ListsRunnersNewestFirst(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	older := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())
	newer := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())

	answer := send(t, fake, http.MethodGet, "/2.0/workspaces/acme/pipelines-config/runners")

	values := answer.body["values"].([]any)
	require.Len(t, values, 2)
	assert.Equal(t, newer.UUID, values[0].(map[string]any)["uuid"])
	assert.Equal(t, older.UUID, values[1].(map[string]any)["uuid"])
}

func TestServer_RefusesAWriteWithoutAKeyOrAName(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	seededRepository(fake, workspace, project, "website")

	cases := []struct {
		name            string
		method          string
		path            string
		body            string
		expectedMessage string
	}{
		{
			name:            "a project without a name",
			method:          http.MethodPost,
			path:            "/2.0/workspaces/acme/projects",
			body:            `{"key": "NEW"}`,
			expectedMessage: "fakebitbucket takes no project without a key and a name",
		},
		{
			name:            "an environment without a name",
			method:          http.MethodPost,
			path:            "/2.0/repositories/acme/website/environments",
			body:            `{"environment_type": {"name": "Test"}}`,
			expectedMessage: "fakebitbucket takes no environment without a name",
		},
		{
			name:            "a project update to an empty key",
			method:          http.MethodPut,
			path:            "/2.0/workspaces/acme/projects/WEB",
			body:            `{"key": ""}`,
			expectedMessage: "fakebitbucket takes no project without a key",
		},
		{
			name:            "a repository update to a name without a letter or a digit",
			method:          http.MethodPut,
			path:            "/2.0/repositories/acme/website",
			body:            `{"name": "!!"}`,
			expectedMessage: "fakebitbucket takes no repository name without a letter or a digit",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, testCase.method, testCase.path, testCase.body)

			assert.Equal(t, http.StatusBadRequest, answer.status)
			assert.Equal(t, testCase.expectedMessage, answer.body["error"].(map[string]any)["message"])
		})
	}
}

func TestServer_ReadsARepositoryByItsUUID(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")

	answer := send(t, fake, http.MethodGet, "/2.0/repositories/acme/"+url.PathEscape(repository.UUID))

	assert.Equal(t, http.StatusOK, answer.status)
	assert.Equal(t, "website", answer.body["slug"])
}

func TestServer_RefusesWhatTheRepositoryHasAlready(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	seededRepository(fake, workspace, project, "website")
	environment := `{"name": "review", "environment_type": {"name": "Test"}}`
	sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/environments", environment)

	cases := []struct {
		name            string
		path            string
		body            string
		expectedMessage string
	}{
		{
			name:            "a repository's slug",
			path:            "/2.0/repositories/acme/website",
			body:            `{"scm": "git", "is_private": true}`,
			expectedMessage: "Repository with this Slug and Owner already exists.",
		},
		{
			name:            "an environment's slug",
			path:            "/2.0/repositories/acme/website/environments",
			body:            environment,
			expectedMessage: "The request body contains invalid properties",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, http.MethodPost, testCase.path, testCase.body)

			assert.Equal(t, http.StatusBadRequest, answer.status)
			assert.Contains(t, string(answer.raw), testCase.expectedMessage)
		})
	}
}

func TestServer_HidesAPrivateRepositoryFromARequestWithoutACredential(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	seededRepository(fake, workspace, project, "website")

	read := sendAnonymously(t, fake, http.MethodGet, "/2.0/repositories/acme/website")
	update := sendAnonymously(t, fake, http.MethodPut, "/2.0/repositories/acme/website")

	assert.Equal(t, http.StatusNotFound, read.status)
	assert.Equal(t, http.StatusNotFound, update.status)
}

func TestServer_ListsEnvironmentsByRankThenUUID(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")
	staging := fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("Staging"))
	staging.Rank = 1
	later := fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("later"))
	later.UUID = "{00000000-0000-4000-8000-000000000002}"
	earlier := fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("earlier"))
	earlier.UUID = "{00000000-0000-4000-8000-000000000001}"
	fake.SeedEnvironment(repository, staging)
	fake.SeedEnvironment(repository, later)
	fake.SeedEnvironment(repository, earlier)

	answer := send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/environments")

	values := answer.body["values"].([]any)
	names := make([]string, 0, len(values))
	for _, value := range values {
		names = append(names, value.(map[string]any)["name"].(string))
	}

	assert.Equal(t, []string{"earlier", "later", "Staging"}, names)
}

func TestServer_HidesAStoredEnvironmentFromTheListsAsked(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")
	review := fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("review"))
	review.UUID = "{0000000a-0000-4000-8000-00000000000b}"
	fake.SeedEnvironment(repository, review)
	fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("shown")))
	environments := "/2.0/repositories/acme/website/environments"

	hidden := review
	hidden.UUID = strings.ToUpper(review.UUID)
	fake.HideEnvironment(hidden, 2)

	// Only the lists leave it out, whatever the case of the UUID it was hidden by, and only it.
	assert.Equal(t, http.StatusOK, send(t, fake, http.MethodGet, environments+"/"+url.PathEscape(review.UUID)).status)
	assert.Equal(t, []string{"shown"}, listedNames(t, fake, environments))
	assert.Equal(t, []string{"shown"}, listedNames(t, fake, environments))
	assert.ElementsMatch(t, []string{"review", "shown"}, listedNames(t, fake, environments))
}

// listedNames returns the names of the objects the list at path answers.
func listedNames(t *testing.T, fake *fakebitbucket.Server, path string) []string {
	t.Helper()

	values := listed(t, fake, path)
	names := make([]string, 0, len(values))
	for _, value := range values {
		names = append(names, value["name"].(string))
	}

	return names
}

func TestServer_HideEnvironmentRefusesAnEnvironmentItDoesNotHave(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	seededRepository(fake, workspace, project, "website")
	environment := fakebitbucket.NewEnvironment()

	assert.PanicsWithValue(t, fmt.Sprintf("fakebitbucket: HideEnvironment: the fake has no environment %s", environment.UUID), func() {
		fake.HideEnvironment(environment, 1)
	})
}

func TestServer_RefusesAnEnvironmentChangeOfAnythingButTheNameAndTheRestrictions(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")
	environment := fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment())
	changes := "/2.0/repositories/acme/website/environments/" + url.PathEscape(environment.UUID) + "/changes"

	cases := []struct {
		name string
		body string
	}{
		{
			name: "a type",
			body: `{"change": {"environment_type": {"name": "Production"}}}`,
		},
		{
			name: "a rank",
			body: `{"change": {"rank": 7}}`,
		},
		{
			name: "an empty change",
			body: `{"change": {}}`,
		},
		{
			name: "no change at all",
			body: `{}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, http.MethodPost, changes, testCase.body)

			assert.Equal(t, http.StatusBadRequest, answer.status)
			assert.Equal(t, "deploy-service.environment.change-not-supported", answer.body["key"])
		})
	}
}

func TestServer_AnswersAChangeItHasNoRecordedAnswerForWith501(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("DOCS")))
	repository := seededRepository(fake, workspace, project, "website")
	review := fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("review")))
	fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName("staging")))
	open := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("OPEN"), fakebitbucket.Project.WithPrivate(false)))
	seededRepository(fake, workspace, open, "open-site")

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "a project update at a key the workspace does not have, which Bitbucket creates",
			method: http.MethodPut,
			path:   "/2.0/workspaces/acme/projects/NEW",
			body:   `{"name": "New"}`,
		},
		{
			name:   "a project's new key another project has",
			method: http.MethodPut,
			path:   "/2.0/workspaces/acme/projects/WEB",
			body:   `{"key": "DOCS"}`,
		},
		{
			name:   "a repository moved to a project the workspace does not have",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website",
			body:   `{"project": {"key": "NOSUCHPROJECT"}}`,
		},
		{
			name:   "a repository in a private project made public",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website",
			body:   `{"is_private": false}`,
		},
		{
			name:   "a repository made public without public forks",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/open-site",
			body:   `{"is_private": false, "fork_policy": "no_public_forks"}`,
		},
		{
			name:   "a repository update at a slug the workspace does not have, which Bitbucket creates",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/blog",
			body:   `{"description": "A blog"}`,
		},
		{
			name:   "a change of an environment the repository does not have",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/environments/%7B11111111-2222-4333-8444-555555555555%7D/changes",
			body:   `{"change": {"name": "other"}}`,
		},
		{
			name:   "an environment's new name whose slug another environment has",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/environments/" + url.PathEscape(review.UUID) + "/changes",
			body:   `{"change": {"name": "Staging"}}`,
		},
		{
			name:   "an environment's new name together with a new type",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/environments/" + url.PathEscape(review.UUID) + "/changes",
			body:   `{"change": {"name": "other", "environment_type": {"name": "Production"}}}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, testCase.method, testCase.path, testCase.body)

			assert.Equal(t, http.StatusNotImplemented, answer.status)
			assert.Contains(t, errorMessage(answer.body), "fakebitbucket has no recorded answer for "+testCase.method)
		})
	}

	// None of the refused requests changed anything.
	website := send(t, fake, http.MethodGet, "/2.0/repositories/acme/website").body
	assert.Equal(t, "WEB", website["project"].(map[string]any)["key"])
	assert.Equal(t, true, website["is_private"])
	assert.Equal(t, true, send(t, fake, http.MethodGet, "/2.0/repositories/acme/open-site").body["is_private"])
	assert.Equal(t, http.StatusOK, send(t, fake, http.MethodGet, "/2.0/workspaces/acme/projects/WEB").status)
	assert.Equal(t, http.StatusNotFound, send(t, fake, http.MethodGet, "/2.0/workspaces/acme/projects/NEW").status)
	assert.Equal(t, http.StatusNotFound, send(t, fake, http.MethodGet, "/2.0/repositories/acme/blog").status)
	assert.Equal(t, "review", send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/environments/"+url.PathEscape(review.UUID)).body["name"])
}

func TestServer_RefusesAnUpdateBodyItCannotRead(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")
	environment := fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment())
	schedule := fake.SeedSchedule(repository, fakebitbucket.NewSchedule())
	hook := fake.SeedRepositoryWebhook(repository, fakebitbucket.NewRepositoryWebhook())
	host := fake.SeedKnownHost(repository, fakebitbucket.NewKnownHost())
	key := fake.SeedSSHKey(fakebitbucket.NewSSHKey())

	cases := []struct {
		name   string
		method string
		path   string
	}{
		{
			name:   "a project's update",
			method: http.MethodPut,
			path:   "/2.0/workspaces/acme/projects/WEB",
		},
		{
			name:   "a repository's update",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website",
		},
		{
			name:   "a pipelines setting",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/pipelines_config",
		},
		{
			name:   "override settings",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/override-settings",
		},
		{
			name:   "an environment's change",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/environments/" + url.PathEscape(environment.UUID) + "/changes",
		},
		{
			name:   "a schedule's update",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/pipelines_config/schedules/" + url.PathEscape(schedule.UUID),
		},
		{
			name:   "a webhook's update",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/hooks/" + url.PathEscape(hook.UUID),
		},
		{
			name:   "a key pair's put",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/pipelines_config/ssh/key_pair",
		},
		{
			name:   "a known host's update",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/pipelines_config/ssh/known_hosts/" + url.PathEscape(host.UUID),
		},
		{
			name:   "an SSH key's update",
			method: http.MethodPut,
			path:   fmt.Sprintf("/2.0/users/%s/ssh-keys/%s", url.PathEscape(fakebitbucket.User().UUID), url.PathEscape(key.UUID)),
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, testCase.method, testCase.path, "not JSON")

			assert.Equal(t, http.StatusBadRequest, answer.status)
		})
	}
}
