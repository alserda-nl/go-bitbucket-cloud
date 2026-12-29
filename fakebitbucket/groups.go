package fakebitbucket

import (
	_ "embed"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// GroupOption changes a group NewGroup makes.
type GroupOption func(*models.Group)

// GroupOptionSet holds the options of NewGroup: fakebitbucket.Group.WithName("Developers").
type GroupOptionSet struct{}

// Group is how a test reaches NewGroup's options: NewGroup(fakebitbucket.Group.WithName("Developers")).
//
//nolint:gochecknoglobals // the options' namespace: fakebitbucket.Group.WithName
var Group GroupOptionSet

// NewGroup returns a group as Bitbucket answers one in a workspace administered at admin.atlassian.com,
// its slug a UUID without braces no other builder call returns; its full slug and links follow its
// workspace and slug. It stores nothing: SeedGroup puts it in a fake.
func NewGroup(opts ...GroupOption) models.Group {
	id := nextID()
	group := models.Group{
		AccountPrivilege: "member",
		Name:             fmt.Sprintf("Group %d", id),
		Slug:             strings.Trim(uuidFor(id), "{}"),
		Type:             "group",
	}

	for _, opt := range opts {
		opt(&group)
	}

	workspace := group.Workspace.Slug
	group.FullSlug = fmt.Sprintf("%s:%s", workspace, group.Slug)
	group.Links = models.GroupLinks{
		HTML: models.Link{Href: fmt.Sprintf("https://admin.atlassian.com/o/%s/groups/%s", strings.Trim(uuidFor(nextID()), "{}"), group.Slug)},
		Self: models.Link{Href: fmt.Sprintf("https://api.bitbucket.org/1.0/groups/%s/%s", workspace, group.Slug)},
	}
	group.Owner = ownerOf(group.Workspace, workspace)

	return group
}

// WithWorkspace puts the group in workspace, which also gives it its owner, full slug and links.
func (GroupOptionSet) WithWorkspace(workspace models.Workspace) GroupOption {
	return func(g *models.Group) { g.Workspace = workspace }
}

// WithName sets the group's name.
func (GroupOptionSet) WithName(name string) GroupOption {
	return func(g *models.Group) { g.Name = name }
}

// WithSlug sets the group's slug, and so its full slug and links.
func (GroupOptionSet) WithSlug(slug string) GroupOption {
	return func(g *models.Group) { g.Slug = slug }
}

// WithDefaultPermission sets the permission Bitbucket gives the group on each repository made after it.
func (GroupOptionSet) WithDefaultPermission(permission string) GroupOption {
	return func(g *models.Group) { g.DefaultPermission = permission }
}

// SeedGroup stores a group in its workspace, as if it existed in Bitbucket, and returns it. It panics
// when SeedWorkspace did not store that workspace first.
func (s *Server) SeedGroup(group models.Group) models.Group {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(group.Workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: SeedGroup: SeedWorkspace stored no workspace %s", group.Workspace.Slug))
	}

	s.groups[group.Workspace.UUID] = append(s.groups[group.Workspace.UUID], group)

	return group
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

// The 1.0 group API's answers for what is not there or not allowed.
var (
	// groupReadNotFoundSample is the 400 a group's read answers for a group that is not there.
	//
	//go:embed samples/errors/group-read-not-found.json
	groupReadNotFoundSample []byte
	// groupMembersNotFoundSample is the 404 a members list answers for a group that is not there.
	//
	//go:embed samples/errors/group-members-not-found.json
	groupMembersNotFoundSample []byte
	// groupWriteNotAllowedSample is the 405 a group's delete and a member's removal answer in a
	// workspace administered at admin.atlassian.com.
	//
	//go:embed samples/errors/group-write-not-allowed.json
	groupWriteNotAllowedSample []byte
	// groupWriteNotAllowedTextSample is the 405 in text a create, an update and a member add answer there.
	//
	//go:embed samples/errors/group-write-not-allowed-text.json
	groupWriteNotAllowedTextSample []byte
)

// groupNameShape is a name the fake makes a slug from: Bitbucket's slug for one with other characters
// is not recorded.
var groupNameShape = regexp.MustCompile(`^[a-z0-9-]+$`)

// unrecordedGroupName is the case of a name outside groupNameShape, which the fake has no answer for.
const unrecordedGroupName = "a group name with characters other than lowercase letters, digits and dashes"

// groupState is what the 1.0 group API keeps of a group besides its 2.0 form.
type groupState struct {
	// members are the group's members, the first added first.
	members []models.Account
	// forwardingSet is false while a group the 1.0 API made was never updated: its email forwarding
	// setting reads null.
	forwardingSet bool
}

// groupForm is one of the ways a group is answered.
type groupForm int

// How a group is answered: a create's and an update's answer give the owner's is_active and is_staff,
// and they and the list give the members.
const (
	groupRead groupForm = iota
	groupListed
	groupWritten
)

// groupV1Answer is a group as the 1.0 API answers it, Members nil where the answer leaves them out.
type groupV1Answer struct {
	// AutoAdd is true for a group with a default permission.
	AutoAdd bool `json:"auto_add"`
	// EmailForwardingDisabled is the group's email setting, nil until a group the 1.0 create made is
	// updated.
	EmailForwardingDisabled *bool `json:"email_forwarding_disabled"`
	// Members are the group's members, nil in a read, which leaves them out.
	Members *[]models.AccountV1 `json:"members,omitempty"`
	// Name is the group's name.
	Name string `json:"name"`
	// Owner is a groupV1Owner, or in a create's and an update's answer a writtenGroupV1Owner.
	Owner any `json:"owner"`
	// Permission is the group's default repository permission, nil for none.
	Permission *string `json:"permission"`
	// Slug is the group's slug.
	Slug string `json:"slug"`
}

// groupV1Owner is a group's owner, its workspace as a team, as the list and a read answer it.
type groupV1Owner struct {
	// AccountID is always null: a team has no Atlassian account ID.
	AccountID *string `json:"account_id"`
	// Avatar is the address of the team's picture.
	Avatar string `json:"avatar"`
	// DisplayName is the team's name.
	DisplayName string `json:"display_name"`
	// IsTeam is always true.
	IsTeam bool `json:"is_team"`
	// Nickname is the team's name as an account.
	Nickname string `json:"nickname"`
	// ResourceURI is the team's path in the 1.0 API, ownerResourcePath or accountResourcePath.
	ResourceURI string `json:"resource_uri"`
	// UUID is the team's UUID in braces.
	UUID string `json:"uuid"`
}

// writtenGroupV1Owner is the owner as a create's and an update's answer give it.
type writtenGroupV1Owner struct {
	groupV1Owner

	// IsActive is always true.
	IsActive bool `json:"is_active"`
	// IsStaff is always false.
	IsStaff bool `json:"is_staff"`
}

// AdministerAtAtlassian makes a workspace one administered at admin.atlassian.com, where Bitbucket's 1.0
// group API answers every write with 405 and its reads as before. It panics when SeedWorkspace did not
// store that workspace first.
func (s *Server) AdministerAtAtlassian(workspace models.Workspace) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: AdministerAtAtlassian: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	s.readOnlyGroups[workspace.UUID] = true
}

// groupV1Routes returns the routes of Bitbucket's 1.0 group API: a workspace's groups and their members.
func (s *Server) groupV1Routes() map[string]http.HandlerFunc {
	const (
		groups  = "/1.0/groups/{workspace}"
		group   = groups + "/{group_slug}"
		members = group + "/members"
		member  = members + "/{member}"
	)

	return map[string]http.HandlerFunc{
		"GET " + groups:      s.workspaceRoute(s.handleListGroups),
		"POST " + groups:     s.workspaceRoute(s.handleCreateGroup),
		"GET " + group:       s.workspaceRoute(s.handleGetGroup),
		"PUT " + group:       s.workspaceRoute(s.handleUpdateGroup),
		"PUT " + group + "/": s.workspaceRoute(s.handleUpdateGroupWithSlash),
		"DELETE " + group:    s.workspaceRoute(s.handleDeleteGroup),
		"GET " + members:     s.workspaceRoute(s.handleListGroupMembers),
		"PUT " + member:      s.workspaceRoute(s.handleAddGroupMember),
		"DELETE " + member:   s.workspaceRoute(s.handleRemoveGroupMember),
	}
}

// handleListGroups answers every group of the workspace with its members, in one list.
func (s *Server) handleListGroups(w http.ResponseWriter, _ *http.Request, workspace models.Workspace) {
	answers := make([]groupV1Answer, 0, len(s.groups[workspace.UUID]))
	for _, group := range s.groups[workspace.UUID] {
		answers = append(answers, s.answerGroupV1(group, groupListed))
	}

	writeJSON(w, http.StatusOK, answers)
}

// handleCreateGroup makes a group from the name a form sends, its slug the name, as Bitbucket answers a
// lowercase name. A JSON body answers 400 as one without a name does: Bitbucket reads a form only.
func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	if s.readOnlyGroups[workspace.UUID] {
		writeSample(w, groupWriteNotAllowedTextSample)
		return
	}

	name := ""
	if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType == "application/x-www-form-urlencoded" && r.ParseForm() == nil {
		name = r.PostForm.Get("name")
	}

	switch {
	case name == "":
		writeJSON(w, http.StatusBadRequest, map[string][]groupComplaint{"name": complainAbout("required", "This field is required.")})
		return
	case !groupNameShape.MatchString(name):
		handleNoRecordedAnswer(w, r, unrecordedGroupName)
		return
	case slices.ContainsFunc(s.groups[workspace.UUID], func(group models.Group) bool { return group.Name == name }):
		writeJSON(w, http.StatusBadRequest, map[string][]groupComplaint{"name": complainAbout("", "A group with that name already exists.")})
		return
	case s.groupIndex(workspace.UUID, name) >= 0:
		handleNoRecordedAnswer(w, r, "a group name that is another group's slug")
		return
	}

	group := NewGroup(Group.WithWorkspace(workspace), Group.WithName(name), Group.WithSlug(name))
	s.groups[workspace.UUID] = append(s.groups[workspace.UUID], group)
	s.statesOf(workspace.UUID)[group.Slug] = &groupState{}

	writeJSON(w, http.StatusOK, s.answerGroupV1(group, groupWritten))
}

