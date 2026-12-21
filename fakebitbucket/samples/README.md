# Sample answers

Each file here is an answer Bitbucket Cloud gave in the maintainers' test workspace, with every UUID, every name of an account, a workspace or a repository, and every commit hash replaced by a placeholder, unless the table marks it as hand-written. A variable's value and a webhook's address hold the placeholder the recording already gave them, such as `<redacted: string, 3 chars>`. The fake's builders start from them, so a test starts from what Bitbucket sends. The maintainers make these files, and this one, from the answers they record in that workspace: a sample changes through a new recording, not by hand.

| Sample | Endpoint | Replaced, or the source of a hand-written one |
|---|---|---|
| `branch-restriction.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions/{id}` | 2 UUIDs, 5 names, 1 error ID, 1 avatar, 1 restriction number |
| `branch.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/refs/branches/{name}` | 3 UUIDs, 5 names, 1 commit hash, 1 error ID, 1 avatar |
| `branching-model-settings.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/branching-model/settings` | 2 names |
| `commits.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/commits/{revision}` | 3 UUIDs, 5 names, 2 commit hashes, 1 error ID, 1 avatar |
| `default-reviewers.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/default-reviewers` | 2 UUIDs, 3 names, 1 error ID, 1 avatar |
| `deploy-key.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/deploy-keys/{key_id}` | 1 UUID, 2 names, 1 deploy key comment, 1 deploy key label, 1 deploy key number |
| `deployment-variable-created.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/deployments_config/environments/{environment_uuid}/variables` | 4 UUIDs |
| `deployment-variable.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/deployments_config/environments/{environment_uuid}/variables/{variable_uuid}` | 1 UUID |
| `environment.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/environments/{environment_uuid}` | 1 UUID |
| `errors/branch-create-failed.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/refs/branches` | nothing |
| `errors/branch-exists.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/refs/branches` | nothing |
| `errors/branch-name-invalid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/refs/branches` | nothing |
| `errors/branch-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/refs/branches/{name}` | nothing |
| `errors/branch-restriction-exists.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | 1 restriction number |
| `errors/branch-restriction-group-not-found.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | nothing |
| `errors/branch-restriction-group-without-access.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | 1 name |
| `errors/branch-restriction-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions/{id}` | nothing |
| `errors/branch-restriction-premium.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | nothing |
| `errors/branch-restriction-source-branch-empty.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | nothing |
| `errors/branch-restriction-source-branch-invalid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | nothing |
| `errors/branch-restriction-source-branches-on-another-kind.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | nothing |
| `errors/branch-restriction-unknown-kind.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | nothing |
| `errors/branch-restriction-user-not-found.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/branch-restrictions` | 1 UUID |
| `errors/commit-not-found.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/refs/branches` | nothing |
| `errors/default-reviewer-no-user.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/default-reviewers/{target_username}` | 1 UUID |
| `errors/default-reviewer-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/default-reviewers/{target_username}` | nothing |
| `errors/default-reviewer-team.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/default-reviewers/{target_username}` | nothing |
| `errors/default-reviewer-without-access.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/default-reviewers/{target_username}` | 1 name |
| `errors/deploy-key-exists.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/deploy-keys` | nothing |
| `errors/deploy-key-invalid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/deploy-keys` | nothing |
| `errors/deploy-key-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/deploy-keys/{key_id}` | nothing |
| `errors/deploy-key-too-short.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/deploy-keys` | nothing |
| `errors/deployment-variable-read-refused.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/deployments_config/environments/{environment_uuid}/variables/{variable_uuid}` | nothing |
| `errors/development-branch-next-to-main-branch.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/branching-model/settings` | nothing |
| `errors/development-branch-not-found.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/branching-model/settings` | nothing |
| `errors/environment-change-not-supported.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/environments/{environment_uuid}/changes` | nothing |
| `errors/environment-exists.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/environments` | nothing |
| `errors/environment-limit.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/environments` | nothing |
| `errors/environment-never-existed.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/deployments_config/environments/{environment_uuid}/variables` | nothing |
| `errors/environment-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/environments/{environment_uuid}` | 2 UUIDs |
| `errors/environment-uuid-not-valid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/deployments_config/environments/{environment_uuid}/variables` | nothing |
| `errors/file-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/src/{commit}/{path}` | nothing |
| `errors/fork-name-taken.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/forks` | 1 name |
| `errors/fork-not-allowed.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/forks` | 1 name |
| `errors/fork-public-in-private-project.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/forks` | nothing |
| `errors/fork-slug-taken.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/forks` | 1 name |
| `errors/group-members-not-found.json` | `GET /1.0/groups/{workspace}/{group_slug}/members` | nothing |
| `errors/group-not-found.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/groups/{group_slug}` | nothing |
| `errors/group-read-not-found.json` | `GET /1.0/groups/{workspace}/{group_slug}` | nothing |
| `errors/group-slug-not-a-uuid.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/groups/{group_slug}` | nothing |
| `errors/group-write-not-allowed-text.json` | `POST /1.0/groups/{workspace}` | hand-written: Bitbucket answers a 1.0 group create, update and member add with 405 in text/plain in a workspace administered at admin.atlassian.com: the text here is made up, the status and the content type are Bitbucket's |
| `errors/group-write-not-allowed.json` | `DELETE /1.0/groups/{workspace}/{group_slug}` | nothing |
| `errors/hook-event-not-for-repositories.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/hooks` | nothing |
| `errors/hook-event-unknown.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/hooks` | nothing |
| `errors/hook-events-none.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/hooks` | nothing |
| `errors/hook-events-subject-unknown.json` | `GET /2.0/hook_events/{subject_type}` | nothing |
| `errors/hook-events-token-refused.json` | `GET /2.0/hook_events/{subject_type}` | nothing |
| `errors/hook-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/hooks/{uid}` | 1 UUID |
| `errors/hook-secret-too-long.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/hooks` | nothing |
| `errors/hook-url-not-public.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/hooks` | nothing |
| `errors/hook-url-unparsable.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/hooks` | nothing |
| `errors/invalid-pagelen.json` | `GET /2.0/workspaces/{workspace}/projects` | nothing |
| `errors/known-host-hostname-not-allowed.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts` | nothing |
| `errors/known-host-hostname-required.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts` | nothing |
| `errors/known-host-key-invalid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts` | nothing |
| `errors/known-host-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts/{known_host_uuid}` | 2 UUIDs |
| `errors/known-host-public-key-not-allowed.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts` | nothing |
| `errors/main-branch-delete-refused.json` | `DELETE /2.0/repositories/{workspace}/{repo_slug}/refs/branches/{name}` | nothing |
| `errors/no-such-file.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/src/{commit}/{path}` | nothing |
| `errors/oidc-configuration-token-refused.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/identity/oidc/.well-known/openid-configuration` | nothing |
| `errors/oidc-configuration-workspace-not-found.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/identity/oidc/.well-known/openid-configuration` | nothing |
| `errors/oidc-keys-token-refused.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/identity/oidc/keys.json` | nothing |
| `errors/oidc-keys-workspace-not-found.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/identity/oidc/keys.json` | nothing |
| `errors/parent-not-found.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/src` | nothing |
| `errors/permission-no-user.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/users/{selected_user_id}` | 1 UUID |
| `errors/permission-not-a-member.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/users/{selected_user_id}` | nothing |
| `errors/permission-not-valid.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/users/{selected_user_id}` | nothing |
| `errors/pipelines-config-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config` | 2 UUIDs |
| `errors/production-branch-not-found.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/branching-model/settings` | nothing |
| `errors/project-default-reviewer-no-user.json` | `PUT /2.0/workspaces/{workspace}/projects/{project_key}/default-reviewers/{selected_user}` | 1 UUID |
| `errors/project-default-reviewer-not-a-member.json` | `PUT /2.0/workspaces/{workspace}/projects/{project_key}/default-reviewers/{selected_user}` | nothing |
| `errors/project-default-reviewer-not-found.json` | `GET /2.0/workspaces/{workspace}/projects/{project_key}/default-reviewers/{selected_user}` | nothing |
| `errors/project-exists.json` | `POST /2.0/workspaces/{workspace}/projects` | nothing |
| `errors/project-not-empty.json` | `DELETE /2.0/workspaces/{workspace}/projects/{project_key}` | nothing |
| `errors/project-not-found.json` | `GET /2.0/workspaces/{workspace}/projects/{project_key}` | nothing |
| `errors/project-private-with-public-repositories.json` | `PUT /2.0/workspaces/{workspace}/projects/{project_key}` | nothing |
| `errors/push-refused.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/src` | nothing |
| `errors/repository-exists.json` | `POST /2.0/repositories/{workspace}/{repo_slug}` | 1 name |
| `errors/repository-name-taken.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}` | 1 name |
| `errors/repository-not-available.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}` | nothing |
| `errors/repository-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}` | nothing |
| `errors/repository-public-forks-required.json` | `POST /2.0/repositories/{workspace}/{repo_slug}` | nothing |
| `errors/repository-public-in-private-project.json` | `POST /2.0/repositories/{workspace}/{repo_slug}` | nothing |
| `errors/repository-runner-name-missing.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines-config/runners` | nothing |
| `errors/repository-runners-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines-config/runners/{runner_uuid}` | nothing |
| `errors/repository-variables-not-found.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/variables` | nothing |
| `errors/revision-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/src/{commit}/{path}` | nothing |
| `errors/runner-custom-labels.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | nothing |
| `errors/runner-label-not-allowed.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | nothing |
| `errors/runner-name-empty.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | nothing |
| `errors/runner-name-missing.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | nothing |
| `errors/runner-name-too-long.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | nothing |
| `errors/runner-not-found.json` | `DELETE /2.0/workspaces/{workspace}/pipelines-config/runners/{runner_uuid}` | 1 UUID |
| `errors/runner-platform-labels.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | nothing |
| `errors/schedule-cron-invalid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules` | nothing |
| `errors/schedule-limit-reached.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules` | nothing |
| `errors/schedule-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules/{schedule_uuid}` | 3 UUIDs |
| `errors/schedule-reference-type-unsupported.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules` | nothing |
| `errors/schedule-request-invalid.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules` | nothing |
| `errors/schedule-server-error.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules` | 1 error ID |
| `errors/scope-refused.json` | `GET /2.0/workspaces/{workspace}/projects/{project_key}` | nothing |
| `errors/server-error.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/src` | 1 error ID |
| `errors/ssh-key-exists.json` | `POST /2.0/users/{selected_user}/ssh-keys` | nothing |
| `errors/ssh-key-expiry-past.json` | `POST /2.0/users/{selected_user}/ssh-keys` | nothing |
| `errors/ssh-key-expiry-unchangeable.json` | `PUT /2.0/users/{selected_user}/ssh-keys/{key_id}` | nothing |
| `errors/ssh-key-held-as-deploy-key.json` | `POST /2.0/users/{selected_user}/ssh-keys` | nothing |
| `errors/ssh-key-not-found.json` | `GET /2.0/users/{selected_user}/ssh-keys/{key_id}` | nothing |
| `errors/ssh-key-pair-not-found.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/key_pair` | 2 UUIDs |
| `errors/ssh-key-pair-private-key-required.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/key_pair` | nothing |
| `errors/ssh-key-pair-public-key-missing.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/key_pair` | 1 error ID |
| `errors/ssh-key-too-short.json` | `POST /2.0/users/{selected_user}/ssh-keys` | nothing |
| `errors/ssh-key-unchangeable.json` | `PUT /2.0/users/{selected_user}/ssh-keys/{key_id}` | nothing |
| `errors/text-answer.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/runners` | hand-written: Bitbucket answers some errors in text/plain or text/html: the text here is made up, the status and the content type are Bitbucket's |
| `errors/user-not-found.json` | `GET /2.0/users/{selected_user}` | 1 UUID |
| `errors/variable-duplicate.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/deployments_config/environments/{environment_uuid}/variables` | 2 UUIDs |
| `errors/variable-key-invalid.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/variables` | nothing |
| `errors/variable-not-found.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/variables/{variable_uuid}` | 2 UUIDs |
| `errors/variable-secured-required.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/variables` | nothing |
| `errors/variable-value-required.json` | `POST /2.0/workspaces/{workspace}/pipelines-config/variables` | nothing |
| `forked-repository.json` | `POST /2.0/repositories/{workspace}/{repo_slug}/forks` | 4 UUIDs, 5 names, 1 project name |
| `group-members.json` | `GET /1.0/groups/{workspace}/{group_slug}/members` | 4 UUIDs, 4 names, 1 error ID, 2 avatars |
| `groups.json` | `GET /1.0/groups/{workspace}` | 9 UUIDs, 6 names, 1 error ID, 4 avatars |
| `hook-events-repository.json` | `GET /2.0/hook_events/{subject_type}` | 24 descriptions |
| `hook-events-workspace.json` | `GET /2.0/hook_events/{subject_type}` | 29 descriptions |
| `oauth-token.json` | `POST https://bitbucket.org/site/oauth2/access_token` | hand-written: Atlassian's OAuth 2.0 documentation and changelog: one hour, no refresh token for the client credentials grant and `scope` instead of `scopes` since 2026-05-04 |
| `oidc-configuration.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/identity/oidc/.well-known/openid-configuration` | 1 name |
| `oidc-keys.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/identity/oidc/keys.json` | 1 UUID |
| `pipeline-known-host.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts/{known_host_uuid}` | 1 UUID |
| `pipeline-known-hosts.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/known_hosts` | 5 UUIDs |
| `pipeline-schedule.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/schedules/{schedule_uuid}` | 1 UUID, 1 custom pipeline name |
| `pipeline-ssh-key-pair.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/ssh/key_pair` | nothing |
| `pipelines-config.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config` | 1 UUID, 2 names |
| `project-default-reviewers.json` | `GET /2.0/workspaces/{workspace}/projects/{project_key}/default-reviewers` | 2 UUIDs, 3 names, 1 error ID, 1 avatar |
| `project-group-permission.json` | `PUT /2.0/workspaces/{workspace}/projects/{project_key}/permissions-config/groups/{group_slug}` | 3 UUIDs, 2 names |
| `project-user-permission.json` | `PUT /2.0/workspaces/{workspace}/projects/{project_key}/permissions-config/users/{selected_user_id}` | 2 UUIDs, 4 names, 1 error ID, 1 avatar |
| `project.json` | `GET /2.0/workspaces/{workspace}/projects/{project_key}` | 2 UUIDs, 2 names, 1 project name |
| `repository-group-permission.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/groups/{group_slug}` | 3 UUIDs, 3 names |
| `repository-user-permission.json` | `PUT /2.0/repositories/{workspace}/{repo_slug}/permissions-config/users/{selected_user_id}` | 2 UUIDs, 5 names, 1 error ID, 1 avatar |
| `repository-variable.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/pipelines_config/variables/{variable_uuid}` | 1 UUID |
| `repository-webhook.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/hooks/{uid}` | 2 UUIDs, 2 names, 1 description |
| `repository-webhooks.json` | `GET /2.0/repositories/{workspace}/{repo_slug}/hooks` | 2 UUIDs, 2 names, 1 description |
| `repository.json` | `GET /2.0/repositories/{workspace}/{repo_slug}` | 3 UUIDs, 3 names, 1 project name |
| `runner.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/runners/{runner_uuid}` | 1 UUID, 1 name, 1 OAuth client ID |
| `ssh-key-expiring.json` | `GET /2.0/users/{selected_user}/ssh-keys/{key_id}` | 3 UUIDs, 4 names, 1 error ID, 1 avatar |
| `ssh-key.json` | `GET /2.0/users/{selected_user}/ssh-keys/{key_id}` | 3 UUIDs, 4 names, 1 error ID, 1 avatar |
| `ssh-keys.json` | `GET /2.0/users/{selected_user}/ssh-keys` | 6 UUIDs, 4 names, 1 error ID, 4 avatars |
| `user-lookup.json` | `GET /2.0/users/{selected_user}` | 2 UUIDs, 3 names, 1 error ID, 1 avatar |
| `user.json` | `GET /2.0/user` | 2 UUIDs, 4 names, 1 error ID, 1 avatar |
| `webhook.json` | `GET /2.0/workspaces/{workspace}/hooks/{uid}` | 2 UUIDs, 1 name, 1 description |
| `workspace-members.json` | `GET /2.0/workspaces/{workspace}/members` | 3 UUIDs, 4 names, 1 error ID, 1 avatar |
| `workspace-variable.json` | `GET /2.0/workspaces/{workspace}/pipelines-config/variables/{variable_uuid}` | 1 UUID |
| `workspace.json` | `GET /2.0/workspaces/{workspace}` | 1 UUID, 1 name |
