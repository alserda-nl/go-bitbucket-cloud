package fakebitbucket

import (
	"crypto/ed25519"
	"crypto/x509"
	_ "embed"
	"encoding/pem"
	"fmt"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The answers of a repository's SSH key pair endpoints: a key pair, and the errors.
var (
	//go:embed samples/pipeline-ssh-key-pair.json
	sshKeyPairSample []byte
	//go:embed samples/errors/ssh-key-pair-not-found.json
	sshKeyPairNotFoundSample []byte
	//go:embed samples/errors/ssh-key-pair-private-key-required.json
	sshKeyPairPrivateKeyRequiredSample []byte
	//go:embed samples/errors/ssh-key-pair-public-key-missing.json
	sshKeyPairPublicKeyMissingSample []byte
)

// sshKeyPairRequest is the body of a key pair's put; PublicKey is nil when the body leaves it out.
type sshKeyPairRequest struct {
	// PrivateKey is the pair's private key.
	PrivateKey string `json:"private_key"`
	// PublicKey is the pair's public key.
	PublicKey *string `json:"public_key"`
}

// NewSSHKeyPair returns a new ed25519 key pair as a key pair's put sends it: the private key in PKCS #8
// PEM, the public key in OpenSSH's authorized-keys form, without a comment.
func NewSSHKeyPair() models.PipelineSSHKeyPairRequest {
	// With a nil source GenerateKey reads the system's, which crashes the program rather than fail.
	public, private, _ := ed25519.GenerateKey(nil)
	// MarshalPKCS8PrivateKey fails only for a key type it does not know.
	encoded, _ := x509.MarshalPKCS8PrivateKey(private)

	return models.PipelineSSHKeyPairRequest{
		PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded})),
		PublicKey:  openSSHKey(keyTypeEd25519, public),
	}
}

// handleGetSSHKeyPair answers the repository's key pair: its public key only.
func (s *Server) handleGetSSHKeyPair(w http.ResponseWriter, _ *http.Request, repository *storedRepository) {
	if repository.keyPair == nil {
		writeSSHKeyPairNotFound(w, repository)
		return
	}

	writeJSON(w, http.StatusOK, sshKeyPairAnswer(*repository.keyPair))
}

// handlePutSSHKeyPair stores the body's pair in the repository the path names, in place of any it has,
// and answers its public key. As Bitbucket, it reads neither half; a body without a private key answers
// 400 and one without a public key 500.
func (s *Server) handlePutSSHKeyPair(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[sshKeyPairRequest](w, r, "key pair")
	if !ok {
		return
	}

	switch {
	case body.PrivateKey == "":
		writeSample(w, sshKeyPairPrivateKeyRequiredSample)
		return
	case body.PublicKey == nil:
		writeSample(w, sshKeyPairPublicKeyMissingSample)
		return
	case *body.PublicKey == "":
		handleNoRecordedAnswer(w, r, "a key pair with an empty public key")
		return
	}

	repository.keyPair = &models.PipelineSSHKeyPairRequest{
		PrivateKey: body.PrivateKey,
		PublicKey:  *body.PublicKey,
	}

	writeJSON(w, http.StatusOK, sshKeyPairAnswer(*repository.keyPair))
}

// handleDeleteSSHKeyPair deletes the repository's key pair and answers 204.
func (s *Server) handleDeleteSSHKeyPair(w http.ResponseWriter, _ *http.Request, repository *storedRepository) {
	if repository.keyPair == nil {
		writeSSHKeyPairNotFound(w, repository)
		return
	}

	repository.keyPair = nil

	w.WriteHeader(http.StatusNoContent)
}

// sshKeyPairAnswer returns a key pair as Bitbucket answers it, without its private key.
func sshKeyPairAnswer(pair models.PipelineSSHKeyPairRequest) models.PipelineSSHKeyPair {
	var answer models.PipelineSSHKeyPair
	decodeSample(sshKeyPairSample, &answer)
	answer.PublicKey = pair.PublicKey

	return answer
}

// writeSSHKeyPairNotFound answers Bitbucket's 404 for the key pair of a repository without one, which
// names the repository and its workspace by their UUIDs.
func writeSSHKeyPairNotFound(w http.ResponseWriter, repository *storedRepository) {
	writeChangedSample(w, sshKeyPairNotFoundSample, func(body map[string]any) {
		failure := body["error"].(map[string]any)
		failure["data"].(map[string]any)["arguments"] = map[string]any{uuidField: repository.repository.UUID}
		failure["detail"] = fmt.Sprintf("SSH key pair for account %s, repository %s does not exist.", repository.repository.Workspace.UUID, repository.repository.UUID)
	})
}