// handleGetGroup answers a group without its members, or Bitbucket's 400 for a group that is not there.
func (s *Server) handleGetGroup(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	index := s.groupIndex(workspace.UUID, r.PathValue("group_slug"))
	if index < 0 {
		writeSample(w, groupReadNotFoundSample)
		return
	}

	writeJSON(w, http.StatusOK, s.answerGroupV1(s.groups[workspace.UUID][index], groupRead))
}

// handleUpdateGroup replaces a group's name, and so its slug, and its email forwarding setting, which a
// body without it sets to false. Bitbucket refuses a permission and auto_add true.
func (s *Server) handleUpdateGroup(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	if s.readOnlyGroups[workspace.UUID] {
		writeSample(w, groupWriteNotAllowedTextSample)
		return
	}

	index := s.groupIndex(workspace.UUID, r.PathValue("group_slug"))
	if index < 0 {
		writeText(w, http.StatusNotFound, "Not found")
		return
	}

	body, ok := decodeBody[groupV1Update](w, r, "group")
	if !ok {
		return
	}

	refusals := body.refusals()
	group := &s.groups[workspace.UUID][index]
	switch {
	case body.Permission != nil && *body.Permission == "":
		handleNoRecordedAnswer(w, r, "a group's update with an empty permission")
		return
	case len(refusals) > 0:
		writeJSON(w, http.StatusBadRequest, refusals)
		return
	case body.Name == "":
		handleNoRecordedAnswer(w, r, "a group's update without a name")
		return
	case body.Name != group.Name && !groupNameShape.MatchString(body.Name):
		handleNoRecordedAnswer(w, r, unrecordedGroupName)
		return
	case body.Name != group.Name && s.groupNamed(workspace.UUID, body.Name):
		handleNoRecordedAnswer(w, r, "a group's new name that a group of the workspace has as its name or slug")
		return
	}

	if body.Name != group.Name {
		s.renameGroup(group, body.Name)
	}

	group.EmailForwardingDisabled = body.EmailForwardingDisabled
	s.stateOf(*group).forwardingSet = true

	writeJSON(w, http.StatusOK, s.answerGroupV1(*group, groupWritten))
}

