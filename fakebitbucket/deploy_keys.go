package fakebitbucket

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// deployKeySample is Bitbucket's answer for a deploy key, which NewDeployKey starts from.
//
//go:embed samples/deploy-key.json
var deployKeySample []byte

// The error answers of the deploy key endpoints.
var (
	//go:embed samples/errors/deploy-key-not-found.json
	deployKeyNotFoundSample []byte
	//go:embed samples/errors/deploy-key-exists.json
	deployKeyExistsSample []byte
	//go:embed samples/errors/deploy-key-invalid.json
	deployKeyInvalidSample []byte
	//go:embed samples/errors/deploy-key-too-short.json
	deployKeyTooShortSample []byte
)

// The page sizes of the deploy keys list.
const (
	// deployKeysDefaultPage is the list's page size when none is asked.
	deployKeysDefaultPage = 10
	// deployKeysLargestPage is the largest page size the list takes.
	deployKeysLargestPage = 100
)

// The OpenSSH names of two key types.
const (
	keyTypeEd25519 = "ssh-ed25519"
	keyTypeRSA     = "ssh-rsa"
)

// smallestRSAKey is the fewest bits Bitbucket takes in an RSA key's modulus.
const smallestRSAKey = 2048

// NewDeployKey returns a deploy key as Bitbucket answers one, with an id no other builder call returns,
// a new ed25519 key and no comment. It stores nothing: SeedDeployKey adds it to a repository.
func NewDeployKey() models.DeployKey {
	var key models.DeployKey
	decodeSample(deployKeySample, &key)

	id := nextID()
	key.ID = int(id)
	key.Key = NewEd25519Key()
	key.Comment = ""
	key.Label = fmt.Sprintf("key %d", id)

	return key
}

// NewEd25519Key returns a new OpenSSH ed25519 public key, its type and base64, whose private key is
// thrown away: a key to add as a deploy key, to the fake or to Bitbucket.
func NewEd25519Key() string {
	// With a nil source GenerateKey reads the system's, which crashes the program rather than fail.
	public, _, _ := ed25519.GenerateKey(nil)

	return openSSHKey(keyTypeEd25519, public)
}

// NewRSAKey returns a new OpenSSH RSA public key with a modulus of bits bits, its type and base64, whose
// private key is thrown away: Bitbucket refuses one of 1024 bits as too short.
func NewRSAKey(bits int) string {
	private, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		panic(fmt.Sprintf("fakebitbucket: NewRSAKey(%d): %v", bits, err))
	}

	return openSSHKey(keyTypeRSA, mpint(big.NewInt(int64(private.E))), mpint(private.N))
}

// SeedDeployKey stores a deploy key in a repository, as if it was added in Bitbucket, and returns it;
// its Key is a type and base64 without a comment, as Bitbucket answers it. It panics when
// SeedRepository did not store that repository first.
func (s *Server) SeedDeployKey(repository models.Repository, key models.DeployKey) models.DeployKey {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedDeployKey", repository)
	stored.deployKeys = append(stored.deployKeys, key)

	return key
}

// handleCreateDeployKey adds a deploy key to the repository the path names and answers 200, as Bitbucket
// does where its specification says 201. It refuses a key it cannot read, an RSA key under 2048 bits,
// and a key the repository or the account has, whatever its comment, with Bitbucket's answers.
func (s *Server) handleCreateDeployKey(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[models.DeployKeyRequest](w, r, "deploy key")
	if !ok {
		return
	}

	sent, readable := readPublicKey(body.Key)
	switch {
	case !readable:
		writeSample(w, deployKeyInvalidSample)
		return
	case sent.rsaBits > 0 && sent.rsaBits < smallestRSAKey:
		writeSample(w, deployKeyTooShortSample)
		return
	case slices.ContainsFunc(repository.deployKeys, func(key models.DeployKey) bool { return key.Key == sent.key }):
		writeSample(w, deployKeyExistsSample)
		return
	case slices.ContainsFunc(s.sshKeys, func(key models.SSHKey) bool { return key.Key == sent.key }):
		writeSample(w, sshKeyNotUniqueSample)
		return
	}

	key := NewDeployKey()
	key.CreatedOn = time.Now().UTC()
	key.Key = sent.key
	key.Comment = sent.comment
	key.Label = body.Label

	repository.deployKeys = append(repository.deployKeys, key)

	writeJSON(w, http.StatusOK, deployKeyAnswer(key, repository))
}

// handleGetDeployKey answers the deploy key the path names.
func (s *Server) handleGetDeployKey(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index, ok := deployKeyIndex(w, r, repository)
	if !ok {
		return
	}

	writeJSON(w, http.StatusOK, deployKeyAnswer(repository.deployKeys[index], repository))
}

