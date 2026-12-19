package models

// PipelineSSHKeyPair is a repository's SSH key pair for its pipelines, of which Bitbucket answers the
// public key only.
type PipelineSSHKeyPair struct {
	// PublicKey is the public key as it was sent, a comment and a line break included.
	PublicKey string `json:"public_key"`
	// Type is "pipeline_ssh_key_pair".
	Type string `json:"type"`
}

// PipelineSSHKeyPairRequest is what a key pair's put sends, both halves required: Bitbucket refuses an
// empty private key with 400, and does not check that the halves belong together.
type PipelineSSHKeyPairRequest struct {
	// PrivateKey is the private key; Bitbucket takes PEM, PKCS #8 and OpenSSH's own form.
	PrivateKey string `json:"private_key"`
	// PublicKey is the public key in OpenSSH's authorized-keys form.
	PublicKey string `json:"public_key"`
}