// renameGroup gives a group a new name, and the slug and addresses made from it; the group keeps
// everything else, its 1.0 state too. The lock is held.
func (s *Server) renameGroup(group *models.Group, name string) {
	state := s.stateOf(*group)
	renamed := NewGroup(Group.WithWorkspace(group.Workspace), Group.WithSlug(name))

	states := s.statesOf(group.Workspace.UUID)
	delete(states, group.Slug)
	group.Name = name
	group.Slug = renamed.Slug
	group.FullSlug = renamed.FullSlug
	group.Links = renamed.Links
	states[group.Slug] = state
}

// groupV1Update is the body of a group's update.
type groupV1Update struct {
	// Name is the group's name, new or as it is.
	Name string `json:"name"`
	// Permission is a permission the body sends, which Bitbucket refuses; nil when it sends none.
	Permission *string `json:"permission"`
	// AutoAdd is the body's auto_add, which Bitbucket refuses as true.
	AutoAdd bool `json:"auto_add"`
	// EmailForwardingDisabled is the body's email setting; one the body leaves out is false.
	EmailForwardingDisabled bool `json:"email_forwarding_disabled"`
}

// refusals returns Bitbucket's complaints about the settings it no longer takes, a permission and
// auto_add true, under the field names its 400 gives them: privilege and __all__, both in one answer.
func (u groupV1Update) refusals() map[string][]groupComplaint {
	refusals := map[string][]groupComplaint{}
	if u.Permission != nil {
		refusals["privilege"] = complainAbout("", "Auto-add is no longer supported")
	}
	if u.AutoAdd {
		refusals["__all__"] = complainAbout("", "A group must have a valid privilege if auto_add is set to true.")
	}

	return refusals
}

