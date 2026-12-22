package fakebitbucket

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// environmentSample is Bitbucket's answer for a deployment environment, which NewEnvironment starts from.
//
//go:embed samples/environment.json
var environmentSample []byte

// The error answers of the environment endpoints.
var (
	//go:embed samples/errors/environment-not-found.json
	environmentNotFoundSample []byte
	//go:embed samples/errors/environment-exists.json
	environmentExistsSample []byte
	//go:embed samples/errors/environment-change-not-supported.json
	environmentChangeNotSupportedSample []byte
	//go:embed samples/errors/environment-limit.json
	environmentLimitSample []byte
)

// The number of environments a repository holds, and the page sizes of their list.
const (
	// environmentsLimit is how many environments the Free plan gives a repository, hidden ones included.
	environmentsLimit = 10
	// environmentsDefaultPage is the list's page size when none is asked, which holds them all.
	environmentsDefaultPage = environmentsLimit
	// environmentsLargestPage is the largest page size the fake's environments list takes; Bitbucket's
	// takes it too.
	environmentsLargestPage = 100
)

// environmentRanks are the ranks Bitbucket gives the three environment types.
//
//nolint:gochecknoglobals // a fixed table of Bitbucket's
var environmentRanks = map[string]int64{
	models.DeploymentEnvironmentTypeTest:       0,
	models.DeploymentEnvironmentTypeStaging:    1,
	models.DeploymentEnvironmentTypeProduction: 2,
}

// EnvironmentOption changes an environment NewEnvironment makes.
type EnvironmentOption func(*models.DeploymentEnvironment)

// EnvironmentOptionSet holds the options of NewEnvironment: fakebitbucket.Environment.WithName("review").
type EnvironmentOptionSet struct{}

// Environment is how a test reaches NewEnvironment's options:
// NewEnvironment(fakebitbucket.Environment.WithName("review")).
//
//nolint:gochecknoglobals // the options' namespace: fakebitbucket.Environment.WithName
var Environment EnvironmentOptionSet

// NewEnvironment returns a deployment environment of the Staging type as Bitbucket answers one, with a
// name and a UUID no other builder call returns; its slug and category follow its name, and its rank
// its type. It stores nothing: SeedEnvironment puts it in a fake.
func NewEnvironment(opts ...EnvironmentOption) models.DeploymentEnvironment {
	var environment models.DeploymentEnvironment
	decodeSample(environmentSample, &environment)

	id := nextID()
	environment.UUID = uuidFor(id)
	environment.Name = fmt.Sprintf("environment %d", id)

	for _, opt := range opts {
		opt(&environment)
	}

	setEnvironmentName(&environment, environment.Name)
	environment.EnvironmentType.Rank = environmentRanks[environment.EnvironmentType.Name]

	return environment
}

// WithName sets the environment's name, and so its slug and category.
func (EnvironmentOptionSet) WithName(name string) EnvironmentOption {
	return func(e *models.DeploymentEnvironment) { e.Name = name }
}

// WithType sets the environment's type, one of [models.DeploymentEnvironmentTypeTest],
// [models.DeploymentEnvironmentTypeStaging] and [models.DeploymentEnvironmentTypeProduction].
func (EnvironmentOptionSet) WithType(environmentType string) EnvironmentOption {
	return func(e *models.DeploymentEnvironment) { e.EnvironmentType.Name = environmentType }
}

// SeedEnvironment stores a deployment environment in a repository, as if it existed in Bitbucket, and
// returns it. It panics when SeedRepository did not store that repository first.
func (s *Server) SeedEnvironment(repository models.Repository, environment models.DeploymentEnvironment) models.DeploymentEnvironment {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedEnvironment", repository)
	stored.environments = append(stored.environments, environment)

	return environment
}

// HideEnvironment keeps a stored deployment environment out of its repository's next list requests, as
// many as lists, as Bitbucket's list can leave out an environment created moments before. It panics for
// an environment the fake does not have.
func (s *Server) HideEnvironment(environment models.DeploymentEnvironment, lists int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, repositories := range s.repositories {
		for _, repository := range repositories {
			if repository.environmentIndex(environment.UUID) < 0 {
				continue
			}

			if repository.hiddenEnvironmentLists == nil {
				repository.hiddenEnvironmentLists = map[string]int{}
			}
			repository.hiddenEnvironmentLists[strings.ToLower(environment.UUID)] = lists
			return
		}
	}

	panic(fmt.Sprintf("fakebitbucket: HideEnvironment: the fake has no environment %s", environment.UUID))
}

// handleCreateEnvironment creates an environment in the repository the path names. A name whose slug
// the repository has is refused, as Bitbucket does where its specification documents 409, and so is
// an environment beyond environmentsLimit.
func (s *Server) handleCreateEnvironment(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[models.DeploymentEnvironmentRequest](w, r, "environment")
	if !ok {
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "fakebitbucket takes no environment without a name")
		return
	}

	if repository.environmentSlugTaken(models.DeploymentEnvironmentSlug(body.Name), "") {
		writeSample(w, environmentExistsSample)
		return
	}
	if len(repository.environments) >= environmentsLimit {
		writeSample(w, environmentLimitSample)
		return
	}

	environment := NewEnvironment(Environment.WithName(body.Name), Environment.WithType(body.EnvironmentType.Name))
	if body.Restrictions != nil {
		environment.Restrictions.AdminOnly = body.Restrictions.AdminOnly
	}

	repository.environments = append(repository.environments, environment)

	writeJSON(w, http.StatusCreated, environment)
}

