package fakebitbucket

import (
	"cmp"
	_ "embed"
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
	//go:embed samples/errors/repository-name-taken.json
	repositoryNameTakenSample []byte
	//go:embed samples/errors/repository-public-forks-required.json
	repositoryPublicForksRequiredSample []byte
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
	// runners are its self-hosted runners, oldest first, which its delete takes along.
	runners []models.PipelineRunner
	// environments are its deployment environments, oldest first.
	environments []models.DeploymentEnvironment
	// hiddenEnvironmentLists counts, by the environment's UUID in lowercase, the list requests that still
	// leave an environment out.
	hiddenEnvironmentLists map[string]int
	// hiddenVariableRequests counts the requests to its variables that still answer 404.
	hiddenVariableRequests int
	// unavailableRequests counts the reads and updates of it that still answer 403, as a new fork's can.
	unavailableRequests int
	// pipelines says whether its pipelines run; nil until they were switched on or off once.
	pipelines *bool
	// pipelinesWereOn is true once its pipelines were switched on; the fake makes the hidden default
	// environments only at the first switch on.
	pipelinesWereOn bool
	// commits holds its commits by their hash.
	commits map[string]*storedCommit
	// branches holds the hash of each branch's head commit by the branch's name.
	branches map[string]string
	// committing holds the branches a commit through the API is in progress on, for SlowCommits.
	committing map[string]bool
	// branchingModel is its own branching model, which it follows once it stops following its project's.
	branchingModel *models.BranchingModelSettings
	// defaultReviewers are its default reviewers, in the order they were added.
	defaultReviewers []models.Account
	// permissions are its users' and groups' explicit permissions.
	permissions permissions
	// restrictions are its branch restrictions, oldest first.
	restrictions []models.BranchRestriction
	// schedules are its pipeline schedules, oldest first.
	schedules []models.PipelineSchedule
	// deployKeys are its deploy keys, oldest first.
	deployKeys []models.DeployKey
	// hooks are its webhooks, oldest first.
	hooks []storedWebhook
	// keyPair is its pipelines' SSH key pair, nil for none.
	keyPair *models.PipelineSSHKeyPairRequest
	// knownHosts are its pipelines' known hosts, oldest first.
	knownHosts []models.PipelineKnownHost
	// parent is the repository it was forked from, nil unless it is a fork.
	parent *storedRepository
}

// apiBase returns the repository's address in the API.
func (r *storedRepository) apiBase() string {
	return fmt.Sprintf("%s/repositories/%s", apiAddress, r.repository.FullName)
}