// handleUpdateGroupWithSlash answers an update whose path ends in a slash, which Bitbucket takes too.
func (s *Server) handleUpdateGroupWithSlash(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	// The route's pattern matches every longer path too, which has no route.
	if r.URL.Path != fmt.Sprintf("/1.0/groups/%s/%s/", r.PathValue("workspace"), r.PathValue("group_slug")) {
		handleNoRoute(w, r)
		return
	}

	s.handleUpdateGroup(w, r, workspace)
}

// handleDeleteGroup deletes a group, also one with members.
func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	if s.readOnlyGroups[workspace.UUID] {
		writeSample(w, groupWriteNotAllowedSample)
		return
	}

	index := s.groupIndex(workspace.UUID, r.PathValue("group_slug"))
	if index < 0 {
		writeError(w, http.StatusNotFound, "No Group matches the given query.")
		return
	}

	delete(s.statesOf(workspace.UUID), s.groups[workspace.UUID][index].Slug)
	s.groups[workspace.UUID] = slices.Delete(s.groups[workspace.UUID], index, index+1)

	w.WriteHeader(http.StatusNoContent)
}

// handleListGroupMembers answers a group's members in one list.
func (s *Server) handleListGroupMembers(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	index := s.groupIndex(workspace.UUID, r.PathValue("group_slug"))
	if index < 0 {
		writeSample(w, groupMembersNotFoundSample)
		return
	}

	writeJSON(w, http.StatusOK, membersV1(s.stateOf(s.groups[workspace.UUID][index]).members))
}

// handleAddGroupMember adds a member of the workspace by its UUID in braces or its account ID. Bitbucket
// answers 404 to the UUID without braces and 409 to an account in the group already.
func (s *Server) handleAddGroupMember(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	if s.readOnlyGroups[workspace.UUID] {
		writeSample(w, groupWriteNotAllowedTextSample)
		return
	}

	index := s.groupIndex(workspace.UUID, r.PathValue("group_slug"))
	if index < 0 {
		writeText(w, http.StatusNotFound, "Not found")
		return
	}

	account, found := s.workspaceMember(workspace, r.PathValue("member"))
	if !found {
		// Bitbucket answers a member's UUID without braces with 404.
		if _, known := s.workspaceMember(workspace, fmt.Sprintf("{%s}", r.PathValue("member"))); known {
			writeText(w, http.StatusNotFound, "Not found")
			return
		}

		handleNoRecordedAnswer(w, r, "an account that is no member of the workspace")
		return
	}

	state := s.stateOf(s.groups[workspace.UUID][index])
	if slices.ContainsFunc(state.members, func(member models.Account) bool { return member.UUID == account.UUID }) {
		writeText(w, http.StatusConflict, "Conflict")
		return
	}

	state.members = append(state.members, account)

	writeJSON(w, http.StatusOK, accountV1(account))
}

// handleRemoveGroupMember removes an account by its UUID in braces or its account ID, and answers 204
// for an account that is no member too.
func (s *Server) handleRemoveGroupMember(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	if s.readOnlyGroups[workspace.UUID] {
		writeSample(w, groupWriteNotAllowedSample)
		return
	}

	index := s.groupIndex(workspace.UUID, r.PathValue("group_slug"))
	if index < 0 {
		writeError(w, http.StatusNotFound, "No Group matches the given query.")
		return
	}

	member := r.PathValue("member")
	state := s.stateOf(s.groups[workspace.UUID][index])
	state.members = slices.DeleteFunc(state.members, func(account models.Account) bool {
		return strings.EqualFold(account.UUID, member) || account.AccountID == member
	})

	w.WriteHeader(http.StatusNoContent)
}

// groupIndex returns the index of the workspace's group with slug in s.groups, or -1. The lock is held.
func (s *Server) groupIndex(workspaceUUID models.UUID, slug string) int {
	return slices.IndexFunc(s.groups[workspaceUUID], func(group models.Group) bool { return group.Slug == slug })
}

// groupNamed reports whether a group of the workspace has name as its name or slug. The lock is held.
func (s *Server) groupNamed(workspaceUUID models.UUID, name string) bool {
	return slices.ContainsFunc(s.groups[workspaceUUID], func(group models.Group) bool {
		return group.Name == name || group.Slug == name
	})
}