// handleEnvironment reads or deletes the environment the path names. Deleting one that is not there
// answers 204, as Bitbucket does, and its variables stay.
func (s *Server) handleEnvironment(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index := repository.environmentIndex(r.PathValue("environment_uuid"))
	if r.Method == http.MethodDelete {
		if index >= 0 {
			repository.environments = slices.Delete(repository.environments, index, index+1)
		}

		w.WriteHeader(http.StatusNoContent)
		return
	}

	if index < 0 {
		writeSample(w, environmentNotFoundSample)
		return
	}

	writeJSON(w, http.StatusOK, repository.environments[index])
}

// handleListEnvironments lists the repository's environments, the hidden ones included, ordered by rank
// and then UUID, as Bitbucket orders them.
func (s *Server) handleListEnvironments(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	environments := slices.SortedFunc(slices.Values(repository.environments), func(a, b models.DeploymentEnvironment) int {
		return cmp.Or(cmp.Compare(a.Rank, b.Rank), cmp.Compare(a.UUID, b.UUID))
	})

	items := make([]any, 0, len(environments))
	for _, environment := range environments {
		if uuid := strings.ToLower(environment.UUID); repository.hiddenEnvironmentLists[uuid] > 0 {
			repository.hiddenEnvironmentLists[uuid]--
			continue
		}

		items = append(items, environment)
	}

	writePage(w, r, items, environmentsDefaultPage, environmentsLargestPage)
}

// handleChangeEnvironment changes the environment's name or restrictions and answers 202 without a body,
// as Bitbucket does, refusing a change of neither. The cases it has no recorded answer for get
// handleNoRecordedAnswer's 501.
func (s *Server) handleChangeEnvironment(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index := repository.environmentIndex(r.PathValue("environment_uuid"))
	if index < 0 {
		handleNoRecordedAnswer(w, r, "a change of an environment the repository does not have")
		return
	}

	type changeBody struct {
		Change json.RawMessage `json:"change"`
	}

	body, ok := decodeBody[changeBody](w, r, "change")
	if !ok {
		return
	}

	// Bitbucket changes only the name and the restrictions, and refuses any other change, an empty one too.
	var change models.DeploymentEnvironmentChange
	if json.Unmarshal(body.Change, &change) != nil || (change.Name == nil && change.Restrictions == nil) {
		writeSample(w, environmentChangeNotSupportedSample)
		return
	}

	strict := json.NewDecoder(bytes.NewReader(body.Change))
	strict.DisallowUnknownFields()
	if strict.Decode(&change) != nil {
		handleNoRecordedAnswer(w, r, "a change of the name or the restrictions together with another field")
		return
	}

	environment := &repository.environments[index]
	if change.Name != nil {
		if repository.environmentSlugTaken(models.DeploymentEnvironmentSlug(*change.Name), environment.UUID) {
			handleNoRecordedAnswer(w, r, "a new name whose slug another environment has")
			return
		}

		setEnvironmentName(environment, *change.Name)
	}

	if change.Restrictions != nil {
		environment.Restrictions.AdminOnly = change.Restrictions.AdminOnly
	}

	w.WriteHeader(http.StatusAccepted)
}

// environmentIndex returns the index of the repository's environment with uuid, in any case, or -1.
func (r *storedRepository) environmentIndex(uuid string) int {
	return slices.IndexFunc(r.environments, func(e models.DeploymentEnvironment) bool {
		return strings.EqualFold(e.UUID, uuid)
	})
}

// environmentSlugTaken reports whether an environment of the repository, but the one with exceptUUID,
// has slug.
func (r *storedRepository) environmentSlugTaken(slug, exceptUUID string) bool {
	return slices.ContainsFunc(r.environments, func(e models.DeploymentEnvironment) bool {
		return e.Slug == slug && e.UUID != exceptUUID
	})
}

// setEnvironmentName gives the environment name, and the slug and category Bitbucket makes from it.
func setEnvironmentName(environment *models.DeploymentEnvironment, name string) {
	environment.Name = name
	environment.Slug = models.DeploymentEnvironmentSlug(name)
	environment.Category.Name = capitalised(name)
}

// hiddenDefaults returns the hidden environments Test, Staging and Production, ranked in that order,
// which Bitbucket makes when a repository without environments first switches its pipelines on.
func hiddenDefaults() []models.DeploymentEnvironment {
	types := []string{
		models.DeploymentEnvironmentTypeTest,
		models.DeploymentEnvironmentTypeStaging,
		models.DeploymentEnvironmentTypeProduction,
	}

	defaults := make([]models.DeploymentEnvironment, 0, len(types))
	for rank, environmentType := range types {
		environment := NewEnvironment(Environment.WithName(environmentType), Environment.WithType(environmentType))
		environment.Hidden = true
		environment.Rank = int64(rank)
		defaults = append(defaults, environment)
	}

	return defaults
}

// capitalised returns name with its first letter in capitals, as Bitbucket names a category.
func capitalised(name string) string {
	first, size := utf8.DecodeRuneInString(name)
	if size == 0 {
		return name
	}

	return string(unicode.ToUpper(first)) + name[size:]
}
