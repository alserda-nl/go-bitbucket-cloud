package fakebitbucket

import (
	"fmt"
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
