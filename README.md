# go-bitbucket-cloud

go-bitbucket-cloud is a Go client for the [Bitbucket Cloud REST API](https://developer.atlassian.com/cloud/bitbucket/rest/intro/). It is for Bitbucket Cloud only, not Bitbucket Data Center or Server. Its runtime code depends on the Go standard library only.

The module also ships `fakebitbucket`, an in-memory Bitbucket for tests, built from answers Bitbucket Cloud really gave.

## Install

```sh
go get github.com/alserda-nl/go-bitbucket-cloud
```

## Usage

```go
apiClient, err := client.New(client.APIToken{
	Email: "someone@example.com",
	Token: os.Getenv("BITBUCKET_API_TOKEN"),
})
if err != nil {
	log.Fatal(err)
}

project, err := apiClient.Projects.Get(ctx, "my-workspace", "PROJ")
if errors.Is(err, client.ErrNotFound) {
	// no such project, or the credential may not see it
}
```

`client.New` takes one credential: an Atlassian account's [API token](https://support.atlassian.com/bitbucket-cloud/docs/create-an-api-token), sent as Basic authentication, or a workspace's [OAuth consumer](https://support.atlassian.com/bitbucket-cloud/docs/use-oauth-on-bitbucket-cloud) (`client.OAuthConsumer{Key: ..., Secret: ...}`), which the client trades for an access token with the client credentials grant and renews when it expires. A `nil` credential sends none, and Bitbucket then shows only what anyone may see.

An API token needs the scope of each call it makes, as Atlassian's API reference names them:

| Call | API token scope |
|---|---|
| `Workspaces.Get` | `read:workspace:bitbucket` |
| `Workspaces.ListProjects`, `Projects.Get` | `read:project:bitbucket` |
| `Projects.Create`, `Projects.Update`, `Projects.Delete` | `admin:project:bitbucket` |
| `Repositories.Get`, `Source.GetFile`, `Refs.GetBranch`, `Commits.List` | `read:repository:bitbucket` |
| `Source.CommitFiles`, `Refs.DeleteBranch` | `write:repository:bitbucket` |
| `Refs.CreateBranch` | `read:repository:bitbucket` and `write:repository:bitbucket` |
| `Repositories.Create`, `Repositories.Update`, `Repositories.GetOverrideSettings`, `Repositories.UpdateOverrideSettings`, `Pipelines.GetConfig`, `Pipelines.UpdateConfig`, the `BranchingModel` and `BranchRestrictions` calls | `admin:repository:bitbucket` |
| `Repositories.Delete` | `delete:repository:bitbucket` |
| `Deployments.GetEnvironment`, `Deployments.ListEnvironments`, and the `List...Variables` and `Get...Variable` calls of `Pipelines` | `read:pipeline:bitbucket` |
| `Deployments.CreateEnvironment`, `Deployments.UpdateEnvironment`, `Deployments.DeleteEnvironment`, and the `Create`, `Update` and `Delete` variable calls of `Pipelines` | `admin:pipeline:bitbucket` |
| `Pipelines.ListWorkspaceRunners`, `Pipelines.ListRepositoryRunners` | `read:runner:bitbucket` |
| `Webhooks.ListWorkspaceWebhooks` | `read:webhook:bitbucket` |
| `Users.GetCurrent`, `Users.ListCurrentEmails`, `Users.Get` | `read:user:bitbucket` |

`Pipelines.GetOIDCConfiguration`, `Pipelines.GetOIDCKeys` and `Webhooks.ListWebhookEvents` go without the credential, as Bitbucket refuses an API token on them.

The `Groups` calls are Bitbucket's 1.0 group API, which Atlassian's API reference does not cover. Its writes work with a token that has `admin:workspace:bitbucket`, `read:permission:bitbucket`, `write:permission:bitbucket` and `delete:permission:bitbucket`; `admin:workspace:bitbucket` alone is not enough for a create or a delete. Their `workspace` takes the workspace's UUID in braces as well as its slug.

In `Repositories.Get`, `Update`, `Delete`, `GetOverrideSettings` and `UpdateOverrideSettings`, and in `Pipelines.GetConfig` and `UpdateConfig`, `repoSlug` takes the repository's UUID in braces as well as its slug. Unlike the slug, the UUID stays the same when a rename moves the repository.

### Options

```go
client.New(credential,
	client.WithEndpoint("https://api.bitbucket.org"),                         // default shown
	client.WithOAuthTokenURL("https://bitbucket.org/site/oauth2/access_token"), // default shown
	client.WithHTTPClient(customHTTPClient),
	client.WithMaxRetries(3),                   // default shown
	client.WithRetryWait(200*time.Millisecond), // default shown
	client.WithLogger(logger),                  // off by default
)
```

An answer of 429, 500, 502, 503 or 504 is tried again, waiting 200 milliseconds and doubling up to 5 seconds, plus or minus 20 percent; a `Retry-After` header of up to a minute wins when Bitbucket sends one, and a longer one returns that answer at once. A POST is tried again after a 429 only: after a 5xx Bitbucket may have done the work, and a second POST could, for example, start a pipeline twice. So is an update that moves its object, a project's new key or a repository's new name sent to its slug, which sent again would go to the address the object left; a repository addressed by its UUID in braces keeps its address. The OAuth consumer's token request is the exception and is tried again after a 5xx too, since a second request only gets another token.

The logger gets one line per attempt, the token request's included: the method, the path, the status, the attempt's number and how long it took until the answer's headers. Never the query, a header or a body, which can hold a signed address, a variable's value or the credential. An attempt that got no answer, a 429 or a 5xx logs at warn level, except a 501, which says the address is wrong; every other attempt logs at debug level, so give the logger a handler that shows the level you want:

```go
logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
```

### Lists

A list call fetches every page unless an option says otherwise, asking for the largest page the list takes:

```go
projects, err := apiClient.Workspaces.ListProjects(ctx, "my-workspace")                      // every project
first, err := apiClient.Workspaces.ListProjects(ctx, "my-workspace", client.WithLimit(5))     // one request
pages, err := apiClient.Workspaces.ListProjects(ctx, "my-workspace", client.WithPageSize(10)) // smaller pages
```

### Errors

Every answer of 400 or above comes back as a `*client.APIError`, whatever the shape Bitbucket answered in: its status, message, detail, the fields it refused, the key and arguments of the Pipelines services, on a 403 for a scope, the scopes the call needs and the ones the credential has, and on a 500 the error ID Atlassian's support asks for. Its text also says how often the call was sent when the retries ran out. `errors.Is(err, client.ErrNotFound)` is true for every 404, and for the 400 `Groups.Get` gets for a group that is not there. In a workspace administered at admin.atlassian.com, whose groups are managed in Atlassian Administration instead of the workspace's settings in Bitbucket, Bitbucket's 1.0 group API answers every write with 405, and the `Groups` writes then fail with `client.ErrGroupsReadOnly`, which says so. When an OAuth consumer gets no access token, the call fails with `client.ErrLogin` instead, which never matches `ErrNotFound`.

### Waiting for a write to show

Bitbucket does not always answer with what was just written: a new project can answer 404 for 38 seconds and more. `client.Verify` reads until a check says the object is there as expected, 3 seconds apart and at most 20 times by default, each read one request: the client's retries are off for its calls. A 404, a 429, a 5xx other than 501 or a read that got no answer reads again; any other refusal ends the reads at once, a 501 included, as it says the address is wrong. However the reads end, the error matches `client.ErrNotVerified`, as the object was written:

```go
err := client.Verify(ctx, func(ctx context.Context) (bool, error) {
	project, err := apiClient.Projects.Get(ctx, "my-workspace", "PROJ")
	if err != nil {
		return false, err
	}
	if project.Name != "Wanted name" {
		return false, fmt.Errorf("name is %q, want %q", project.Name, "Wanted name")
	}

	return true, nil
})
if errors.Is(err, client.ErrNotVerified) {
	// written, but not read back as expected in time
}
```

## Testing against the fake

```go
func TestSomething(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("acme"))
	fake.SeedWorkspace(workspace)
	fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("ABC")))

	apiClient, err := client.New(
		client.APIToken{Email: fakebitbucket.Email, Token: fakebitbucket.APIToken},
		client.WithEndpoint(fake.URL),
	)
	// ...
}
```

The fake answers as Bitbucket does, from answers Bitbucket gave (`fakebitbucket/samples/README.md` lists them), and its package documentation lists where it knowingly differs.

## Development

```sh
make lint   # golangci-lint, the version pinned in the Makefile
make test   # every test, with the race detector
make cover  # every test, and how much of the code they cover
```

## Versioning

Releases follow [semantic versioning](https://semver.org). Every merge to `main` tags and releases a version: the [Conventional Commits](https://www.conventionalcommits.org) type of the merged commit picks the bump, and a commit without one releases a patch. Until v1.0.0, a minor release may break the API; the [release notes](https://github.com/alserda-nl/go-bitbucket-cloud/releases), which list each release's commits, say where.

## Contributing

Issues and pull requests are welcome. Run `make lint` and `make cover` before opening one. Title the pull request as a Conventional Commit: `main` takes squash merges only, and the maintainers merge each pull request under its title, which picks the next version.

The fake's samples are Bitbucket's own answers with names and IDs replaced; a change that needs a new one asks the maintainers for it.

## License

MIT
