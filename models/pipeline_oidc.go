package models

import (
	"encoding/json"
	"slices"
)

// PipelineOIDCConfiguration is the OpenID Connect discovery document of a workspace's Pipelines,
// which a cloud provider reads to trust the identity tokens the workspace's pipeline steps get.
type PipelineOIDCConfiguration struct {
	// AuthorizationEndpoint is a URN, as steps get their identity token without signing in.
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	// ClaimsSupported names the claims an identity token holds, such as repositoryUuid.
	ClaimsSupported []string `json:"claims_supported"`
	// IDTokenSigningAlgValuesSupported names the algorithms that sign the identity tokens.
	IDTokenSigningAlgValuesSupported []string `json:"id_token_signing_alg_values_supported"`
	// Issuer is the identity tokens' issuer, an address that names the workspace by its slug.
	Issuer string `json:"issuer"`
	// JWKSURI is the address of the keys that sign the identity tokens, which GetOIDCKeys reads.
	JWKSURI string `json:"jwks_uri"`
	// ResponseTypesSupported names the kinds of answer the provider gives, such as id_token.
	ResponseTypesSupported []string `json:"response_types_supported"`
	// SubjectTypesSupported names the kinds of subject an identity token names, such as public.
	SubjectTypesSupported []string `json:"subject_types_supported"`
	// Raw is the document as Bitbucket sent it, with any field this type leaves out.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the document's fields and keeps the document itself in Raw.
func (c *PipelineOIDCConfiguration) UnmarshalJSON(data []byte) error {
	type fields PipelineOIDCConfiguration
	if err := json.Unmarshal(data, (*fields)(c)); err != nil {
		return err
	}

	c.Raw = slices.Clone(data)

	return nil
}

// PipelineOIDCKeys is the JSON Web Key Set of a workspace's Pipelines: the public keys that sign the
// identity tokens of its pipeline steps.
type PipelineOIDCKeys struct {
	// Keys are the keys, each a JSON Web Key.
	Keys []PipelineOIDCKey `json:"keys"`
	// Raw is the key set as Bitbucket sent it, with any field this type leaves out.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the key set's fields and keeps the key set itself in Raw.
func (k *PipelineOIDCKeys) UnmarshalJSON(data []byte) error {
	type fields PipelineOIDCKeys
	if err := json.Unmarshal(data, (*fields)(k)); err != nil {
		return err
	}

	k.Raw = slices.Clone(data)

	return nil
}

// PipelineOIDCKey is one of the public keys of a PipelineOIDCKeys, as a JSON Web Key.
type PipelineOIDCKey struct {
	// Algorithm is the key's alg, such as RS256.
	Algorithm string `json:"alg"`
	// Exponent is an RSA key's e, its public exponent in base64url.
	Exponent string `json:"e"`
	// KeyID is the key's kid, which an identity token's header names.
	KeyID string `json:"kid"`
	// KeyType is the key's kty, such as RSA.
	KeyType string `json:"kty"`
	// Modulus is an RSA key's n, its modulus in base64url.
	Modulus string `json:"n"`
	// Use is the key's use, "sig" for a key that signs.
	Use string `json:"use"`
}
