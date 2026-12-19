package models

import "time"

// SSHKey is an SSH key an account holds, which reaches every repository the account can. An account
// holds a key once, its comment apart, and a deploy key's key is refused.
type SSHKey struct {
	// Comment is the comment the key was sent with, which Bitbucket keeps apart from it; empty for none.
	// A label change empties it.
	Comment string `json:"comment"`
	// CreatedOn is when the key was added.
	CreatedOn time.Time `json:"created_on"`
	// ExpiresOn is when the key expires, nil for never; Bitbucket answers it in UTC, to the microsecond.
	ExpiresOn *time.Time `json:"expires_on"`
	// Fingerprint is the key's SHA-256 hash in base64 without padding.
	Fingerprint string `json:"fingerprint"`
	// Key is the key's type and base64, without its comment.
	Key string `json:"key"`
	// Label is the key's label, empty for none.
	Label string `json:"label"`
	// LastUsed is when the key was last used, nil for a key never used.
	LastUsed *time.Time `json:"last_used"`
	// Links are the key's address in the API.
	Links SelfLinks `json:"links"`
	// Owner is the account that holds the key.
	Owner Account `json:"owner"`
	// Type is "ssh_key".
	Type string `json:"type"`
	// UUID is the key's UUID in braces, which its calls take.
	UUID UUID `json:"uuid"`
}

// SSHKeyRequest is what an add of an account's SSH key sends.
type SSHKeyRequest struct {
	// ExpiresOn is when the key expires, which Bitbucket refuses in the past; nil leaves it out, for a key
	// that never expires. An update cannot change it.
	ExpiresOn *time.Time `json:"expires_on,omitempty"`
	// Key is an OpenSSH public key: its type, its base64 and a comment if any. Bitbucket refuses an RSA
	// key under 2048 bits with 400, and an update cannot change it.
	Key string `json:"key"`
	// Label is the key's label; an empty one is left out.
	Label string `json:"label,omitempty"`
}

// SSHKeyUpdate is what an update of an account's SSH key sends: its label alone, as Bitbucket refuses a
// change of the key or of its expiry with 400.
type SSHKeyUpdate struct {
	// Label is the key's new label.
	Label string `json:"label"`
}
