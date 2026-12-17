package client

import (
	"context"
	"net/url"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// commitsLargestPage is the page size the commits list gives by default, the largest the client
// asks for.
const commitsLargestPage = 30

// CommitsArea holds the calls of the Commits group of Atlassian's API reference.
type CommitsArea struct {
	// client sends the calls.
	client *Client
}

// List returns the commits that revision reaches and none of exclude does: List(ctx, "acme",
// "website", "feature/login", []string{"main"}, WithLimit(1)) is empty when main holds every commit
// of feature/login. A revision that is not there fails with an error matching ErrNotFound.
func (a *CommitsArea) List(ctx context.Context, workspace, repoSlug, revision string, exclude []string, opts ...ListOption) ([]models.Commit, error) {
	opts = append([]ListOption{withQuery(url.Values{"exclude": exclude})}, opts...)

	return list[models.Commit](ctx, a.client, apiPath("repositories", workspace, repoSlug, "commits", revision), commitsLargestPage, opts)
}
