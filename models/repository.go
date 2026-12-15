package models

import (
	"encoding/json"
	"time"
)

// Repository is a Bitbucket repository. Another object embeds a shorter form, with only the full
// name, links, name, type and UUID, such as a fork's parent.
type Repository struct {
	// CreatedOn is when the repository was created.
	CreatedOn time.Time `json:"created_on"`
	// Description is the repository's description, empty when it has none.
	Description string `json:"description"`
	// EnforcedSignedCommits is left out of Bitbucket's specification and answered as null, so its type
	// is unknown and it stays raw JSON.
	EnforcedSignedCommits json.RawMessage `json:"enforced_signed_commits"`
	// ForkPolicy says who may fork the repository: "allow_forks", "no_public_forks" or "no_forks".
	ForkPolicy string `json:"fork_policy"`
	// FullName is the workspace's slug and the repository's slug: "acme/website".
	FullName string `json:"full_name"`
	// IsPrivate is true when only those with access to the workspace may see the repository.
	IsPrivate bool `json:"is_private"`
	// Language is the programming language set for the repository, empty when none is.
	Language string `json:"language"`
	// Links are the repository's picture, its pages, the API addresses of its parts and its clone addresses.
	Links RepositoryLinks `json:"links"`
	// MainBranch is the branch that pull requests target by default.
	MainBranch Branch `json:"mainbranch"`
	// Name is the repository's name, from which Bitbucket makes its slug.
	Name string `json:"name"`
	// OverrideSettings says which of its project's settings the repository follows.
	OverrideSettings OverrideSettings `json:"override_settings"`
	// Owner is the team account of the repository's workspace.
	Owner Account `json:"owner"`
	// Parent is the repository a fork was made from, in the short form; nil unless it is a fork.
	Parent *Repository `json:"parent"`
	// Project is the project the repository is in, in the short form.
	Project Project `json:"project"`
	// SCM is "git", the only kind of repository Bitbucket keeps.
	SCM string `json:"scm"`
	// Size is the repository's size in bytes.
	Size int64 `json:"size"`
	// Slug names the repository in its workspace and in addresses, such as website in acme/website.
	Slug string `json:"slug"`
	// Type is "repository".
	Type string `json:"type"`
	// UpdatedOn is when the repository last changed.
	UpdatedOn time.Time `json:"updated_on"`
	// UUID is the repository's UUID, which never changes, not even with its slug.
	UUID UUID `json:"uuid"`
	// Website is the repository's website, empty when it has none.
	Website string `json:"website"`
	// Workspace is the repository's workspace, in the shorter form another object embeds.
	Workspace Workspace `json:"workspace"`
}

// RepositoryLinks are a repository's "links": repository.Links.HTML.Href is its page on bitbucket.org.
type RepositoryLinks struct {
	// Avatar is the address of the repository's picture.
	Avatar Link `json:"avatar"`
	// Branches is the API address that lists the repository's branches.
	Branches Link `json:"branches"`
	// Clone are the addresses git clones the repository from, one for each protocol.
	Clone []CloneLink `json:"clone"`
	// Commits is the API address that lists the repository's commits.
	Commits Link `json:"commits"`
	// Downloads is the API address that lists the repository's downloads.
	Downloads Link `json:"downloads"`
	// Forks is the API address that lists the repository's forks.
	Forks Link `json:"forks"`
	// Hooks is the API address that lists the repository's webhooks.
	Hooks Link `json:"hooks"`
	// HTML is the repository's page on bitbucket.org.
	HTML Link `json:"html"`
	// PullRequests is the API address that lists the repository's pull requests.
	PullRequests Link `json:"pullrequests"`
	// Self is the repository's address in the API.
	Self Link `json:"self"`
	// Source is the API address of the repository's files.
	Source Link `json:"source"`
	// Tags is the API address that lists the repository's tags.
	Tags Link `json:"tags"`
	// Watchers is the API address that lists the repository's watchers.
	Watchers Link `json:"watchers"`
}

// CloneLink is one address git clones a repository from.
type CloneLink struct {
	// Href is the address, such as https://bitbucket.org/acme/website.git.
	Href string `json:"href"`
	// Name is the protocol: "https" or "ssh".
	Name string `json:"name"`
}

// Branch is a branch as a repository names it: its main branch.
type Branch struct {
	// Name is the branch's name, such as main.
	Name string `json:"name"`
	// Type is "branch".
	Type string `json:"type"`
}

// OverrideSettings say which of its project's settings a repository follows, as a new repository
// follows both: false puts the repository's own setting in force.
type OverrideSettings struct {
	// BranchingModel is true when the repository follows its project's branching model.
	BranchingModel bool `json:"branching_model"`
	// DefaultMergeStrategy is true when the repository follows its project's default merge strategy.
	DefaultMergeStrategy bool `json:"default_merge_strategy"`
}

// RepositoryRequest is what a repository's create sends: Create(ctx, "acme", "website",
// RepositoryRequest{SCM: "git", IsPrivate: true, Project: &ProjectKey{Key: "WEB"}}).
type RepositoryRequest struct {
	// SCM is "git", the only kind Bitbucket makes.
	SCM string `json:"scm"`
	// IsPrivate is always sent, as Bitbucket makes a repository public when it is left out.
	IsPrivate bool `json:"is_private"`
	// Project is the project to put the repository in; nil puts it in the workspace's oldest project.
	Project *ProjectKey `json:"project,omitempty"`
}

// ProjectKey names a project by its key, as a repository's create takes it.
type ProjectKey struct {
	// Key is the project's key, which is case-sensitive.
	Key string `json:"key"`
}
