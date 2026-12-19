package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestPipelineOIDCConfiguration_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelineOIDCConfiguration](t, "oidc-configuration.json"), "json.Unmarshal of oidc-configuration.json into a models.PipelineOIDCConfiguration should keep every field")
}

func TestPipelineOIDCConfiguration_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{"authorization_endpoint": "urn:example", "claims_supported": ["sub"], "id_token_signing_alg_values_supported": ["RS256"], "issuer": "https://example.com/oidc", "jwks_uri": "https://example.com/oidc/keys.json", "response_types_supported": ["id_token"], "subject_types_supported": ["public"]}`
	expected := models.PipelineOIDCConfiguration{
		AuthorizationEndpoint:            "urn:example",
		ClaimsSupported:                  []string{"sub"},
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
		Issuer:                           "https://example.com/oidc",
		JWKSURI:                          "https://example.com/oidc/keys.json",
		ResponseTypesSupported:           []string{"id_token"},
		SubjectTypesSupported:            []string{"public"},
		Raw:                              json.RawMessage(document),
	}

	var actual models.PipelineOIDCConfiguration
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}

func TestPipelineOIDCConfiguration_RawKeepsAFieldTheTypeLeavesOut(t *testing.T) {
	document := `{"issuer": "https://example.com/oidc", "added_later": [1, 2]}`

	var actual models.PipelineOIDCConfiguration
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, "https://example.com/oidc", actual.Issuer)
	assert.Equal(t, document, string(actual.Raw))
}

func TestPipelineOIDCConfiguration_ADocumentThatIsNotAnObjectFails(t *testing.T) {
	var actual models.PipelineOIDCConfiguration

	require.Error(t, json.Unmarshal([]byte(`["issuer"]`), &actual))
}

func TestPipelineOIDCKeys_DecodingKeepsEveryRecordedField(t *testing.T) {
	assert.Empty(t, fieldsLostDecoding[models.PipelineOIDCKeys](t, "oidc-keys.json"), "json.Unmarshal of oidc-keys.json into a models.PipelineOIDCKeys should keep every field")
}

func TestPipelineOIDCKeys_EachFieldDecodesFromItsOwnKey(t *testing.T) {
	document := `{"keys": [{"alg": "RS256", "e": "AQAB", "kid": "key-1", "kty": "RSA", "n": "modulus", "use": "sig"}]}`
	expected := models.PipelineOIDCKeys{
		Keys: []models.PipelineOIDCKey{
			{
				Algorithm: "RS256",
				Exponent:  "AQAB",
				KeyID:     "key-1",
				KeyType:   "RSA",
				Modulus:   "modulus",
				Use:       "sig",
			},
		},
		Raw: json.RawMessage(document),
	}

	var actual models.PipelineOIDCKeys
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, expected, actual)
}

func TestPipelineOIDCKeys_RawKeepsAFieldTheTypeLeavesOut(t *testing.T) {
	document := `{"keys": [{"kid": "key-1", "x5c": ["certificate"]}]}`

	var actual models.PipelineOIDCKeys
	require.NoError(t, json.Unmarshal([]byte(document), &actual))

	assert.Equal(t, "key-1", actual.Keys[0].KeyID)
	assert.Equal(t, document, string(actual.Raw))
}

func TestPipelineOIDCKeys_ADocumentThatIsNotAnObjectFails(t *testing.T) {
	var actual models.PipelineOIDCKeys

	require.Error(t, json.Unmarshal([]byte(`"keys"`), &actual))
}
