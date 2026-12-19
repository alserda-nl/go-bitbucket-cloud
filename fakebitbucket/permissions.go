package fakebitbucket

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// Bitbucket's refusals of the permission calls, on repositories and projects alike.
var (
	//go:embed samples/errors/permission-not-valid.json
	permissionNotValidSample []byte
	//go:embed samples/errors/permission-not-a-member.json
	permissionNotAMemberSample []byte
	//go:embed samples/errors/permission-no-user.json
	permissionNoUserSample []byte
	//go:embed samples/errors/group-slug-not-a-uuid.json
	groupSlugNotAUUIDSample []byte
	//go:embed samples/errors/group-not-found.json
	groupNotFoundSample []byte
)

// groupSlugShape is a group's slug in a workspace administered at admin.atlassian.com: a UUID, which
// Bitbucket takes with braces too.
var groupSlugShape = regexp.MustCompile(`^\{?[0-9A-Fa-f]{8}(-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}\}?$`)

// permissions are the explicit permissions of users and groups on a repository or a project.
type permissions struct {
	// users holds each user's permission by their UUID in lowercase.
	users map[string]string
	// groups holds each group's permission by its slug.
	groups map[string]string
}

// grantUser gives the user with uuid permission.
func (p *permissions) grantUser(uuid models.UUID, permission string) {
	if p.users == nil {
		p.users = map[string]string{}
	}

	p.users[strings.ToLower(uuid)] = permission
}

// userPermission returns the permission of the user with uuid, models.PermissionNone for none.
func (p *permissions) userPermission(uuid models.UUID) string {
	return cmp.Or(p.users[strings.ToLower(uuid)], models.PermissionNone)
}

// grantGroup gives the group with slug permission.
func (p *permissions) grantGroup(slug, permission string) {
	if p.groups == nil {
		p.groups = map[string]string{}
	}

	p.groups[slug] = permission
}

// permissionTarget is the repository or the project a permission call is on.
type permissionTarget struct {
	// permissions are its explicit permissions.
	permissions *permissions
	// workspaceUUID is the UUID of its workspace.
	workspaceUUID models.UUID
	// kind is "repository" or "project", which the type of a permission's answer starts with.
	kind string
	// address is the API address of its permissions-config.
	address string
}

// SeedGroup stores a group in a workspace, as if it existed in Bitbucket, and returns it. Its slug is its
// UUID without braces, as in a workspace administered at admin.atlassian.com. It panics when
// SeedWorkspace did not store the workspace.
func (s *Server) SeedGroup(workspace models.Workspace, name string) models.Group {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: SeedGroup: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	slug := strings.Trim(uuidFor(nextID()), "{}")
	organization := strings.Trim(uuidFor(nextID()), "{}")
	group := models.Group{
		AccountPrivilege: "member",
		FullSlug:         fmt.Sprintf("%s:%s", workspace.Slug, slug),
		Links: models.GroupLinks{
			HTML: models.Link{Href: fmt.Sprintf("https://admin.atlassian.com/o/%s/groups/%s", organization, slug)},
			Self: models.Link{Href: fmt.Sprintf("https://api.bitbucket.org/1.0/groups/%s/%s", workspace.Slug, slug)},
		},
		Name:      name,
		Owner:     ownerOf(workspace, workspace.Slug),
		Slug:      slug,
		Type:      "group",
		Workspace: workspace,
	}
	s.groups[workspace.UUID] = append(s.groups[workspace.UUID], group)

	return group
}

// permissionRoutes returns the routes of the explicit permissions of users and groups on repositories and
// projects.
func (s *Server) permissionRoutes() map[string]http.HandlerFunc {
	const (
		onRepository = repositoryPattern + "/permissions-config"
		onProject    = "/2.0/workspaces/{workspace}/projects/{project_key}/permissions-config"
		user         = "/users/{selected_user_id}"
		group        = "/groups/{group_slug}"
	)

	routes := map[string]http.HandlerFunc{}
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		routes[fmt.Sprintf("%s %s%s", method, onRepository, user)] = s.repositoryPermissionRoute(s.handleUserPermission)
		routes[fmt.Sprintf("%s %s%s", method, onRepository, group)] = s.repositoryPermissionRoute(s.handleGroupPermission)
		routes[fmt.Sprintf("%s %s%s", method, onProject, user)] = s.projectPermissionRoute(s.handleUserPermission)
		routes[fmt.Sprintf("%s %s%s", method, onProject, group)] = s.projectPermissionRoute(s.handleGroupPermission)
	}

	return routes
}

