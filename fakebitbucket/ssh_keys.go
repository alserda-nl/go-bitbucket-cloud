package fakebitbucket

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// sshKeySample is Bitbucket's answer for an account's SSH key, which NewSSHKey starts from.
//
//go:embed samples/ssh-key.json
var sshKeySample []byte

// The error answers of the SSH key endpoints.
var (
	//go:embed samples/errors/ssh-key-not-found.json
	sshKeyNotFoundSample []byte
	//go:embed samples/errors/ssh-key-exists.json
	sshKeyExistsSample []byte
	// sshKeyNotUniqueSample refuses a key as an account's and as a deploy key, whichever came second.
	//
	//go:embed samples/errors/ssh-key-held-as-deploy-key.json
	sshKeyNotUniqueSample []byte
	//go:embed samples/errors/ssh-key-too-short.json
	sshKeyTooShortSample []byte
	//go:embed samples/errors/ssh-key-unchangeable.json
	sshKeyUnchangeableSample []byte
	//go:embed samples/errors/ssh-key-expiry-past.json
	sshKeyExpiryPastSample []byte
	//go:embed samples/errors/ssh-key-expiry-unchangeable.json
	sshKeyExpiryUnchangeableSample []byte
)

// The page sizes of an account's SSH keys list.
const (
	// sshKeysDefaultPage is the list's page size when none is asked.
	sshKeysDefaultPage = 10
	// sshKeysLargestPage is the largest page size the list takes.
	sshKeysLargestPage = 100
)

// NewSSHKey returns an SSH key of the account the fake's credentials belong to as Bitbucket answers one,
// with a UUID no other builder call returns, a new ed25519 key and no comment, expiry or use. It stores
// nothing: SeedSSHKey adds it to the account.
func NewSSHKey() models.SSHKey {
	var key models.SSHKey
	decodeSample(sshKeySample, &key)

	id := nextID()
	key.UUID = uuidFor(id)
	key.Key = NewEd25519Key()
	key.Fingerprint = sshFingerprint(key.Key)
	key.Comment = ""
	key.Label = fmt.Sprintf("key %d", id)
	key.ExpiresOn = nil
	key.LastUsed = nil
	key.Owner = User()

	return key
}

// SeedSSHKey stores an SSH key in the account the fake's credentials belong to, as if it was added in
// Bitbucket, and returns it; its Key is a type and base64 without a comment, as Bitbucket answers it.
func (s *Server) SeedSSHKey(key models.SSHKey) models.SSHKey {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sshKeys = append(s.sshKeys, key)

	return key
}

// sshKeysRoute serves a route under /2.0/users/{selected_user}/ssh-keys: handle runs with the lock held
// when the path names the account the fake's credentials belong to. Another account answers 501.
func (s *Server) sshKeysRoute(handle func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()

		account, found := s.accountFor(r.PathValue("selected_user"))
		switch {
		case credentialOf(r) == CredentialNone:
			handleNoRecordedAnswer(w, r, "an account's SSH keys asked for without a credential")
		case !found || account.UUID != User().UUID:
			handleNoRecordedAnswer(w, r, "the SSH keys of an account other than the fake's")
		default:
			handle(w, r)
		}
	}
}

// sshKeyBody is an SSH key's create as sent; ExpiresOn is a date-time or a date, nil for none.
type sshKeyBody struct {
	ExpiresOn *string `json:"expires_on"`
	Key       string  `json:"key"`
	Label     string  `json:"label"`
}

// handleCreateSSHKey adds an SSH key to the account and answers 201. It refuses an RSA key under 2048
// bits, a key the account holds whatever its comment, one a repository holds as a deploy key, and an
// expiry in the past, with Bitbucket's answers.
func (s *Server) handleCreateSSHKey(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeBody[sshKeyBody](w, r, "SSH key")
	if !ok {
		return
	}

	sent, readable := readPublicKey(body.Key)
	if !readable {
		handleNoRecordedAnswer(w, r, "an SSH key the fake cannot read")
		return
	}

	expiresOn, ok := sshKeyExpiry(w, r, body.ExpiresOn)
	if !ok {
		return
	}

	switch {
	case sent.rsaBits > 0 && sent.rsaBits < smallestRSAKey:
		writeSample(w, sshKeyTooShortSample)
		return
	case slices.ContainsFunc(s.sshKeys, func(key models.SSHKey) bool { return key.Key == sent.key }):
		writeSample(w, sshKeyExistsSample)
		return
	case s.heldAsDeployKey(sent.key):
		writeSample(w, sshKeyNotUniqueSample)
		return
	case expiresOn != nil && expiresOn.Before(time.Now()):
		writeSample(w, sshKeyExpiryPastSample)
		return
	}

	key := NewSSHKey()
	key.CreatedOn = time.Now().UTC()
	key.ExpiresOn = expiresOn
	key.Key = sent.key
	key.Fingerprint = sshFingerprint(sent.key)
	key.Comment = sent.comment
	key.Label = body.Label
	s.sshKeys = append(s.sshKeys, key)

	writeJSON(w, http.StatusCreated, sshKeyAnswer(key))
}