// statesOf returns the 1.0 states of a workspace's groups by their slugs, making the map on first use.
// The lock is held.
func (s *Server) statesOf(workspaceUUID models.UUID) map[string]*groupState {
	if s.groupStates[workspaceUUID] == nil {
		s.groupStates[workspaceUUID] = map[string]*groupState{}
	}

	return s.groupStates[workspaceUUID]
}

// stateOf returns a group's 1.0 state. A group SeedGroup stored gets one on first use with its email
// forwarding setting set, true or false as a workspace's existing groups answer it; only a group the
// 1.0 create made answers null until its first update. The lock is held.
func (s *Server) stateOf(group models.Group) *groupState {
	states := s.statesOf(group.Workspace.UUID)
	if states[group.Slug] == nil {
		states[group.Slug] = &groupState{forwardingSet: true}
	}

	return states[group.Slug]
}

// workspaceMember returns the member of the workspace a path names by its UUID in braces, in any case,
// or its account ID: the fake's login account or a member SeedWorkspaceMember stored. The lock is held.
func (s *Server) workspaceMember(workspace models.Workspace, identifier string) (models.Account, bool) {
	account, found := s.accountFor(identifier)

	return account, found && s.isMember(workspace.UUID, account)
}

// answerGroupV1 returns a group as the 1.0 API answers it in form. The lock is held.
func (s *Server) answerGroupV1(group models.Group, form groupForm) groupV1Answer {
	state := s.stateOf(group)
	answer := groupV1Answer{
		AutoAdd:    group.DefaultPermission != "",
		Name:       group.Name,
		Permission: defaultPermissionOf(group),
		Slug:       group.Slug,
	}
	if state.forwardingSet {
		answer.EmailForwardingDisabled = &group.EmailForwardingDisabled
	}

	owner := groupV1Owner{
		Avatar:      group.Owner.Links.Avatar.Href,
		DisplayName: group.Owner.DisplayName,
		IsTeam:      true,
		Nickname:    group.Owner.Username,
		ResourceURI: fmt.Sprintf(ownerResourcePath, url.PathEscape(group.Owner.UUID)),
		UUID:        group.Owner.UUID,
	}
	answer.Owner = owner
	if form == groupWritten {
		owner.ResourceURI = fmt.Sprintf(accountResourcePath, url.PathEscape(group.Owner.UUID))
		answer.Owner = writtenGroupV1Owner{groupV1Owner: owner, IsActive: true}
	}

	if form != groupRead {
		members := membersV1(state.members)
		answer.Members = &members
	}

	return answer
}

// defaultPermissionOf returns the group's default repository permission as Bitbucket answers it, nil for
// none.
func defaultPermissionOf(group models.Group) *string {
	if group.DefaultPermission == "" {
		return nil
	}

	return &group.DefaultPermission
}

// membersV1 returns accounts as the 1.0 API answers a group's members: a list, empty for none.
func membersV1(accounts []models.Account) []models.AccountV1 {
	members := make([]models.AccountV1, 0, len(accounts))
	for _, account := range accounts {
		members = append(members, accountV1(account))
	}

	return members
}

// accountV1 returns an account as the 1.0 API answers a group's member.
func accountV1(account models.Account) models.AccountV1 {
	return models.AccountV1{
		AccountID:   account.AccountID,
		Avatar:      account.Links.Avatar.Href,
		DisplayName: account.DisplayName,
		IsActive:    true,
		Nickname:    account.Nickname,
		ResourceURI: fmt.Sprintf(accountResourcePath, url.PathEscape(account.UUID)),
		UUID:        account.UUID,
	}
}

// The paths the 1.0 API names an account by: a group's owner in a read or a list by the first, a member
// and the owner in a create's or an update's answer by the second.
const (
	ownerResourcePath   = "/1.0/users/%s"
	accountResourcePath = "/api/1.0/users/%s"
)

// groupComplaint is how the 1.0 group API refuses a field in a 400:
// {"name": [{"code": "", "message": "..."}]}.
type groupComplaint struct {
	// Code is the complaint's code, such as "required", or empty.
	Code string `json:"code"`
	// Message is the complaint in Bitbucket's words.
	Message string `json:"message"`
}

// complainAbout returns the one complaint the 1.0 group API answers about a field.
func complainAbout(code, message string) []groupComplaint {
	return []groupComplaint{{Code: code, Message: message}}
}

// writeText answers status with text in text/plain, as the 1.0 API answers some errors; the text is the
// fake's own.
func writeText(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, text)
}