// repositoryPermissionRoute serves a route of a repository's permissions: handle gets the repository as
// their target, and a repository that is not there answers Bitbucket's 404.
func (s *Server) repositoryPermissionRoute(handle func(http.ResponseWriter, *http.Request, permissionTarget)) http.HandlerFunc {
	return s.repositoryRoute(repositoryNotFoundSample, func(w http.ResponseWriter, r *http.Request, stored *storedRepository) {
		repository := stored.repository
		handle(w, r, permissionTarget{
			permissions:   &stored.permissions,
			workspaceUUID: repository.Workspace.UUID,
			kind:          repositorySubject,
			address:       fmt.Sprintf("%s/repositories/%s/%s/permissions-config", apiAddress, repository.Workspace.Slug, repository.Slug),
		})
	})
}

// projectPermissionRoute serves a route of a project's permissions: handle gets the project as their
// target, and a project that is not there answers Bitbucket's 404.
func (s *Server) projectPermissionRoute(handle func(http.ResponseWriter, *http.Request, permissionTarget)) http.HandlerFunc {
	return s.workspaceRoute(func(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
		project, found := s.projects[workspace.UUID][r.PathValue("project_key")]
		if !found {
			writeSample(w, projectNotFoundSample)
			return
		}

		handle(w, r, permissionTarget{
			permissions:   &project.permissions,
			workspaceUUID: workspace.UUID,
			kind:          projectType,
			address:       fmt.Sprintf("%s/workspaces/%s/projects/%s/permissions-config", apiAddress, workspace.Slug, project.project.Key),
		})
	})
}

// handleUserPermission reads, grants or deletes the permission of the user the path names, as Bitbucket
// answers it: none for a user without one, a non-member's read too, and a delete of none succeeds.
func (s *Server) handleUserPermission(w http.ResponseWriter, r *http.Request, target permissionTarget) {
	user := r.PathValue("selected_user_id")
	account, known := s.accountFor(user)
	if !known {
		writeSampleWithMessage(w, permissionNoUserSample, fmt.Sprintf(`No user with username "%s".`, user))
		return
	}

	switch r.Method {
	case http.MethodDelete:
		delete(target.permissions.users, strings.ToLower(account.UUID))
		w.WriteHeader(http.StatusNoContent)

		return
	case http.MethodPut:
		permission, ok := target.permissionToWrite(w, r)
		if !ok {
			return
		}

		if !s.isMember(target.workspaceUUID, account) {
			writeSample(w, permissionNotAMemberSample)
			return
		}

		target.permissions.grantUser(account.UUID, permission)
	}

	writeJSON(w, http.StatusOK, userPermissionAnswer{
		Links:      models.SelfLinks{Self: models.Link{Href: fmt.Sprintf("%s/users/%s", target.address, account.AccountID)}},
		Permission: target.permissions.userPermission(account.UUID),
		Type:       fmt.Sprintf("%s_user_permission", target.kind),
		User:       userReferenceTo(account),
	})
}

// handleGroupPermission reads, grants or deletes the permission of the group the path names by its UUID,
// as Bitbucket answers it in a workspace administered at admin.atlassian.com.
func (s *Server) handleGroupPermission(w http.ResponseWriter, r *http.Request, target permissionTarget) {
	slug := r.PathValue("group_slug")
	if !groupSlugShape.MatchString(slug) {
		message := fmt.Sprintf("%s is not a valid UUID, remember to use the uuid as the group slug.", slug)
		writeSampleWithMessage(w, groupSlugNotAUUIDSample, message)

		return
	}

	group, found := s.groupFor(target.workspaceUUID, slug)
	if !found {
		writeSample(w, groupNotFoundSample)
		return
	}

	switch r.Method {
	case http.MethodDelete:
		delete(target.permissions.groups, group.Slug)
		w.WriteHeader(http.StatusNoContent)

		return
	case http.MethodPut:
		permission, ok := target.permissionToWrite(w, r)
		if !ok {
			return
		}

		target.permissions.grantGroup(group.Slug, permission)
	}

	writeJSON(w, http.StatusOK, groupPermissionAnswer{
		Group:      groupAnswerTo(group),
		Links:      models.SelfLinks{Self: models.Link{Href: fmt.Sprintf("%s/groups/%s", target.address, group.Slug)}},
		Permission: cmp.Or(target.permissions.groups[group.Slug], models.PermissionNone),
		Type:       fmt.Sprintf("%s_group_permission", target.kind),
	})
}

