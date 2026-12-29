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
	client.WithRateLimit(8),                    // requests a second, default shown
	client.WithRateLimitTimeout(5*time.Minute), // default shown
	client.WithMaxRetries(3),                   // default shown
	client.WithRetryWait(200*time.Millisecond), // default shown
	client.WithLogger(logger),                  // off by default
)
```

A client sends at most 8 requests a second, evenly spaced and shared by all its calls. That stays under Bitbucket's limit on bursts, about 600 requests a minute, which Atlassian does not document. `WithRateLimit` sets another rate, or 0 for none. Two clients with the same credential send twice as many.

Bitbucket answers 429 to a burst of requests, and once an hourly allowance is spent ([Atlassian's request limits](https://support.atlassian.com/bitbucket-cloud/docs/api-request-limits/)). The client then tries the refused request again, a POST too, until Bitbucket answers it: after 1 second, doubling up to a minute, plus or minus 20 percent, or after a longer `Retry-After`. Its other requests wait meanwhile, except one that was next in line. A program that asks for more than its allowance therefore slows down to the rate at which it refills. Once these waits add up to 5 minutes, with nothing but 429s between them, the client gives up: that call fails with the 429, and so does each later one that gets a 429, until Bitbucket answers again. `WithRateLimitTimeout` sets another time, or 0 to get the first 429 back at once. A `Retry-After` that asks for more than is left of it returns its 429 at once too. A call's context ends its wait.

An answer of 500, 502, 503 or 504 is tried again at most 3 times, waiting 200 milliseconds and doubling up to 5 seconds, plus or minus 20 percent; a `Retry-After` header of up to a minute wins when Bitbucket sends one, and a longer one returns that answer at once. A POST is not tried again: after a 5xx Bitbucket may have done the work, and a second POST could, for example, start a pipeline twice. Neither is an update that moves its object, a project's new key or a repository's new name sent to its slug, which sent again would go to the address the object left; a repository addressed by its UUID in braces keeps its address. The OAuth consumer's token request is the exception and is tried again after a 5xx too, since a second request only gets another token.

A GET that gets no answer is tried again as well, with the same waits and out of the same 3 tries, whether its connection could not be made, broke before or during the answer, or brought no headers for 60 seconds. So is the token request. A POST, PUT or DELETE without an answer is not sent again, as Bitbucket may have done the work or still be doing it. When the last attempt gets no answer either, its error comes back with the attempt's number, such as `attempt 4: read tcp ...: connection reset by peer`. From then on nothing is tried again after no answer until Bitbucket answers a request, so a program without a connection fails soon.

An HTTP/2 connection that brings nothing for 15 seconds is checked with a ping, and closed when that gets no answer in another 15, so the next attempt goes over another one. A GET that Bitbucket receives but does not answer takes four times 60 seconds to fail; a call's context sets a shorter limit. The transport of an HTTP client given with `WithHTTPClient` keeps its own settings, so it has these 60 seconds and this ping only when you set them.

The logger gets one line per attempt, the token request's included: the method, the path, the status, the attempt's number and how long it took. Each wait after a 429 is a line at warn level, with its length, how many times in a row Bitbucket refused and which limit answered, `burst` or `hourly`. Never the query, a header or a body, which can hold a signed address, a variable's value or the credential. An attempt that got no answer, a 429 or a 5xx logs at warn level, except a 501, which says the address is wrong; every other attempt logs at debug level, so give the logger a handler that shows the level you want:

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

Bitbucket does not always answer with what was just written: a new project can answer 404 for 38 seconds and more. `client.Verify` reads until a check says the object is there as expected, 3 seconds apart and at most 20 times by default. A read is not sent again after a 5xx or no answer, only after a 429. A 404, a 429, a 5xx other than 501 or a read that got no answer reads again; any other refusal ends the reads at once, a 501 included, as it says the address is wrong. However the reads end, the error matches `client.ErrNotVerified`, as the object was written:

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
