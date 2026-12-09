package fakebitbucket

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// pipelinesConfigNotFoundSample is Bitbucket's 404 for the pipelines setting of a repository whose
// pipelines were never switched on or off, which claims the repository does not exist.
//
//go:embed samples/errors/pipelines-config-not-found.json
var pipelinesConfigNotFoundSample []byte

// handlePipelinesConfig reads or switches the repository's pipelines. A read answers 404 until they
// were switched on or off once. The first switch on in a repository without environments makes the
// hidden Test, Staging and Production, at once where Bitbucket takes a few seconds.
func (s *Server) handlePipelinesConfig(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if r.Method == http.MethodPut {
		var body models.PipelinesConfigRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("fakebitbucket cannot read the pipelines setting: %v", err))
			return
		}

		if body.Enabled && !repository.pipelinesWereOn {
			repository.pipelinesWereOn = true
			if len(repository.environments) == 0 {
				repository.environments = hiddenDefaults()
			}
		}

		repository.pipelines = &body.Enabled
	}

	if repository.pipelines == nil {
		writeSample(w, pipelinesConfigNotFoundSample)
		return
	}

	writeJSON(w, http.StatusOK, struct {
		Enabled    bool                `json:"enabled"`
		Repository repositoryReference `json:"repository"`
		Type       string              `json:"type"`
	}{
		Enabled:    *repository.pipelines,
		Repository: repositoryReferenceTo(repository.repository),
		Type:       "repository_pipelines_configuration",
	})
}

// handleOverrideSettings reads or changes which of its project's settings the repository follows. A
// change keeps a setting its body leaves out, and answers 204 without a body.
func (s *Server) handleOverrideSettings(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	settings := &repository.repository.OverrideSettings
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, settings)
		return
	}

	var body models.OverrideSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("fakebitbucket cannot read the override settings: %v", err))
		return
	}

	settings.BranchingModel = valueOr(body.BranchingModel, settings.BranchingModel)
	settings.DefaultMergeStrategy = valueOr(body.DefaultMergeStrategy, settings.DefaultMergeStrategy)
	w.WriteHeader(http.StatusNoContent)
}
