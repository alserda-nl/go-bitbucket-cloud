package fakebitbucket

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The page sizes of Bitbucket's projects list.
const (
	// projectsDefaultPage is the projects list's page size when none is asked.
	projectsDefaultPage = 50
	// projectsLargestPage is the largest it takes: Bitbucket refuses 101 with 400.
	projectsLargestPage = 100
)

// projectType is the type Bitbucket gives a project, and the reviewer_type of a project's default
// reviewer.
const projectType = "project"

// projectSample is Bitbucket's answer for a project, which NewProject starts from.
//
//go:embed samples/project.json
var projectSample []byte

// projectNotFoundSample is Bitbucket's answer for a project that is not there, or not visible.
//
//go:embed samples/errors/project-not-found.json
var projectNotFoundSample []byte

// ProjectOption changes a project NewProject makes.
type ProjectOption func(*models.Project)

// ProjectOptionSet holds the options of NewProject: fakebitbucket.Project.WithKey("ABC").
type ProjectOptionSet struct{}

// Project is how a test reaches NewProject's options: NewProject(fakebitbucket.Project.WithKey("ABC")).
//
//nolint:gochecknoglobals // the options' namespace: fakebitbucket.Project.WithKey
var Project ProjectOptionSet

// NewProject returns a private project as Bitbucket answers one, with a key, name and UUID no
// other builder call returns; its owner and links follow its workspace and key. It stores nothing:
// SeedProject puts it in a fake.
func NewProject(opts ...ProjectOption) models.Project {
	var project models.Project
	decodeSample(projectSample, &project)

	id := nextID()
	project.UUID = uuidFor(id)
	project.Key = fmt.Sprintf("P%d", id)
	project.Name = fmt.Sprintf("Project %d", id)

	for _, opt := range opts {
		opt(&project)
	}

	project.Owner = ownerOf(project.Workspace, project.Owner.Username)
	project.Links = projectLinks(project.Workspace.Slug, project.Key)

	return project
}

// WithKey sets the project's key, and so its links.
func (ProjectOptionSet) WithKey(key string) ProjectOption {
	return func(p *models.Project) { p.Key = key }
}

// WithPrivate sets whether the project is private: WithPrivate(false) makes it public, where
// NewProject's projects are private.
func (ProjectOptionSet) WithPrivate(isPrivate bool) ProjectOption {
	return func(p *models.Project) { p.IsPrivate = isPrivate }
}

// WithWorkspace puts the project in workspace, which also gives it its owner and links.
func (ProjectOptionSet) WithWorkspace(workspace models.Workspace) ProjectOption {
	return func(p *models.Project) { p.Workspace = workspace }
}

// storedProject is a project as the fake keeps it, with what it needs to answer as Bitbucket does.
type storedProject struct {
	// project is the project as SeedProject stored it.
	project models.Project
	// seeded is the project's place in the order SeedProject stored projects in.
	seeded int
	// hiddenReads counts the reads the project still answers 404 to.
	hiddenReads int
	// branchingModel is its branching model, nil for Bitbucket's default until it is changed.
	branchingModel *models.BranchingModelSettings
	// defaultReviewers are its default reviewers, in the order they were added.
	defaultReviewers []models.Account
	// permissions are its users' and groups' explicit permissions.
	permissions permissions
}

// SeedProject stores a project in its workspace, as if it existed in Bitbucket, and returns it.
// It panics when SeedWorkspace did not store that workspace first.
func (s *Server) SeedProject(project models.Project) models.Project {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(project.Workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: SeedProject: SeedWorkspace stored no workspace %s", project.Workspace.Slug))
	}

	s.storeProject(project)

	return project
}

// storeProject keeps project under its workspace and key, as the newest stored; s.mu is held.
func (s *Server) storeProject(project models.Project) {
	workspaceUUID := project.Workspace.UUID
	if s.projects[workspaceUUID] == nil {
		s.projects[workspaceUUID] = map[string]*storedProject{}
	}

	s.lastSeeded++
	s.projects[workspaceUUID][project.Key] = &storedProject{
		project: project,
		seeded:  s.lastSeeded,
	}
}

// HideProject makes the next reads of a stored project answer 404, as many as reads, and keeps it
// out of the projects list until then without spending one, as Bitbucket can for a while after its
// create: HideProject(project, 2) hides it from the next two reads. It panics for a project
// SeedProject did not store.
func (s *Server) HideProject(project models.Project, reads int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored, found := s.projects[project.Workspace.UUID][project.Key]
	if !found {
		panic(fmt.Sprintf("fakebitbucket: HideProject: SeedProject stored no project %s in %s", project.Key, project.Workspace.Slug))
	}

	stored.hiddenReads = reads
}

