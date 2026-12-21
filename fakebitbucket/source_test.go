package fakebitbucket_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// formHeader is the header of a commit's form.
func formHeader() http.Header {
	return http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}
}

// seededEmptySource seeds a repository without a commit, and returns it.
func seededEmptySource(fake *fakebitbucket.Server) models.Repository {
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))

	return seededRepository(fake, workspace, project, "website")
}

// seededSource seeds a repository whose main branch holds README.md and docs/guide.md, and returns it.
func seededSource(t *testing.T, fake *fakebitbucket.Server) models.Repository {
	t.Helper()

	repository := seededEmptySource(fake)
	fake.SeedCommit(repository, models.CommitFiles{Files: map[string]string{"README.md": "# Website\n", "docs/guide.md": "# Guide\n"}})

	return repository
}

func TestServer_AnswersAGitCallItHasNoRecordedAnswerForWith501(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	restriction := fake.SeedBranchRestriction(repository, fakebitbucket.NewBranchRestriction(fakebitbucket.BranchRestriction.WithPattern("frozen")))
	empty := seededRepository(fake, repository.Workspace, repository.Project, "empty")
	restrictionPath := fmt.Sprintf("/2.0/repositories/acme/website/branch-restrictions/%d", restriction.ID)
	mainBranch := repository.MainBranch.Name
	writer, creator := seededGroup(fake, repository), seededGroup(fake, repository)
	grantGroup(t, fake, websitePermissions, writer, models.PermissionWrite)
	grantGroup(t, fake, webProjectPermissions, creator, models.PermissionCreateRepo)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		header http.Header
	}{
		{
			name:   "a commit that is not a form",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   `{"message": "a JSON commit"}`,
		},
		{
			name:   "a form that cannot be read",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   "message=%zz",
			header: formHeader(),
		},
		{
			name:   "a commit naming its parents",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   "parents=abc&README.md=x",
			header: formHeader(),
		},
		{
			name:   "a first commit on a branch other than the main branch",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/" + empty.Slug + "/src",
			body:   "branch=develop&README.md=x",
			header: formHeader(),
		},
		{
			name:   "a commit of a path with a . part",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   url.Values{"/docs/./guide.md": {"x"}}.Encode(),
			header: formHeader(),
		},
		{
			name:   "a commit of a path that climbs out of a directory",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   url.Values{"/docs/../guide.md": {"x"}}.Encode(),
			header: formHeader(),
		},
		{
			name:   "a commit of a file without a path",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   url.Values{"/..": {"x"}}.Encode(),
			header: formHeader(),
		},
		{
			name:   "a commit of two files at one path",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   url.Values{"/docs//guide.md": {"x"}, "/docs/guide.md": {"y"}}.Encode(),
			header: formHeader(),
		},
		{
			name:   "a commit by a name alone",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   "author=Jane+Doe&README.md=x",
			header: formHeader(),
		},
		{
			name:   "a commit by an email alone",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   url.Values{"author": {"<jane@example.com>"}, "README.md": {"x"}}.Encode(),
			header: formHeader(),
		},
		{
			name:   "a commit to a new branch whose name git refuses",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/src",
			body:   "branch=with+space&README.md=x",
			header: formHeader(),
		},
		{
			name:   "a read of a directory",
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/website/src/" + mainBranch + "/docs",
		},
		{
			name:   "commits excluding a revision the repository does not have",
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/website/commits/" + mainBranch + "?exclude=nothing-here",
		},
		{
			name:   "a branch type of an unknown kind",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"branch_types": [{"kind": "experiment", "enabled": true, "prefix": "x/"}]}`,
		},
		{
			name:   "a branch type sent twice",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"branch_types": [{"kind": "feature", "prefix": "f/"}, {"kind": "feature", "prefix": "g/"}]}`,
		},
		{
			name:   "an enabled prefix with a star",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"branch_types": [{"kind": "feature", "enabled": true, "prefix": "f*/"}]}`,
		},
		{
			name:   "an enabled prefix that starts another",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"branch_types": [{"kind": "feature", "enabled": true, "prefix": "bugfix/more/"}]}`,
		},
		{
			name:   "a production branch named next to use_mainbranch",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"production": {"enabled": true, "name": "develop", "use_mainbranch": true}}`,
		},
		{
			name:   "a branch named without use_mainbranch",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"development": {"name": "develop"}}`,
		},
		{
			name:   "a development branch without use_mainbranch or a name",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
			body:   `{"development": {"use_mainbranch": false}}`,
		},
		{
			name:   "a restriction without a kind",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"pattern": "main"}`,
		},
		{
			name:   "a value that is not a whole number on a kind that takes none",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"kind": "delete", "pattern": "main", "value": "1"}`,
		},
		{
			name:   "a pattern match without a pattern",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"kind": "delete", "pattern": "  "}`,
		},
		{
			name:   "a pattern match with a branch type",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"kind": "delete", "pattern": "main", "branch_type": "production"}`,
		},
		{
			name:   "a branch type match on an unknown type",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"kind": "delete", "branch_match_kind": "branching_model", "branch_type": "experiment"}`,
		},
		{
			name:   "a branch type match with a pattern",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"kind": "delete", "branch_match_kind": "branching_model", "branch_type": "production", "pattern": "main"}`,
		},
		{
			name:   "an unknown match kind",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   `{"kind": "delete", "branch_match_kind": "regex", "pattern": "main"}`,
		},
		{
			name:   "users on a kind that takes none",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   fmt.Sprintf(`{"kind": "delete", "pattern": "main", "users": [{"uuid": %q}]}`, fakebitbucket.User().UUID),
		},
		{
			name:   "groups on a kind that takes none",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   fmt.Sprintf(`{"kind": "delete", "pattern": "main", "groups": [{"slug": %q}]}`, writer.Slug),
		},
		{
			name:   "a group named by its UUID in braces",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   fmt.Sprintf(`{"kind": "push", "pattern": "main", "groups": [{"slug": "{%s}"}]}`, writer.Slug),
		},
		{
			name:   "a group with create-repo access through the project",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
			body:   fmt.Sprintf(`{"kind": "push", "pattern": "main", "groups": [{"slug": %q}]}`, creator.Slug),
		},
		{
			name:   "a change of a restriction's kind",
			method: http.MethodPut,
			path:   restrictionPath,
			body:   `{"kind": "delete"}`,
		},
		{
			name:   "a change to a pattern match without a pattern",
			method: http.MethodPut,
			path:   restrictionPath,
			body:   `{"pattern": ""}`,
		},
		{
			name:   "a filtered list of restrictions",
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/website/branch-restrictions?kind=push",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendWithHeader(t, fake, testCase.method, testCase.path, testCase.body, testCase.header)

			assert.Equal(t, http.StatusNotImplemented, answer.status)
			assert.Contains(t, errorMessage(answer.body), fmt.Sprintf("fakebitbucket has no recorded answer for %s", testCase.method))
		})
	}

	// None of the refused requests changed the restriction.
	unchanged := send(t, fake, http.MethodGet, restrictionPath).body
	assert.Equal(t, "push", unchanged["kind"])
	assert.Equal(t, "frozen", unchanged["pattern"])
}

