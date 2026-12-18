package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"
	"net/url"
	"slices"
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

// membersFilterLimit is the most addresses the members list filters by.
const membersFilterLimit = 90

// NewAccount returns a user's account as Bitbucket embeds one in a workspace's members, with a UUID, an
// account ID, names and an address no other builder call returns. It stores nothing:
// SeedWorkspaceMember makes it a workspace's member in a fake.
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
	account.Email = fmt.Sprintf("user-%d@example.com", id)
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

// handleListMembers lists the workspace's members: the account the fake's credentials belong to, whose
// address is Email, then the ones SeedWorkspaceMember stored, in the order it stored them. A filter,
// q=user.email IN (...), keeps the members with one of its addresses, in any case.
func (s *Server) handleListMembers(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	self := User()
	self.Email = Email
	members := append([]models.Account{self}, s.members[workspace.UUID]...)

	query := r.URL.Query()
	filtered := query.Has("q")
	if filtered {
		emails, status, message := emailFilter(query.Get("q"))
		if status == http.StatusNotImplemented {
			handleNoRecordedAnswer(w, r, message)
			return
		}
		if status != 0 {
			writeError(w, status, message)
			return
		}

		members = slices.DeleteFunc(members, func(account models.Account) bool {
			return !hasAddress(account, emails)
		})
	}

	// Bitbucket adds an address only to a list filtered by it.
	withEmail := filtered && query.Get("fields") == "+values.user.email"
	items := make([]any, 0, len(members))
	for _, account := range members {
		items = append(items, membershipAnswer(account, workspace, withEmail))
	}

	writePage(w, r, items, membersDefaultPage, membersLargestPage)
}

// hasAddress reports whether account has one of emails, in any case; an account without one has none.
func hasAddress(account models.Account, emails []string) bool {
	return account.Email != "" && slices.ContainsFunc(emails, func(email string) bool {
		return strings.EqualFold(email, account.Email)
	})
}

// emailFilter returns the addresses of a members list's filter, user.email IN ("a","b") with \" and \\
// inside the quotes, or the status and message to answer instead: Bitbucket's 400s, and 501 for a
// form the fake has no recorded answer for.
func emailFilter(filter string) ([]string, int, string) {
	if strings.HasPrefix(filter, "user.email=") {
		return nil, http.StatusBadRequest, `Invalid filter query expression: Email filtering expressions only support "IN" and "NOT IN" operations`
	}

	list, opened := strings.CutPrefix(filter, "user.email IN (")
	list, closed := strings.CutSuffix(list, ")")
	if !opened || !closed {
		return nil, http.StatusNotImplemented, fmt.Sprintf("the filter %q", filter)
	}

	// Bitbucket's answers are recorded for the escapes \" and \\ only.
	if strings.Contains(strings.NewReplacer(`\\`, "", `\"`, "").Replace(list), `\`) {
		return nil, http.StatusNotImplemented, fmt.Sprintf("the filter %q", filter)
	}

	var emails []string
	for rest := list; ; {
		email, after, ok := cutQuoted(strings.TrimSpace(rest))
		after = strings.TrimSpace(after)
		if !ok && strings.HasPrefix(after, `"`) {
			return nil, http.StatusNotImplemented, fmt.Sprintf("the filter %q", filter)
		}

		if !ok || (after != "" && !strings.HasPrefix(after, ",")) {
			return nil, http.StatusBadRequest, fmt.Sprintf("Invalid filter query expression: Illegal character in input: '%s)', line: 1, error", after)
		}

		emails = append(emails, email)
		if after == "" {
			break
		}

		rest = after[1:]
	}

	if len(emails) > membersFilterLimit {
		return nil, http.StatusBadRequest, fmt.Sprintf("Invalid filter query expression: Can only filter against a maximum of %d emails", membersFilterLimit)
	}

	return emails, 0, ""
}

// cutQuoted returns the string text starts with, in double quotes with \" and \\ inside, and the text
// after it; ok is false when text starts with no such string.
func cutQuoted(text string) (string, string, bool) {
	rest, found := strings.CutPrefix(text, `"`)
	if !found {
		return "", text, false
	}

	var value strings.Builder
	for i := 0; i < len(rest); i++ {
		if rest[i] == '"' {
			return value.String(), rest[i+1:], true
		}

		// A backslash keeps the double quote or backslash after it.
		if rest[i] == '\\' && i+1 < len(rest) {
			i++
		}

		value.WriteByte(rest[i])
	}

	return "", text, false
}

// membershipAnswer returns an account's membership of a workspace as Bitbucket answers it, the user and
// the workspace in the short forms Bitbucket embeds, and the user's address when withEmail.
func membershipAnswer(account models.Account, workspace models.Workspace, withEmail bool) any {
	user := memberUser{userReference: userReferenceTo(account)}
	if withEmail {
		user.Email = account.Email
	}

	return struct {
		Links     models.SelfLinks   `json:"links"`
		Type      string             `json:"type"`
		User      memberUser         `json:"user"`
		Workspace workspaceReference `json:"workspace"`
	}{
		Links:     models.SelfLinks{Self: models.Link{Href: fmt.Sprintf("%s/members/%s", workspace.Links.Self.Href, url.PathEscape(account.UUID))}},
		Type:      "workspace_membership",
		User:      user,
		Workspace: workspaceReferenceTo(workspace),
	}
}

// memberUser is a member's user as the members list answers it; only a list filtered by the address
// adds it.
type memberUser struct {
	userReference
	// Email is the member's address.
	Email string `json:"email,omitempty"`
}
