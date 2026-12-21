package fakebitbucket

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The error answers of the branch restriction endpoints.
var (
	//go:embed samples/errors/branch-restriction-not-found.json
	branchRestrictionNotFoundSample []byte
	//go:embed samples/errors/branch-restriction-premium.json
	branchRestrictionPremiumSample []byte
	//go:embed samples/errors/branch-restriction-user-not-found.json
	branchRestrictionUserNotFoundSample []byte
	//go:embed samples/errors/branch-restriction-group-not-found.json
	branchRestrictionGroupNotFoundSample []byte
	//go:embed samples/errors/branch-restriction-group-without-access.json
	branchRestrictionGroupWithoutAccessSample []byte
)

// The kinds of branch restriction the fake's own rules look at.
const (
	restrictionKindDelete = "delete"
	restrictionKindPush   = "push"
)

// branchRestrictionType is the type Bitbucket gives a branch restriction.
const branchRestrictionType = "branchrestriction"

// The page sizes of the branch restrictions list.
const (
	branchRestrictionsDefaultPage = 10
	branchRestrictionsLargestPage = 100
)

// restrictionKinds are the kinds of branch restriction, in the order Bitbucket's refusal of another names them.
//
//nolint:gochecknoglobals // a fixed table of Bitbucket's
var restrictionKinds = []string{
	"push", "delete", "force", "restrict_merges", "require_tasks_to_be_completed", "require_approvals_to_merge",
	"require_review_group_approvals_to_merge", "require_default_reviewer_approvals_to_merge", "require_no_changes_requested",
	"require_passing_builds_to_merge", "require_commits_behind", "reset_pullrequest_approvals_on_change",
	"smart_reset_pullrequest_approvals", "reset_pullrequest_changes_requested_on_change", "require_all_dependencies_merged",
	"enforce_merge_checks", "allow_auto_merge_when_builds_pass", "require_all_comments_resolved",
}

// premiumRestrictionKinds are the kinds a workspace on the Free plan, as the fake's are, cannot create.
//
//nolint:gochecknoglobals // a fixed table of Bitbucket's
var premiumRestrictionKinds = []string{"enforce_merge_checks", "reset_pullrequest_approvals_on_change", "smart_reset_pullrequest_approvals"}

// restrictionValueRanges are the kinds that take a value, with the lowest and highest value each takes.
//
//nolint:gochecknoglobals // a fixed table of Bitbucket's
var restrictionValueRanges = map[string][2]int{
	"require_approvals_to_merge":                  {1, 1000},
	"require_commits_behind":                      {0, 250},
	"require_default_reviewer_approvals_to_merge": {1, 1000},
	"require_passing_builds_to_merge":             {1, 1000},
}

// restrictionBranchTypes are the branch types a restriction can match.
//
//nolint:gochecknoglobals // a fixed table of Bitbucket's
var restrictionBranchTypes = slices.Concat([]string{developmentBranch, productionBranch}, branchTypeKinds)

// branchRestrictionWrite is a branch restriction's create or update as the fake reads it, telling a
// field left out from one sent empty.
type branchRestrictionWrite struct {
	// BranchMatchKind is glob or branching_model.
	BranchMatchKind *string `json:"branch_match_kind"`
	// BranchType is the branch type to match.
	BranchType *string `json:"branch_type"`
	// Groups are the groups excepted; Bitbucket ignores an owner sent with one.
	Groups []models.GroupSlug `json:"groups"`
	// Kind is what it restricts.
	Kind *string `json:"kind"`
	// Pattern is the glob to match.
	Pattern *string `json:"pattern"`
	// PipelinesSourceBranches are the branches whose pipelines may push.
	PipelinesSourceBranches *[]string `json:"pipelines_source_branches"`
	// Users are the accounts excepted.
	Users []models.AccountUUID `json:"users"`
	// Value is the number the kind takes, or null.
	Value json.RawMessage `json:"value"`
}

