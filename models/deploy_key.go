package models

import (
	"encoding/json"
	"time"
)

// DeployKey is an SSH key added to one repository. A repository holds a key once, its comment apart,
// and Bitbucket refuses every change to a deploy key: a new label takes a new key.
type DeployKey struct {
	// Comment is the comment the key was sent with, which Bitbucket keeps apart from it; empty for none.
	Comment string `json:"comment"`
	// CreatedOn is when the key was added.
	CreatedOn time.Time `json:"created_on"`
	// ID is the key's number, which its calls take.
	ID int `json:"id"`
	// Key is the key's type and base64, without its comment.
	Key string `json:"key"`
	// Label is the key's label, empty for none.
	Label string `json:"label"`
	// LastUsed is null in every recorded answer and untyped in Bitbucket's specification, so it stays
	// raw JSON.
	LastUsed json.RawMessage `json:"last_used"`
	// Links are the key's address in the API.
	Links SelfLinks `json:"links"`
	// Repository is the key's repository, in the short form.
	Repository Repository `json:"repository"`
	// Type is "deploy_key".
	Type string `json:"type"`
}

// DeployKeyRequest is what an add of a deploy key sends.
type DeployKeyRequest struct {
	// Key is an OpenSSH public key: its type, its base64 and a comment if any. Bitbucket refuses an RSA
	// key under 2048 bits with 400.
	Key string `json:"key"`
	// Label is the key's label; an empty one is left out.
	Label string `json:"label,omitempty"`
}