func TestServer_StoresACommittedFileAtThePathBitbucketMakesOfIt(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)

	cases := []struct {
		name     string
		field    string
		expected string
	}{
		{
			name:     "a leading slash left out",
			field:    "/lead.txt",
			expected: "lead.txt",
		},
		{
			name:     "a repeated slash as one",
			field:    "/x//y.txt",
			expected: "x/y.txt",
		},
		{
			name:     "a climb out of the root left out",
			field:    "/../escape.txt",
			expected: "escape.txt",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			form := url.Values{testCase.field: {testCase.name}}.Encode()

			committed := sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", form, formHeader())
			require.Equal(t, http.StatusCreated, committed.status)

			read := send(t, fake, http.MethodGet, fmt.Sprintf("/2.0/repositories/acme/website/src/%s/%s", repository.MainBranch.Name, testCase.expected))
			assert.Equal(t, http.StatusOK, read.status)
			assert.Equal(t, testCase.name, string(read.raw))
		})
	}
}

func TestServer_ReplacesEachByteOfACommittedFileThatIsNotUTF8(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)

	cases := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "two bytes",
			content:  "\xff\xfe not text\n",
			expected: "\ufffd\ufffd not text\n",
		},
		{
			name:     "one byte after text",
			content:  "caf\xe9\n",
			expected: "caf\ufffd\n",
		},
		{
			name:     "text that holds a replacement character",
			content:  "caf\u00e9 \ufffd\n",
			expected: "caf\u00e9 \ufffd\n",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			form := url.Values{"/file.txt": {testCase.content}}.Encode()

			committed := sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", form, formHeader())
			require.Equal(t, http.StatusCreated, committed.status)

			read := send(t, fake, http.MethodGet, fmt.Sprintf("/2.0/repositories/acme/website/src/%s/file.txt", repository.MainBranch.Name))
			assert.Equal(t, testCase.expected, string(read.raw))
		})
	}
}

