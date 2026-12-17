package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The error answers of the branching model's settings.
var (
	//go:embed samples/errors/development-branch-not-found.json
	developmentBranchNotFoundSample []byte
	//go:embed samples/errors/production-branch-not-found.json
	productionBranchNotFoundSample []byte
)

// branchTypeKinds are the four kinds of branch type, in the order a repository's own model lists them.
//
//nolint:gochecknoglobals // a fixed table of Bitbucket's
var branchTypeKinds = []string{models.BranchTypeBugfix, models.BranchTypeFeature, models.BranchTypeHotfix, models.BranchTypeRelease}

// defaultBranchingModel returns the model Bitbucket gives a repository or a project: every branch type
// on with its kind and a slash as its prefix, development on the main branch and production off. A
// project's lists its types in the reverse order and says nothing of whether its branches exist.
func defaultBranchingModel(own bool) models.BranchingModelSettings {
	model := models.BranchingModelSettings{
		Development: models.BranchingModelBranch{UseMainBranch: true},
		Production:  models.BranchingModelBranch{Enabled: new(bool), UseMainBranch: true},
		Type:        "branching_model_settings",
	}
	for _, kind := range branchTypeKinds {
		model.BranchTypes = append(model.BranchTypes, models.BranchType{Enabled: true, Kind: kind, Prefix: kind + "/"})
	}

	if own {
		model.Development.IsValid = new(true)
		model.Production.IsValid = new(true)
	} else {
		slices.Reverse(model.BranchTypes)
	}

	return model
}

// branchingModelUpdate is a branching model's update as the fake reads it, telling a field left out
// from one sent empty.
type branchingModelUpdate struct {
	// BranchTypes are the kinds of branch to change.
	BranchTypes []struct {
		// Enabled turns the kind on or off; nil keeps it.
		Enabled *bool `json:"enabled"`
		// Kind is the kind to change.
		Kind string `json:"kind"`
		// Prefix is the kind's prefix; nil keeps it.
		Prefix *string `json:"prefix"`
	} `json:"branch_types"`
	// DefaultBranchDeletion sets the default for a pull request's source branch; nil keeps it.
	DefaultBranchDeletion *models.StringBool `json:"default_branch_deletion"`
	// Development is the development branch; nil keeps it.
	Development *models.BranchingModelBranchUpdate `json:"development"`
	// Production is the production branch; nil keeps it.
	Production *models.BranchingModelBranchUpdate `json:"production"`
}

// handleBranchingModel reads or changes the repository's branching model: a read answers its
// project's model while the repository follows it, and a change makes the repository stop following it
// and changes only what its body names.
func (s *Server) handleBranchingModel(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, repository.branchingModelAnswer())
		return
	}

	body, ok := decodeBody[branchingModelUpdate](w, r, "branching model")
	if !ok {
		return
	}

	model := repository.ownBranchingModel()
	switch sample, unrecorded := repository.applyBranchingModel(&model, body); {
	case sample != nil:
		writeSample(w, sample)
		return
	case unrecorded != "":
		handleNoRecordedAnswer(w, r, unrecorded)
		return
	}

	repository.branchingModel = &model
	repository.repository.OverrideSettings.BranchingModel = false
	writeJSON(w, http.StatusOK, repository.branchingModelAnswer())
}

// ownBranchingModel returns a copy of the repository's own model, the default until it is changed.
// The lock is held.
func (r *storedRepository) ownBranchingModel() models.BranchingModelSettings {
	if r.branchingModel == nil {
		return defaultBranchingModel(true)
	}

	model := *r.branchingModel
	model.BranchTypes = slices.Clone(model.BranchTypes)

	return model
}

// branchingModelInForce returns the model in force, the project's while the repository follows it,
// each named branch valid while it exists. The lock is held.
func (r *storedRepository) branchingModelInForce() models.BranchingModelSettings {
	if r.repository.OverrideSettings.BranchingModel {
		return defaultBranchingModel(false)
	}

	model := r.ownBranchingModel()
	for _, branch := range []*models.BranchingModelBranch{&model.Development, &model.Production} {
		if branch.Name != nil {
			_, exists := r.branches[*branch.Name]
			branch.IsValid = &exists
		}
	}

	return model
}