// handleCreateBranchRestriction creates the branch restriction a body describes, refusing a kind the
// Free plan lacks, a user other than the fake's account, a group without write access to the
// repository and one a restriction of the same kind and match has.
func (s *Server) handleCreateBranchRestriction(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[branchRestrictionWrite](w, r, "branch restriction")
	if !ok {
		return
	}

	if body.Kind == nil {
		handleNoRecordedAnswer(w, r, "a branch restriction without a kind")
		return
	}
	if !slices.Contains(restrictionKinds, *body.Kind) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("kind (%s) must be one of: %s", *body.Kind, strings.Join(restrictionKinds, ", ")))
		return
	}

	restriction := models.BranchRestriction{
		BranchMatchKind: models.BranchMatchKindGlob,
		ID:              int(nextID()),
		Kind:            *body.Kind,
		Type:            branchRestrictionType,
	}
	if !s.writeBranchRestriction(w, r, repository, &restriction, body) {
		return
	}

	repository.restrictions = append(repository.restrictions, restriction)
	writeJSON(w, http.StatusCreated, repository.branchRestrictionAnswer(restriction))
}

// handleBranchRestriction reads, changes or deletes the branch restriction the path names. A change
// sets the users and the groups to what its body sends, but keeps any other field it leaves out; a
// kind that takes a value needs it sent again.
func (s *Server) handleBranchRestriction(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	index := slices.IndexFunc(repository.restrictions, func(restriction models.BranchRestriction) bool { return restriction.ID == id })
	if index < 0 {
		writeSample(w, branchRestrictionNotFoundSample)
		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, repository.branchRestrictionAnswer(repository.restrictions[index]))
	case http.MethodDelete:
		repository.restrictions = slices.Delete(repository.restrictions, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	default:
		body, ok := decodeBody[branchRestrictionWrite](w, r, "branch restriction")
		if !ok {
			return
		}

		restriction := repository.restrictions[index]
		if body.Kind != nil && *body.Kind != restriction.Kind {
			handleNoRecordedAnswer(w, r, "a change of a branch restriction's kind")
			return
		}
		if !s.writeBranchRestriction(w, r, repository, &restriction, body) {
			return
		}

		repository.restrictions[index] = restriction
		writeJSON(w, http.StatusOK, repository.branchRestrictionAnswer(restriction))
	}
}

// writeBranchRestriction changes restriction, one of repository's, as body asks and reports whether it
// could; when it could not, it has answered the refusal. The lock is held.
func (s *Server) writeBranchRestriction(w http.ResponseWriter, req *http.Request, repository *storedRepository, restriction *models.BranchRestriction, body branchRestrictionWrite) bool {
	switch refusal, unrecorded := applyRestrictionValue(restriction, body.Value); {
	case refusal != "":
		writeError(w, http.StatusBadRequest, refusal)
		return false
	case unrecorded != "":
		handleNoRecordedAnswer(w, req, unrecorded)
		return false
	}
	if unrecorded := applyRestrictionMatch(restriction, body); unrecorded != "" {
		handleNoRecordedAnswer(w, req, unrecorded)
		return false
	}

	if sent := body.PipelinesSourceBranches; sent != nil {
		if refused := sourceBranchRefusal(*sent); refused != nil {
			refused.write(w)
			return false
		}
		if len(*sent) > 0 && restriction.Kind != restrictionKindPush {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("kind %s requires pipelines_source_branches to be empty, null, or omitted", restriction.Kind))
			return false
		}

		restriction.PipelinesSourceBranches = withoutRepeats(*sent)
	}

	if (len(body.Users) > 0 || len(body.Groups) > 0) && restriction.Kind != restrictionKindPush && restriction.Kind != "restrict_merges" {
		handleNoRecordedAnswer(w, req, "users or groups on a kind that takes none")
		return false
	}

	// Bitbucket knows one account in the fake: the one its credentials belong to.
	user := User()
	restriction.Users = nil
	for _, sent := range body.Users {
		if !strings.EqualFold(sent.UUID, user.UUID) {
			writeSample(w, branchRestrictionUserNotFoundSample)
			return false
		}
	}
	if len(body.Users) > 0 {
		restriction.Users = []models.Account{user}
	}

	groups, ok := s.exceptedGroups(w, req, repository, body.Groups)
	if !ok {
		return false
	}

	restriction.Groups = groups

	if slices.Contains(premiumRestrictionKinds, restriction.Kind) {
		writeSample(w, branchRestrictionPremiumSample)
		return false
	}
	if existing, found := repository.duplicate(*restriction); found {
		writeError(w, http.StatusConflict, existsMessage(existing))
		return false
	}

	return true
}