// sshKeyExpiry returns the instant of an SSH key's expiry, a date standing for its midnight UTC, or nil
// for none. One it cannot read, or finer than the microsecond Bitbucket keeps, answers 501, and false.
func sshKeyExpiry(w http.ResponseWriter, r *http.Request, sent *string) (*time.Time, bool) {
	if sent == nil {
		return nil, true
	}

	expiresOn, err := time.Parse(time.RFC3339Nano, *sent)
	if err != nil {
		expiresOn, err = time.Parse(time.DateOnly, *sent)
	}

	switch {
	case err != nil:
		handleNoRecordedAnswer(w, r, "an SSH key expiry that is neither a date-time nor a date")
		return nil, false
	case expiresOn.Nanosecond()%int(time.Microsecond) != 0:
		handleNoRecordedAnswer(w, r, "an SSH key expiry finer than a microsecond")
		return nil, false
	}

	expiresOn = expiresOn.UTC()

	return &expiresOn, true
}

// heldAsDeployKey reports whether a repository holds key, a type and base64, as a deploy key; the lock
// is held.
func (s *Server) heldAsDeployKey(key string) bool {
	for _, repositories := range s.repositories {
		for _, repository := range repositories {
			if slices.ContainsFunc(repository.deployKeys, func(held models.DeployKey) bool { return held.Key == key }) {
				return true
			}
		}
	}

	return false
}

// handleSSHKey reads, changes or deletes the account's SSH key the path names.
func (s *Server) handleSSHKey(w http.ResponseWriter, r *http.Request) {
	index := slices.IndexFunc(s.sshKeys, func(key models.SSHKey) bool { return key.UUID == r.PathValue("key_id") })

	switch {
	case index < 0:
		writeSample(w, sshKeyNotFoundSample)
	case r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, sshKeyAnswer(s.sshKeys[index]))
	case r.Method == http.MethodDelete:
		s.sshKeys = slices.Delete(s.sshKeys, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	default:
		updateSSHKey(w, r, &s.sshKeys[index])
	}
}

// sshKeyUpdate is an SSH key's update as sent; a nil field was left out, and ExpiresOn holds null too.
type sshKeyUpdate struct {
	Comment   json.RawMessage `json:"comment"`
	ExpiresOn json.RawMessage `json:"expires_on"`
	Key       json.RawMessage `json:"key"`
	Label     *string         `json:"label"`
}

// updateSSHKey changes key as Bitbucket's PUT does and answers 200 with it: a label empties the comment,
// a comment alone changes nothing and a null expiry keeps it, while a key or an expiry is refused.
func updateSSHKey(w http.ResponseWriter, r *http.Request, key *models.SSHKey) {
	body, ok := decodeBody[sshKeyUpdate](w, r, "SSH key")
	if !ok {
		return
	}

	switch {
	case body.Key != nil:
		writeSample(w, sshKeyUnchangeableSample)
		return
	case body.ExpiresOn != nil && string(body.ExpiresOn) != "null":
		writeSample(w, sshKeyExpiryUnchangeableSample)
		return
	case body.Label != nil && body.Comment != nil:
		handleNoRecordedAnswer(w, r, "an SSH key update with a label and a comment")
		return
	case body.Label == nil && body.Comment == nil && body.ExpiresOn == nil:
		handleNoRecordedAnswer(w, r, "an SSH key update without a label, a comment or an expiry")
		return
	}

	if body.Label != nil {
		key.Label = *body.Label
		key.Comment = ""
	}

	writeJSON(w, http.StatusOK, sshKeyAnswer(*key))
}

// handleListSSHKeys lists the account's SSH keys, the newest first, as Bitbucket orders them.
func (s *Server) handleListSSHKeys(w http.ResponseWriter, r *http.Request) {
	items := make([]any, 0, len(s.sshKeys))
	for _, key := range slices.Backward(s.sshKeys) {
		items = append(items, sshKeyAnswer(key))
	}

	writePage(w, r, items, sshKeysDefaultPage, sshKeysLargestPage)
}

// sshKeyAnswer returns key as Bitbucket answers it, with its address and its owner in the short form.
func sshKeyAnswer(key models.SSHKey) any {
	owner := User()
	key.Links = models.SelfLinks{
		Self: models.Link{Href: fmt.Sprintf("%s/users/%s/ssh-keys/%s", apiAddress, url.PathEscape(owner.UUID), strings.Trim(key.UUID, "{}"))},
	}

	return struct {
		models.SSHKey
		Owner userReference `json:"owner"`
	}{
		SSHKey: key,
		Owner:  userReferenceTo(owner),
	}
}

// sshFingerprint returns an SSH key's fingerprint as Bitbucket answers it: the SHA-256 hash of the key's
// base64, decoded, in base64 without padding.
func sshFingerprint(key string) string {
	// The key is one readPublicKey read, or one NewEd25519Key made.
	_, encoded, _ := strings.Cut(key, " ")
	blob, _ := base64.StdEncoding.DecodeString(encoded)
	sum := sha256.Sum256(blob)

	return base64.RawStdEncoding.EncodeToString(sum[:])
}
