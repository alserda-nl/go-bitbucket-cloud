package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// Bitbucket's OpenID Connect discovery document and keys of a workspace's Pipelines, and its refusals
// of each to a request with a credential and for a workspace that is not there.
var (
	//go:embed samples/oidc-configuration.json
	oidcConfigurationSample []byte
	//go:embed samples/oidc-keys.json
	oidcKeysSample []byte
	//go:embed samples/errors/oidc-configuration-token-refused.json
	oidcConfigurationRefusedSample []byte
	//go:embed samples/errors/oidc-configuration-workspace-not-found.json
	oidcConfigurationNotFoundSample []byte
	//go:embed samples/errors/oidc-keys-token-refused.json
	oidcKeysRefusedSample []byte
	//go:embed samples/errors/oidc-keys-workspace-not-found.json
	oidcKeysNotFoundSample []byte
)

// oidcProvider is the path of a workspace's Pipelines OpenID Connect provider.
const oidcProvider = "/2.0/workspaces/{workspace}/pipelines-config/identity/oidc"

// oidcRoutes returns the routes of a workspace's Pipelines OpenID Connect provider.
func (s *Server) oidcRoutes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET " + oidcProvider + "/.well-known/openid-configuration": s.oidcRoute(oidcConfigurationRefusedSample, oidcConfigurationNotFoundSample, writeOIDCConfiguration),
		"GET " + oidcProvider + "/keys.json":                        s.oidcRoute(oidcKeysRefusedSample, oidcKeysNotFoundSample, writeOIDCKeys),
	}
}

// oidcRoute serves a route of a workspace's OpenID Connect provider as Bitbucket does: a request with
// a credential gets the answer refused, and a workspace that is not there notFound. write answers for
// the workspace the path names by its slug in any case or its UUID in braces.
func (s *Server) oidcRoute(refused, notFound []byte, write func(http.ResponseWriter, models.Workspace)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if credentialOf(r) != CredentialNone {
			writeSample(w, refused)
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		workspace, found := s.findWorkspace(r.PathValue("workspace"))
		if !found {
			writeSample(w, notFound)
			return
		}

		write(w, workspace)
	}
}

// writeOIDCConfiguration answers the recorded discovery document with the workspace's issuer and keys
// address, which name it by its slug however the path names it.
func writeOIDCConfiguration(w http.ResponseWriter, workspace models.Workspace) {
	var document map[string]any
	decodeSample(oidcConfigurationSample, &document)

	issuer := fmt.Sprintf("%s/workspaces/%s/pipelines-config/identity/oidc", apiAddress, workspace.Slug)
	document["issuer"] = issuer
	document["jwks_uri"] = fmt.Sprintf("%s/keys.json", issuer)

	writeJSON(w, http.StatusOK, document)
}

// writeOIDCKeys answers the recorded keys, for every workspace.
func writeOIDCKeys(w http.ResponseWriter, _ models.Workspace) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(oidcKeysSample)
}
