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

// runnersPath is the path of the workspace acme's runners.
const runnersPath = "/2.0/workspaces/acme/pipelines-config/runners"

func TestServer_AnswersARunnersSecretInItsCreateOnly(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")

	created := sendBody(t, fake, http.MethodPost, runnersPath, `{"name": "build-1", "labels": ["self.hosted", "linux", "build"]}`)
	require.Equal(t, http.StatusOK, created.status)

	client := created.body["oauth_client"].(map[string]any)
	assert.NotEmpty(t, client["secret"])
	assert.NotEmpty(t, client["id"])

	read := send(t, fake, http.MethodGet, runnerPath(created.body["uuid"]))
	require.Equal(t, http.StatusOK, read.status)
	assert.NotContains(t, read.body["oauth_client"], "secret")
	assert.Equal(t, "build-1", read.body["name"])

	listed := send(t, fake, http.MethodGet, runnersPath)
	require.Equal(t, http.StatusOK, listed.status)
	first := listed.body["values"].([]any)[0].(map[string]any)
	assert.Equal(t, created.body["uuid"], first["uuid"])
	assert.NotContains(t, first["oauth_client"], "secret")
}

func TestServer_CompletesARunnersLabelsAsBitbucketDoes(t *testing.T) {
	cases := []struct {
		name     string
		labels   string
		expected []any
	}{
		{
			name:     "a label twice",
			labels:   `, "labels": ["self.hosted", "linux", "dup", "dup"]`,
			expected: []any{"self.hosted", "linux", "dup"},
		},
		{
			name:     "without self.hosted",
			labels:   `, "labels": ["linux", "custom.only"]`,
			expected: []any{"linux", "custom.only", "self.hosted"},
		},
		{
			name:     "only self.hosted",
			labels:   `, "labels": ["self.hosted"]`,
			expected: []any{"self.hosted", "linux"},
		},
		{
			name:     "no labels",
			labels:   `, "labels": []`,
			expected: []any{"self.hosted", "linux"},
		},
		{
			name:     "the labels left out",
			labels:   "",
			expected: []any{"self.hosted", "linux"},
		},
		{
			name:     "another platform",
			labels:   `, "labels": ["self.hosted", "windows", "a.b"]`,
			expected: []any{"self.hosted", "windows", "a.b"},
		},
		{
			name:     "a platform without self.hosted",
			labels:   `, "labels": ["linux.arm64"]`,
			expected: []any{"linux.arm64", "self.hosted"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			seededWorkspace(fake, "acme")

			answer := sendBody(t, fake, http.MethodPost, runnersPath, fmt.Sprintf(`{"name": "build"%s}`, testCase.labels))

			require.Equal(t, http.StatusOK, answer.status)
			assert.Equal(t, testCase.expected, answer.body["labels"])
		})
	}
}

func TestServer_RefusesARunnerAsBitbucketDoes(t *testing.T) {
	custom := make([]string, 11)
	for i := range custom {
		custom[i] = fmt.Sprintf("%q", fmt.Sprintf("c%d", i))
	}

	cases := []struct {
		name   string
		body   string
		sample string
	}{
		{
			name:   "no name",
			body:   `{"labels": ["self.hosted", "linux"]}`,
			sample: "errors/runner-name-missing.json",
		},
		{
			name:   "an empty name",
			body:   `{"name": ""}`,
			sample: "errors/runner-name-empty.json",
		},
		{
			name:   "a name of 51 characters",
			body:   fmt.Sprintf(`{"name": %q}`, strings.Repeat("é", 51)),
			sample: "errors/runner-name-too-long.json",
		},
		{
			name:   "a name of 26 emoji",
			body:   fmt.Sprintf(`{"name": %q}`, strings.Repeat("\U0001F600", 26)),
			sample: "errors/runner-name-too-long.json",
		},
		{
			name:   "a label with capitals",
			body:   `{"name": "build", "labels": ["self.hosted", "linux", "Upper.Case"]}`,
			sample: "errors/runner-label-not-allowed.json",
		},
		{
			name:   "a label with a hyphen",
			body:   `{"name": "build", "labels": ["has-hyphen"]}`,
			sample: "errors/runner-label-not-allowed.json",
		},
		{
			name:   "an empty label",
			body:   `{"name": "build", "labels": [""]}`,
			sample: "errors/runner-label-not-allowed.json",
		},
		{
			name:   "two platforms",
			body:   `{"name": "build", "labels": ["self.hosted", "linux", "windows"]}`,
			sample: "errors/runner-platform-labels.json",
		},
		{
			name:   "linux with linux.shell",
			body:   `{"name": "build", "labels": ["linux", "linux.shell"]}`,
			sample: "errors/runner-platform-labels.json",
		},
		{
			name:   "macos with windows",
			body:   `{"name": "build", "labels": ["macos", "windows"]}`,
			sample: "errors/runner-platform-labels.json",
		},
		{
			name:   "eleven custom labels",
			body:   fmt.Sprintf(`{"name": "build", "labels": [%s]}`, strings.Join(custom, ", ")),
			sample: "errors/runner-custom-labels.json",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := fakebitbucket.New(t)
			workspace := seededWorkspace(fake, "acme")
			runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())

			created := sendBody(t, fake, http.MethodPost, runnersPath, testCase.body)
			updated := sendBody(t, fake, http.MethodPut, runnerPath(runner.UUID), testCase.body)

			assert.Equal(t, http.StatusBadRequest, created.status)
			assert.Equal(t, recordedBody(t, testCase.sample), created.body)
			assert.Equal(t, http.StatusBadRequest, updated.status)
			assert.Equal(t, recordedBody(t, testCase.sample), updated.body)
		})
	}
}

