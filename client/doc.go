// Package client is a Go client for Bitbucket Cloud's REST API. Its runtime code depends on the Go
// standard library only.
//
// New makes a Client from one credential, an API token or an OAuth consumer, and options; the
// Client's calls are grouped per area, as Atlassian's API reference groups them. Every answer of
// 400 or above comes back as an *APIError, and errors.Is(err, ErrNotFound) is true for every 404:
//
//	c, err := client.New(client.APIToken{Email: "someone@example.com", Token: token})
//	project, err := c.Projects.Get(ctx, "acme", "ABC")
//
// A Client sends at most 8 requests a second, unless WithRateLimit says otherwise. Bitbucket answers
// 429 to a burst of requests and once an hourly allowance is spent. The Client then tries the refused
// request again, after about 1 second and doubling to about a minute, until Bitbucket answers; its other
// requests wait meanwhile, except one that was next in line. Once these waits add up to 5 minutes, with
// nothing but 429s between them, it gives up, unless WithRateLimitTimeout says otherwise: that call
// fails with the 429, and so does each later one that gets a 429, until Bitbucket answers again. A
// call's context ends its wait.
package client