func TestSeedCommit_KeepsTheBytesOfAFileThatIsNotUTF8(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)

	fake.SeedCommit(repository, models.CommitFiles{Files: map[string]string{"binary.bin": "\xff\xfe"}})

	read := send(t, fake, http.MethodGet, fmt.Sprintf("/2.0/repositories/acme/website/src/%s/binary.bin", repository.MainBranch.Name))
	assert.Equal(t, "\xff\xfe", string(read.raw))
}

func TestServer_AnswersACommitOfAPathEndingInASlashWith500(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)

	actual := sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", url.Values{"/a/b/": {"dir"}}.Encode(), formHeader())

	assert.Equal(t, http.StatusInternalServerError, actual.status)
	assert.Equal(t, "Something went wrong", errorMessage(actual.body))
}

// slowCommit is how long a commit takes in the tests that overlap two, so the second arrives while the
// first is in progress even on a slow run.
const slowCommit = time.Second

func TestServer_AnswersACommitWhileAnotherToItsBranchIsInProgressWith500(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SlowCommits(slowCommit)

	first := commitInBackground(t, fake, url.Values{"first.txt": {"first"}})
	require.Eventually(t, func() bool {
		return fakebitbucket.Committing(fake, "acme", "website", repository.MainBranch.Name)
	}, time.Second, time.Millisecond)

	second := sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", url.Values{"second.txt": {"second"}}.Encode(), formHeader())

	assert.Equal(t, http.StatusInternalServerError, second.status)
	assert.Equal(t, "Something went wrong", errorMessage(second.body))
	assert.Equal(t, http.StatusCreated, <-first)

	// Once the first commit is made, the branch takes the next.
	third := sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", url.Values{"third.txt": {"third"}}.Encode(), formHeader())

	assert.Equal(t, http.StatusCreated, third.status)
}

func TestServer_CommitsToTwoBranchesAtOnce(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SlowCommits(slowCommit)

	first := commitInBackground(t, fake, url.Values{"first.txt": {"first"}})
	require.Eventually(t, func() bool {
		return fakebitbucket.Committing(fake, "acme", "website", repository.MainBranch.Name)
	}, time.Second, time.Millisecond)

	second := sendWithHeader(t, fake, http.MethodPost, "/2.0/repositories/acme/website/src", url.Values{"branch": {"feature"}, "second.txt": {"second"}}.Encode(), formHeader())

	assert.Equal(t, http.StatusCreated, second.status)
	assert.Equal(t, http.StatusCreated, <-first)
}

// commitInBackground sends a commit of form to acme/website as the API token's holder, and returns the
// channel its status comes on, 0 when the request fails.
func commitInBackground(t *testing.T, fake *fakebitbucket.Server, form url.Values) <-chan int {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, fmt.Sprintf("%s/2.0/repositories/acme/website/src", fake.URL), strings.NewReader(form.Encode()))
	require.NoError(t, err)
	maps.Copy(request.Header, formHeader())
	request.SetBasicAuth(fakebitbucket.Email, fakebitbucket.APIToken)

	statuses := make(chan int, 1)
	go func() {
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			statuses <- 0
			return
		}

		_ = response.Body.Close()
		statuses <- response.StatusCode
	}()

	return statuses
}

func TestServer_NamesWhatItDoesNotFindInItsRefusal(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)

	cases := []struct {
		name          string
		method        string
		path          string
		body          string
		expectedError map[string]any
	}{
		{
			name:   "a file read at a revision the repository lacks",
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/website/src/no-such/README.md",
			expectedError: map[string]any{
				"data":    map[string]any{"shas": []any{"no-such"}},
				"message": "Commit not found",
			},
		},
		{
			name:   "a file read at a revision with a slash, cut at the slash",
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/website/src/feature/x/README.md",
			expectedError: map[string]any{
				"data":    map[string]any{"shas": []any{"feature"}},
				"message": "Commit not found",
			},
		},
		{
			name:          "a file the revision lacks",
			method:        http.MethodGet,
			path:          "/2.0/repositories/acme/website/src/" + repository.MainBranch.Name + "/missing.txt",
			expectedError: map[string]any{"message": "No such file or directory: missing.txt"},
		},
		{
			name:   "the commits of a revision the repository lacks",
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/website/commits/no-such",
			expectedError: map[string]any{
				"data":    map[string]any{"shas": []any{"no-such"}},
				"message": "Commit not found",
			},
		},
		{
			name:          "a branch the repository lacks",
			method:        http.MethodGet,
			path:          "/2.0/repositories/acme/website/refs/branches/gone",
			expectedError: map[string]any{"message": "gone"},
		},
		{
			name:          "a delete of a branch the repository lacks",
			method:        http.MethodDelete,
			path:          "/2.0/repositories/acme/website/refs/branches/gone",
			expectedError: map[string]any{"message": "gone"},
		},
		{
			name:   "a branch at a target the repository lacks",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/refs/branches",
			body:   `{"name": "new", "target": {"hash": "nowhere"}}`,
			expectedError: map[string]any{
				"fields":  map[string]any{"target.hash": "Commit not found: nowhere"},
				"message": "Bad request",
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := sendBody(t, fake, testCase.method, testCase.path, testCase.body)

			assert.Equal(t, testCase.expectedError, actual.body["error"])
		})
	}
}

