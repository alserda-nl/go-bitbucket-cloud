package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The pages the Pipelines lists are asked for: 100, the largest page the other lists take.
const (
	// variablesLargestPage is the largest page the three variables lists are asked for.
	variablesLargestPage = 100
	// runnersLargestPage is the largest page the runners list is asked for.
	runnersLargestPage = 100
	// schedulesLargestPage is the largest page the schedules list is asked for; a repository holds at
	// most 100 schedules.
	schedulesLargestPage = 100
	// knownHostsLargestPage is the page the known hosts list is asked for, which takes larger ones too.
	knownHostsLargestPage = 100
)

// PipelinesArea holds the calls of the Pipelines group of Atlassian's API reference. For the
// variables an API token needs the scope read:pipeline:bitbucket to read and admin:pipeline:bitbucket
// to write.
type PipelinesArea struct {
	// client sends the calls.
	client *Client
}

// GetConfig reads whether a repository's pipelines run. Until they are switched on or off once,
// Bitbucket answers 404, an error matching ErrNotFound that means they are off, although its message
// says the repository does not exist; a missing repository answers 404 too, so read it first. An API
// token needs the scope admin:repository:bitbucket, even to read.
func (a *PipelinesArea) GetConfig(ctx context.Context, workspace, repoSlug string) (*models.PipelinesConfig, error) {
	return callFor[models.PipelinesConfig](ctx, a.client, http.MethodGet, apiPath("repositories", workspace, repoSlug, "pipelines_config"), nil)
}

// UpdateConfig switches a repository's pipelines on or off. Switched on for the first time in a
// repository without deployment environments, they bring the hidden environments Test, Staging and
// Production a few seconds later. An API token needs the scope admin:repository:bitbucket.
func (a *PipelinesArea) UpdateConfig(ctx context.Context, workspace, repoSlug string, config models.PipelinesConfigRequest) (*models.PipelinesConfig, error) {
	return callFor[models.PipelinesConfig](ctx, a.client, http.MethodPut, apiPath("repositories", workspace, repoSlug, "pipelines_config"), config)
}

// ListWorkspaceVariables returns a workspace's pipeline variables, oldest first as Bitbucket orders
// them: all of them unless a ListOption says otherwise; a secured one comes without its value.
func (a *PipelinesArea) ListWorkspaceVariables(ctx context.Context, workspace string, opts ...ListOption) ([]models.PipelineVariable, error) {
	return list[models.PipelineVariable](ctx, a.client, workspaceVariables(workspace), variablesLargestPage, opts)
}

// GetWorkspaceVariable reads a workspace's variable by its UUID in braces. One that is not there
// fails with an error matching ErrNotFound.
func (a *PipelinesArea) GetWorkspaceVariable(ctx context.Context, workspace, variableUUID string) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodGet, append(workspaceVariables(workspace), variableUUID), nil)
}

// CreateWorkspaceVariable creates a variable in a workspace. A key the workspace has fails with 409
// and the key variable-service.variable.duplicate.
func (a *PipelinesArea) CreateWorkspaceVariable(ctx context.Context, workspace string, variable models.PipelineVariableRequest) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodPost, workspaceVariables(workspace), variable)
}

// UpdateWorkspaceVariable replaces a workspace variable's key, value and secured.
func (a *PipelinesArea) UpdateWorkspaceVariable(ctx context.Context, workspace, variableUUID string, variable models.PipelineVariableRequest) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodPut, append(workspaceVariables(workspace), variableUUID), variable)
}

// DeleteWorkspaceVariable deletes a workspace's variable. One that is not there fails with an error
// matching ErrNotFound.
func (a *PipelinesArea) DeleteWorkspaceVariable(ctx context.Context, workspace, variableUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(workspaceVariables(workspace), variableUUID), nil, nil, nil)
}

// ListRepositoryVariables returns a repository's pipeline variables, oldest first as Bitbucket
// orders them: all of them unless a ListOption says otherwise; a secured one comes without its value.
func (a *PipelinesArea) ListRepositoryVariables(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.PipelineVariable, error) {
	return list[models.PipelineVariable](ctx, a.client, repositoryVariables(workspace, repoSlug), variablesLargestPage, opts)
}

