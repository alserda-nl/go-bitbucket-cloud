package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// workspaceMembersSample is Bitbucket's answer for a workspace's members, whose user NewAccount starts
// from.
//
//go:embed samples/workspace-members.json
var workspaceMembersSample []byte

// The page sizes of a workspace's members list.
const (
	// membersDefaultPage is the list's page size when none is asked.
	membersDefaultPage = 50
	// membersLargestPage is the largest page size the list takes.
	membersLargestPage = 100
)

// NewAccount returns a user's account as Bitbucket embeds one in a workspace's members, with a UUID, an
// account ID and names no other builder call returns. It stores nothing: SeedWorkspaceMember makes it
// a workspace's member in a fake.
func NewAccount() models.Account {
	var page struct {
		Values []models.WorkspaceMembership `json:"values"`
	}
	decodeSample(workspaceMembersSample, &page)
	account := page.Values[0].User

	id := nextID()
	account.UUID = uuidFor(id)
	account.AccountID = fmt.Sprintf("557058:%s", strings.Trim(account.UUID, "{}"))
	account.DisplayName = fmt.Sprintf("User %d", id)
	account.Nickname = fmt.Sprintf("user-%d", id)
	account.Links.HTML = models.Link{Href: fmt.Sprintf("%s/%s/", webAddress, url.PathEscape(account.UUID))}
	account.Links.Self = models.Link{Href: fmt.Sprintf("%s/users/%s", apiAddress, url.PathEscape(account.UUID))}

	return account
}

// SeedWorkspaceMember makes an account a member of a workspace, as if it was invited in Bitbucket, and
// returns it; User() is a member of every workspace already. It panics when SeedWorkspace did not
// store that workspace first.
func (s *Server) SeedWorkspaceMember(workspace models.Workspace, account models.Account) models.Account {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.workspaces[strings.ToLower(workspace.Slug)]; !found {
		panic(fmt.Sprintf("fakebitbucket: SeedWorkspaceMember: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	s.members[workspace.UUID] = append(s.members[workspace.UUID], account)

	return account
}

// handleListMembers lists the workspace's members: the account the fake's credentials belong to,
// then the ones SeedWorkspaceMember stored, in the order it stored them.
func (s *Server) handleListMembers(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	members := append([]models.Account{User()}, s.members[workspace.UUID]...)

	items := make([]any, 0, len(members))
	for _, account := range members {
		items = append(items, membershipAnswer(account, workspace))
	}

	writePage(w, r, items, membersDefaultPage, membersLargestPage)
}

// membershipAnswer returns an account's membership of a workspace as Bitbucket answers it, the user and
// the workspace in the short forms Bitbucket embeds.
func membershipAnswer(account models.Account, workspace models.Workspace) any {
	return struct {
		Links     models.SelfLinks   `json:"links"`
		Type      string             `json:"type"`
		User      userReference      `json:"user"`
		Workspace workspaceReference `json:"workspace"`
	}{
		Links:     models.SelfLinks{Self: models.Link{Href: fmt.Sprintf("%s/members/%s", workspace.Links.Self.Href, url.PathEscape(account.UUID))}},
		Type:      "workspace_membership",
		User:      userReferenceTo(account),
		Workspace: workspaceReferenceTo(workspace),
	}
}
