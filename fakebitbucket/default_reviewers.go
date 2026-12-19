package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// Bitbucket's refusals of a repository's default reviewer calls.
var (
	//go:embed samples/errors/default-reviewer-not-found.json
	defaultReviewerNotFoundSample []byte
	//go:embed samples/errors/default-reviewer-without-access.json
	defaultReviewerWithoutAccessSample []byte
	//go:embed samples/errors/default-reviewer-no-user.json
	defaultReviewerNoUserSample []byte
	//go:embed samples/errors/default-reviewer-team.json
	defaultReviewerTeamSample []byte
)

// Bitbucket's refusals of a project's default reviewer calls.
var (
	//go:embed samples/errors/project-default-reviewer-not-found.json
	projectDefaultReviewerNotFoundSample []byte
	//go:embed samples/errors/project-default-reviewer-not-a-member.json
	projectDefaultReviewerNotAMemberSample []byte
	//go:embed samples/errors/project-default-reviewer-no-user.json
	projectDefaultReviewerNoUserSample []byte
)

// The page sizes of the default reviewer lists: Bitbucket refuses a page size of 101 with 400.
const (
	defaultReviewersDefaultPage = 10
	defaultReviewersLargestPage = 100
)

// GrantRepositoryAccess lets a member of a repository's workspace read the repository, as a permission
// in Bitbucket does; the fake's login account reads every repository already. It panics when
// SeedRepository did not store the repository or the account is not a member of its workspace.
func (s *Server) GrantRepositoryAccess(repository models.Repository, account models.Account) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("GrantRepositoryAccess", repository)
	if !s.isMember(repository.Workspace.UUID, account) {
		panic(fmt.Sprintf("fakebitbucket: GrantRepositoryAccess: %s is not a member of %s", account.DisplayName, repository.Workspace.Slug))
	}

	if !stored.canRead(account) {
		stored.readers = append(stored.readers, account.UUID)
	}
}

// RevokeRepositoryAccess takes back what GrantRepositoryAccess gave. A default reviewer who loses it
// stays one, but the repository's list leaves them out until the access returns, as Bitbucket does.
func (s *Server) RevokeRepositoryAccess(repository models.Repository, account models.Account) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("RevokeRepositoryAccess", repository)
	stored.readers = slices.DeleteFunc(stored.readers, func(reader models.UUID) bool {
		return strings.EqualFold(reader, account.UUID)
	})
}

// canRead reports whether account reads the repository: the fake's login account, or a member
// GrantRepositoryAccess let in.
func (stored *storedRepository) canRead(account models.Account) bool {
	return account.UUID == User().UUID || slices.ContainsFunc(stored.readers, func(reader models.UUID) bool {
		return strings.EqualFold(reader, account.UUID)
	})
}

// isMember reports whether account is a member of the workspace with workspaceUUID; the fake's login
// account is a member of every workspace. The lock is held.
func (s *Server) isMember(workspaceUUID models.UUID, account models.Account) bool {
	return account.UUID == User().UUID || slices.ContainsFunc(s.members[workspaceUUID], func(member models.Account) bool {
		return strings.EqualFold(member.UUID, account.UUID)
	})
}

// accountFor returns the account a path names by its UUID in braces, in any case, or its account ID:
// the fake's login account or a member SeedWorkspaceMember stored. The lock is held.
func (s *Server) accountFor(user string) (models.Account, bool) {
	if self := User(); strings.EqualFold(self.UUID, user) || self.AccountID == user {
		return self, true
	}

	for _, members := range s.members {
		for _, member := range members {
			if strings.EqualFold(member.UUID, user) || member.AccountID == user {
				return member, true
			}
		}
	}

	return models.Account{}, false
}

// isWorkspace reports whether uuid, in braces in any case, is a stored workspace's. The lock is held.
func (s *Server) isWorkspace(uuid string) bool {
	for _, workspace := range s.workspaces {
		if strings.EqualFold(workspace.UUID, uuid) {
			return true
		}
	}

	return false
}

// indexOfReviewer returns where reviewers holds account, or -1.
func indexOfReviewer(reviewers []models.Account, account models.Account) int {
	return slices.IndexFunc(reviewers, func(reviewer models.Account) bool {
		return reviewer.UUID == account.UUID
	})
}

// handleListDefaultReviewers lists a repository's default reviewers who can read it, as Bitbucket leaves
// out one who cannot while it keeps them; the answer has a size only while the repository has none.
func (s *Server) handleListDefaultReviewers(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	items := []any{}
	for _, reviewer := range repository.defaultReviewers {
		if repository.canRead(reviewer) {
			items = append(items, userReferenceTo(reviewer))
		}
	}

	var left []string
	if len(repository.defaultReviewers) > 0 {
		left = append(left, "size")
	}

	writePage(w, r, items, defaultReviewersDefaultPage, defaultReviewersLargestPage, left...)
}