func TestServer_RefusesABodyItCannotReadInTheGitCalls(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	restriction := fake.SeedBranchRestriction(repository, fakebitbucket.NewBranchRestriction())

	cases := []struct {
		name   string
		method string
		path   string
	}{
		{
			name:   "a branch's create",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/refs/branches",
		},
		{
			name:   "a branching model's update",
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/branching-model/settings",
		},
		{
			name:   "a restriction's create",
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/branch-restrictions",
		},
		{
			name:   "a restriction's update",
			method: http.MethodPut,
			path:   fmt.Sprintf("/2.0/repositories/acme/website/branch-restrictions/%d", restriction.ID),
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, testCase.method, testCase.path, "{")

			assert.Equal(t, http.StatusBadRequest, answer.status)
			assert.Contains(t, errorMessage(answer.body), "fakebitbucket cannot read the")
		})
	}
}

func TestServer_MatchesACommitsAuthorToTheFakesAccountByItsEmail(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SeedCommit(repository, models.CommitFiles{Author: fmt.Sprintf("Someone <%s>", fakebitbucket.Email), Files: map[string]string{"a.txt": "a"}})
	fake.SeedCommit(repository, models.CommitFiles{
		Author:  "Other <other@example.org>",
		Message: "without a newline",
		Files:   map[string]string{"b.txt": "b"},
	})

	commits := send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/commits/"+repository.MainBranch.Name).body["values"].([]any)

	require.Len(t, commits, 3)
	other, someone, first := commits[0].(map[string]any), commits[1].(map[string]any), commits[2].(map[string]any)
	assert.Equal(t, "Other <other@example.org>", other["author"].(map[string]any)["raw"])
	assert.NotContains(t, other["author"], "user")
	assert.Equal(t, "without a newline\n", other["message"])
	assert.Equal(t, fakebitbucket.User().UUID, someone["author"].(map[string]any)["user"].(map[string]any)["uuid"])
	assert.Equal(t, "Edited with Bitbucket\n", first["message"])
	assert.Empty(t, first["parents"])
}

func TestServer_ListsTheCommitsNoExcludedRevisionReaches(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SeedCommit(repository, models.CommitFiles{Branch: "develop", Files: map[string]string{"a.txt": "a"}})
	fake.SeedCommit(repository, models.CommitFiles{Branch: "feature/a", Files: map[string]string{"b.txt": "b"}})
	tip := fake.SeedCommit(repository, models.CommitFiles{Branch: "feature/a", Files: map[string]string{"c.txt": "c"}})

	path := fmt.Sprintf("/2.0/repositories/acme/website/commits/feature%%2Fa?exclude=%s&exclude=develop", repository.MainBranch.Name)
	commits := send(t, fake, http.MethodGet, path).body["values"].([]any)

	require.Len(t, commits, 2)
	assert.Equal(t, tip, commits[0].(map[string]any)["hash"], "the newest commit comes first")
}

func TestServer_TagsEveryFileAtACommitAlikeButNotWithTheCommitsHash(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededEmptySource(fake)
	hash := fake.SeedCommit(repository, models.CommitFiles{Files: map[string]string{"README.md": "# Website\n", "docs/guide.md": "# Guide\n"}})

	readme := send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/src/"+hash+"/README.md").header.Get("ETag")
	guide := send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/src/"+hash+"/docs/guide.md").header.Get("ETag")

	assert.Regexp(t, `^"cset:1:[0-9a-f]{40}"$`, readme)
	assert.Equal(t, readme, guide, "every file at a commit has the commit's tag")
	assert.NotContains(t, readme, hash)
}