// handleGetProject answers the project the path names, its key case-sensitive, or Bitbucket's 404
// for one that is not there, is hidden, or is private and asked for without a credential.
func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	stored, found := s.projects[workspace.UUID][r.PathValue("project_key")]
	if found && stored.hiddenReads > 0 {
		stored.hiddenReads--
		writeSample(w, projectNotFoundSample)
		return
	}
	if !found || !visible(r, stored.project.IsPrivate) {
		writeSample(w, projectNotFoundSample)
		return
	}

	writeJSON(w, http.StatusOK, projectAnswer(stored.project, workspace))
}

// handleListProjects lists a workspace's projects newest first, as Bitbucket does, the one seeded
// last counting as the newest. It leaves out a hidden project, and a private one for a request
// without a credential.
func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	newestFirst := func(a, b *storedProject) int {
		return cmp.Compare(b.seeded, a.seeded)
	}

	var answers []any
	for _, stored := range slices.SortedFunc(maps.Values(s.projects[workspace.UUID]), newestFirst) {
		// A hidden project keeps its reads: only a read of the project itself spends one.
		if stored.hiddenReads > 0 || !visible(r, stored.project.IsPrivate) {
			continue
		}

		answers = append(answers, projectAnswer(stored.project, workspace))
	}

	writePage(w, r, answers, projectsDefaultPage, projectsLargestPage)
}

// projectAnswer is a project as Bitbucket answers it, its owner and its workspace in the short
// forms Bitbucket embeds, both made from workspace as it is stored, so a workspace seeded again
// shows in its projects.
func projectAnswer(project models.Project, workspace models.Workspace) any {
	return struct {
		models.Project
		Owner     teamReference      `json:"owner"`
		Workspace workspaceReference `json:"workspace"`
	}{
		Project:   project,
		Owner:     teamReferenceTo(ownerOf(workspace, project.Owner.Username)),
		Workspace: workspaceReferenceTo(workspace),
	}
}

// projectLinks returns a project's links as Bitbucket writes them: for ("acme", "ABC") its Self
// is https://api.bitbucket.org/2.0/workspaces/acme/projects/ABC.
func projectLinks(workspaceSlug, key string) models.ProjectLinks {
	html := fmt.Sprintf("%s/%s/workspace/projects/%s", webAddress, workspaceSlug, key)

	return models.ProjectLinks{
		Avatar:       models.Link{Href: fmt.Sprintf("%s/avatar/32", html)},
		HTML:         models.Link{Href: html},
		Repositories: models.Link{Href: fmt.Sprintf("%s/repositories/%s?q=project.key=%q", apiAddress, workspaceSlug, key)},
		Self:         models.Link{Href: fmt.Sprintf("%s/workspaces/%s/projects/%s", apiAddress, workspaceSlug, key)},
	}
}

// projectExistsSample is Bitbucket's 400 for a project key the workspace has.
//
//go:embed samples/errors/project-exists.json
var projectExistsSample []byte

// projectNotEmptySample is Bitbucket's 403 for the delete of a project that holds a repository.
//
//go:embed samples/errors/project-not-empty.json
var projectNotEmptySample []byte

// projectPrivateWithPublicRepositoriesSample is Bitbucket's 400 for making a project that holds a
// public repository private.
//
//go:embed samples/errors/project-private-with-public-repositories.json
var projectPrivateWithPublicRepositoriesSample []byte

// handleCreateProject creates a project in the workspace the path names; a key it has is refused.
func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	body, ok := decodeBody[models.ProjectRequest](w, r, "project")
	if !ok {
		return
	}
	if body.Key == "" || body.Name == "" {
		writeError(w, http.StatusBadRequest, "fakebitbucket takes no project without a key and a name")
		return
	}
	if _, found := s.projects[workspace.UUID][body.Key]; found {
		writeSample(w, projectExistsSample)
		return
	}

	project := NewProject(Project.WithWorkspace(workspace), Project.WithKey(body.Key), Project.WithPrivate(body.IsPrivate))
	project.Name = body.Name
	project.Description = body.Description
	s.storeProject(project)

	// Bitbucket gives a project's creator an explicit admin permission on it.
	s.projects[workspace.UUID][project.Key].permissions.grantUser(User().UUID, models.PermissionAdmin)

	writeJSON(w, http.StatusCreated, writtenProjectAnswer(project, workspace))
}