// GetRepositoryVariable reads a repository's variable by its UUID in braces. One that is not there
// fails with an error matching ErrNotFound.
func (a *PipelinesArea) GetRepositoryVariable(ctx context.Context, workspace, repoSlug, variableUUID string) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodGet, append(repositoryVariables(workspace, repoSlug), variableUUID), nil)
}

// CreateRepositoryVariable creates a variable in a repository. A key the repository has fails with
// 409; right after the repository's create, Bitbucket can answer 404 for a few seconds.
func (a *PipelinesArea) CreateRepositoryVariable(ctx context.Context, workspace, repoSlug string, variable models.PipelineVariableRequest) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodPost, repositoryVariables(workspace, repoSlug), variable)
}

// UpdateRepositoryVariable replaces a repository variable's key, value and secured.
func (a *PipelinesArea) UpdateRepositoryVariable(ctx context.Context, workspace, repoSlug, variableUUID string, variable models.PipelineVariableRequest) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodPut, append(repositoryVariables(workspace, repoSlug), variableUUID), variable)
}

// DeleteRepositoryVariable deletes a repository's variable. One that is not there fails with an
// error matching ErrNotFound.
func (a *PipelinesArea) DeleteRepositoryVariable(ctx context.Context, workspace, repoSlug, variableUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(repositoryVariables(workspace, repoSlug), variableUUID), nil, nil, nil)
}

// ListDeploymentVariables returns a deployment environment's variables, oldest first as Bitbucket
// orders them and a secured one without its value: all of them unless a ListOption says otherwise.
// It is also how one is read, which Bitbucket has no call for; a deleted environment's are still listed.
func (a *PipelinesArea) ListDeploymentVariables(ctx context.Context, workspace, repoSlug, environmentUUID string, opts ...ListOption) ([]models.PipelineVariable, error) {
	return list[models.PipelineVariable](ctx, a.client, deploymentVariables(workspace, repoSlug, environmentUUID), variablesLargestPage, opts)
}

// CreateDeploymentVariable creates a variable in a deployment environment. A key the environment
// has fails with 409. The answer has the workspace's, the repository's and the environment's UUIDs,
// and no scope, system or type.
func (a *PipelinesArea) CreateDeploymentVariable(ctx context.Context, workspace, repoSlug, environmentUUID string, variable models.PipelineVariableRequest) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodPost, deploymentVariables(workspace, repoSlug, environmentUUID), variable)
}

// UpdateDeploymentVariable replaces a deployment variable's key, value and secured.
func (a *PipelinesArea) UpdateDeploymentVariable(ctx context.Context, workspace, repoSlug, environmentUUID, variableUUID string, variable models.PipelineVariableRequest) (*models.PipelineVariable, error) {
	return callFor[models.PipelineVariable](ctx, a.client, http.MethodPut, append(deploymentVariables(workspace, repoSlug, environmentUUID), variableUUID), variable)
}

// DeleteDeploymentVariable deletes a deployment environment's variable. One that is not there fails
// with an error matching ErrNotFound.
func (a *PipelinesArea) DeleteDeploymentVariable(ctx context.Context, workspace, repoSlug, environmentUUID, variableUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(deploymentVariables(workspace, repoSlug, environmentUUID), variableUUID), nil, nil, nil)
}

// ListWorkspaceRunners returns a workspace's self-hosted runners, newest first as Bitbucket orders
// them: all of them unless a ListOption says otherwise. An API token needs the scope
// read:runner:bitbucket.
func (a *PipelinesArea) ListWorkspaceRunners(ctx context.Context, workspace string, opts ...ListOption) ([]models.PipelineRunner, error) {
	return list[models.PipelineRunner](ctx, a.client, workspaceRunners(workspace), runnersLargestPage, opts)
}

// CreateWorkspaceRunner creates a self-hosted runner in a workspace. Its answer is the only one that
// holds the runner's OAuth client secret, which a runner process needs to register. Two runners may
// share a name. An API token needs the scopes read:runner:bitbucket and write:runner:bitbucket.
func (a *PipelinesArea) CreateWorkspaceRunner(ctx context.Context, workspace string, runner models.PipelineRunnerRequest) (*models.PipelineRunner, error) {
	return callFor[models.PipelineRunner](ctx, a.client, http.MethodPost, workspaceRunners(workspace), runner)
}

