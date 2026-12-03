package fakebitbucket

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// repositorySample is Bitbucket's answer for a repository, which NewRepository starts from.
//
//go:embed samples/repository.json
var repositorySample []byte

// The error answers of the repository endpoints.
var (
	//go:embed samples/errors/repository-not-found.json
	repositoryNotFoundSample []byte
	//go:embed samples/errors/repository-exists.json
	repositoryExistsSample []byte
	//go:embed samples/errors/repository-public-in-private-project.json
	repositoryPublicInPrivateProjectSample []byte
)

// RepositoryOption changes a repository NewRepository makes.
type RepositoryOption func(*models.Repository)

// RepositoryOptionSet holds the options of NewRepository: fakebitbucket.Repository.WithSlug("website").
type RepositoryOptionSet struct{}

// Repository is how a test reaches NewRepository's options:
// NewRepository(fakebitbucket.Repository.WithSlug("website")).
//
//nolint:gochecknoglobals // the options' namespace: fakebitbucket.Repository.WithSlug
var Repository RepositoryOptionSet

// NewRepository returns a private repository as Bitbucket answers one, with a slug and a UUID no other
// builder call returns; its name, full name, owner and links follow its workspace and slug. It stores
// nothing: SeedRepository puts it in a fake.
func NewRepository(opts ...RepositoryOption) models.Repository {
	var repository models.Repository
	decodeSample(repositorySample, &repository)

	id := nextID()
	repository.UUID = uuidFor(id)
	repository.Slug = fmt.Sprintf("repository-%d", id)
	repository.IsPrivate = true

	for _, opt := range opts {
		opt(&repository)
	}

	repository.Name = repository.Slug
	repository.FullName = fmt.Sprintf("%s/%s", repository.Workspace.Slug, repository.Slug)
	repository.Links = repositoryLinks(repository.Workspace.Slug, repository.Slug, repository.UUID)
	repository.Owner = ownerOf(repository.Workspace, repository.Owner.Username)

	return repository
}

// WithSlug sets the repository's slug, and so its name and links.
func (RepositoryOptionSet) WithSlug(slug string) RepositoryOption {
	return func(r *models.Repository) { r.Slug = slug }
}

// WithWorkspace puts the repository in workspace, which also gives it its owner and links.
func (RepositoryOptionSet) WithWorkspace(workspace models.Workspace) RepositoryOption {
	return func(r *models.Repository) { r.Workspace = workspace }
}

// WithProject puts the repository in project, in the short form a repository embeds.
func (RepositoryOptionSet) WithProject(project models.Project) RepositoryOption {
	return func(r *models.Repository) { r.Project = projectReferenceTo(project) }
}

// storedRepository is a repository as the fake keeps it, with what is in it.
type storedRepository struct {
	// repository is the repository as it was stored.
	repository models.Repository
	// variables are its pipeline variables.
	variables variables
	// deploymentVariables are its deployment environments' variables by the environment's UUID in
	// lowercase, which Bitbucket does not check: a deleted environment's variables are still listed.
	deploymentVariables map[string]*variables
	// environments are its deployment environments, oldest first.
	environments []models.DeploymentEnvironment
	// hiddenVariableRequests counts the requests to its variables that still answer 404.
	hiddenVariableRequests int
}

// deploymentVariablesOf returns an environment's variables, made on first use; the lock is held.
func (r *storedRepository) deploymentVariablesOf(environmentUUID string) *variables {
	key := strings.ToLower(environmentUUID)
	if r.deploymentVariables[key] == nil {
		r.deploymentVariables[key] = &variables{}
	}

	return r.deploymentVariables[key]
}

// variablesHidden spends one of the requests to the repository's variables that still answer 404,
// and reports whether there was one; the lock is held.
func (r *storedRepository) variablesHidden() bool {
	if r.hiddenVariableRequests == 0 {
		return false
	}

	r.hiddenVariableRequests--

	return true
}

// SeedRepository stores a repository in its workspace, as if it existed in Bitbucket, and returns it.
// It panics when SeedWorkspace did not store that workspace first.
func (s *Server) SeedRepository(repository models.Repository) models.Repository {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(repository.Workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: SeedRepository: SeedWorkspace stored no workspace %s", repository.Workspace.Slug))
	}

	s.storeRepository(repository)

	return repository
}

