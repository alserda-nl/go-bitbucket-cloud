package models

// Branch is a git branch. A repository names its main branch in a shorter form, with only the name
// and the type, which leaves the other fields empty.
type Branch struct {
	// DefaultMergeStrategy is the strategy a pull request from the branch merges with by default.
	DefaultMergeStrategy string `json:"default_merge_strategy,omitempty"`
	// Links are the branch's commits, its page, the page that opens a pull request from it and its address.
	Links *BranchLinks `json:"links,omitempty"`
	// MergeStrategies are the strategies a pull request from the branch may merge with.
	MergeStrategies []string `json:"merge_strategies,omitempty"`
	// Name is the branch's name, such as main or feature/login.
	Name string `json:"name"`
	// SyncStrategies are the strategies the branch may be synced with, such as rebase.
	SyncStrategies []string `json:"sync_strategies,omitempty"`
	// Target is the commit at the branch's head.
	Target *Commit `json:"target,omitempty"`
	// Type is "branch".
	Type string `json:"type"`
}

// BranchLinks are a branch's "links": branch.Links.HTML.Href is its page on bitbucket.org.
type BranchLinks struct {
	// Commits is the API address that lists the branch's commits.
	Commits Link `json:"commits"`
	// HTML is the branch's page on bitbucket.org.
	HTML Link `json:"html"`
	// PullRequestCreate is the page on bitbucket.org that opens a pull request from the branch.
	PullRequestCreate Link `json:"pullrequest_create"`
	// Self is the branch's address in the API.
	Self Link `json:"self"`
}

// BranchRequest is the body of a branch's create: BranchRequest{Name: "develop", Target:
// BranchTarget{Hash: "main"}} starts develop at main's head.
type BranchRequest struct {
	// Name is the new branch's name.
	Name string `json:"name"`
	// Target names the commit the branch starts at.
	Target BranchTarget `json:"target"`
}

// BranchTarget names the commit a new branch starts at. Hash takes a commit's hash, a branch's name,
// a ref such as refs/heads/main, or HEAD.
type BranchTarget struct {
	// Hash names the commit.
	Hash string `json:"hash"`
}
