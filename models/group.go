package models

// Group is a workspace's group of users.
type Group struct {
	// AccountPrivilege is the group's privilege in the workspace, "member" or "admin", or empty.
	AccountPrivilege string `json:"account_privilege"`
	// DefaultPermission is the permission Bitbucket gives the group on each new repository, such as
	// "write", or empty.
	DefaultPermission string `json:"default_permission"`
	// EmailForwardingDisabled is true when the group's setting turns email forwarding to its members off.
	EmailForwardingDisabled bool `json:"email_forwarding_disabled"`
	// FullSlug is the workspace's slug, a colon and the group's slug, which no permission call takes.
	FullSlug string `json:"full_slug"`
	// Links are the group's page and its address in Bitbucket's 1.0 API.
	Links GroupLinks `json:"links"`
	// Name is the group's name.
	Name string `json:"name"`
	// Owner is the team account of the group's workspace.
	Owner Account `json:"owner"`
	// Slug names the group in the permission calls; in a workspace administered at admin.atlassian.com
	// it is the group's UUID without braces.
	Slug string `json:"slug"`
	// Type is "group".
	Type string `json:"type"`
	// Workspace is the group's workspace, in short.
	Workspace Workspace `json:"workspace"`
}

// GroupLinks are a group's "links".
type GroupLinks struct {
	// HTML is the group's page.
	HTML Link `json:"html"`
	// Self is the group's address in Bitbucket's 1.0 API.
	Self Link `json:"self"`
}