// writtenProjectAnswer is a project as its create and its update answer it: projectAnswer's form, but
// with the links of writtenProjectLinks.
func writtenProjectAnswer(project models.Project, workspace models.Workspace) any {
	return struct {
		models.Project
		Links     writtenProjectLinks `json:"links"`
		Owner     teamReference       `json:"owner"`
		Workspace workspaceReference  `json:"workspace"`
	}{
		Project: project,
		Links: writtenProjectLinks{
			Avatar: project.Links.Avatar,
			HTML:   project.Links.HTML,
			Self:   project.Links.Self,
		},
		Owner:     teamReferenceTo(ownerOf(workspace, project.Owner.Username)),
		Workspace: workspaceReferenceTo(workspace),
	}
}

// writtenProjectLinks are a project's links as its create and its update answer them.
type writtenProjectLinks struct {
	// Avatar is the address of the project's picture.
	Avatar models.Link `json:"avatar"`
	// HTML is the project's page on bitbucket.org.
	HTML models.Link `json:"html"`
	// Repositories is an empty object, where a read's answer has the address that lists them.
	Repositories struct{} `json:"repositories"`
	// Self is the project's address in the API.
	Self models.Link `json:"self"`
}

// handleUpdateProject changes the project as Bitbucket's PUT does: only the fields the body has, and a new
// key moves it with its repositories. It refuses to make a project that holds a public repository private,
// and the cases it has no recorded answer for get handleNoRecordedAnswer's 501.
func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	key := r.PathValue("project_key")
	stored, found := s.projects[workspace.UUID][key]
	if !found {
		handleNoRecordedAnswer(w, r, "an update at a key the workspace does not have, where Bitbucket creates a project")
		return
	}

	body, ok := decodeBody[models.ProjectUpdate](w, r, "project")
	if !ok {
		return
	}

	project := stored.project
	switch {
	case body.Key != nil && *body.Key == "":
		writeError(w, http.StatusBadRequest, "fakebitbucket takes no project without a key")
		return
	case body.IsPrivate != nil && *body.IsPrivate && s.holdsPublicRepository(workspace, project):
		writeSample(w, projectPrivateWithPublicRepositoriesSample)
		return
	}

	if body.Key != nil && *body.Key != key {
		if _, taken := s.projects[workspace.UUID][*body.Key]; taken {
			handleNoRecordedAnswer(w, r, "a new key another project has")
			return
		}

		delete(s.projects[workspace.UUID], key)
		s.projects[workspace.UUID][*body.Key] = stored
		project.Key = *body.Key
		project.Links = projectLinks(workspace.Slug, project.Key)
	}

	project.Name = valueOr(body.Name, project.Name)
	project.Description = valueOr(body.Description, project.Description)
	project.IsPrivate = valueOr(body.IsPrivate, project.IsPrivate)
	project.UpdatedOn = time.Now().UTC()
	stored.project = project

	for _, repository := range s.repositories[workspace.UUID] {
		if repository.repository.Project.UUID == project.UUID {
			repository.repository.Project = projectReferenceTo(project)
		}
	}

	writeJSON(w, http.StatusOK, writtenProjectAnswer(project, workspace))
}

// holdsPublicRepository reports whether a public repository of the workspace is in project; s.mu is held.
func (s *Server) holdsPublicRepository(workspace models.Workspace, project models.Project) bool {
	for _, stored := range s.repositories[workspace.UUID] {
		if stored.repository.Project.UUID == project.UUID && !stored.repository.IsPrivate {
			return true
		}
	}

	return false
}

// valueOr returns *value, or fallback when value is nil, so an update keeps what it does not set.
func valueOr[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}

	return *value
}

// handleDeleteProject deletes the project the path names, and refuses one that holds a repository.
func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	key := r.PathValue("project_key")
	if _, found := s.projects[workspace.UUID][key]; !found {
		writeSample(w, projectNotFoundSample)
		return
	}
	for _, repository := range s.repositories[workspace.UUID] {
		if repository.repository.Project.Key == key {
			writeSample(w, projectNotEmptySample)
			return
		}
	}

	delete(s.projects[workspace.UUID], key)
	w.WriteHeader(http.StatusNoContent)
}