func TestServer_TakesARunnerNameOf50CharactersAndTenCustomLabels(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")
	body := fmt.Sprintf(`{"name": %q, "labels": ["c0", "c1", "c2", "c3", "c4", "c5", "c6", "c7", "c8", "c9"]}`, strings.Repeat("é", 50))

	answer := sendBody(t, fake, http.MethodPost, runnersPath, body)

	assert.Equal(t, http.StatusOK, answer.status)
}

func TestServer_TakesARunnerNameOf25Emoji(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")

	answer := sendBody(t, fake, http.MethodPost, runnersPath, fmt.Sprintf(`{"name": %q}`, strings.Repeat("\U0001F600", 25)))

	assert.Equal(t, http.StatusOK, answer.status)
}

func TestServer_AnswersARunnersUpdateWithTheRunnerAsItWas(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())

	updated := sendBody(t, fake, http.MethodPut, runnerPath(runner.UUID), `{"name": "renamed", "labels": ["self.hosted", "linux", "other"]}`)
	require.Equal(t, http.StatusOK, updated.status)
	assert.Equal(t, runner.Name, updated.body["name"])
	assert.NotContains(t, updated.body["state"], "version")

	read := send(t, fake, http.MethodGet, runnerPath(runner.UUID))
	assert.Equal(t, "renamed", read.body["name"])
	assert.Equal(t, []any{"self.hosted", "linux", "other"}, read.body["labels"])
}

func TestServer_ResetsARunnersLabelsOnAnUpdateWithoutThemAndIgnoresItsState(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())

	updated := sendBody(t, fake, http.MethodPut, runnerPath(runner.UUID), `{"name": "renamed", "state": {"status": "DISABLED"}}`)
	require.Equal(t, http.StatusOK, updated.status)

	read := send(t, fake, http.MethodGet, runnerPath(runner.UUID))
	assert.Equal(t, []any{"self.hosted", "linux"}, read.body["labels"])
	assert.Equal(t, runner.State.Status, read.body["state"].(map[string]any)["status"])
}

func TestServer_DeletesARunnerAndNamesItInEach404After(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())

	deleted := send(t, fake, http.MethodDelete, runnerPath(runner.UUID))
	require.Equal(t, http.StatusNoContent, deleted.status)

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		answer := sendBody(t, fake, method, runnerPath(runner.UUID), `{"name": "build"}`)

		assert.Equal(t, http.StatusNotFound, answer.status, method)
		assert.Equal(t, "agent-service.runner.not-found", answer.body["key"], method)
		assert.Equal(t, fmt.Sprintf("Runner with the uuid %s not found.", runner.UUID), answer.body["message"], method)
	}
}

func TestServer_AnswersARunnerBodyItCannotReadWith400(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())

	created := sendBody(t, fake, http.MethodPost, runnersPath, "not json")
	updated := sendBody(t, fake, http.MethodPut, runnerPath(runner.UUID), "not json")

	assert.Equal(t, http.StatusBadRequest, created.status)
	assert.Equal(t, http.StatusBadRequest, updated.status)
}