// GetWorkspaceRunner reads a workspace's runner by its UUID in braces, without its OAuth client secret.
// One that is not there fails with an error matching ErrNotFound. An API token needs the scope
// read:runner:bitbucket.
func (a *PipelinesArea) GetWorkspaceRunner(ctx context.Context, workspace, runnerUUID string) (*models.PipelineRunner, error) {
	return callFor[models.PipelineRunner](ctx, a.client, http.MethodGet, append(workspaceRunners(workspace), runnerUUID), nil)
}

// UpdateWorkspaceRunner replaces a runner's name and labels. Bitbucket can answer with the runner as it
// was before the change, so read it again for the new one. An API token needs the scopes
// read:runner:bitbucket and write:runner:bitbucket.
func (a *PipelinesArea) UpdateWorkspaceRunner(ctx context.Context, workspace, runnerUUID string, runner models.PipelineRunnerRequest) (*models.PipelineRunner, error) {
	return callFor[models.PipelineRunner](ctx, a.client, http.MethodPut, append(workspaceRunners(workspace), runnerUUID), runner)
}

// DeleteWorkspaceRunner deletes a workspace's runner. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope write:runner:bitbucket.
func (a *PipelinesArea) DeleteWorkspaceRunner(ctx context.Context, workspace, runnerUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(workspaceRunners(workspace), runnerUUID), nil, nil, nil)
}

// ListRepositoryRunners returns a repository's self-hosted runners, newest first as Bitbucket orders
// them: all of them unless a ListOption says otherwise. The workspace's runners are not among them. An
// API token needs the scope read:runner:bitbucket.
func (a *PipelinesArea) ListRepositoryRunners(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.PipelineRunner, error) {
	return list[models.PipelineRunner](ctx, a.client, repositoryRunners(workspace, repoSlug), runnersLargestPage, opts)
}

// CreateRepositoryRunner creates a self-hosted runner in a repository; deleting the repository deletes
// it. Only this answer holds the runner's OAuth client secret, which a runner process needs to register.
// An API token needs the scopes read:runner:bitbucket and write:runner:bitbucket.
func (a *PipelinesArea) CreateRepositoryRunner(ctx context.Context, workspace, repoSlug string, runner models.PipelineRunnerRequest) (*models.PipelineRunner, error) {
	return callFor[models.PipelineRunner](ctx, a.client, http.MethodPost, repositoryRunners(workspace, repoSlug), runner)
}

// GetRepositoryRunner reads a repository's runner by its UUID in braces, without its OAuth client
// secret. One that is not there, or is another repository's or the workspace's, fails with an error
// matching ErrNotFound. An API token needs the scope read:runner:bitbucket.
func (a *PipelinesArea) GetRepositoryRunner(ctx context.Context, workspace, repoSlug, runnerUUID string) (*models.PipelineRunner, error) {
	return callFor[models.PipelineRunner](ctx, a.client, http.MethodGet, append(repositoryRunners(workspace, repoSlug), runnerUUID), nil)
}

// UpdateRepositoryRunner replaces a repository runner's name and labels. Bitbucket can answer with the
// runner as it was before the change, so read it again for the new one. An API token needs the scopes
// read:runner:bitbucket and write:runner:bitbucket.
func (a *PipelinesArea) UpdateRepositoryRunner(ctx context.Context, workspace, repoSlug, runnerUUID string, runner models.PipelineRunnerRequest) (*models.PipelineRunner, error) {
	return callFor[models.PipelineRunner](ctx, a.client, http.MethodPut, append(repositoryRunners(workspace, repoSlug), runnerUUID), runner)
}

// DeleteRepositoryRunner deletes a repository's runner. One that is not there fails with an error
// matching ErrNotFound. An API token needs the scope write:runner:bitbucket.
func (a *PipelinesArea) DeleteRepositoryRunner(ctx context.Context, workspace, repoSlug, runnerUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(repositoryRunners(workspace, repoSlug), runnerUUID), nil, nil, nil)
}

// CreateSchedule creates a schedule in a repository. Bitbucket makes the same schedule twice and refuses
// a repository's 101st with 403. An API token needs the scopes read:pipeline:bitbucket and
// write:pipeline:bitbucket.
func (a *PipelinesArea) CreateSchedule(ctx context.Context, workspace, repoSlug string, schedule models.PipelineScheduleRequest) (*models.PipelineSchedule, error) {
	return callFor[models.PipelineSchedule](ctx, a.client, http.MethodPost, schedules(workspace, repoSlug), schedule)
}

