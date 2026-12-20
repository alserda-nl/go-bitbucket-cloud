package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"
	"net/url"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// Bitbucket's answers for the account a credential belongs to, for a user's lookup, and for a lookup
// of an identifier no user has.
var (
	//go:embed samples/user.json
	userSample []byte
	//go:embed samples/user-lookup.json
	userLookupSample []byte
	//go:embed samples/errors/user-not-found.json
	userNotFoundSample []byte
)

// The address list's page sizes: ten by default, and Bitbucket refuses 101 with 400.
const (
	emailsDefaultPage = 10
	emailsLargestPage = 100
)

// SeedEmail adds an address to the account the fake's credentials belong to, listed after Email, its
// primary and confirmed address, and returns it as the address list answers it.
func (s *Server) SeedEmail(email models.Email) models.Email {
	s.mu.Lock()
	defer s.mu.Unlock()

	email = emailAnswer(email)
	s.emails = append(s.emails, email)

	return email
}

// userRoutes returns the routes of the Users group. Bitbucket's answers to them without a credential
// were not recorded, so such a request answers 501.
func (s *Server) userRoutes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /2.0/user":                  withCredential("the credential's own account", handleGetCurrentUser),
		"GET /2.0/user/emails":           withCredential("the credential's own addresses", s.handleListEmails),
		"GET /2.0/users/{selected_user}": withCredential("a user", s.handleGetUser),
	}
}

// withCredential serves a route whose answer to a request without a credential was not recorded:
// such a request answers 501, naming the route's object by what.
func withCredential(what string, handle http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if credentialOf(r) == CredentialNone {
			handleNoRecordedAnswer(w, r, fmt.Sprintf("%s asked for without a credential", what))
			return
		}

		handle(w, r)
	}
}

// handleGetCurrentUser answers the account the fake's credentials belong to, with the username only
// this read answers.
func handleGetCurrentUser(w http.ResponseWriter, _ *http.Request) {
	var user models.User
	decodeSample(userSample, &user)

	writeJSON(w, http.StatusOK, userAnswer(user, User()))
}

// handleListEmails answers the addresses of the fake's account in pages: Email first, then the ones
// SeedEmail added, in the order it added them.
func (s *Server) handleListEmails(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	primary := emailAnswer(models.Email{
		Email:       Email,
		IsConfirmed: true,
		IsPrimary:   true,
	})
	writePage(w, r, anys(append([]models.Email{primary}, s.emails...)), emailsDefaultPage, emailsLargestPage)
}

// handleGetUser answers the user the path names by their UUID in braces or their account ID, the
// fake's account or a member SeedWorkspaceMember stored, without a username, as Bitbucket's lookup
// answers. Any other identifier answers 404 with the identifier as its message.
func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	identifier := r.PathValue("selected_user")
	account, found := s.accountFor(identifier)
	if !found {
		writeSampleWithMessage(w, userNotFoundSample, identifier)
		return
	}

	var user models.User
	decodeSample(userLookupSample, &user)

	writeJSON(w, http.StatusOK, userAnswer(user, account))
}

// userAnswer returns answer, one of Bitbucket's answers for a user, with account's identity and links.
func userAnswer(answer models.User, account models.Account) models.User {
	escaped := url.PathEscape(account.UUID)

	answer.AccountID = account.AccountID
	answer.DisplayName = account.DisplayName
	answer.Nickname = account.Nickname
	answer.UUID = account.UUID
	answer.Links = models.UserLinks{
		Avatar: account.Links.Avatar,
		// Bitbucket writes this link's UUID with its braces as they are.
		Hooks:        models.Link{Href: fmt.Sprintf("%s/workspaces/%s/hooks", apiAddress, account.UUID)},
		HTML:         models.Link{Href: fmt.Sprintf("%s/%s/", webAddress, escaped)},
		Repositories: models.Link{Href: fmt.Sprintf("%s/repositories/%s", apiAddress, escaped)},
		Self:         models.Link{Href: fmt.Sprintf("%s/users/%s", apiAddress, escaped)},
		Snippets:     models.Link{Href: fmt.Sprintf("%s/snippets/%s", apiAddress, escaped)},
	}

	return answer
}

// emailAnswer returns an address as the address list answers it, with its type and its link.
func emailAnswer(email models.Email) models.Email {
	email.Links = models.SelfLinks{Self: models.Link{Href: fmt.Sprintf("%s/user/emails/%s", apiAddress, url.PathEscape(email.Email))}}
	email.Type = "email"

	return email
}
