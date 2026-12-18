package models

// WorkspaceMembership is an account's membership of a workspace, as the workspace's members list
// answers it.
type WorkspaceMembership struct {
	// Links are the membership's address in the API.
	Links SelfLinks `json:"links"`
	// Type is "workspace_membership".
	Type string `json:"type"`
	// User is the member's account, in the short form: Bitbucket gives a member no username.
	User Account `json:"user"`
	// Workspace is the workspace, in the short form.
	Workspace Workspace `json:"workspace"`
}
