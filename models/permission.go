package models

// The permissions on a repository or a project, PermissionCreateRepo a project's only. A read answers
// PermissionNone for a user or a group without an explicit permission, which a write refuses.
const (
	PermissionRead       = "read"
	PermissionWrite      = "write"
	PermissionCreateRepo = "create-repo"
	PermissionAdmin      = "admin"
	PermissionNone       = "none"
)

// UserPermission is a user's explicit permission on a repository or a project.
type UserPermission struct {
	// Links holds the permission's address in the API, which names the user by their account ID.
	Links SelfLinks `json:"links"`
	// Permission is one of the Permission constants.
	Permission string `json:"permission"`
	// Type is "repository_user_permission" or "project_user_permission".
	Type string `json:"type"`
	// User is the user, with their UUID and their account ID.
	User Account `json:"user"`
}

// GroupPermission is a group's explicit permission on a repository or a project.
type GroupPermission struct {
	// Group is the group.
	Group Group `json:"group"`
	// Links holds the permission's address in the API.
	Links SelfLinks `json:"links"`
	// Permission is one of the Permission constants.
	Permission string `json:"permission"`
	// Type is "repository_group_permission" or "project_group_permission".
	Type string `json:"type"`
}
