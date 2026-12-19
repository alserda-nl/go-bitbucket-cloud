package fakebitbucket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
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
		model.BranchTypes = append(model.BranchTypes, models.BranchType{
			Enabled: true,
			Kind:    kind,
			Prefix:  kind + "/",
		})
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
	Development *branchUpdate `json:"development"`
	// Production is the production branch; nil keeps it.
	Production *branchUpdate `json:"production"`
}

// branchUpdate is a development or production branch in a model's update, telling a name left out,
// which keeps the stored one, from one sent as null.
type branchUpdate struct {
	// Enabled turns the production branch on or off; nil keeps it.
	Enabled *bool `json:"enabled"`
	// Name is the branch's name, which a null clears.
	Name sentString `json:"name"`
	// UseMainBranch makes the branch the repository's main branch; nil keeps it.
	UseMainBranch *bool `json:"use_mainbranch"`
}

// handleBranchingModel reads or changes the repository's branching model: a read answers its
// project's model while the repository follows it, and a change makes the repository stop following it
// and changes only what its body names.
func (s *Server) handleBranchingModel(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if r.Method == http.MethodPut {
		model, changed := changedBranchingModel(w, r, modelOrDefault(repository.branchingModel, true), repository.hasBranch)
		if !changed {
			return
		}

		repository.branchingModel = &model
		repository.repository.OverrideSettings.BranchingModel = false
	}

	writeJSON(w, http.StatusOK, s.branchingModelAnswer(repository))
}

// handleProjectBranchingModel reads or changes the branching model of the project the path names, as
// handleBranchingModel does a repository's, but a branch it names need not exist anywhere. A project
// that is not there answers its 404.
func (s *Server) handleProjectBranchingModel(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	project, found := s.projects[workspace.UUID][r.PathValue("project_key")]
	if !found {
		writeSample(w, projectNotFoundSample)
		return
	}

	if r.Method == http.MethodPut {
		model, changed := changedBranchingModel(w, r, modelOrDefault(project.branchingModel, false), anyBranch)
		if !changed {
			return
		}

		project.branchingModel = &model
	}

	writeJSON(w, http.StatusOK, projectBranchingModelAnswer(project.branchingModel, project.project.Links.Self.Href))
}

// changedBranchingModel returns model changed as the request's body asks and true, or answers the
// refusal Bitbucket gave, or 501 for a case the fake has no recorded answer for, and returns false.
// branchExists reports whether a branch the body names exists.
func changedBranchingModel(w http.ResponseWriter, r *http.Request, model models.BranchingModelSettings, branchExists func(string) bool) (models.BranchingModelSettings, bool) {
	body, ok := decodeBody[branchingModelUpdate](w, r, "branching model")
	if !ok {
		return model, false
	}

	switch refused, unrecorded := applyBranchingModel(&model, body, branchExists); {
	case refused != nil:
		refused.write(w)
		return model, false
	case unrecorded != "":
		handleNoRecordedAnswer(w, r, unrecorded)
		return model, false
	}

	return model, true
}

// hasBranch reports whether the repository has a branch called name. The lock is held.
func (r *storedRepository) hasBranch(name string) bool {
	_, exists := r.branches[name]

	return exists
}

// anyBranch reports that a branch a project's model names exists: no repository need have it.
func anyBranch(string) bool {
	return true
}

// modelOrDefault returns a copy of model, or Bitbucket's default for a repository (own) or a project
// when it is nil, as it is until it is changed.
func modelOrDefault(model *models.BranchingModelSettings, own bool) models.BranchingModelSettings {
	if model == nil {
		return defaultBranchingModel(own)
	}

	copied := *model
	copied.BranchTypes = slices.Clone(copied.BranchTypes)

	return copied
}

// branchingModelInForce returns the model in force, each named branch valid while it exists. It is
// Bitbucket's default while the repository follows its project, which a change of the project's model
// leaves in force. The lock is held.
func (r *storedRepository) branchingModelInForce() models.BranchingModelSettings {
	if r.repository.OverrideSettings.BranchingModel {
		return defaultBranchingModel(false)
	}

	model := modelOrDefault(r.branchingModel, true)
	for _, branch := range []*models.BranchingModelBranch{&model.Development, &model.Production} {
		if branch.Name != nil {
			exists := r.hasBranch(*branch.Name)
			branch.IsValid = &exists
		}
	}

	return model
}

