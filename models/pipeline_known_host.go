package models

// PipelineKnownHost is a host a repository's pipelines trust over SSH, with its public key. A repository
// takes the same host and key more than once.
type PipelineKnownHost struct {
	// Hostname is the host's name as it was sent, a port or the [host]:port form included.
	Hostname string `json:"hostname"`
	// PublicKey is the host's public key and its fingerprints.
	PublicKey PipelineSSHPublicKey `json:"public_key"`
	// Type is "pipeline_known_host".
	Type string `json:"type"`
	// UUID is the known host's UUID in braces, which its calls take.
	UUID UUID `json:"uuid"`
}

// PipelineSSHPublicKey is a known host's public key as Bitbucket answers it.
type PipelineSSHPublicKey struct {
	// Key is the key's base64, without its type.
	Key string `json:"key"`
	// KeyType is the key's type as it was sent, such as ssh-ed25519, which Bitbucket does not check.
	KeyType string `json:"key_type"`
	// MD5Fingerprint is "md5:" and the key's MD5 hash in hexadecimal pairs separated by colons.
	MD5Fingerprint string `json:"md5_fingerprint"`
	// SHA256Fingerprint is "SHA256:" and the key's SHA-256 hash in base64 without padding.
	SHA256Fingerprint string `json:"sha256_fingerprint"`
	// Type is "pipeline_ssh_public_key".
	Type string `json:"type"`
}

// PipelineKnownHostRequest is what a known host's create and update send.
type PipelineKnownHostRequest struct {
	// Hostname is the host's name; an empty one is left out, which Bitbucket refuses with 400. It refuses
	// bitbucket.org and github.com, which it configures itself, but takes them in other capitals.
	Hostname string `json:"hostname,omitempty"`
	// PublicKey is the host's public key; Bitbucket refuses its own keys and GitHub's.
	PublicKey PipelineSSHPublicKeyRequest `json:"public_key"`
}

// PipelineSSHPublicKeyRequest is a known host's public key as its create and update send it.
type PipelineSSHPublicKeyRequest struct {
	// Key is the key's base64 alone; Bitbucket refuses one with its type in front with 400.
	Key string `json:"key"`
	// KeyType is the key's type, such as ssh-ed25519.
	KeyType string `json:"key_type"`
}