// webBase returns the repository's page on bitbucket.org.
func (r *storedRepository) webBase() string {
	return fmt.Sprintf("%s/%s", webAddress, r.repository.FullName)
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

// unavailable spends one of the reads and updates of the repository that still answer 403, and reports
// whether there was one; the lock is held.
func (r *storedRepository) unavailable() bool {
	if r.unavailableRequests == 0 {
		return false
	}

	r.unavailableRequests--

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
		commits:             map[string]*storedCommit{},
		branches:            map[string]string{},
		committing:          map[string]bool{},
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
// in the workspace's oldest, and answers 200, as Bitbucket does where its specification says 201. It
// refuses a public repository in a private project or without public forks, and a name nameTaken finds.
func (s *Server) handleCreateRepository(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	slug := r.PathValue("repo_slug")
	if _, found := s.repositories[workspace.UUID][slug]; found {
		writeSample(w, repositoryExistsSample)
		return
	}

	body, ok := decodeBody[models.RepositoryRequest](w, r, "repository")
	if !ok {
		return
	}

	name := cmp.Or(body.Name, slug)
	project, found := s.projectFor(workspace, body.Project)
	switch {
	case !found:
		handleNoRecordedAnswer(w, r, "a repository in a project the workspace does not have")
		return
	case project.project.IsPrivate && !body.IsPrivate:
		writeSample(w, repositoryPublicInPrivateProjectSample)
		return
	case !body.IsPrivate && body.ForkPolicy == models.ForkPolicyNoPublicForks:
		writeSample(w, repositoryPublicForksRequiredSample)
		return
	case s.nameTaken(workspace, name):
		writeSample(w, repositoryNameTakenSample)
		return
	}

	repository := NewRepository(
		Repository.WithSlug(slug),
		Repository.WithWorkspace(workspace),
		Repository.WithProject(project.project),
	)
	repository.Name = name
	repository.Description = body.Description
	repository.Website = body.Website
	repository.Language = body.Language
	repository.ForkPolicy = cmp.Or(body.ForkPolicy, repository.ForkPolicy)
	repository.IsPrivate = body.IsPrivate
	repository.CreatedOn = time.Now().UTC()
	repository.UpdatedOn = repository.CreatedOn
	s.storeRepository(repository)

	// Bitbucket gives a new repository's creator an explicit admin permission, and a group its default one.
	stored := s.repositories[workspace.UUID][slug]
	stored.permissions.grantUser(User().UUID, models.PermissionAdmin)
	for _, group := range s.groups[workspace.UUID] {
		if group.DefaultPermission != "" {
			stored.permissions.grantGroup(group.Slug, group.DefaultPermission)
		}
	}

	writeJSON(w, http.StatusOK, repositoryAnswer(stored, workspace))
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
	if repository.unavailable() {
		writeSample(w, repositoryNotAvailableSample)
		return
	}

	workspace, _ := s.findWorkspace(repository.repository.Workspace.UUID)
	writeJSON(w, http.StatusOK, repositoryAnswer(repository, workspace))
}

// handleUpdateRepository changes the fields the body has, as Bitbucket's PUT does: a name of another slug
// moves the repository there, and a repository at a slug its own name does not make takes nothing else.
// The cases it has no recorded answer for get handleNoRecordedAnswer's 501.
func (s *Server) handleUpdateRepository(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	stored, found := s.findRepository(workspace, r.PathValue("repo_slug"))
	switch {
	case !found:
		handleNoRecordedAnswer(w, r, "an update at a slug the workspace does not have, where Bitbucket creates a repository")
		return
	case !visible(r, stored.repository.IsPrivate):
		writeSample(w, repositoryNotFoundSample)
		return
	case stored.unavailable():
		writeSample(w, repositoryNotAvailableSample)
		return
	}

	body, ok := decodeBody[models.RepositoryUpdate](w, r, "repository")
	if !ok {
		return
	}

	slug, project, ok := s.checkRepositoryUpdate(w, r, workspace, stored.repository, body)
	if !ok {
		return
	}

	repository := stored.repository
	if slug != repository.Slug {
		delete(s.repositories[workspace.UUID], repository.Slug)
		repository.Slug = slug
		repository.FullName = fmt.Sprintf("%s/%s", workspace.Slug, slug)
		repository.Links = repositoryLinks(workspace.Slug, slug, repository.UUID)
		s.repositories[workspace.UUID][slug] = stored
	}

	if project != nil {
		repository.Project = projectReferenceTo(project.project)
	}

	repository.Name = valueOr(body.Name, repository.Name)
	repository.Description = valueOr(body.Description, repository.Description)
	repository.Website = valueOr(body.Website, repository.Website)
	repository.Language = valueOr(body.Language, repository.Language)
	repository.IsPrivate = valueOr(body.IsPrivate, repository.IsPrivate)
	repository.ForkPolicy = valueOr(body.ForkPolicy, repository.ForkPolicy)
	repository.UpdatedOn = time.Now().UTC()
	stored.repository = repository

	writeJSON(w, http.StatusOK, repositoryAnswer(stored, workspace))
}

// checkRepositoryUpdate returns the slug and the project a repository update leaves the repository
// with, or writes the answer to an update the fake refuses or has no recorded answer for and reports false.
func (s *Server) checkRepositoryUpdate(w http.ResponseWriter, r *http.Request, workspace models.Workspace, repository models.Repository, body models.RepositoryUpdate) (string, *storedProject, bool) {
	slug := repository.Slug
	if body.Name != nil {
		slug = models.RepositorySlug(*body.Name)
	}

	project := s.projects[workspace.UUID][repository.Project.Key]
	if body.Project != nil {
		var found bool
		if project, found = s.projectFor(workspace, body.Project); !found {
			handleNoRecordedAnswer(w, r, "a move to a project the workspace does not have")
			return "", nil, false
		}
	}

	public := !valueOr(body.IsPrivate, repository.IsPrivate)
	switch {
	case slug == "":
		writeError(w, http.StatusBadRequest, "fakebitbucket takes no repository name without a letter or a digit")
	case slug == repository.Slug && models.RepositorySlug(repository.Name) != repository.Slug,
		slug != repository.Slug && s.nameTaken(workspace, *body.Name):
		writeSample(w, repositoryNameTakenSample)
	case public && project != nil && project.project.IsPrivate:
		handleNoRecordedAnswer(w, r, "an update that leaves a public repository in a private project")
	case public && valueOr(body.ForkPolicy, repository.ForkPolicy) == models.ForkPolicyNoPublicForks:
		handleNoRecordedAnswer(w, r, "an update that leaves a public repository without public forks")
	default:
		return slug, project, true
	}

	return "", nil, false
}

// nameTaken reports whether a repository in the workspace has the slug RepositorySlug makes from name,
// or a name that makes it. The caller holds s.mu.
func (s *Server) nameTaken(workspace models.Workspace, name string) bool {
	slug := models.RepositorySlug(name)
	for _, stored := range s.repositories[workspace.UUID] {
		if stored.repository.Slug == slug || models.RepositorySlug(stored.repository.Name) == slug {
			return true
		}
	}

	return false
}

// handleDeleteRepository deletes the repository the path names, with its variables, environments and
// runners.
func (s *Server) handleDeleteRepository(w http.ResponseWriter, _ *http.Request, repository *storedRepository) {
	delete(s.repositories[repository.repository.Workspace.UUID], repository.repository.Slug)
	w.WriteHeader(http.StatusNoContent)
}

// repositoryAnswer is a stored repository as Bitbucket answers it, its owner, parent, project and
// workspace in the short forms Bitbucket embeds, made from workspace as it is stored.
func repositoryAnswer(stored *storedRepository, workspace models.Workspace) any {
	var parent *repositoryReference
	if stored.parent != nil {
		reference := repositoryReferenceTo(stored.parent.repository)
		parent = &reference
	}

	repository := stored.repository

	return struct {
		models.Repository
		Owner     teamReference        `json:"owner"`
		Parent    *repositoryReference `json:"parent"`
		Project   projectReference     `json:"project"`
		Workspace workspaceReference   `json:"workspace"`
	}{
		Repository: repository,
		Owner:      teamReferenceTo(ownerOf(workspace, repository.Owner.Username)),
		Parent:     parent,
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
		Type: projectType,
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
		Type: projectType,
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
		Avatar:   models.Link{Href: fmt.Sprintf("https://bytebucket.org/ravatar/%s?ts=default", strings.NewReplacer("{", "%7B", "}", "%7D").Replace(uuid))},
		Branches: link("refs/branches"),
		Clone: []models.CloneLink{
			{Href: fmt.Sprintf("%s/%s/%s.git", webAddress, workspaceSlug, slug), Name: "https"},
			{Href: fmt.Sprintf("git@ssh.bitbucket.org:%s/%s.git", workspaceSlug, slug), Name: "ssh"},
		},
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

// repositoryReference is the short form of a repository that Bitbucket embeds in another object, such
// as its pipelines setting.
type repositoryReference struct {
	// FullName is the workspace's slug and the repository's slug.
	FullName string `json:"full_name"`
	// Links are the repository's picture, page and address in the API.
	Links referenceLinks `json:"links"`
	// Name is the repository's name.
	Name string `json:"name"`
	// Type is "repository".
	Type string `json:"type"`
	// UUID is the repository's UUID.
	UUID models.UUID `json:"uuid"`
}

// repositoryReferenceTo returns repository in the short form another object embeds.
func repositoryReferenceTo(repository models.Repository) repositoryReference {
	return repositoryReference{
		FullName: repository.FullName,
		Links: referenceLinks{
			Avatar: repository.Links.Avatar,
			HTML:   repository.Links.HTML,
			Self:   repository.Links.Self,
		},
		Name: repository.Name,
		Type: "repository",
		UUID: repository.UUID,
	}
}