// handleDeleteDeployKey deletes the deploy key the path names and answers 204.
func (s *Server) handleDeleteDeployKey(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index, ok := deployKeyIndex(w, r, repository)
	if !ok {
		return
	}

	repository.deployKeys = slices.Delete(repository.deployKeys, index, index+1)

	w.WriteHeader(http.StatusNoContent)
}

// handleListDeployKeys lists the repository's deploy keys, the newest first, as Bitbucket orders them.
func (s *Server) handleListDeployKeys(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	items := make([]any, 0, len(repository.deployKeys))
	for _, key := range slices.Backward(repository.deployKeys) {
		items = append(items, deployKeyAnswer(key, repository))
	}

	writePage(w, r, items, deployKeysDefaultPage, deployKeysLargestPage)
}

// deployKeyIndex returns the index of the repository's deploy key the path names. For one the repository
// does not have it answers Bitbucket's 404, and false.
func deployKeyIndex(w http.ResponseWriter, r *http.Request, repository *storedRepository) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("key_id"))
	if err != nil {
		handleNoRecordedAnswer(w, r, "a deploy key id that is not a number")
		return 0, false
	}

	index := slices.IndexFunc(repository.deployKeys, func(key models.DeployKey) bool { return key.ID == id })
	if index < 0 {
		writeSample(w, deployKeyNotFoundSample)
		return 0, false
	}

	return index, true
}

// deployKeyAnswer returns key as Bitbucket answers it, with its address and its repository in the
// short form.
func deployKeyAnswer(key models.DeployKey, repository *storedRepository) any {
	key.Links = models.SelfLinks{Self: models.Link{Href: fmt.Sprintf("%s/deploy-keys/%d", repository.apiBase(), key.ID)}}

	return struct {
		models.DeployKey
		Repository repositoryReference `json:"repository"`
	}{
		DeployKey:  key,
		Repository: repositoryReferenceTo(repository.repository),
	}
}

// publicKey is an OpenSSH public key as a deploy key's create sends it.
type publicKey struct {
	// key is its type and base64, as Bitbucket stores them.
	key string
	// comment is what follows them, empty for none.
	comment string
	// rsaBits is the length of an RSA key's modulus, 0 for a key of another type.
	rsaBits int
}

// readPublicKey reads an OpenSSH public key, "ssh-ed25519 AAAA... comment", and reports false for text
// whose base64 does not hold a key of the type it names.
func readPublicKey(text string) (publicKey, bool) {
	fields := strings.SplitN(strings.TrimSpace(text), " ", 3)
	if len(fields) < 2 {
		return publicKey{}, false
	}

	wire, err := base64.StdEncoding.DecodeString(fields[1])
	if err != nil {
		return publicKey{}, false
	}

	parts, ok := wireFields(wire)
	if !ok || len(parts) == 0 || string(parts[0]) != fields[0] {
		return publicKey{}, false
	}

	read := publicKey{key: fmt.Sprintf("%s %s", fields[0], fields[1])}
	if len(fields) == 3 {
		read.comment = fields[2]
	}

	// An RSA key holds its exponent and then its modulus.
	if fields[0] == keyTypeRSA {
		if len(parts) != 3 {
			return publicKey{}, false
		}

		read.rsaBits = new(big.Int).SetBytes(parts[2]).BitLen()
	}

	return read, true
}

// wireFields splits a public key in the SSH wire format into its fields, each a 32-bit big-endian length
// and that many bytes, and reports false for bytes that are not in that format.
func wireFields(wire []byte) ([][]byte, bool) {
	var parts [][]byte
	for len(wire) > 0 {
		if len(wire) < 4 {
			return nil, false
		}

		size := binary.BigEndian.Uint32(wire)
		wire = wire[4:]
		if uint64(size) > uint64(len(wire)) {
			return nil, false
		}

		parts = append(parts, wire[:size])
		wire = wire[size:]
	}

	return parts, true
}

// openSSHKey returns a public key as OpenSSH writes it: its type, then the type and fields in the SSH
// wire format, in base64.
func openSSHKey(keyType string, fields ...[]byte) string {
	var wire []byte
	for _, field := range append([][]byte{[]byte(keyType)}, fields...) {
		wire = binary.BigEndian.AppendUint32(wire, uint32(len(field))) //nolint:gosec // a key's fields are far shorter than 4 GiB
		wire = append(wire, field...)
	}

	return fmt.Sprintf("%s %s", keyType, base64.StdEncoding.EncodeToString(wire))
}

// mpint returns a positive number as the SSH wire format writes one: big-endian, with a zero byte in
// front when its top bit is set.
func mpint(number *big.Int) []byte {
	encoded := number.Bytes()
	if len(encoded) > 0 && encoded[0]&0x80 != 0 {
		return append([]byte{0}, encoded...)
	}

	return encoded
}