// exceptedGroups returns the groups a restriction of repository excepts, each once, from the slugs
// sent, and reports whether it could; when it could not, it has answered the refusal. The lock is held.
func (s *Server) exceptedGroups(w http.ResponseWriter, r *http.Request, repository *storedRepository, sent []models.GroupSlug) ([]models.Group, bool) {
	var groups []models.Group
	for _, named := range sent {
		group, found := s.groupFor(repository.repository.Workspace.UUID, named.Slug)
		switch {
		case !found:
			writeSampleWithMessage(w, branchRestrictionGroupNotFoundSample, fmt.Sprintf("group not found: %s", named.Slug))
			return nil, false
		case group.Slug != named.Slug:
			handleNoRecordedAnswer(w, r, "a restriction's group named by its UUID in braces or in other capitals")
			return nil, false
		}

		switch access := s.groupAccess(repository, group.Slug); {
		case access == models.PermissionCreateRepo:
			handleNoRecordedAnswer(w, r, "a restriction's group with create-repo access through the project")
			return nil, false
		case access != models.PermissionWrite && access != models.PermissionAdmin:
			message := fmt.Sprintf("%s needs to have write or admin access to the repository before you can add them to this branch restriction.", group.Name)
			writeSampleWithMessage(w, branchRestrictionGroupWithoutAccessSample, message)

			return nil, false
		}

		if !slices.ContainsFunc(groups, func(kept models.Group) bool { return kept.Slug == group.Slug }) {
			groups = append(groups, group)
		}
	}

	return groups, true
}

// groupAccess returns the group's permission on repository when it is write or admin, and otherwise
// the group's permission on the repository's project. The lock is held.
func (s *Server) groupAccess(repository *storedRepository, slug string) string {
	if own := repository.permissions.groupPermission(slug); own == models.PermissionWrite || own == models.PermissionAdmin {
		return own
	}

	project, found := s.projects[repository.repository.Workspace.UUID][repository.repository.Project.Key]
	if !found {
		return models.PermissionNone
	}

	return project.permissions.groupPermission(slug)
}

// dropGroup takes the group with slug out of the repository's branch restrictions, as Bitbucket does
// when the group's permission on the repository is deleted. The lock is held.
func (r *storedRepository) dropGroup(slug string) {
	for index, restriction := range r.restrictions {
		r.restrictions[index].Groups = slices.DeleteFunc(slices.Clone(restriction.Groups), func(group models.Group) bool {
			return group.Slug == slug
		})
	}
}

// applyRestrictionValue sets restriction's value from the one a body sends, nil when it sends none, and
// returns Bitbucket's message refusing it, or a refused case the fake has no recorded answer for.
func applyRestrictionValue(restriction *models.BranchRestriction, sent json.RawMessage) (refusal, unrecorded string) {
	valueRange, valued := restrictionValueRanges[restriction.Kind]
	if sent == nil || string(sent) == jsonNull {
		if valued {
			return fmt.Sprintf("kind %s requires value", restriction.Kind), ""
		}

		restriction.Value = nil

		return "", ""
	}

	value, err := strconv.Atoi(string(sent))
	switch {
	case !valued && err != nil:
		return "", fmt.Sprintf("a value that is not a whole number on the kind %s", restriction.Kind)
	case !valued:
		return fmt.Sprintf("kind %s can't accept non-null value", restriction.Kind), ""
	case err != nil:
		return "malformed value", ""
	case value < valueRange[0] || value > valueRange[1]:
		return fmt.Sprintf("value out of range: %d", value), ""
	}

	restriction.Value = &value

	return "", ""
}