// handleDefaultReviewer reads, adds or removes the repository's default reviewer the path names, and
// answers as Bitbucket does: a read answers one the list leaves out too, and a remove of a user who is
// not a reviewer succeeds.
func (s *Server) handleDefaultReviewer(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	user := r.PathValue("target_username")
	account, known := s.accountFor(user)
	index := -1
	if known {
		index = indexOfReviewer(repository.defaultReviewers, account)
	}

	switch r.Method {
	case http.MethodGet:
		if index < 0 {
			writeSample(w, defaultReviewerNotFoundSample)
			return
		}

		writeJSON(w, http.StatusOK, userReferenceTo(account))
	case http.MethodPut:
		s.addDefaultReviewer(w, repository, user, account, known)
	default:
		if !known {
			writeSampleWithMessage(w, defaultReviewerNoUserSample, fmt.Sprintf("No user with username %s.", user))
			return
		}

		if index >= 0 {
			repository.defaultReviewers = slices.Delete(repository.defaultReviewers, index, index+1)
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// addDefaultReviewer makes account, which the path names as user, the repository's default reviewer
// once, or answers Bitbucket's refusal of a workspace, an unknown account or one who cannot read it.
func (s *Server) addDefaultReviewer(w http.ResponseWriter, repository *storedRepository, user string, account models.Account, known bool) {
	switch {
	case s.isWorkspace(user):
		writeSample(w, defaultReviewerTeamSample)
	case !known:
		writeSampleWithMessage(w, defaultReviewerNoUserSample, fmt.Sprintf("No user with username %s.", user))
	case !repository.canRead(account):
		message := fmt.Sprintf("%s cannot be added as a default reviewer because they do not have access to this repository", account.DisplayName)
		writeSampleWithMessage(w, defaultReviewerWithoutAccessSample, message)
	default:
		if indexOfReviewer(repository.defaultReviewers, account) < 0 {
			repository.defaultReviewers = append(repository.defaultReviewers, account)
		}

		writeJSON(w, http.StatusOK, userReferenceTo(account))
	}
}

// handleListProjectDefaultReviewers lists a project's default reviewers, each in an entry with the user,
// as Bitbucket does; the answer always has a size.
func (s *Server) handleListProjectDefaultReviewers(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	project, found := s.projects[workspace.UUID][r.PathValue("project_key")]
	if !found {
		writeSample(w, projectNotFoundSample)
		return
	}

	items := make([]any, 0, len(project.defaultReviewers))
	for _, reviewer := range project.defaultReviewers {
		items = append(items, projectDefaultReviewerAnswer(reviewer))
	}

	writePage(w, r, items, defaultReviewersDefaultPage, defaultReviewersLargestPage)
}

// handleProjectDefaultReviewer reads, adds or removes the project's default reviewer the path names, and
// answers as Bitbucket does: a member without any access is taken, and a read or a remove of a user who
// is not a reviewer is refused with 400.
func (s *Server) handleProjectDefaultReviewer(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	project, found := s.projects[workspace.UUID][r.PathValue("project_key")]
	if !found {
		writeSample(w, projectNotFoundSample)
		return
	}

	user := r.PathValue("selected_user")
	account, known := s.accountFor(user)
	if !known {
		writeSampleWithMessage(w, projectDefaultReviewerNoUserSample, fmt.Sprintf("No user with identifier %s.", user))
		return
	}

	index := indexOfReviewer(project.defaultReviewers, account)
	switch {
	case r.Method == http.MethodPut && !s.isMember(workspace.UUID, account):
		writeSample(w, projectDefaultReviewerNotAMemberSample)
	case r.Method == http.MethodPut:
		if index < 0 {
			project.defaultReviewers = append(project.defaultReviewers, account)
		}

		writeJSON(w, http.StatusOK, userReferenceTo(account))
	case index < 0:
		writeSample(w, projectDefaultReviewerNotFoundSample)
	case r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, userReferenceTo(account))
	default:
		project.defaultReviewers = slices.Delete(project.defaultReviewers, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	}
}

// projectDefaultReviewerAnswer returns a project's default reviewer as its list's entry.
func projectDefaultReviewerAnswer(account models.Account) any {
	return struct {
		ReviewerType string        `json:"reviewer_type"`
		Type         string        `json:"type"`
		User         userReference `json:"user"`
	}{
		ReviewerType: projectType,
		Type:         "default_reviewer",
		User:         userReferenceTo(account),
	}
}