func TestServer_KeepsARepositorysRunnersApartFromTheWorkspacesAndOtherRepositories(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	seededRepository(fake, workspace, project, "website")
	seededRepository(fake, workspace, project, "docs")

	created := sendBody(t, fake, http.MethodPost, repositoryRunnersPath("website"), `{"name": "build", "labels": ["self.hosted", "linux"]}`)
	require.Equal(t, http.StatusOK, created.status)
	assert.NotEmpty(t, created.body["oauth_client"].(map[string]any)["secret"])

	read := send(t, fake, http.MethodGet, repositoryRunnerPath("website", created.body["uuid"]))
	require.Equal(t, http.StatusOK, read.status)
	assert.NotContains(t, read.body["oauth_client"], "secret")

	listed := send(t, fake, http.MethodGet, repositoryRunnersPath("website"))
	require.Equal(t, http.StatusOK, listed.status)
	assert.Len(t, listed.body["values"], 1)

	// Neither the workspace's path nor another repository's finds it, and their lists leave it out.
	for _, path := range []string{runnerPath(created.body["uuid"]), repositoryRunnerPath("docs", created.body["uuid"])} {
		answer := send(t, fake, http.MethodGet, path)

		assert.Equal(t, http.StatusNotFound, answer.status, path)
		assert.Equal(t, "agent-service.runner.not-found", answer.body["key"], path)
	}

	for _, path := range []string{runnersPath, repositoryRunnersPath("docs")} {
		answer := send(t, fake, http.MethodGet, path)

		require.Equal(t, http.StatusOK, answer.status, path)
		assert.Empty(t, answer.body["values"], path)
	}
}

func TestServer_DeletesARepositorysRunnersWithTheRepository(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))
	repository := seededRepository(fake, workspace, project, "website")
	runner := fake.SeedRepositoryRunner(repository, fakebitbucket.NewRunner())

	deleted := send(t, fake, http.MethodDelete, "/2.0/repositories/acme/website")
	require.Equal(t, http.StatusNoContent, deleted.status)

	// Through a repository that is not there, Bitbucket's own 404, not the runner service's.
	gone := send(t, fake, http.MethodGet, repositoryRunnerPath("website", runner.UUID))
	assert.Equal(t, http.StatusNotFound, gone.status)
	assert.Equal(t, "error", gone.body["type"])

	// A new repository of the same slug starts without runners.
	seededRepository(fake, workspace, project, "website")

	again := send(t, fake, http.MethodGet, repositoryRunnerPath("website", runner.UUID))
	assert.Equal(t, http.StatusNotFound, again.status)
	assert.Equal(t, "agent-service.runner.not-found", again.body["key"])
}

func TestServer_RefusesARepositoryRunnerWithoutANameInItsOwnWords(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	runner := fake.SeedRepositoryRunner(repository, fakebitbucket.NewRunner())

	created := sendBody(t, fake, http.MethodPost, repositoryRunnersPath("website"), `{"labels": ["self.hosted", "linux"]}`)
	updated := sendBody(t, fake, http.MethodPut, repositoryRunnerPath("website", runner.UUID), `{}`)

	for _, answer := range []answer{created, updated} {
		assert.Equal(t, http.StatusBadRequest, answer.status)
		assert.Equal(t, "Cannot build RepositoryRunner, some of required attributes are not set [name]", answer.body["message"])
	}
}

// repositoryRunnersPath is the path of the runners of acme's repository slug.
func repositoryRunnersPath(slug string) string {
	return fmt.Sprintf("/2.0/repositories/acme/%s/pipelines-config/runners", slug)
}

// repositoryRunnerPath is the path of the runner with uuid of acme's repository slug.
func repositoryRunnerPath(slug string, uuid any) string {
	return fmt.Sprintf("%s/%s", repositoryRunnersPath(slug), url.PathEscape(fmt.Sprint(uuid)))
}

// runnerPath is the path of the workspace acme's runner with uuid.
func runnerPath(uuid any) string {
	return fmt.Sprintf("%s/%s", runnersPath, url.PathEscape(fmt.Sprint(uuid)))
}