// applyRestrictionMatch sets restriction's match from a body: a pattern, which Bitbucket stores
// trimmed, or a branch type. It names a case Bitbucket refuses and the fake has no recorded answer for.
func applyRestrictionMatch(restriction *models.BranchRestriction, body branchRestrictionWrite) string {
	restriction.BranchMatchKind = valueOr(body.BranchMatchKind, restriction.BranchMatchKind)
	pattern := strings.TrimSpace(valueOr(body.Pattern, restriction.Pattern))
	branchType := valueOr(body.BranchType, restriction.BranchType)

	switch restriction.BranchMatchKind {
	case models.BranchMatchKindGlob:
		if pattern == "" || (body.BranchType != nil && *body.BranchType != "") {
			return "a pattern match without a pattern, or with a branch type"
		}

		restriction.Pattern, restriction.BranchType = pattern, ""
	case models.BranchMatchKindBranchingModel:
		if !slices.Contains(restrictionBranchTypes, branchType) || (body.Pattern != nil && strings.TrimSpace(*body.Pattern) != "") {
			return "a branch type match without a known branch type, or with a pattern"
		}

		restriction.Pattern, restriction.BranchType = "", branchType
	default:
		return fmt.Sprintf("the match kind %q", restriction.BranchMatchKind)
	}

	return ""
}

// sourceBranchRefusal is Bitbucket's refusal of the first pipelines source branch it does not take: an
// empty one, or one that is not a branch name by git's rules.
func sourceBranchRefusal(branches []string) *fieldRefusal {
	for i, branch := range branches {
		field := fmt.Sprintf("pipelines_source_branches.%d", i)
		switch {
		case branch == "":
			return &fieldRefusal{
				field:   field,
				message: "String should have at least 1 character",
			}
		case !validBranchName(branch):
			return &fieldRefusal{
				field:   field,
				message: fmt.Sprintf("Value error, '%s' is not a valid branch name", branch),
			}
		}
	}

	return nil
}

// validBranchName reports whether name is a branch name by git's rules, as Bitbucket checks a pipelines
// source branch, which takes HEAD and no limit the fake knows of on its length.
func validBranchName(name string) bool {
	return !slices.ContainsFunc(branchNameRefusals(name), func(refusal string) bool { return refusal != branchNameTooLong })
}

// withoutRepeats returns values with each value once, in the order they first appear.
func withoutRepeats(values []string) []string {
	unique := []string{}
	for _, value := range values {
		if !slices.Contains(unique, value) {
			unique = append(unique, value)
		}
	}

	return unique
}

// duplicate returns another restriction with restriction's kind and match, if there is one. The lock
// is held.
func (r *storedRepository) duplicate(restriction models.BranchRestriction) (models.BranchRestriction, bool) {
	i := slices.IndexFunc(r.restrictions, func(other models.BranchRestriction) bool {
		return other.ID != restriction.ID && other.Kind == restriction.Kind && other.BranchMatchKind == restriction.BranchMatchKind &&
			other.Pattern == restriction.Pattern && other.BranchType == restriction.BranchType
	})
	if i < 0 {
		return models.BranchRestriction{}, false
	}

	return r.restrictions[i], true
}

// existsMessage is Bitbucket's 409 message for a restriction of existing's kind and match, which names
// existing's id.
func existsMessage(existing models.BranchRestriction) string {
	match, value := "pattern", existing.Pattern
	if existing.BranchMatchKind == models.BranchMatchKindBranchingModel {
		match, value = "branch type", existing.BranchType
	}

	return fmt.Sprintf("a branch restriction with that kind (%s) and %s (%s) already exists (id=%d)", existing.Kind, match, value, existing.ID)
}