// branchingModelAnswer returns a repository's model as Bitbucket answers it: while the repository
// follows its project, the project's, at the project's address. s.mu is held.
func (s *Server) branchingModelAnswer(repository *storedRepository) models.BranchingModelSettings {
	if !repository.repository.OverrideSettings.BranchingModel {
		model := repository.branchingModelInForce()
		model.Links.Self.Href = fmt.Sprintf("%s/branching-model/settings", repository.apiBase())

		return model
	}

	project := repository.repository.Project
	var model *models.BranchingModelSettings
	if stored, found := s.projects[repository.repository.Workspace.UUID][project.Key]; found {
		model = stored.branchingModel
	}

	return projectBranchingModelAnswer(model, project.Links.Self.Href)
}

// projectBranchingModelAnswer returns a project's model, Bitbucket's default for nil, as Bitbucket answers
// it for the project at the API address project.
func projectBranchingModelAnswer(model *models.BranchingModelSettings, project string) models.BranchingModelSettings {
	answer := modelOrDefault(model, false)
	answer.Links.Self.Href = fmt.Sprintf("%s/branching-model/settings", project)

	return answer
}

// applyBranchingModel changes model as body asks and returns the refusal Bitbucket gave, or a case the
// fake has no recorded answer for. branchExists reports whether a branch the body names exists.
func applyBranchingModel(model *models.BranchingModelSettings, body branchingModelUpdate, branchExists func(string) bool) (*fieldRefusal, string) {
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
		if refused, unrecorded := applyBranch(&model.Development, developmentBranch, sent, true, branchExists); refused != nil || unrecorded != "" {
			return refused, unrecorded
		}
	}
	if sent := body.Production; sent != nil {
		enabled := valueOr(sent.Enabled, *model.Production.Enabled)
		model.Production.Enabled = &enabled
		if refused, unrecorded := applyBranch(&model.Production, productionBranch, sent, enabled, branchExists); refused != nil || unrecorded != "" {
			return refused, unrecorded
		}
	}

	if body.DefaultBranchDeletion != nil {
		model.DefaultBranchDeletion = body.DefaultBranchDeletion
	}

	return nil, ""
}

// The names of a model's development and production branches: also a restriction's branch types, and
// the start of the field names in Bitbucket's refusals.
const (
	developmentBranch = "development"
	productionBranch  = "production"
)

// applyBranch changes the model's development or production branch, as which names, the way sent asks:
// a name left out keeps the stored one, and an enabled branch must exist by branchExists.
func applyBranch(branch *models.BranchingModelBranch, which string, sent *branchUpdate, enabled bool, branchExists func(string) bool) (*fieldRefusal, string) {
	if sent.UseMainBranch == nil && sent.Name.sent {
		return nil, "a branch name without use_mainbranch"
	}

	name := sent.Name.or(branch.Name)
	switch useMainBranch := valueOr(sent.UseMainBranch, branch.UseMainBranch); {
	case useMainBranch && name != nil && which == developmentBranch:
		return &fieldRefusal{
			field:   which + ".name",
			message: fmt.Sprintf("Trying to update development branch to track '%s' and main branch at the same time.", *name),
		}, ""
	case useMainBranch && name != nil:
		return nil, "a production branch named next to use_mainbranch"
	case useMainBranch:
		branch.Name, branch.UseMainBranch = nil, true
	case name == nil:
		return nil, "use_mainbranch false without a name"
	default:
		if !branchExists(*name) && enabled {
			return &fieldRefusal{
				field:   which + ".name",
				message: fmt.Sprintf("Branch '%s' does not exist.", *name),
			}, ""
		}

		branch.Name, branch.UseMainBranch = name, false
	}

	return nil, ""
}

// sentString is a string field of a body that tells one left out from one sent as null.
type sentString struct {
	// sent is whether the body names the field.
	sent bool
	// value is what it sent, nil for null.
	value *string
}

// UnmarshalJSON reads the field, which the body names.
func (s *sentString) UnmarshalJSON(data []byte) error {
	s.sent = true

	return json.Unmarshal(data, &s.value)
}

// or returns what was sent, or stored when the body left the field out.
func (s sentString) or(stored *string) *string {
	if !s.sent {
		return stored
	}

	return s.value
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
