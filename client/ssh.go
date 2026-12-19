package client

import (
	"context"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// sshKeysLargestPage is the largest page an account's SSH keys list takes.
const sshKeysLargestPage = 100

// SSHArea holds the calls of the SSH group of Atlassian's API reference: an account's SSH keys. A call
// names the account by its UUID in braces or its account ID, as Bitbucket documents.
type SSHArea struct {
	// client sends the calls.
	client *Client
}

// CreateKey adds an SSH key to an account and answers it with the key's comment apart. A key the account
// holds, with or without a comment, or a repository holds as a deploy key, fails with 400. An API token
// needs the scopes read:ssh-key:bitbucket and write:ssh-key:bitbucket.
func (a *SSHArea) CreateKey(ctx context.Context, user string, key models.SSHKeyRequest) (*models.SSHKey, error) {
	return callFor[models.SSHKey](ctx, a.client, http.MethodPost, sshKeys(user), key)
}

// GetKey reads an account's SSH key by its UUID. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope read:ssh-key:bitbucket.
func (a *SSHArea) GetKey(ctx context.Context, user, keyUUID string) (*models.SSHKey, error) {
	return callFor[models.SSHKey](ctx, a.client, http.MethodGet, sshKey(user, keyUUID), nil)
}

// UpdateKey changes an SSH key's label, which empties its comment. An API token needs the scopes
// read:ssh-key:bitbucket and write:ssh-key:bitbucket.
func (a *SSHArea) UpdateKey(ctx context.Context, user, keyUUID string, update models.SSHKeyUpdate) (*models.SSHKey, error) {
	return callFor[models.SSHKey](ctx, a.client, http.MethodPut, sshKey(user, keyUUID), update)
}

// DeleteKey deletes an account's SSH key. One that is not there fails with an error matching
// ErrNotFound. An API token needs the scope delete:ssh-key:bitbucket.
func (a *SSHArea) DeleteKey(ctx context.Context, user, keyUUID string) error {
	return a.client.call(ctx, http.MethodDelete, sshKey(user, keyUUID), nil, nil, nil)
}

// ListKeys returns an account's SSH keys, the newest first: all of them unless a ListOption says
// otherwise. An API token needs the scope read:ssh-key:bitbucket.
func (a *SSHArea) ListKeys(ctx context.Context, user string, opts ...ListOption) ([]models.SSHKey, error) {
	return list[models.SSHKey](ctx, a.client, sshKeys(user), sshKeysLargestPage, opts)
}

// sshKeys is the path of an account's SSH keys.
func sshKeys(user string) []string {
	return apiPath("users", user, "ssh-keys")
}

// sshKey is the path of one SSH key.
func sshKey(user, keyUUID string) []string {
	return append(sshKeys(user), keyUUID)
}