// handleListBranchRestrictions answers the repository's branch restrictions, the newest first.
func (s *Server) handleListBranchRestrictions(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if query := r.URL.Query(); query.Has("kind") || query.Has("pattern") {
		handleNoRecordedAnswer(w, r, "a filtered list of branch restrictions")
		return
	}

	items := make([]any, 0, len(repository.restrictions))
	for _, restriction := range slices.Backward(repository.restrictions) {
		items = append(items, repository.branchRestrictionAnswer(restriction))
	}

	writePage(w, r, items, branchRestrictionsDefaultPage, branchRestrictionsLargestPage)
}

// restricted reports whether a restriction of kind applies to branch and does not except the fake's
// account. The lock is held.
func (r *storedRepository) restricted(kind, branch string) bool {
	user := User()
	model := r.branchingModelInForce()

	return slices.ContainsFunc(r.restrictions, func(restriction models.BranchRestriction) bool {
		excepted := slices.ContainsFunc(restriction.Users, func(account models.Account) bool { return account.UUID == user.UUID })

		return restriction.Kind == kind && !excepted && r.matches(restriction, model, branch)
	})
}

// matches reports whether restriction applies to branch, by its pattern or by model's branch type.
// The fake's glob takes * for any run of characters, slashes included. The lock is held.
func (r *storedRepository) matches(restriction models.BranchRestriction, model models.BranchingModelSettings, branch string) bool {
	if restriction.BranchMatchKind == models.BranchMatchKindGlob {
		glob := "^" + strings.ReplaceAll(regexp.QuoteMeta(restriction.Pattern), `\*`, ".*") + "$"

		return regexp.MustCompile(glob).MatchString(branch)
	}

	switch restriction.BranchType {
	case developmentBranch:
		return r.branchOf(model.Development) == branch
	case productionBranch:
		return *model.Production.Enabled && r.branchOf(model.Production) == branch
	default:
		return slices.ContainsFunc(model.BranchTypes, func(branchType models.BranchType) bool {
			return branchType.Kind == restriction.BranchType && branchType.Enabled && strings.HasPrefix(branch, branchType.Prefix)
		})
	}
}

// branchOf returns the name of a model's development or production branch.
func (r *storedRepository) branchOf(branch models.BranchingModelBranch) string {
	if branch.UseMainBranch {
		return r.repository.MainBranch.Name
	}

	return *branch.Name
}

// branchRestrictionAnswer is a branch restriction as Bitbucket answers it: a pattern always, "" when it
// matches a branch type, and a branch type only then.
type branchRestrictionAnswer struct {
	// BranchMatchKind is glob or branching_model.
	BranchMatchKind string `json:"branch_match_kind"`
	// BranchType is the branch type it matches.
	BranchType string `json:"branch_type,omitempty"`
	// Groups are the groups it excepts.
	Groups []groupAnswer `json:"groups"`
	// ID is its id.
	ID int `json:"id"`
	// Kind is what it restricts.
	Kind string `json:"kind"`
	// Links holds its address.
	Links models.SelfLinks `json:"links"`
	// Pattern is the glob it matches.
	Pattern string `json:"pattern"`
	// PipelinesSourceBranches are the branches whose pipelines may push.
	PipelinesSourceBranches []string `json:"pipelines_source_branches"`
	// Type is branchRestrictionType.
	Type string `json:"type"`
	// Users are the accounts it excepts.
	Users []userReference `json:"users"`
	// Value is the number its kind takes, or null.
	Value *int `json:"value"`
}

