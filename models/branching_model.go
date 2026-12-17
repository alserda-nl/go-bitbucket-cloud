package models

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// The Kind of each BranchType in a branching model, all four in every model.
const (
	BranchTypeBugfix  = "bugfix"
	BranchTypeFeature = "feature"
	BranchTypeHotfix  = "hotfix"
	BranchTypeRelease = "release"
)

// BranchingModelSettings are a repository's branching model as its settings answer it: while the
// repository follows its project's model, the project's.
type BranchingModelSettings struct {
	// BranchTypes are the four kinds of branch and their prefixes.
	BranchTypes []BranchType `json:"branch_types"`
	// DefaultBranchDeletion says whether a pull request deletes its source branch by default when it
	// merges; nil until it is set.
	DefaultBranchDeletion *StringBool `json:"default_branch_deletion"`
	// Development is the branch development happens on.
	Development BranchingModelBranch `json:"development"`
	// Links are the settings' address in the API.
	Links SelfLinks `json:"links"`
	// Production is the branch releases come from, when it is enabled.
	Production BranchingModelBranch `json:"production"`
	// Type is "branching_model_settings".
	Type string `json:"type"`
}

// BranchType is one kind of branch in a branching model; a write names every field.
type BranchType struct {
	// Enabled says whether the kind is in use. Bitbucket checks the prefix of an enabled kind only.
	Enabled bool `json:"enabled"`
	// Kind is one of the BranchType constants.
	Kind string `json:"kind"`
	// Prefix starts the name of every branch of the kind, such as feature/.
	Prefix string `json:"prefix"`
}

// BranchingModelBranch is a branching model's development or production branch.
type BranchingModelBranch struct {
	// Enabled says whether the production branch is in use; the development branch has none.
	Enabled *bool `json:"enabled,omitempty"`
	// IsValid is false once the branch Name names is deleted; left out while the repository follows its project.
	IsValid *bool `json:"is_valid,omitempty"`
	// Name is the branch's name; nil when UseMainBranch.
	Name *string `json:"name"`
	// UseMainBranch says the branch is the repository's main branch, whatever its name.
	UseMainBranch bool `json:"use_mainbranch"`
}

// BranchingModelSettingsUpdate is the body of a branching model's update: a nil field keeps its
// value, and BranchTypes changes the kinds it names only. A repository that follows its project's
// model stops following it.
type BranchingModelSettingsUpdate struct {
	// BranchTypes are the kinds of branch to change.
	BranchTypes []BranchType `json:"branch_types,omitempty"`
	// DefaultBranchDeletion sets whether a pull request deletes its source branch by default.
	DefaultBranchDeletion *StringBool `json:"default_branch_deletion,omitempty"`
	// Development is the development branch.
	Development *BranchingModelBranchUpdate `json:"development,omitempty"`
	// Production is the production branch.
	Production *BranchingModelBranchUpdate `json:"production,omitempty"`
}

// BranchingModelBranchUpdate is a branching model's development or production branch in an update, in
// which a nil field keeps its value. Bitbucket refuses a development Name next to UseMainBranch, and an
// enabled branch Name names that does not exist.
type BranchingModelBranchUpdate struct {
	// Enabled turns the production branch on or off; the development branch takes none.
	Enabled *bool `json:"enabled,omitempty"`
	// Name is the branch's name, when UseMainBranch is false.
	Name *string `json:"name,omitempty"`
	// UseMainBranch makes the branch the repository's main branch.
	UseMainBranch *bool `json:"use_mainbranch,omitempty"`
}

// MarshalJSON sends a nil Name as null next to a true UseMainBranch: Bitbucket keeps a development
// branch's stored name an update leaves out, and refuses it next to use_mainbranch.
func (u BranchingModelBranchUpdate) MarshalJSON() ([]byte, error) {
	type fields BranchingModelBranchUpdate
	if u.Name != nil || u.UseMainBranch == nil || !*u.UseMainBranch {
		return json.Marshal(fields(u))
	}

	return json.Marshal(struct {
		fields
		// Name, outside fields, is sent even as null.
		Name *string `json:"name"`
	}{fields: fields(u)})
}

// StringBool is a bool that Bitbucket answers and takes as the string "true" or "false".
type StringBool bool

// MarshalJSON writes the bool as the string "true" or "false".
func (b StringBool) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatBool(bool(b)))
}

// UnmarshalJSON reads the string "true" or "false"; anything else fails.
func (b *StringBool) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}

	switch text {
	case "true":
		*b = true
	case "false":
		*b = false
	default:
		return fmt.Errorf("models: %q is neither \"true\" nor \"false\"", text)
	}

	return nil
}
