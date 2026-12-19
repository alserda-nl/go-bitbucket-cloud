package fakebitbucket

import (
	"cmp"
	"crypto/md5" //nolint:gosec // Bitbucket answers a known host's MD5 fingerprint
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// pipelineKnownHostSample is Bitbucket's answer for a known host, which NewKnownHost starts from.
//
//go:embed samples/pipeline-known-host.json
var pipelineKnownHostSample []byte

// The error answers of the pipeline known host endpoints.
var (
	//go:embed samples/errors/known-host-not-found.json
	knownHostNotFoundSample []byte
	//go:embed samples/errors/known-host-hostname-required.json
	knownHostHostnameRequiredSample []byte
	//go:embed samples/errors/known-host-hostname-not-allowed.json
	knownHostHostnameNotAllowedSample []byte
	//go:embed samples/errors/known-host-public-key-not-allowed.json
	knownHostPublicKeyNotAllowedSample []byte
	//go:embed samples/errors/known-host-key-invalid.json
	knownHostKeyInvalidSample []byte
)

// The page sizes of the known hosts list, which takes a page of 101, as the variables lists do.
const (
	knownHostsDefaultPage = variablesDefaultPage
	knownHostsLargestPage = variablesLargestPage
)

// The hostnames Bitbucket refuses as written, as it configures them itself.
const (
	hostnameBitbucket = "bitbucket.org"
	hostnameGitHub    = "github.com"
)

// The ed25519 host keys of bitbucket.org and github.com, which Bitbucket refuses under any hostname.
const (
	bitbucketHostKey = "AAAAC3NzaC1lZDI1NTE5AAAAIIazEu89wgQZ4bqs3d63QSMzYVa0MuJ2e2gKTKqu+UUO"
	gitHubHostKey    = "AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"
)

// NewKnownHost returns a known host as Bitbucket answers one, with a hostname and a UUID no other
// builder call returns and a new ed25519 key. It stores nothing: SeedKnownHost adds it to a repository.
func NewKnownHost() models.PipelineKnownHost {
	var host models.PipelineKnownHost
	decodeSample(pipelineKnownHostSample, &host)

	id := nextID()
	host.UUID = uuidFor(id)
	host.Hostname = fmt.Sprintf("git%d.example.com", id)
	_, key, _ := strings.Cut(NewEd25519Key(), " ")
	host.PublicKey = knownHostKey(host.PublicKey, models.PipelineSSHPublicKeyRequest{
		Key:     key,
		KeyType: keyTypeEd25519,
	})

	return host
}

// SeedKnownHost stores a known host in a repository, as if it was added in Bitbucket, and returns it.
// It panics when SeedRepository did not store that repository first.
func (s *Server) SeedKnownHost(repository models.Repository, host models.PipelineKnownHost) models.PipelineKnownHost {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedKnownHost", repository)
	stored.knownHosts = append(stored.knownHosts, host)

	return host
}

// knownHostBody is a known host's create or update as sent; a nil Hostname was left out.
type knownHostBody struct {
	Hostname  *string                            `json:"hostname"`
	PublicKey models.PipelineSSHPublicKeyRequest `json:"public_key"`
}

// handleCreateKnownHost adds a known host to the repository the path names and answers 201. It takes a
// host and key the repository has, and refuses what knownHostRefusal returns.
func (s *Server) handleCreateKnownHost(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[knownHostBody](w, r, "known host")
	if !ok {
		return
	}

	refusal, unrecorded := knownHostRefusal(body)
	switch {
	case refusal != nil:
		writeSample(w, refusal)
		return
	case unrecorded != "":
		handleNoRecordedAnswer(w, r, unrecorded)
		return
	}

	host := NewKnownHost()
	host.Hostname = *body.Hostname
	host.PublicKey = knownHostKey(host.PublicKey, body.PublicKey)
	repository.knownHosts = append(repository.knownHosts, host)

	writeJSON(w, http.StatusCreated, host)
}

// handleKnownHost reads, changes or deletes the known host the path names. An update the fake has no
// recorded answer for, of a host the repository does not have or one a create refuses, answers 501.
func (s *Server) handleKnownHost(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index := slices.IndexFunc(repository.knownHosts, func(host models.PipelineKnownHost) bool {
		return host.UUID == r.PathValue("known_host_uuid")
	})

	switch {
	case index < 0 && r.Method == http.MethodPut:
		handleNoRecordedAnswer(w, r, "an update of a known host the repository does not have")
	case index < 0:
		writeSample(w, knownHostNotFoundSample)
	case r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, repository.knownHosts[index])
	case r.Method == http.MethodDelete:
		repository.knownHosts = slices.Delete(repository.knownHosts, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	default:
		updateKnownHost(w, r, &repository.knownHosts[index])
	}
}

// updateKnownHost changes host's hostname and key to those the body has, and answers 200 with it.
func updateKnownHost(w http.ResponseWriter, r *http.Request, host *models.PipelineKnownHost) {
	body, ok := decodeBody[knownHostBody](w, r, "known host")
	if !ok {
		return
	}

	if refusal, unrecorded := knownHostRefusal(body); refusal != nil || unrecorded != "" {
		handleNoRecordedAnswer(w, r, cmp.Or(unrecorded, "an update a known host's create refuses"))
		return
	}

	host.Hostname = *body.Hostname
	host.PublicKey = knownHostKey(host.PublicKey, body.PublicKey)

	writeJSON(w, http.StatusOK, host)
}

// handleListKnownHosts lists the repository's known hosts, the oldest first, as Bitbucket orders them.
func (s *Server) handleListKnownHosts(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	writePage(w, r, anys(repository.knownHosts), knownHostsDefaultPage, knownHostsLargestPage)
}

// knownHostRefusal returns Bitbucket's refusal of a known host's create, of a host without a hostname,
// a key that is not base64 and the hostnames and keys Bitbucket configures, or the case the fake has no
// recorded answer for; both are empty for a host Bitbucket takes.
func knownHostRefusal(body knownHostBody) ([]byte, string) {
	_, err := base64.StdEncoding.DecodeString(body.PublicKey.Key)
	switch {
	case body.Hostname == nil:
		return knownHostHostnameRequiredSample, ""
	case *body.Hostname == "":
		return nil, "a known host with an empty hostname"
	case body.PublicKey.Key == "":
		return nil, "a known host without a key"
	case err != nil:
		return knownHostKeyInvalidSample, ""
	case *body.Hostname == hostnameBitbucket, *body.Hostname == hostnameGitHub:
		return knownHostHostnameNotAllowedSample, ""
	case body.PublicKey.Key == bitbucketHostKey, body.PublicKey.Key == gitHubHostKey:
		return knownHostPublicKeyNotAllowedSample, ""
	}

	return nil, ""
}

// knownHostKey returns key with its fingerprints, as Bitbucket answers it, in the form of answered.
func knownHostKey(answered models.PipelineSSHPublicKey, key models.PipelineSSHPublicKeyRequest) models.PipelineSSHPublicKey {
	// knownHostRefusal refused a key that is not base64.
	blob, _ := base64.StdEncoding.DecodeString(key.Key)
	md5Sum := md5.Sum(blob) //nolint:gosec // the fingerprint Bitbucket answers
	sha256Sum := sha256.Sum256(blob)

	pairs := make([]string, 0, len(md5Sum))
	for _, b := range md5Sum {
		pairs = append(pairs, hex.EncodeToString([]byte{b}))
	}

	answered.Key = key.Key
	answered.KeyType = key.KeyType
	answered.MD5Fingerprint = fmt.Sprintf("md5:%s", strings.Join(pairs, ":"))
	answered.SHA256Fingerprint = fmt.Sprintf("SHA256:%s", base64.RawStdEncoding.EncodeToString(sha256Sum[:]))

	return answered
}
