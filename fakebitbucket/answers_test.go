package fakebitbucket_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// answersRequest is a request TestAnswers sends.
type answersRequest struct {
	method string
	path   string
	body   string
	header http.Header
	// anonymous sends the request without a credential.
	anonymous bool
}

// send sends the request, with the fake's credential unless it is anonymous.
func (request answersRequest) send(t *testing.T, fake *fakebitbucket.Server) answer {
	t.Helper()

	if request.anonymous {
		return sendAnonymously(t, fake, request.method, request.path)
	}

	return sendWithHeader(t, fake, request.method, request.path, request.body, request.header)
}

// TestAnswers sends a request to every API route the fake serves and, when FAKEBITBUCKET_ANSWERS
// names a file, writes the answers there as a list of operation, status and body. A check the
// maintainers run outside this repository calls go test -run '^TestAnswers$' ./fakebitbucket/ with
// FAKEBITBUCKET_ANSWERS set and compares each answer's shape with Bitbucket's answer to the same
// route and status, so the test's name, the variable and the three keys stay as they are.
func TestAnswers(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, "acme")
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("ABC")))
	fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("EMPTY")))
	fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("OLD")))
	seededRepository(fake, workspace, project, "renamable")
	repository := seededRepository(fake, workspace, project, "website")
	hidden := seededRepository(fake, workspace, project, "hidden")
	fake.HideRepositoryVariables(hidden, 1)
	fake.DelayNewForks(2)
	environment := fake.SeedEnvironment(repository, fakebitbucket.NewEnvironment())
	workspaceVariable := fake.SeedWorkspaceVariable(workspace, fakebitbucket.NewVariable())
	repositoryVariable := fake.SeedRepositoryVariable(repository, fakebitbucket.NewVariable())
	deploymentVariable := fake.SeedDeploymentVariable(repository, environment.UUID, fakebitbucket.NewVariable())
	workspaceWebhook := fake.SeedWorkspaceWebhook(workspace, fakebitbucket.NewWebhook())
	runner := fake.SeedWorkspaceRunner(workspace, fakebitbucket.NewRunner())
	repositoryRunner := fake.SeedRepositoryRunner(repository, fakebitbucket.NewRunner())
	source := seededRepository(fake, workspace, project, "source")
	fake.SeedCommit(source, models.CommitFiles{Files: map[string]string{"README.md": "# Source\n"}})
	fake.SeedCommit(source, models.CommitFiles{Branch: "develop", Files: map[string]string{"CHANGELOG.md": "# Changes\n"}})
	fake.SeedCommit(source, models.CommitFiles{Branch: "protected", Files: map[string]string{"CHANGELOG.md": "# Kept\n"}})
	fake.SeedBranchRestriction(source, fakebitbucket.NewBranchRestriction(fakebitbucket.BranchRestriction.WithPattern("frozen")))
	fake.SeedBranchRestriction(source, fakebitbucket.NewBranchRestriction(
		fakebitbucket.BranchRestriction.WithKind("delete"),
		fakebitbucket.BranchRestriction.WithPattern("protected"),
	))
	restriction := fake.SeedBranchRestriction(source, fakebitbucket.NewBranchRestriction(
		fakebitbucket.BranchRestriction.WithKind("restrict_merges"),
		fakebitbucket.BranchRestriction.WithPattern("release/*"),
	))
	schedule := fake.SeedSchedule(repository, fakebitbucket.NewSchedule())
	full := seededRepository(fake, workspace, project, "full")
	for range 100 {
		fake.SeedSchedule(full, fakebitbucket.NewSchedule())
	}
	deployKey := fake.SeedDeployKey(repository, fakebitbucket.NewDeployKey())
	member := fake.SeedWorkspaceMember(workspace, fakebitbucket.NewAccount())
	outsider := fake.SeedWorkspaceMember(seededWorkspace(fake, "other"), fakebitbucket.NewAccount())
	repositoryWebhook := fake.SeedRepositoryWebhook(repository, fakebitbucket.NewRepositoryWebhook())
	group := fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(workspace), fakebitbucket.Group.WithName("Developers")))
	managed := seededWorkspace(fake, "managed")
	fake.AdministerAtAtlassian(managed)
	managedGroup := fake.SeedGroup(fakebitbucket.NewGroup(fakebitbucket.Group.WithWorkspace(managed)))
	knownHost := fake.SeedKnownHost(repository, fakebitbucket.NewKnownHost())
	sshKey := fake.SeedSSHKey(fakebitbucket.NewSSHKey())
	heldDeployKey := fake.SeedDeployKey(full, fakebitbucket.NewDeployKey())

	// Paths, a body and UUIDs that several requests below share.
	const (
		workspaceVariables  = "/2.0/workspaces/acme/pipelines-config/variables"
		repositoryVariables = "/2.0/repositories/acme/website/pipelines_config/variables"
		variable            = `{"key": "NEW_VARIABLE", "value": "new", "secured": false}`
		noEnvironment       = "%7B00000000-0000-0000-0000-000000000000%7D"
		workspaceHooks      = "/2.0/workspaces/acme/hooks"
		projectModel        = "/2.0/workspaces/acme/projects/ABC/branching-model/settings"
		missingProjectModel = "/2.0/workspaces/acme/projects/NOSUCHPROJECT/branching-model/settings"
		unknownUUID         = "%7B11111111-2222-4333-8444-555555555555%7D"
		oidcProvider        = "/2.0/workspaces/acme/pipelines-config/identity/oidc"
		missingOIDCProvider = "/2.0/workspaces/" + unknownUUID + "/pipelines-config/identity/oidc"
	)
	environmentPath := fmt.Sprintf("/2.0/repositories/acme/website/environments/%s", url.PathEscape(environment.UUID))
	deploymentVariables := fmt.Sprintf("/2.0/repositories/acme/website/deployments_config/environments/%s/variables", url.PathEscape(environment.UUID))
	restrictionPath := fmt.Sprintf("/2.0/repositories/acme/source/branch-restrictions/%d", restriction.ID)
	schedules := "/2.0/repositories/acme/website/pipelines_config/schedules"
	schedulePath := fmt.Sprintf("%s/%s", schedules, url.PathEscape(schedule.UUID))
	deployKeys := "/2.0/repositories/acme/website/deploy-keys"
	deployKeyPath := fmt.Sprintf("%s/%d", deployKeys, deployKey.ID)
	membersFilter := func(filter string) string {
		return fmt.Sprintf("/2.0/workspaces/acme/members?q=%s", url.QueryEscape(filter))
	}
	newKey := fakebitbucket.NewEd25519Key()
	workspaceHookPath := fmt.Sprintf("%s/%s", workspaceHooks, url.PathEscape(workspaceWebhook.UUID))
	hooks := "/2.0/repositories/acme/website/hooks"
	hookPath := fmt.Sprintf("%s/%s", hooks, url.PathEscape(repositoryWebhook.UUID))
	newWebhook := func(address, events, more string) string {
		return fmt.Sprintf(`{"url": %q, "description": "Deploys", "active": true, "events": %s%s}`, address, events, more)
	}
	keyPair := "/2.0/repositories/acme/website/pipelines_config/ssh/key_pair"
	runnerPath := fmt.Sprintf("/2.0/workspaces/acme/pipelines-config/runners/%s", url.PathEscape(runner.UUID))
	repositoryRunners := "/2.0/repositories/acme/website/pipelines-config/runners"
	repositoryRunnerPath := fmt.Sprintf("%s/%s", repositoryRunners, url.PathEscape(repositoryRunner.UUID))
	pair := fakebitbucket.NewSSHKeyPair()
	mainBranch := source.MainBranch.Name
	reviewers := "/2.0/repositories/acme/website/default-reviewers"
	missingReviewers := "/2.0/repositories/acme/nosuchrepository/default-reviewers"
	projectReviewers := "/2.0/workspaces/acme/projects/ABC/default-reviewers"
	missingProjectReviewers := "/2.0/workspaces/acme/projects/NOSUCHPROJECT/default-reviewers"
	permissions := "/2.0/repositories/acme/website/permissions-config"
	missingPermissions := "/2.0/repositories/acme/nosuchrepository/permissions-config"
	projectPermissions := "/2.0/workspaces/acme/projects/ABC/permissions-config"
	missingProjectPermissions := "/2.0/workspaces/acme/projects/NOSUCHPROJECT/permissions-config"
	memberPath := url.PathEscape(member.UUID)
	noGroup := "00000000-0000-0000-0000-000000000000"
	self := url.PathEscape(fakebitbucket.User().UUID)
	form := http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}
	forks := "/2.0/repositories/acme/website/forks"
	knownHosts := "/2.0/repositories/acme/website/pipelines_config/ssh/known_hosts"
	knownHostPath := fmt.Sprintf("%s/%s", knownHosts, url.PathEscape(knownHost.UUID))
	newKnownHost := func(hostname, key string) string {
		return fmt.Sprintf(`{"hostname": %q, "public_key": {"key": %q, "key_type": "ssh-ed25519"}}`, hostname, key)
	}
	_, hostKey, _ := strings.Cut(fakebitbucket.NewEd25519Key(), " ")
	sshKeys := fmt.Sprintf("/2.0/users/%s/ssh-keys", self)
	sshKeyPath := fmt.Sprintf("%s/%s", sshKeys, url.PathEscape(sshKey.UUID))
	accountKey := fakebitbucket.NewEd25519Key()
	groupsV1 := "/1.0/groups/acme"
	newGroup := groupsV1 + "/tfacc-new"
	managedGroupPath := "/1.0/groups/managed/" + managedGroup.Slug
	requests := []answersRequest{
		{method: http.MethodGet, path: "/2.0/workspaces/acme"},
		{method: http.MethodGet, path: "/2.0/workspaces/%7B11111111-2222-4333-8444-555555555555%7D"},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/projects"},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/projects?pagelen=101"},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/projects/ABC"},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/projects/NOSUCHPROJECT"},
		{method: http.MethodGet, path: projectModel},
		{
			method: http.MethodPut,
			path:   projectModel,
			body:   `{"development": {"use_mainbranch": false, "name": "develop"}, "branch_types": [{"kind": "feature", "prefix": "feat/"}]}`,
		},
		{
			method: http.MethodPut,
			path:   projectModel,
			body:   `{"development": {"use_mainbranch": true, "name": "develop"}}`,
		},
		{method: http.MethodGet, path: reviewers},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", reviewers, self)},
		{method: http.MethodGet, path: reviewers},
		{method: http.MethodGet, path: fmt.Sprintf("%s?pagelen=101", reviewers)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", reviewers, self)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", reviewers, url.PathEscape(member.UUID))},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", reviewers, url.PathEscape(member.UUID))},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", reviewers, url.PathEscape(workspace.UUID))},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", reviewers, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", reviewers, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", reviewers, self)},
		{method: http.MethodGet, path: missingReviewers},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", missingReviewers, self)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", missingReviewers, self)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", missingReviewers, self)},
		{method: http.MethodGet, path: projectReviewers},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", projectReviewers, self)},
		{method: http.MethodGet, path: projectReviewers},
		{method: http.MethodGet, path: fmt.Sprintf("%s?pagelen=101", projectReviewers)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", projectReviewers, self)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", projectReviewers, url.PathEscape(member.UUID))},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", projectReviewers, url.PathEscape(outsider.UUID))},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", projectReviewers, unknownUUID)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", projectReviewers, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", projectReviewers, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", projectReviewers, self)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", projectReviewers, self)},
		{method: http.MethodGet, path: missingProjectReviewers},
		{method: http.MethodGet, path: fmt.Sprintf("%s/%s", missingProjectReviewers, self)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/%s", missingProjectReviewers, self)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/%s", missingProjectReviewers, self)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", permissions, self)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", permissions, memberPath), body: `{"permission": "read"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", permissions, member.AccountID), body: `{"permission": "admin"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", permissions, member.AccountID)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", permissions, memberPath), body: `{"permission": "none"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", permissions, url.PathEscape(outsider.UUID)), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", permissions, url.PathEscape(outsider.UUID))},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", permissions, unknownUUID), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", permissions, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/users/%s", permissions, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/users/%s", permissions, memberPath)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/users/%s", permissions, memberPath)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", missingPermissions, self)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/groups/%s", permissions, group.Slug)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/%s", permissions, group.Slug), body: `{"permission": "write"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/%s", permissions, group.Slug), body: `{"permission": "maintain"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/developers", permissions), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/groups/developers", permissions)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/%s", permissions, noGroup), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/groups/%s", permissions, url.PathEscape(fmt.Sprintf("{%s}", noGroup)))},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/groups/%s", permissions, noGroup)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/groups/%s", permissions, group.Slug)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/%s", missingPermissions, group.Slug), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", projectPermissions, self)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", projectPermissions, memberPath), body: `{"permission": "create-repo"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", projectPermissions, memberPath), body: `{"permission": "CREATE-REPO"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", projectPermissions, url.PathEscape(outsider.UUID)), body: `{"permission": "read"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/users/%s", projectPermissions, unknownUUID), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/users/%s", projectPermissions, unknownUUID)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/users/%s", projectPermissions, memberPath)},
		{method: http.MethodGet, path: fmt.Sprintf("%s/groups/%s", projectPermissions, group.Slug)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/%s", projectPermissions, group.Slug), body: `{"permission": "create-repo"}`},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/developers", projectPermissions), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: fmt.Sprintf("%s/groups/%s", projectPermissions, noGroup)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/groups/%s", projectPermissions, noGroup)},
		{method: http.MethodDelete, path: fmt.Sprintf("%s/groups/%s", projectPermissions, group.Slug)},
		{method: http.MethodPut, path: fmt.Sprintf("%s/groups/%s", missingProjectPermissions, group.Slug), body: `{"permission": "read"}`},
		{method: http.MethodGet, path: missingProjectModel},
		{
			method: http.MethodPut,
			path:   missingProjectModel,
			body:   `{"development": {"use_mainbranch": true}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/workspaces/acme/projects",
			body:   `{"key": "NEW", "name": "New", "is_private": true}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/workspaces/acme/projects",
			body:   `{"key": "NEW", "name": "New again", "is_private": true}`,
		},
		{method: http.MethodGet, path: workspaceHooks},
		{
			method: http.MethodPost,
			path:   workspaceHooks,
			body:   newWebhook("https://example.com/hook", `["repo:created", "repo:push"]`, `, "secret": "s3cret"`),
		},
		{
			method: http.MethodPost,
			path:   workspaceHooks,
			body:   newWebhook("https://example.com/hook", `["repo:pushed"]`, ""),
		},
		{
			method: http.MethodPost,
			path:   workspaceHooks,
			body:   newWebhook("not a url", `["repo:push"]`, ""),
		},
		{method: http.MethodGet, path: workspaceHookPath},
		{
			method: http.MethodPut,
			path:   workspaceHookPath,
			body:   newWebhook("https://example.com/hook", `["project:updated"]`, ""),
		},
		{
			method: http.MethodPut,
			path:   workspaceHookPath,
			body:   newWebhook("https://example.com/hook", `["repo:push"]`, fmt.Sprintf(`, "secret": %q`, strings.Repeat("é", 65))),
		},
		{method: http.MethodDelete, path: workspaceHookPath},
		{method: http.MethodGet, path: workspaceHookPath},
		{
			method: http.MethodPut,
			path:   workspaceHookPath,
			body:   newWebhook("https://example.com/hook", `["repo:push"]`, ""),
		},
		{method: http.MethodDelete, path: workspaceHookPath},
		{method: http.MethodGet, path: "/2.0/hook_events/repository", anonymous: true},
		{method: http.MethodGet, path: "/2.0/hook_events/workspace?pagelen=10", anonymous: true},
		{method: http.MethodGet, path: "/2.0/hook_events/workspace?pagelen=101", anonymous: true},
		{method: http.MethodGet, path: "/2.0/hook_events/project", anonymous: true},
		{method: http.MethodGet, path: "/2.0/hook_events/repository"},
		{method: http.MethodGet, path: "/2.0/user"},
		{method: http.MethodGet, path: "/2.0/user/emails"},
		{method: http.MethodGet, path: "/2.0/user/emails?pagelen=101"},
		{method: http.MethodGet, path: "/2.0/users/" + url.PathEscape(member.UUID)},
		{method: http.MethodGet, path: "/2.0/users/" + url.PathEscape(member.AccountID)},
		{method: http.MethodGet, path: "/2.0/users/" + unknownUUID},
		{method: http.MethodGet, path: oidcProvider + "/.well-known/openid-configuration", anonymous: true},
		{method: http.MethodGet, path: oidcProvider + "/.well-known/openid-configuration"},
		{method: http.MethodGet, path: missingOIDCProvider + "/.well-known/openid-configuration", anonymous: true},
		{method: http.MethodGet, path: oidcProvider + "/keys.json", anonymous: true},
		{method: http.MethodGet, path: oidcProvider + "/keys.json"},
		{method: http.MethodGet, path: missingOIDCProvider + "/keys.json", anonymous: true},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/pipelines-config/runners"},
		{
			method: http.MethodPost,
			path:   "/2.0/workspaces/acme/pipelines-config/runners",
			body:   `{"name": "build", "labels": ["self.hosted", "linux", "build"]}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/workspaces/acme/pipelines-config/runners",
			body:   `{"labels": ["self.hosted", "linux"]}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/workspaces/acme/pipelines-config/runners",
			body:   `{"name": "build", "labels": ["self.hosted", "linux", "windows"]}`,
		},
		{method: http.MethodGet, path: runnerPath},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/pipelines-config/runners/" + unknownUUID},
		{
			method: http.MethodPut,
			path:   runnerPath,
			body:   `{"name": "renamed", "labels": ["self.hosted", "linux", "other"]}`,
		},
		{
			method: http.MethodPut,
			path:   runnerPath,
			body:   `{"name": ""}`,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/workspaces/acme/pipelines-config/runners/" + unknownUUID,
			body:   `{"name": "renamed"}`,
		},
		{method: http.MethodDelete, path: runnerPath},
		{method: http.MethodDelete, path: runnerPath},
		{method: http.MethodGet, path: repositoryRunners},
		{
			method: http.MethodPost,
			path:   repositoryRunners,
			body:   `{"name": "build", "labels": ["self.hosted", "linux", "build"]}`,
		},
		{
			method: http.MethodPost,
			path:   repositoryRunners,
			body:   `{"labels": ["self.hosted", "linux"]}`,
		},
		{method: http.MethodGet, path: repositoryRunnerPath},
		{method: http.MethodGet, path: repositoryRunners + "/" + unknownUUID},
		{method: http.MethodGet, path: "/2.0/repositories/acme/nosuchrepository/pipelines-config/runners/" + unknownUUID},
		{
			method: http.MethodPut,
			path:   repositoryRunnerPath,
			body:   `{"name": "renamed", "labels": ["self.hosted", "linux", "other"]}`,
		},
		{
			method: http.MethodPut,
			path:   repositoryRunnerPath,
			body:   `{}`,
		},
		{
			method: http.MethodPut,
			path:   repositoryRunners + "/" + unknownUUID,
			body:   `{"name": "renamed"}`,
		},
		{method: http.MethodDelete, path: repositoryRunnerPath},
		{method: http.MethodDelete, path: repositoryRunnerPath},
		{method: http.MethodGet, path: workspaceVariables},
		{method: http.MethodGet, path: workspaceVariables + "/" + url.PathEscape(workspaceVariable.UUID)},
		{method: http.MethodGet, path: workspaceVariables + "/" + unknownUUID},
		{
			method: http.MethodPost,
			path:   workspaceVariables,
			body:   variable,
		},
		{
			method: http.MethodPost,
			path:   workspaceVariables,
			body:   variable,
		},
		{
			method: http.MethodPost,
			path:   workspaceVariables,
			body:   `{"key": "NO_SECURED", "value": "x"}`,
		},
		{
			method: http.MethodPost,
			path:   workspaceVariables,
			body:   `{"key": "EMPTY_VALUE", "value": "", "secured": false}`,
		},
		{
			method: http.MethodPost,
			path:   workspaceVariables,
			body:   `{"key": "A-DASH", "value": "x", "secured": false}`,
		},
		{
			method: http.MethodPut,
			path:   workspaceVariables + "/" + url.PathEscape(workspaceVariable.UUID),
			body:   `{"key": "RENAMED", "value": "x", "secured": true}`,
		},
		{
			method: http.MethodPut,
			path:   workspaceVariables + "/" + unknownUUID,
			body:   variable,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website"},
		{method: http.MethodGet, path: "/2.0/repositories/acme/nosuchrepository"},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/created",
			body:   `{"scm": "git", "is_private": true, "project": {"key": "ABC"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/created",
			body:   `{"scm": "git", "is_private": true, "project": {"key": "ABC"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/public",
			body:   `{"scm": "git", "project": {"key": "ABC"}}`,
		},
		{method: http.MethodGet, path: environmentPath},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website/environments/" + unknownUUID},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/environments",
			body:   `{"name": "review", "environment_type": {"name": "Test"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/environments",
			body:   `{"name": "Review", "environment_type": {"name": "Test"}}`,
		},
		{method: http.MethodGet, path: repositoryVariables},
		{method: http.MethodGet, path: repositoryVariables + "/" + url.PathEscape(repositoryVariable.UUID)},
		{
			method: http.MethodPost,
			path:   repositoryVariables,
			body:   variable,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/hidden/pipelines_config/variables",
			body:   variable,
		},
		{
			method: http.MethodPut,
			path:   repositoryVariables + "/" + url.PathEscape(repositoryVariable.UUID),
			body:   `{"key": "RENAMED", "value": "x", "secured": false}`,
		},
		{method: http.MethodGet, path: deploymentVariables},
		{method: http.MethodGet, path: deploymentVariables + "/" + url.PathEscape(deploymentVariable.UUID)},
		{
			method: http.MethodPost,
			path:   deploymentVariables,
			body:   variable,
		},
		{
			method: http.MethodPut,
			path:   deploymentVariables + "/" + url.PathEscape(deploymentVariable.UUID),
			body:   `{"key": "RENAMED", "value": "x", "secured": false}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website/deployments_config/environments/" + noEnvironment + "/variables"},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website/deployments_config/environments/" + noEnvironment + "/variables",
			body:   variable,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/workspaces/acme/projects/OLD",
			body:   `{"key": "RENAMED", "name": "Renamed"}`,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website",
			body:   `{"description": "changed"}`,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/renamable",
			body:   `{"name": "Renamed Repository"}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/own-slug",
			body:   `{"scm": "git", "is_private": true, "project": {"key": "ABC"}, "name": "Own Name"}`,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/own-slug",
			body:   `{"name": "Own Name", "description": "changed"}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/website-again",
			body:   `{"scm": "git", "is_private": true, "project": {"key": "ABC"}, "name": "Website"}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website/pipelines_config"},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/pipelines_config",
			body:   `{"enabled": true}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website/pipelines_config"},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website/override-settings"},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website/override-settings",
			body:   `{"branching_model": false}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website/environments"},
		{
			method: http.MethodPost,
			path:   environmentPath + "/changes",
			body:   `{"change": {"name": "renamed"}}`,
		},
		{
			method: http.MethodPost,
			path:   environmentPath + "/changes",
			body:   `{"change": {"environment_type": {"name": "Production"}}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/src",
			body:   "message=Add+a+guide&%2Fdocs%2Fguide.md=%23+Guide",
			header: form,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/src",
			body:   "branch=frozen&%2FREADME.md=%23+Frozen",
			header: form,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/src/" + mainBranch + "/README.md"},
		{
			method: http.MethodGet,
			path:   "/2.0/repositories/acme/source/src/" + mainBranch + "/README.md",
			header: http.Header{"If-None-Match": {models.FileETag([]byte("# Source\n"))}},
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/src/" + mainBranch + "/nothing.txt"},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/commits/develop?exclude=" + mainBranch},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/commits/nothing-here"},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/refs/branches",
			body:   `{"name": "feature", "target": {"hash": "HEAD"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/refs/branches",
			body:   `{"name": "feature", "target": {"hash": "HEAD"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/refs/branches",
			body:   `{"name": "release^1", "target": {"hash": "HEAD"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/refs/branches",
			body:   `{"name": "` + strings.Repeat("b", 245) + `", "target": {"hash": "HEAD"}}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/refs/branches/develop"},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/refs/branches/nothing-here"},
		{method: http.MethodDelete, path: "/2.0/repositories/acme/source/refs/branches/" + mainBranch},
		{method: http.MethodDelete, path: "/2.0/repositories/acme/source/refs/branches/protected"},
		{method: http.MethodDelete, path: "/2.0/repositories/acme/source/refs/branches/feature"},
		{method: http.MethodDelete, path: "/2.0/repositories/acme/source/refs/branches/feature"},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/branching-model/settings"},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/source/branching-model/settings",
			body:   `{"development": {"name": "develop", "use_mainbranch": false}}`,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/source/branching-model/settings",
			body:   `{"production": {"enabled": true, "name": "nothing-here", "use_mainbranch": false}}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/branch-restrictions"},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   `{"kind": "delete", "pattern": "develop"}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   `{"kind": "delete", "pattern": "develop"}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   `{"kind": "push", "pattern": "develop", "users": [{"uuid": "{11111111-2222-4333-8444-555555555555}"}]}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   `{"kind": "enforce_merge_checks", "pattern": "main"}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   `{"kind": "push", "pattern": "develop", "groups": [{"slug": "no-such-group"}]}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   fmt.Sprintf(`{"kind": "restrict_merges", "pattern": "develop", "groups": [{"slug": %q}]}`, group.Slug),
		},
		{
			method: http.MethodPut,
			path:   fmt.Sprintf("/2.0/repositories/acme/source/permissions-config/groups/%s", group.Slug),
			body:   `{"permission": "write"}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/source/branch-restrictions",
			body:   fmt.Sprintf(`{"kind": "restrict_merges", "pattern": "develop", "groups": [{"slug": %q}]}`, group.Slug),
		},
		{method: http.MethodGet, path: restrictionPath},
		{method: http.MethodGet, path: "/2.0/repositories/acme/source/branch-restrictions/0"},
		{
			method: http.MethodPut,
			path:   restrictionPath,
			body:   `{"kind": "restrict_merges", "pattern": "release/*", "users": []}`,
		},
		{method: http.MethodDelete, path: restrictionPath},
		{method: http.MethodDelete, path: restrictionPath},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/members"},
		{method: http.MethodGet, path: "/2.0/workspaces/acme/members?pagelen=101"},
		{
			method: http.MethodGet,
			path:   fmt.Sprintf("%s&fields=%%2Bvalues.user.email", membersFilter(fmt.Sprintf("user.email IN (%q)", fakebitbucket.Email))),
		},
		{method: http.MethodGet, path: membersFilter(`user.email="someone@example.com"`)},
		{method: http.MethodGet, path: membersFilter(`user.email IN ("no"body@example.org")`)},
		{method: http.MethodGet, path: membersFilter(filterOf91Addresses())},
		{method: http.MethodGet, path: schedules},
		{
			method: http.MethodPost,
			path:   schedules,
			body:   `{"cron_pattern": "0 0 * * * ? *", "target": {"ref_name": "main", "ref_type": "branch", "selector": {"type": "default"}}}`,
		},
		{
			method: http.MethodPost,
			path:   schedules,
			body:   `{"cron_pattern": "0 0 * * * ? *"}`,
		},
		{
			method: http.MethodPost,
			path:   schedules,
			body:   `{"cron_pattern": "0 0 * * * ? *", "target": {"ref_name": "v1", "ref_type": "tag", "selector": {"type": "default"}}}`,
		},
		{
			method: http.MethodPost,
			path:   schedules,
			body:   `{"cron_pattern": "0 0 * * *", "target": {"ref_name": "main", "ref_type": "branch", "selector": {"type": "default"}}}`,
		},
		{
			method: http.MethodPost,
			path:   schedules,
			body:   `{"cron_pattern": "0 0 * * * ? *", "target": {"ref_name": "main", "ref_type": "branch"}}`,
		},
		{
			method: http.MethodPost,
			path:   "/2.0/repositories/acme/full/pipelines_config/schedules",
			body:   `{"cron_pattern": "0 0 * * * ? *", "target": {"ref_name": "main", "ref_type": "branch", "selector": {"type": "default"}}}`,
		},
		{method: http.MethodGet, path: schedulePath},
		{method: http.MethodGet, path: schedules + "/" + unknownUUID},
		{
			method: http.MethodPut,
			path:   schedulePath,
			body:   `{"enabled": false}`,
		},
		{method: http.MethodDelete, path: schedulePath},
		{method: http.MethodDelete, path: schedulePath},
		{method: http.MethodGet, path: deployKeys},
		{
			method: http.MethodPost,
			path:   deployKeys,
			body:   fmt.Sprintf(`{"key": "%s ci@example.com", "label": "ci"}`, newKey),
		},
		{
			method: http.MethodPost,
			path:   deployKeys,
			body:   fmt.Sprintf(`{"key": "%s"}`, newKey),
		},
		{
			method: http.MethodPost,
			path:   deployKeys,
			body:   `{"key": "not a key"}`,
		},
		{
			method: http.MethodPost,
			path:   deployKeys,
			body:   fmt.Sprintf(`{"key": "%s"}`, fakebitbucket.NewRSAKey(1024)),
		},
		{
			method: http.MethodPost,
			path:   deployKeys,
			body:   fmt.Sprintf(`{"key": %q}`, sshKey.Key),
		},
		{method: http.MethodGet, path: deployKeyPath},
		{method: http.MethodGet, path: deployKeys + "/1"},
		{method: http.MethodDelete, path: deployKeyPath},
		{method: http.MethodDelete, path: deployKeyPath},
		{method: http.MethodGet, path: hooks},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("https://example.com/hook", `["repo:updated", "repo:push"]`, `, "secret": "s3cret"`),
		},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("https://example.com/hook", `["repo:pushed"]`, ""),
		},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("https://example.com/hook", `["repo:created"]`, ""),
		},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("https://example.com/hook", "[]", ""),
		},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("not a url", `["repo:push"]`, ""),
		},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("https://[fd00::1]/hook", `["repo:push"]`, ""),
		},
		{
			method: http.MethodPost,
			path:   hooks,
			body:   newWebhook("https://example.com/hook", `["repo:push"]`, fmt.Sprintf(`, "secret": %q`, strings.Repeat("s", 129))),
		},
		{method: http.MethodGet, path: hookPath},
		{
			method: http.MethodPut,
			path:   hookPath,
			body:   newWebhook("https://example.com/hook", `["pullrequest:fulfilled", "repo:push"]`, ""),
		},
		{method: http.MethodDelete, path: hookPath},
		{method: http.MethodGet, path: hookPath},
		{method: http.MethodDelete, path: hookPath},
		{method: http.MethodGet, path: keyPair},
		{
			method: http.MethodPut,
			path:   keyPair,
			body:   fmt.Sprintf(`{"private_key": %q, "public_key": %q}`, pair.PrivateKey, pair.PublicKey),
		},
		{
			method: http.MethodPut,
			path:   keyPair,
			body:   fmt.Sprintf(`{"public_key": %q}`, pair.PublicKey),
		},
		{
			method: http.MethodPut,
			path:   keyPair,
			body:   fmt.Sprintf(`{"private_key": %q}`, pair.PrivateKey),
		},
		{method: http.MethodGet, path: keyPair},
		{method: http.MethodDelete, path: keyPair},
		{method: http.MethodDelete, path: keyPair},
		{method: http.MethodGet, path: knownHosts},
		{method: http.MethodGet, path: fmt.Sprintf("%s?pagelen=101", knownHosts)},
		{
			method: http.MethodPost,
			path:   knownHosts,
			body:   newKnownHost("git.example.com", hostKey),
		},
		{
			method: http.MethodPost,
			path:   knownHosts,
			body:   fmt.Sprintf(`{"public_key": {"key": %q, "key_type": "ssh-ed25519"}}`, hostKey),
		},
		{
			method: http.MethodPost,
			path:   knownHosts,
			body:   newKnownHost("prefixed.example.com", fmt.Sprintf("ssh-ed25519 %s", hostKey)),
		},
		{
			method: http.MethodPost,
			path:   knownHosts,
			body:   newKnownHost("bitbucket.org", hostKey),
		},
		{
			method: http.MethodPost,
			path:   knownHosts,
			body:   newKnownHost("git.example.com", "AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"),
		},
		{method: http.MethodGet, path: knownHostPath},
		{
			method: http.MethodPut,
			path:   knownHostPath,
			body:   newKnownHost("[git.example.com]:2222", hostKey),
		},
		{method: http.MethodDelete, path: knownHostPath},
		{method: http.MethodGet, path: knownHostPath},
		{method: http.MethodDelete, path: knownHostPath},
		{method: http.MethodGet, path: sshKeys},
		{method: http.MethodGet, path: fmt.Sprintf("%s?pagelen=101", sshKeys)},
		{
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": "%s ci@example.com", "label": "ci"}`, accountKey),
		},
		{
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": %q}`, accountKey),
		},
		{
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": %q}`, fakebitbucket.NewRSAKey(1024)),
		},
		{
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": %q}`, heldDeployKey.Key),
		},
		{
			method: http.MethodPost,
			path:   sshKeys,
			body:   fmt.Sprintf(`{"key": %q, "expires_on": "2026-01-01T00:00:00Z"}`, fakebitbucket.NewEd25519Key()),
		},
		{method: http.MethodGet, path: sshKeyPath},
		{
			method: http.MethodPut,
			path:   sshKeyPath,
			body:   `{"label": "relabelled"}`,
		},
		{
			method: http.MethodPut,
			path:   sshKeyPath,
			body:   `{"key": "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIPBCN42/I26g+roPua4yVTdkJKQnwqvJ9AP6dZCG5lok"}`,
		},
		{
			method: http.MethodPut,
			path:   sshKeyPath,
			body:   `{"expires_on": "2099-01-01T00:00:00Z"}`,
		},
		{method: http.MethodDelete, path: sshKeyPath},
		{method: http.MethodGet, path: sshKeyPath},
		{method: http.MethodDelete, path: sshKeyPath},
		{
			method: http.MethodPost,
			path:   forks,
			body:   `{"name": "website fork", "is_private": true, "project": {"key": "ABC"}}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website-fork"},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website-fork",
			body:   `{"description": "A fork"}`,
		},
		{method: http.MethodGet, path: "/2.0/repositories/acme/website-fork"},
		{
			method: http.MethodPost,
			path:   forks,
			body:   `{"name": "website fork", "is_private": true, "project": {"key": "ABC"}}`,
		},
		{
			method: http.MethodPost,
			path:   forks,
			body:   `{"is_private": true}`,
		},
		{
			method: http.MethodPost,
			path:   forks,
			body:   `{"name": "public fork", "is_private": false, "project": {"key": "ABC"}}`,
		},
		{
			method: http.MethodPut,
			path:   "/2.0/repositories/acme/website",
			body:   `{"fork_policy": "no_forks"}`,
		},
		{
			method: http.MethodPost,
			path:   forks,
			body:   `{"name": "forbidden fork", "is_private": true, "project": {"key": "ABC"}}`,
		},
		{method: http.MethodDelete, path: workspaceVariables + "/" + url.PathEscape(workspaceVariable.UUID)},
		{method: http.MethodDelete, path: workspaceVariables + "/" + url.PathEscape(workspaceVariable.UUID)},
		{method: http.MethodDelete, path: repositoryVariables + "/" + url.PathEscape(repositoryVariable.UUID)},
		{method: http.MethodDelete, path: deploymentVariables + "/" + url.PathEscape(deploymentVariable.UUID)},
		{method: http.MethodDelete, path: deploymentVariables + "/" + url.PathEscape(deploymentVariable.UUID)},
		{method: http.MethodGet, path: groupsV1},
		{method: http.MethodPost, path: groupsV1, body: "name=tfacc-new", header: form},
		{method: http.MethodPost, path: groupsV1, body: "name=tfacc-new", header: form},
		{method: http.MethodPost, path: groupsV1, body: `{"name": "tfacc-json"}`},
		{method: http.MethodGet, path: groupsV1 + "/" + group.Slug},
		{method: http.MethodGet, path: groupsV1 + "/" + noGroup},
		{method: http.MethodPut, path: newGroup, body: `{"name": "tfacc-new", "email_forwarding_disabled": true}`},
		{method: http.MethodPut, path: newGroup, body: `{"name": "tfacc-new", "permission": "read"}`},
		{method: http.MethodPut, path: newGroup, body: `{"name": "tfacc-new", "auto_add": true}`},
		{method: http.MethodPut, path: newGroup + "/", body: `{"name": "tfacc-new", "email_forwarding_disabled": false}`},
		{method: http.MethodPut, path: groupsV1 + "/" + noGroup, body: `{"name": "tfacc-none"}`},
		{method: http.MethodPut, path: newGroup + "/members/" + self},
		{method: http.MethodPut, path: newGroup + "/members/" + self},
		{method: http.MethodPut, path: newGroup + "/members/" + strings.Trim(fakebitbucket.User().UUID, "{}")},
		{method: http.MethodGet, path: newGroup + "/members"},
		{method: http.MethodGet, path: groupsV1 + "/" + noGroup + "/members"},
		{method: http.MethodDelete, path: newGroup + "/members/" + self},
		{method: http.MethodDelete, path: groupsV1 + "/" + noGroup + "/members/" + self},
		{method: http.MethodDelete, path: newGroup},
		{method: http.MethodDelete, path: newGroup},
		{method: http.MethodPost, path: "/1.0/groups/managed", body: "name=tfacc-new", header: form},
		{method: http.MethodPut, path: managedGroupPath, body: `{"name": "tfacc-new"}`},
		{method: http.MethodPut, path: managedGroupPath + "/members/" + self},
		{method: http.MethodDelete, path: managedGroupPath + "/members/" + self},
		{method: http.MethodDelete, path: managedGroupPath},
		{method: http.MethodDelete, path: environmentPath},
		{method: http.MethodDelete, path: "/2.0/workspaces/acme/projects/ABC"},
		{method: http.MethodDelete, path: "/2.0/workspaces/acme/projects/EMPTY"},
		{method: http.MethodDelete, path: "/2.0/workspaces/acme/projects/NOSUCHPROJECT"},
		{method: http.MethodDelete, path: "/2.0/repositories/acme/website"},
		{method: http.MethodDelete, path: "/2.0/repositories/acme/website"},
	}

	answers := make([]map[string]any, 0, len(requests))
	answered := map[string]bool{}
	for _, request := range requests {
		answer := request.send(t, fake)
		requests := fake.Requests()
		route := requests[len(requests)-1].Route
		answered[route] = true

		// The body goes as it came, so an array or a string is compared too, not lost as null; one
		// that is not JSON, such as a file's content, goes as a string.
		body := json.RawMessage("null")
		switch {
		case len(answer.raw) == 0:
		case strings.HasPrefix(answer.header.Get("Content-Type"), "application/json"):
			require.True(t, json.Valid(answer.raw), "TestAnswers: %s %s answered a body that is not JSON", request.method, request.path)
			body = answer.raw
		default:
			encoded, err := json.Marshal(string(answer.raw))
			require.NoError(t, err)
			body = encoded
		}

		answers = append(answers, map[string]any{
			"operation": route,
			"status":    answer.status,
			"body":      body,
		})
	}

	for _, route := range fakebitbucket.RoutePatterns(fake) {
		// The token address is left out, with no answer of Bitbucket's to compare it with.
		if route != fmt.Sprintf("POST %s", fakebitbucket.TokenPath) {
			assert.True(t, answered[route], "TestAnswers sends no request to %s", route)
		}
	}

	if file := os.Getenv("FAKEBITBUCKET_ANSWERS"); file != "" {
		encoded, err := json.MarshalIndent(answers, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(file, encoded, 0o600)) //nolint:gosec // the file the caller named
	}
}
