package models

import "time"

// Project is a Bitbucket project: a group of repositories in a workspace. A repository embeds a
// shorter form, with only the key, links, name, type and UUID.
type Project struct {
	// CreatedOn is when the project was created.
	CreatedOn time.Time `json:"created_on"`
	// Description is the project's description, empty when it has none.
	Description string `json:"description"`
	// EnforcedSignedCommits is the project's setting that enforces signed commits, which only a Premium
	// plan can turn on.
	EnforcedSignedCommits bool `json:"enforced_signed_commits"`
	// HasPubliclyVisibleRepos is true when anyone may see one of the project's repositories.
	HasPubliclyVisibleRepos bool `json:"has_publicly_visible_repos"`
	// IsPrivate is true when only the workspace's members may see the project. A private project
	// holds no public repository.
	IsPrivate bool `json:"is_private"`
	// Key names the project in its workspace and in addresses. It starts with a letter, holds only
	// ASCII letters, digits and underscores, and is case-sensitive: ABC and abc are two projects.
	Key string `json:"key"`
	// Links are the project's picture, its page on bitbucket.org, its repositories and its address
	// in the API.
	Links ProjectLinks `json:"links"`
	// Name is the project's name, unique in its workspace.
	Name string `json:"name"`
	// Owner is the team account of the project's workspace.
	Owner Account `json:"owner"`
	// Type is "project".
	Type string `json:"type"`
	// UpdatedOn is when the project last changed.
	UpdatedOn time.Time `json:"updated_on"`
	// UUID is the project's UUID, which never changes, not even with its key.
	UUID UUID `json:"uuid"`
	// Workspace is the project's workspace, in the shorter form another object embeds.
	Workspace Workspace `json:"workspace"`
}

// ProjectLinks are a project's "links": project.Links.HTML.Href is its page on bitbucket.org.
type ProjectLinks struct {
	// Avatar is the address of the project's picture; its ts query changes whenever the project does.
	Avatar Link `json:"avatar"`
	// HTML is the project's page on bitbucket.org.
	HTML Link `json:"html"`
	// Repositories is the API address that lists the project's repositories.
	Repositories Link `json:"repositories"`
	// Self is the project's address in the API.
	Self Link `json:"self"`
}

// ProjectRequest is what a project's create sends: Create(ctx, "acme", ProjectRequest{Key: "WEB",
// Name: "Website", IsPrivate: true}).
type ProjectRequest struct {
	// Key names the project: ASCII letters, digits and underscores, starting with a letter.
	Key string `json:"key"`
	// Name is the project's name, unique in its workspace.
	Name string `json:"name"`
	// Description is the project's description.
	Description string `json:"description,omitempty"`
	// IsPrivate is always sent, as Bitbucket makes a project public when it is left out.
	IsPrivate bool `json:"is_private"`
	// Links holds the project's avatar.
	Links *AvatarLinks `json:"links,omitempty"`
}

// ProjectUpdate is what a project's update sends; a nil field keeps its value:
// Update(ctx, "acme", "WEB", ProjectUpdate{Description: new("")}).
type ProjectUpdate struct {
	// Key renames the project, which keeps its UUID; the old key then answers 404.
	Key *string `json:"key,omitempty"`
	// Name is the project's name, unique in its workspace.
	Name *string `json:"name,omitempty"`
	// Description is the project's description.
	Description *string `json:"description,omitempty"`
	// IsPrivate is true for a project only the workspace's members may see. Bitbucket refuses to make a
	// project that holds a public repository private.
	IsPrivate *bool `json:"is_private,omitempty"`
	// Links holds the project's new avatar.
	Links *AvatarLinks `json:"links,omitempty"`
}