// HideRepositoryVariables makes the next requests to a stored repository's variables answer 404, as
// many as requests, as Bitbucket can for a few seconds after the repository's create. It panics for a
// repository SeedRepository did not store.
func (s *Server) HideRepositoryVariables(repository models.Repository, requests int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.seededRepository("HideRepositoryVariables", repository).hiddenVariableRequests = requests
}

// storeRepository keeps repository under its workspace and slug; s.mu is held.
func (s *Server) storeRepository(repository models.Repository) {
	if s.repositories[repository.Workspace.UUID] == nil {
		s.repositories[repository.Workspace.UUID] = map[string]*storedRepository{}
	}

	s.repositories[repository.Workspace.UUID][repository.Slug] = &storedRepository{
		repository:          repository,
		deploymentVariables: map[string]*variables{},
	}
}

// seededRepository returns a stored repository for a seed method, and panics naming the method when
// SeedRepository did not store it; s.mu is held.
func (s *Server) seededRepository(method string, repository models.Repository) *storedRepository {
	stored, found := s.repositories[repository.Workspace.UUID][repository.Slug]
	if !found {
		panic(fmt.Sprintf("fakebitbucket: %s: SeedRepository stored no repository %s", method, repository.FullName))
	}

	return stored
}

// findRepository returns the workspace's repository with identifier, its slug or its UUID in braces,
// as Bitbucket takes either in a path; s.mu is held.
func (s *Server) findRepository(workspace models.Workspace, identifier string) (*storedRepository, bool) {
	if stored, found := s.repositories[workspace.UUID][identifier]; found {
		return stored, true
	}

	for _, stored := range s.repositories[workspace.UUID] {
		if strings.EqualFold(stored.repository.UUID, identifier) {
			return stored, true
		}
	}

	return nil, false
}

// repositoryRoute serves a route under /2.0/repositories/{workspace}/{repo_slug}: handle gets the
// repository the path names, with the lock held. A workspace that is not there answers its 404, and a
// repository that is not there, or is private and asked for without a credential, answers missing.
func (s *Server) repositoryRoute(missing []byte, handle func(http.ResponseWriter, *http.Request, *storedRepository)) http.HandlerFunc {
	return s.workspaceRoute(func(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
		stored, found := s.findRepository(workspace, r.PathValue("repo_slug"))
		if !found || !visible(r, stored.repository.IsPrivate) {
			writeSample(w, missing)
			return
		}

		handle(w, r, stored)
	})
}