// groupFor returns the workspace's group with the UUID slug, with braces or without, in any case. The
// lock is held.
func (s *Server) groupFor(workspaceUUID models.UUID, slug string) (models.Group, bool) {
	for _, group := range s.groups[workspaceUUID] {
		if strings.EqualFold(group.Slug, strings.Trim(slug, "{}")) {
			return group, true
		}
	}

	return models.Group{}, false
}

// permissionToWrite returns the permission a write's body names, or answers Bitbucket's refusal of one the
// target does not take.
func (target permissionTarget) permissionToWrite(w http.ResponseWriter, r *http.Request) (string, bool) {
	body, ok := decodeBody[map[string]json.RawMessage](w, r, "permission")
	if !ok {
		return "", false
	}

	var permission string
	if len(body) != 1 || json.Unmarshal(body["permission"], &permission) != nil {
		handleNoRecordedAnswer(w, r, "a body other than one permission")
		return "", false
	}

	switch permission {
	case models.PermissionRead, models.PermissionWrite, models.PermissionAdmin:
		return permission, true
	case models.PermissionCreateRepo:
		if target.kind == projectType {
			return permission, true
		}

		handleNoRecordedAnswer(w, r, "create-repo on a repository")
	default:
		writeSampleWithMessage(w, permissionNotValidSample, fmt.Sprintf("%s is not a valid permission", permission))
	}

	return "", false
}

// userPermissionAnswer is a user's permission as Bitbucket answers it.
type userPermissionAnswer struct {
	// Links holds the permission's address in the API, which names the user by their account ID.
	Links models.SelfLinks `json:"links"`
	// Permission is the user's permission, "none" for none.
	Permission string `json:"permission"`
	// Type is "repository_user_permission" or "project_user_permission".
	Type string `json:"type"`
	// User is the user.
	User userReference `json:"user"`
}

// groupPermissionAnswer is a group's permission as Bitbucket answers it.
type groupPermissionAnswer struct {
	// Group is the group.
	Group groupAnswer `json:"group"`
	// Links holds the permission's address in the API.
	Links models.SelfLinks `json:"links"`
	// Permission is the group's permission, "none" for none.
	Permission string `json:"permission"`
	// Type is "repository_group_permission" or "project_group_permission".
	Type string `json:"type"`
}

// groupAnswer is a group as Bitbucket embeds it in a permission.
type groupAnswer struct {
	// AccountPrivilege is the group's privilege in the workspace.
	AccountPrivilege string `json:"account_privilege"`
	// DefaultPermission is null: the fake's groups have no default repository permission.
	DefaultPermission *string `json:"default_permission"`
	// EmailForwardingDisabled is the group's email setting.
	EmailForwardingDisabled bool `json:"email_forwarding_disabled"`
	// FullSlug is the workspace's slug, a colon and the group's slug.
	FullSlug string `json:"full_slug"`
	// Links are the group's page and its address in Bitbucket's 1.0 API.
	Links models.GroupLinks `json:"links"`
	// Name is the group's name.
	Name string `json:"name"`
	// Owner is the team account of the group's workspace.
	Owner teamReference `json:"owner"`
	// Slug is the group's slug, its UUID without braces.
	Slug string `json:"slug"`
	// Type is "group".
	Type string `json:"type"`
	// Workspace is the group's workspace.
	Workspace workspaceReference `json:"workspace"`
}

// groupAnswerTo returns group as Bitbucket embeds it in a permission.
func groupAnswerTo(group models.Group) groupAnswer {
	return groupAnswer{
		AccountPrivilege:        group.AccountPrivilege,
		EmailForwardingDisabled: group.EmailForwardingDisabled,
		FullSlug:                group.FullSlug,
		Links:                   group.Links,
		Name:                    group.Name,
		Owner:                   teamReferenceTo(group.Owner),
		Slug:                    group.Slug,
		Type:                    group.Type,
		Workspace:               workspaceReferenceTo(group.Workspace),
	}
}