func TestServer_RendersEachParagraphOfACommitsMessage(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)
	fake.SeedCommit(repository, models.CommitFiles{Message: "first line\n\nsecond paragraph", Files: map[string]string{"a.txt": "a"}})

	commits := send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/commits/"+repository.MainBranch.Name).body["values"].([]any)

	summary := commits[0].(map[string]any)["summary"].(map[string]any)
	assert.Equal(t, "<p>first line</p>\n<p>second paragraph</p>", summary["html"])
	assert.Equal(t, "first line\n\nsecond paragraph\n", summary["raw"], "the summary is the whole message")
}

func TestServer_CreatesABranchAtARefButNotAtACommitItLacks(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededSource(t, fake)

	atRef := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/refs/branches", fmt.Sprintf(`{"name": "develop", "target": {"hash": "refs/heads/%s"}}`, repository.MainBranch.Name))
	named := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/refs/branches", `{"name": "HEAD", "target": {"hash": "develop"}}`)
	missing := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/refs/branches", `{"name": "lost", "target": {"hash": "0000000000000000000000000000000000000000"}}`)

	assert.Equal(t, http.StatusCreated, atRef.status)
	assert.Equal(t, http.StatusBadRequest, named.status)
	assert.Equal(t, "BRANCH_ALREADY_EXISTS", named.body["error"].(map[string]any)["code"])
	assert.Equal(t, `Branch "HEAD" already exists`, named.body["error"].(map[string]any)["message"])
	assert.Equal(t, http.StatusBadRequest, missing.status)
}

func TestServer_RefusesABranchNameAsBitbucketDoes(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededSource(t, fake)

	cases := []struct {
		name            string
		branch          string
		expectedStatus  int
		expectedMessage string
	}{
		{
			name:            "a space",
			branch:          "with space",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name can't contain ' '",
		},
		{
			name:            "a caret",
			branch:          "release^1",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name can't contain '^'",
		},
		{
			name:            "a backslash",
			branch:          `release\1`,
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: `Branch name can't contain '\'`,
		},
		{
			name:            "two dots in a row",
			branch:          "release..1",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name can't contain '..'",
		},
		{
			name:            "a leading dash",
			branch:          "-release",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name can't start with '-'",
		},
		{
			name:            "a trailing slash",
			branch:          "release/",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name can't end with '/'",
		},
		{
			name:            "a part starting with a dot",
			branch:          "release/.1",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name segment can't start with '.'",
		},
		{
			name:            "a part ending in .lock",
			branch:          "release.lock",
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Branch name segment can't end with '.lock'",
		},
		{
			name:            "245 characters",
			branch:          strings.Repeat("b", 245),
			expectedStatus:  http.StatusInternalServerError,
			expectedMessage: "Failed to create branch.",
		},
		{
			name:            "a part of 256 bytes",
			branch:          strings.Repeat("é", 128) + "/x",
			expectedStatus:  http.StatusInternalServerError,
			expectedMessage: "Failed to create branch.",
		},
		{
			name:            "a last part of 251 bytes",
			branch:          strings.Repeat("é", 125) + "b",
			expectedStatus:  http.StatusInternalServerError,
			expectedMessage: "Failed to create branch.",
		},
		{
			name:           "an empty part, which has no recorded answer",
			branch:         "release//1",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "a trailing dot, which has no recorded answer",
			branch:         "release.",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "an at sign before a brace, which has no recorded answer",
			branch:         "release@{1}",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "only an at sign, which has no recorded answer",
			branch:         "@",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "a control character, which has no recorded answer",
			branch:         "release\x7f1",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "a tab, which has no recorded answer",
			branch:         "release\t1",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "two refusals, which have no recorded answer",
			branch:         "release 1~",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "244 characters in two parts of 240 and 246 bytes",
			branch:         strings.Repeat("é", 120) + "/" + strings.Repeat("é", 123),
			expectedStatus: http.StatusCreated,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"name": testCase.branch, "target": map[string]string{"hash": "HEAD"}})
			require.NoError(t, err)

			actual := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/refs/branches", string(body))

			assert.Equal(t, testCase.expectedStatus, actual.status)
			if testCase.expectedMessage != "" {
				assert.Equal(t, testCase.expectedMessage, actual.body["error"].(map[string]any)["message"])
			}
		})
	}
}

func TestSeedCommit_PanicsForAFirstCommitOffTheMainBranch(t *testing.T) {
	fake := fakebitbucket.New(t)
	repository := seededEmptySource(fake)

	assert.PanicsWithValue(t, "fakebitbucket: SeedCommit: a first commit on a branch other than the main branch", func() {
		fake.SeedCommit(repository, models.CommitFiles{Branch: "develop", Files: map[string]string{"a.txt": "a"}})
	})
}
