package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// emailsLargestPage is the largest page the address list takes: Bitbucket refuses 101 with 400.
const emailsLargestPage = 100

// UsersArea holds the calls of the Users group of Atlassian's API reference.
type UsersArea struct {
	// client sends the calls.
	client *Client
}

// GetCurrent reads the account the credential belongs to, the one read that answers a user's
// Username. An API token needs the scope read:user:bitbucket.
func (a *UsersArea) GetCurrent(ctx context.Context) (*models.User, error) {
	return callFor[models.User](ctx, a.client, http.MethodGet, apiPath("user"), nil)
}

// ListCurrentEmails returns the addresses of the account the credential belongs to: all of them,
// in pages of 100, unless a ListOption says otherwise. An API token needs the scope read:user:bitbucket.
func (a *UsersArea) ListCurrentEmails(ctx context.Context, opts ...ListOption) ([]models.Email, error) {
	return list[models.Email](ctx, a.client, apiPath("user", "emails"), emailsLargestPage, opts)
}

// Get reads a user by their UUID in braces or their Atlassian account ID: a UUID without braces, a
// username or a nickname fails, as a user that is not there does, with an error matching
// ErrNotFound. The answer holds no Username. An API token needs the scope read:user:bitbucket.
func (a *UsersArea) Get(ctx context.Context, user string) (*models.User, error) {
	return callFor[models.User](ctx, a.client, http.MethodGet, apiPath("users", user), nil)
}