// GetSchedule reads a repository's schedule by its UUID in braces. One that is not there fails with an
// error matching ErrNotFound. An API token needs the scope read:pipeline:bitbucket.
func (a *PipelinesArea) GetSchedule(ctx context.Context, workspace, repoSlug, scheduleUUID string) (*models.PipelineSchedule, error) {
	return callFor[models.PipelineSchedule](ctx, a.client, http.MethodGet, append(schedules(workspace, repoSlug), scheduleUUID), nil)
}

// UpdateSchedule turns a schedule on or off, the only change Bitbucket makes to one. An API token needs
// the scopes read:pipeline:bitbucket and write:pipeline:bitbucket.
func (a *PipelinesArea) UpdateSchedule(ctx context.Context, workspace, repoSlug, scheduleUUID string, update models.PipelineScheduleUpdate) (*models.PipelineSchedule, error) {
	return callFor[models.PipelineSchedule](ctx, a.client, http.MethodPut, append(schedules(workspace, repoSlug), scheduleUUID), update)
}

// DeleteSchedule deletes a repository's schedule; Bitbucket answers 204 for one that is not there too.
// An API token needs the scope write:pipeline:bitbucket.
func (a *PipelinesArea) DeleteSchedule(ctx context.Context, workspace, repoSlug, scheduleUUID string) error {
	return a.client.call(ctx, http.MethodDelete, append(schedules(workspace, repoSlug), scheduleUUID), nil, nil, nil)
}

// ListSchedules returns a repository's schedules: all of them unless a ListOption says otherwise. An
// API token needs the scope read:pipeline:bitbucket.
func (a *PipelinesArea) ListSchedules(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.PipelineSchedule, error) {
	return list[models.PipelineSchedule](ctx, a.client, schedules(workspace, repoSlug), schedulesLargestPage, opts)
}

// GetSSHKeyPair reads a repository's SSH key pair for its pipelines: its public key, never the private
// one. A repository without one fails with an error matching ErrNotFound. An API token needs the scope
// read:pipeline:bitbucket.
func (a *PipelinesArea) GetSSHKeyPair(ctx context.Context, workspace, repoSlug string) (*models.PipelineSSHKeyPair, error) {
	return callFor[models.PipelineSSHKeyPair](ctx, a.client, http.MethodGet, sshKeyPair(workspace, repoSlug), nil)
}

// PutSSHKeyPair sets a repository's SSH key pair, in place of any it has. An API token needs the scope
// admin:pipeline:bitbucket.
func (a *PipelinesArea) PutSSHKeyPair(ctx context.Context, workspace, repoSlug string, pair models.PipelineSSHKeyPairRequest) (*models.PipelineSSHKeyPair, error) {
	return callFor[models.PipelineSSHKeyPair](ctx, a.client, http.MethodPut, sshKeyPair(workspace, repoSlug), pair)
}

// DeleteSSHKeyPair deletes a repository's SSH key pair. A repository without one fails with an error
// matching ErrNotFound. An API token needs the scope admin:pipeline:bitbucket.
func (a *PipelinesArea) DeleteSSHKeyPair(ctx context.Context, workspace, repoSlug string) error {
	return a.client.call(ctx, http.MethodDelete, sshKeyPair(workspace, repoSlug), nil, nil, nil)
}

// CreateKnownHost adds a host to those a repository's pipelines trust over SSH. Bitbucket takes the same
// host and key twice. An API token needs the scope admin:pipeline:bitbucket.
func (a *PipelinesArea) CreateKnownHost(ctx context.Context, workspace, repoSlug string, host models.PipelineKnownHostRequest) (*models.PipelineKnownHost, error) {
	return callFor[models.PipelineKnownHost](ctx, a.client, http.MethodPost, knownHosts(workspace, repoSlug), host)
}

// GetKnownHost reads a repository's known host by its UUID. One that is not there fails with an error
// matching ErrNotFound. An API token needs the scope read:pipeline:bitbucket.
func (a *PipelinesArea) GetKnownHost(ctx context.Context, workspace, repoSlug, hostUUID string) (*models.PipelineKnownHost, error) {
	return callFor[models.PipelineKnownHost](ctx, a.client, http.MethodGet, knownHost(workspace, repoSlug, hostUUID), nil)
}

