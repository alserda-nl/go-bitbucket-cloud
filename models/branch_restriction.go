package models

import "encoding/json"

// The ways a branch restriction matches branches.
const (
	// BranchMatchKindGlob matches the branches whose names match a pattern.
	BranchMatchKindGlob = "glob"
	// BranchMatchKindBranchingModel matches the branches of a branching model's branch type.
	BranchMatchKindBranchingModel = "branching_model"
)

// The branches a restriction matches by the branching model, besides the Kind of each BranchType.
const (
	// RestrictionBranchTypeDevelopment matches the model's development branch.
	RestrictionBranchTypeDevelopment = "development"
	// RestrictionBranchTypeProduction matches the model's production branch.
	RestrictionBranchTypeProduction = "production"
)

// BranchRestriction is a rule on the branches a pattern or a branch type matches, such as who may
// push to them or how many approvals a pull request into them needs.
type BranchRestriction struct {
	// BranchMatchKind is BranchMatchKindGlob or BranchMatchKindBranchingModel.
	BranchMatchKind string `json:"branch_match_kind"`
	// BranchType is the branch a BranchMatchKindBranchingModel restriction matches:
	// RestrictionBranchTypeDevelopment, RestrictionBranchTypeProduction or a BranchType's Kind.
	BranchType string `json:"branch_type,omitempty"`
	// Groups are the groups a push or restrict_merges restriction excepts; Bitbucket takes a group out
	// when the group's permission on the repository is deleted.
	Groups []Group `json:"groups"`
	// ID is the restriction's number, which names it in its address.
	ID int `json:"id"`
	// Kind is what it restricts, such as push or require_approvals_to_merge.
	Kind string `json:"kind"`
	// Links are the restriction's address in the API.
	Links SelfLinks `json:"links"`
	// Pattern is the glob the branch names match, such as release/*; empty for a branch type.
	Pattern string `json:"pattern"`
	// PipelinesSourceBranches are the source branch names a push restriction takes; other kinds take none.
	PipelinesSourceBranches []string `json:"pipelines_source_branches"`
	// Type is "branchrestriction".
	Type string `json:"type"`
	// Users are the accounts a push or restrict_merges restriction excepts.
	Users []Account `json:"users"`
	// Value is the number a kind such as require_approvals_to_merge takes; nil for the others.
	Value *int `json:"value"`
}

// BranchRestrictionRequest is the body of a branch restriction's create and update, which sets the
// restriction to it.
type BranchRestrictionRequest struct {
	// BranchMatchKind is BranchMatchKindGlob or BranchMatchKindBranchingModel.
	BranchMatchKind string `json:"branch_match_kind"`
	// BranchType is the branch type to match, with BranchMatchKindBranchingModel.
	BranchType string `json:"branch_type,omitempty"`
	// Groups are the groups a push or restrict_merges restriction excepts, each with write or admin
	// access to the repository; nil sends none.
	Groups []GroupSlug `json:"groups"`
	// Kind is what it restricts; Bitbucket refuses a change of kind.
	Kind string `json:"kind"`
	// Pattern is the glob to match, with BranchMatchKindGlob.
	Pattern string `json:"pattern"`
	// PipelinesSourceBranches are the source branch names, for a push restriction only; nil sends none.
	PipelinesSourceBranches []string `json:"pipelines_source_branches"`
	// Users are the accounts a push or restrict_merges restriction excepts; nil sends none.
	Users []AccountUUID `json:"users"`
	// Value is the number a kind such as require_approvals_to_merge takes; nil for the others.
	Value *int `json:"value"`
}

// MarshalJSON sends nil lists as empty ones, which empty them on an update: an update keeps the
// pipelines source branches a body leaves out.
func (r BranchRestrictionRequest) MarshalJSON() ([]byte, error) {
	type plain BranchRestrictionRequest

	body := plain(r)
	if body.Groups == nil {
		body.Groups = []GroupSlug{}
	}
	if body.PipelinesSourceBranches == nil {
		body.PipelinesSourceBranches = []string{}
	}
	if body.Users == nil {
		body.Users = []AccountUUID{}
	}

	return json.Marshal(body)
}

// AccountUUID names a restriction's user by its UUID; Bitbucket drops a user named by an account ID.
type AccountUUID struct {
	// UUID is the account's UUID in braces.
	UUID UUID `json:"uuid"`
}

// GroupSlug names a restriction's group by its slug; Bitbucket ignores an owner sent with it.
type GroupSlug struct {
	// Slug is the group's slug, its UUID without braces in a workspace administered at admin.atlassian.com.
	Slug string `json:"slug"`
}
