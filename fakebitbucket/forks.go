package fakebitbucket

import (
	"cmp"
	_ "embed"
	"maps"
	"net/http"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The error answers of a repository's fork.
var (
	//go:embed samples/errors/fork-name-taken.json
	forkNameTakenSample []byte
	//go:embed samples/errors/fork-slug-taken.json
	forkSlugTakenSample []byte
	//go:embed samples/errors/fork-public-in-private-project.json
	forkPublicInPrivateProjectSample []byte
	//go:embed samples/errors/fork-not-allowed.json
	forkNotAllowedSample []byte
	//go:embed samples/errors/repository-not-available.json
	repositoryNotAvailableSample []byte
)

// DelayNewForks makes every fork made from now on answer Bitbucket's 403 "Repository currently not
// available." to its first reads and updates, as many as requests, as a new fork can for a few seconds.
func (s *Server) DelayNewForks(requests int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.newForkDelay = requests
}

// handleForkRepository forks the repository the path names and answers 201 with the fork, which takes
// its parent's properties, commits and branches but follows neither of its project's settings. It
// refuses a parent that forbids forks, a public fork in a private project and a name the workspace has.
func (s *Server) handleForkRepository(w http.ResponseWriter, r *http.Request, parent *storedRepository) {
	body, ok := decodeBody[models.ForkRequest](w, r, "fork")
	if !ok {
		return
	}

	workspace, project, ok := s.forkTarget(w, r, parent, body)
	if !ok {
		return
	}

	name := cmp.Or(body.Name, parent.repository.Name)
	switch {
	case parent.repository.ForkPolicy == models.ForkPolicyNoForks:
		writeSample(w, forkNotAllowedSample)
		return
	case !body.IsPrivate && parent.repository.ForkPolicy == models.ForkPolicyNoPublicForks:
		handleNoRecordedAnswer(w, r, "a public fork of a repository without public forks")
		return
	case !body.IsPrivate && project.project.IsPrivate:
		writeSample(w, forkPublicInPrivateProjectSample)
		return
	case body.Name == "" && s.nameTaken(workspace, name):
		writeSample(w, forkSlugTakenSample)
		return
	case s.nameTaken(workspace, name):
		writeSample(w, forkNameTakenSample)
		return
	}

	fork := forkOf(parent.repository, workspace, project.project, name, body.IsPrivate)
	s.storeRepository(fork)

	stored := s.repositories[workspace.UUID][fork.Slug]
	stored.parent = parent
	stored.commits = maps.Clone(parent.commits)
	stored.branches = maps.Clone(parent.branches)
	stored.permissions.grantUser(User().UUID, models.PermissionAdmin)
	stored.unavailableRequests = s.newForkDelay

	writeJSON(w, http.StatusCreated, repositoryAnswer(stored, workspace))
}

// forkTarget returns the workspace and the project a fork goes to: those the body names, or else the
// parent's workspace and its oldest project. For one the fake does not have it answers 501, and false.
func (s *Server) forkTarget(w http.ResponseWriter, r *http.Request, parent *storedRepository, body models.ForkRequest) (models.Workspace, *storedProject, bool) {
	workspace, _ := s.findWorkspace(parent.repository.Workspace.UUID)
	if body.Workspace != nil {
		var found bool
		if workspace, found = s.findWorkspace(body.Workspace.Slug); !found {
			handleNoRecordedAnswer(w, r, "a fork into a workspace the fake does not have")
			return models.Workspace{}, nil, false
		}
	}

	project, found := s.projectFor(workspace, body.Project)
	if !found {
		handleNoRecordedAnswer(w, r, "a fork into a project the workspace does not have")
		return models.Workspace{}, nil, false
	}

	return workspace, project, true
}

// forkOf returns the fork a create makes of parent: its properties but for its name, workspace, project
// and privacy, following neither of its project's settings.
func forkOf(parent models.Repository, workspace models.Workspace, project models.Project, name string, isPrivate bool) models.Repository {
	fork := NewRepository(
		Repository.WithSlug(models.RepositorySlug(name)),
		Repository.WithWorkspace(workspace),
		Repository.WithProject(project),
	)
	fork.Name = name
	fork.Description = parent.Description
	fork.Website = parent.Website
	fork.Language = parent.Language
	fork.ForkPolicy = parent.ForkPolicy
	fork.MainBranch = parent.MainBranch
	fork.IsPrivate = isPrivate
	fork.OverrideSettings = models.OverrideSettings{}
	fork.CreatedOn = time.Now().UTC()
	fork.UpdatedOn = fork.CreatedOn

	return fork
}