// handleCreateRepository creates the repository the path names, in the project the body names or else
// in the workspace's oldest, and answers 200, as Bitbucket does where its specification says 201. A
// repository the body leaves public is refused in a private project.
func (s *Server) handleCreateRepository(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	slug := r.PathValue("repo_slug")
	if _, found := s.repositories[workspace.UUID][slug]; found {
		writeSample(w, repositoryExistsSample)
		return
	}

	var body struct {
		IsPrivate bool               `json:"is_private"`
		Project   *models.ProjectKey `json:"project"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("fakebitbucket cannot read the repository: %v", err))
		return
	}

	project, found := s.projectFor(workspace, body.Project)
	switch {
	case !found:
		handleNoRoute(w, r)
		return
	case project.project.IsPrivate && !body.IsPrivate:
		writeSample(w, repositoryPublicInPrivateProjectSample)
		return
	}

	repository := NewRepository(
		Repository.WithSlug(slug),
		Repository.WithWorkspace(workspace),
		Repository.WithProject(project.project),
	)
	repository.IsPrivate = body.IsPrivate
	repository.CreatedOn = time.Now().UTC()
	repository.UpdatedOn = repository.CreatedOn
	s.storeRepository(repository)

	writeJSON(w, http.StatusOK, repositoryAnswer(repository, workspace))
}

// projectFor returns the project a repository's create names, or the workspace's oldest when it names
// none; s.mu is held. It reports false when there is no such project, which the fake has no recorded
// answer for.
func (s *Server) projectFor(workspace models.Workspace, named *models.ProjectKey) (*storedProject, bool) {
	if named != nil {
		project, found := s.projects[workspace.UUID][named.Key]
		return project, found
	}

	oldestFirst := func(a, b *storedProject) int {
		return cmp.Compare(a.seeded, b.seeded)
	}
	projects := slices.SortedFunc(maps.Values(s.projects[workspace.UUID]), oldestFirst)
	if len(projects) == 0 {
		return nil, false
	}

	return projects[0], true
}

// handleGetRepository answers the repository the path names.
func (s *Server) handleGetRepository(w http.ResponseWriter, _ *http.Request, repository *storedRepository) {
	workspace, _ := s.findWorkspace(repository.repository.Workspace.UUID)
	writeJSON(w, http.StatusOK, repositoryAnswer(repository.repository, workspace))
}

// handleDeleteRepository deletes the repository the path names, with its variables and environments.
func (s *Server) handleDeleteRepository(w http.ResponseWriter, _ *http.Request, repository *storedRepository) {
	delete(s.repositories[repository.repository.Workspace.UUID], repository.repository.Slug)
	w.WriteHeader(http.StatusNoContent)
}

// repositoryAnswer is a repository as Bitbucket answers it, its owner, project and workspace in the
// short forms Bitbucket embeds, made from workspace as it is stored.
func repositoryAnswer(repository models.Repository, workspace models.Workspace) any {
	return struct {
		models.Repository
		Owner     teamReference      `json:"owner"`
		Project   projectReference   `json:"project"`
		Workspace workspaceReference `json:"workspace"`
	}{
		Repository: repository,
		Owner:      teamReferenceTo(ownerOf(workspace, repository.Owner.Username)),
		Project:    projectReferenceFrom(repository.Project),
		Workspace:  workspaceReferenceTo(workspace),
	}
}

// projectReference is the short form of a project that Bitbucket embeds in a repository.
type projectReference struct {
	// Key is the project's key.
	Key string `json:"key"`
	// Links are the project's picture, page and address in the API.
	Links referenceLinks `json:"links"`
	// Name is the project's name.
	Name string `json:"name"`
	// Type is "project".
	Type string `json:"type"`
	// UUID is the project's UUID.
	UUID models.UUID `json:"uuid"`
}

// projectReferenceFrom returns project in the short form a repository embeds.
func projectReferenceFrom(project models.Project) projectReference {
	return projectReference{
		Key: project.Key,
		Links: referenceLinks{
			Avatar: project.Links.Avatar,
			HTML:   project.Links.HTML,
			Self:   project.Links.Self,
		},
		Name: project.Name,
		Type: "project",
		UUID: project.UUID,
	}
}

// projectReferenceTo returns project in the short form a repository embeds, links without repositories.
func projectReferenceTo(project models.Project) models.Project {
	return models.Project{
		Key: project.Key,
		Links: models.ProjectLinks{
			Avatar: project.Links.Avatar,
			HTML:   project.Links.HTML,
			Self:   project.Links.Self,
		},
		Name: project.Name,
		Type: "project",
		UUID: project.UUID,
	}
}

// repositoryLinks returns a repository's links as Bitbucket writes them: for ("acme", "website") its
// Self is https://api.bitbucket.org/2.0/repositories/acme/website.
func repositoryLinks(workspaceSlug, slug string, uuid models.UUID) models.RepositoryLinks {
	api := fmt.Sprintf("%s/repositories/%s/%s", apiAddress, workspaceSlug, slug)
	link := func(part string) models.Link {
		return models.Link{Href: fmt.Sprintf("%s/%s", api, part)}
	}

	return models.RepositoryLinks{
		Avatar:       models.Link{Href: fmt.Sprintf("https://bytebucket.org/ravatar/%s?ts=default", strings.NewReplacer("{", "%7B", "}", "%7D").Replace(uuid))},
		Branches:     link("refs/branches"),
		Clone:        []models.CloneLink{{Href: fmt.Sprintf("%s/%s/%s.git", webAddress, workspaceSlug, slug), Name: "https"}},
		Commits:      link("commits"),
		Downloads:    link("downloads"),
		Forks:        link("forks"),
		Hooks:        link("hooks"),
		HTML:         models.Link{Href: fmt.Sprintf("%s/%s/%s", webAddress, workspaceSlug, slug)},
		PullRequests: link("pullrequests"),
		Self:         models.Link{Href: api},
		Source:       link("src"),
		Tags:         link("refs/tags"),
		Watchers:     link("watchers"),
	}
}