// branchRestrictionAnswer returns restriction as Bitbucket answers it. The lock is held.
func (r *storedRepository) branchRestrictionAnswer(restriction models.BranchRestriction) branchRestrictionAnswer {
	answer := branchRestrictionAnswer{
		BranchMatchKind:         restriction.BranchMatchKind,
		BranchType:              restriction.BranchType,
		Groups:                  []groupAnswer{},
		ID:                      restriction.ID,
		Kind:                    restriction.Kind,
		Pattern:                 restriction.Pattern,
		PipelinesSourceBranches: restriction.PipelinesSourceBranches,
		Type:                    branchRestrictionType,
		Users:                   []userReference{},
		Value:                   restriction.Value,
	}
	answer.Links.Self.Href = fmt.Sprintf("%s/branch-restrictions/%d", r.apiBase(), restriction.ID)
	if answer.PipelinesSourceBranches == nil {
		answer.PipelinesSourceBranches = []string{}
	}
	for _, user := range restriction.Users {
		answer.Users = append(answer.Users, userReferenceTo(user))
	}
	for _, group := range restriction.Groups {
		answer.Groups = append(answer.Groups, groupAnswerTo(group))
	}

	return answer
}

// BranchRestrictionOption changes a branch restriction NewBranchRestriction makes.
type BranchRestrictionOption func(*models.BranchRestriction)

// BranchRestrictionOptionSet holds the options of NewBranchRestriction:
// fakebitbucket.BranchRestriction.WithKind("delete").
type BranchRestrictionOptionSet struct{}

// BranchRestriction is how a test reaches NewBranchRestriction's options:
// NewBranchRestriction(fakebitbucket.BranchRestriction.WithKind("delete")).
//
//nolint:gochecknoglobals // the options' namespace: fakebitbucket.BranchRestriction.WithKind
var BranchRestriction BranchRestrictionOptionSet

// NewBranchRestriction returns a push restriction on main that excepts nobody, as Bitbucket answers
// one, with an id no other builder call returns. It stores nothing: SeedBranchRestriction puts it in
// a fake.
func NewBranchRestriction(opts ...BranchRestrictionOption) models.BranchRestriction {
	restriction := models.BranchRestriction{
		BranchMatchKind:         models.BranchMatchKindGlob,
		Groups:                  []models.Group{},
		ID:                      int(nextID()),
		Kind:                    restrictionKindPush,
		Pattern:                 "main",
		PipelinesSourceBranches: []string{},
		Type:                    branchRestrictionType,
		Users:                   []models.Account{},
	}

	for _, opt := range opts {
		opt(&restriction)
	}

	return restriction
}

// WithKind sets what the restriction restricts, such as delete or require_approvals_to_merge.
func (BranchRestrictionOptionSet) WithKind(kind string) BranchRestrictionOption {
	return func(r *models.BranchRestriction) { r.Kind = kind }
}

// WithPattern makes the restriction match the branches whose names match pattern.
func (BranchRestrictionOptionSet) WithPattern(pattern string) BranchRestrictionOption {
	return func(r *models.BranchRestriction) {
		r.BranchMatchKind, r.Pattern, r.BranchType = models.BranchMatchKindGlob, pattern, ""
	}
}

// WithBranchType makes the restriction match the branches of a branch type, such as production.
func (BranchRestrictionOptionSet) WithBranchType(branchType string) BranchRestrictionOption {
	return func(r *models.BranchRestriction) {
		r.BranchMatchKind, r.Pattern, r.BranchType = models.BranchMatchKindBranchingModel, "", branchType
	}
}

// WithGroups sets the groups a push or restrict_merges restriction excepts.
func (BranchRestrictionOptionSet) WithGroups(groups ...models.Group) BranchRestrictionOption {
	return func(r *models.BranchRestriction) { r.Groups = groups }
}

// WithValue sets the number a kind such as require_approvals_to_merge takes.
func (BranchRestrictionOptionSet) WithValue(value int) BranchRestrictionOption {
	return func(r *models.BranchRestriction) { r.Value = &value }
}

// SeedBranchRestriction stores a branch restriction in a repository, as if it existed in Bitbucket,
// and returns it. It panics when SeedRepository did not store that repository first.
func (s *Server) SeedBranchRestriction(repository models.Repository, restriction models.BranchRestriction) models.BranchRestriction {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedBranchRestriction", repository)
	stored.restrictions = append(stored.restrictions, restriction)

	return restriction
}