// UpdateKnownHost changes a known host's hostname and key. An API token needs the scope
// admin:pipeline:bitbucket.
func (a *PipelinesArea) UpdateKnownHost(ctx context.Context, workspace, repoSlug, hostUUID string, host models.PipelineKnownHostRequest) (*models.PipelineKnownHost, error) {
	return callFor[models.PipelineKnownHost](ctx, a.client, http.MethodPut, knownHost(workspace, repoSlug, hostUUID), host)
}

// DeleteKnownHost deletes a repository's known host. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope admin:pipeline:bitbucket.
func (a *PipelinesArea) DeleteKnownHost(ctx context.Context, workspace, repoSlug, hostUUID string) error {
	return a.client.call(ctx, http.MethodDelete, knownHost(workspace, repoSlug, hostUUID), nil, nil, nil)
}

// ListKnownHosts returns a repository's known hosts, the oldest first: all of them unless a ListOption
// says otherwise. An API token needs the scope read:pipeline:bitbucket.
func (a *PipelinesArea) ListKnownHosts(ctx context.Context, workspace, repoSlug string, opts ...ListOption) ([]models.PipelineKnownHost, error) {
	return list[models.PipelineKnownHost](ctx, a.client, knownHosts(workspace, repoSlug), knownHostsLargestPage, opts)
}

// GetOIDCConfiguration reads the OpenID Connect discovery document of a workspace's Pipelines, by its
// slug in any case or its UUID in braces. It goes without the credential, as Bitbucket refuses an API
// token here; a workspace that is not there fails with an error matching ErrNotFound.
func (a *PipelinesArea) GetOIDCConfiguration(ctx context.Context, workspace string) (*models.PipelineOIDCConfiguration, error) {
	return callFor[models.PipelineOIDCConfiguration](withoutCredential(ctx), a.client, http.MethodGet, oidcProvider(workspace, ".well-known", "openid-configuration"), nil)
}

// GetOIDCKeys reads the public keys that sign the identity tokens of a workspace's steps. It goes
// without the credential, as Bitbucket refuses an API token here; a workspace that is not there fails
// with an error matching ErrNotFound.
func (a *PipelinesArea) GetOIDCKeys(ctx context.Context, workspace string) (*models.PipelineOIDCKeys, error) {
	return callFor[models.PipelineOIDCKeys](withoutCredential(ctx), a.client, http.MethodGet, oidcProvider(workspace, "keys.json"), nil)
}

// workspaceVariables is the path of a workspace's variables; its "pipelines-config" has a hyphen.
func workspaceVariables(workspace string) []string {
	return apiPath("workspaces", workspace, "pipelines-config", "variables")
}

// repositoryVariables is the path of a repository's variables; its "pipelines_config" has an underscore.
func repositoryVariables(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "pipelines_config", "variables")
}

// deploymentVariables is the path of a deployment environment's variables.
func deploymentVariables(workspace, repoSlug, environmentUUID string) []string {
	return apiPath("repositories", workspace, repoSlug, "deployments_config", "environments", environmentUUID, "variables")
}

// workspaceRunners is the path of a workspace's runners.
func workspaceRunners(workspace string) []string {
	return apiPath("workspaces", workspace, "pipelines-config", "runners")
}

// repositoryRunners is the path of a repository's runners.
func repositoryRunners(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "pipelines-config", "runners")
}

// schedules is the path of a repository's schedules.
func schedules(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "pipelines_config", "schedules")
}

// sshKeyPair is the path of a repository's SSH key pair.
func sshKeyPair(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "pipelines_config", "ssh", "key_pair")
}

// knownHosts is the path of a repository's known hosts.
func knownHosts(workspace, repoSlug string) []string {
	return apiPath("repositories", workspace, repoSlug, "pipelines_config", "ssh", "known_hosts")
}

// knownHost is the path of one known host.
func knownHost(workspace, repoSlug, hostUUID string) []string {
	return append(knownHosts(workspace, repoSlug), hostUUID)
}

// oidcProvider is the path of a workspace's Pipelines OpenID Connect provider, then segments.
func oidcProvider(workspace string, segments ...string) []string {
	return append(apiPath("workspaces", workspace, "pipelines-config", "identity", "oidc"), segments...)
}
