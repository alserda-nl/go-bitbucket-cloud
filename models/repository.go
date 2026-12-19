package models

import (
	"encoding/json"
	"strings"
	"time"
)

// The fork policies of a repository, as Atlassian's API reference defines them.
const (
	// ForkPolicyAllowForks allows every fork.
	ForkPolicyAllowForks = "allow_forks"
	// ForkPolicyNoPublicForks allows private forks only.
	ForkPolicyNoPublicForks = "no_public_forks"
	// ForkPolicyNoForks allows no fork.
	ForkPolicyNoForks = "no_forks"
)

// repositorySlugLongest is the longest slug Bitbucket makes from a name.
const repositorySlugLongest = 62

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
	// ForkPolicy says who may fork the repository: [ForkPolicyAllowForks], [ForkPolicyNoPublicForks] or
	// [ForkPolicyNoForks]. Bitbucket refuses [ForkPolicyNoPublicForks] for a public repository.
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

// OverrideSettings say which of its project's settings a repository follows, as a new repository
// follows both: false puts the repository's own setting in force.
type OverrideSettings struct {
	// BranchingModel is true when the repository follows its project's branching model.
	BranchingModel bool `json:"branching_model"`
	// DefaultMergeStrategy is true when the repository follows its project's default merge strategy.
	DefaultMergeStrategy bool `json:"default_merge_strategy"`
}

// RepositoryRequest is what a repository's create sends: Create(ctx, "acme", "website",
// RepositoryRequest{SCM: "git", IsPrivate: true, Project: &ProjectKey{Key: "WEB"}}). An empty text
// is left out.
type RepositoryRequest struct {
	// SCM is "git", the only kind Bitbucket makes.
	SCM string `json:"scm"`
	// IsPrivate is always sent, as Bitbucket makes a repository public when it is left out.
	IsPrivate bool `json:"is_private"`
	// Project is the project to put the repository in; nil puts it in the workspace's oldest project.
	Project *ProjectKey `json:"project,omitempty"`
	// Name is the repository's name, repoSlug when left out. A name whose RepositorySlug is not repoSlug
	// gives a repository that takes only a rename (see RepositoryUpdate.Name). Bitbucket refuses another
	// repository's name, also in another case or with a space for a dash: "Web Site" next to "web-site".
	Name string `json:"name,omitempty"`
	// Description is the repository's description.
	Description string `json:"description,omitempty"`
	// Website is the repository's website.
	Website string `json:"website,omitempty"`
	// Language is the repository's programming language, such as "go".
	Language string `json:"language,omitempty"`
	// ForkPolicy says who may fork the repository; Bitbucket's default is [ForkPolicyAllowForks].
	ForkPolicy string `json:"fork_policy,omitempty"`
	// Links holds the repository's avatar.
	Links *AvatarLinks `json:"links,omitempty"`
}

// ForkRequest is what a fork's create sends: Fork(ctx, "acme", "website", ForkRequest{IsPrivate: true,
// Name: "website fork"}). The fork takes the parent's other properties, such as its description and
// fork policy, which a RepositoryUpdate then changes.
type ForkRequest struct {
	// IsPrivate is always sent; Bitbucket refuses a public fork in a private project with 400.
	IsPrivate bool `json:"is_private"`
	// Name is the fork's name, of which Bitbucket makes its slug. Left out, the fork takes the parent's
	// name, which the parent's workspace refuses with 400.
	Name string `json:"name,omitempty"`
	// Project is the project to put the fork in; nil puts it in the workspace's oldest, not the parent's.
	Project *ProjectKey `json:"project,omitempty"`
	// Workspace is the workspace to put the fork in; nil puts it in the parent's.
	Workspace *WorkspaceSlug `json:"workspace,omitempty"`
}

// RepositoryUpdate is what a repository's update sends; a nil field keeps its value:
// Update(ctx, "acme", "website", RepositoryUpdate{Description: new("")}). Bitbucket ignores a slug,
// so the update has none.
type RepositoryUpdate struct {
	// Name renames the repository, which moves it to the slug RepositorySlug makes from the new name; the
	// old slug then answers 404. A repository at another slug than its name makes takes only such a move:
	// Bitbucket refuses any other update of it with 400 on name, one with the unchanged name included.
	Name *string `json:"name,omitempty"`
	// Description is the repository's description.
	Description *string `json:"description,omitempty"`
	// Website is the repository's website.
	Website *string `json:"website,omitempty"`
	// Language is the repository's programming language; an empty one clears it.
	Language *string `json:"language,omitempty"`
	// IsPrivate is true for a repository only those with access to the workspace may see.
	IsPrivate *bool `json:"is_private,omitempty"`
	// ForkPolicy says who may fork the repository.
	ForkPolicy *string `json:"fork_policy,omitempty"`
	// Project moves the repository to the project with this key.
	Project *ProjectKey `json:"project,omitempty"`
	// Links holds the repository's new avatar.
	Links *AvatarLinks `json:"links,omitempty"`
}

// OverrideSettingsUpdate is what a change of a repository's override settings sends; a nil field
// keeps its value. False puts the repository's own setting in force.
type OverrideSettingsUpdate struct {
	// BranchingModel is true for a repository that follows its project's branching model.
	BranchingModel *bool `json:"branching_model,omitempty"`
	// DefaultMergeStrategy is true for a repository that follows its project's default merge strategy.
	DefaultMergeStrategy *bool `json:"default_merge_strategy,omitempty"`
}

// ProjectKey names a project by its key, as a repository's create takes it.
type ProjectKey struct {
	// Key is the project's key, which is case-sensitive.
	Key string `json:"key"`
}

// WorkspaceSlug names a workspace by its slug, as a fork's create takes it.
type WorkspaceSlug struct {
	// Slug is the workspace's slug.
	Slug string `json:"slug"`
}

// RepositorySlug returns the slug Bitbucket makes from a repository's name, which a rename moves the
// repository to: "My Site & Docs!" makes "my-site-docs". The name is lowered, and every run of characters
// but a-z, 0-9, _ and . becomes one dash, none at the ends. A slug over 62 characters is cut at its last
// dash within the first 63, or at 62 when there is none.
func RepositorySlug(name string) string {
	var slug strings.Builder
	dash := false

	for _, r := range strings.ToLower(name) {
		switch {
		case 'a' <= r && r <= 'z', '0' <= r && r <= '9', r == '_', r == '.':
			if dash {
				slug.WriteByte('-')
				dash = false
			}

			slug.WriteRune(r)
		default:
			dash = slug.Len() > 0
		}
	}

	made := slug.String()
	if len(made) <= repositorySlugLongest {
		return made
	}

	// The 63rd character is read too, so a dash right after 62 characters keeps all 62.
	if cut := strings.LastIndexByte(made[:repositorySlugLongest+1], '-'); cut > 0 {
		return made[:cut]
	}

	return made[:repositorySlugLongest]
}