// branchingModelAnswer returns the model in force as Bitbucket answers it. The lock is held.
func (r *storedRepository) branchingModelAnswer() models.BranchingModelSettings {
	model := r.branchingModelInForce()
	model.Links.Self.Href = fmt.Sprintf("%s/repositories/%s/branching-model/settings", apiAddress, r.repository.FullName)

	return model
}

// applyBranchingModel changes model as body asks and returns the sample of a refusal Bitbucket gave,
// or a case the fake has no recorded answer for. The lock is held.
func (r *storedRepository) applyBranchingModel(model *models.BranchingModelSettings, body branchingModelUpdate) ([]byte, string) {
	sentKinds := map[string]bool{}
	for _, sent := range body.BranchTypes {
		index := slices.IndexFunc(model.BranchTypes, func(branchType models.BranchType) bool { return branchType.Kind == sent.Kind })
		if index < 0 || sentKinds[sent.Kind] {
			return nil, fmt.Sprintf("the branch type %q, unknown or sent twice", sent.Kind)
		}
		sentKinds[sent.Kind] = true

		branchType := &model.BranchTypes[index]
		branchType.Enabled = valueOr(sent.Enabled, branchType.Enabled)
		branchType.Prefix = valueOr(sent.Prefix, branchType.Prefix)
	}
	if unrecorded := refusedPrefixes(model.BranchTypes); unrecorded != "" {
		return nil, unrecorded
	}

	if sent := body.Development; sent != nil {
		if sample, unrecorded := r.applyBranch(&model.Development, sent, true, developmentBranchNotFoundSample); sample != nil || unrecorded != "" {
			return sample, unrecorded
		}
	}
	if sent := body.Production; sent != nil {
		enabled := valueOr(sent.Enabled, *model.Production.Enabled)
		model.Production.Enabled = &enabled
		if sample, unrecorded := r.applyBranch(&model.Production, sent, enabled, productionBranchNotFoundSample); sample != nil || unrecorded != "" {
			return sample, unrecorded
		}
	}

	if body.DefaultBranchDeletion != nil {
		model.DefaultBranchDeletion = body.DefaultBranchDeletion
	}

	return nil, ""
}

// applyBranch changes a model's development or production branch as sent asks; an enabled branch
// must exist, or the answer is missing. The lock is held.
func (r *storedRepository) applyBranch(branch *models.BranchingModelBranch, sent *models.BranchingModelBranchUpdate, enabled bool, missing []byte) ([]byte, string) {
	switch {
	case sent.UseMainBranch && sent.Name != nil:
		return nil, "a branch named next to use_mainbranch"
	case sent.UseMainBranch:
		branch.Name, branch.UseMainBranch = nil, true
	case sent.Name == nil:
		return nil, "use_mainbranch false without a name"
	default:
		if _, exists := r.branches[*sent.Name]; !exists && enabled {
			return missing, ""
		}

		branch.Name, branch.UseMainBranch = sent.Name, false
	}

	return nil, ""
}

// refusedPrefixes names a case of an enabled branch type's prefix that Bitbucket refuses and the fake
// has no recorded answer for: empty, holding *, or the start of another's.
func refusedPrefixes(branchTypes []models.BranchType) string {
	var prefixes []string
	for _, branchType := range branchTypes {
		if branchType.Enabled {
			prefixes = append(prefixes, branchType.Prefix)
		}
	}

	for i, prefix := range prefixes {
		if prefix == "" || strings.Contains(prefix, "*") {
			return fmt.Sprintf("an enabled branch type with the prefix %q", prefix)
		}
		for _, other := range prefixes[i+1:] {
			if strings.HasPrefix(prefix, other) || strings.HasPrefix(other, prefix) {
				return fmt.Sprintf("the overlapping prefixes %q and %q", prefix, other)
			}
		}
	}

	return ""
}
