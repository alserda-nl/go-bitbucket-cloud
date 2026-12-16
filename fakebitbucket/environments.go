package fakebitbucket

import (
	"bytes"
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
	// environmentsLimit is how many environments a repository holds at most, the hidden ones included.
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

	environment.Slug = models.DeploymentEnvironmentSlug(environment.Name)
	environment.Category.Name = capitalised(environment.Name)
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

	slug := models.DeploymentEnvironmentSlug(body.Name)
	if slices.ContainsFunc(repository.environments, func(e models.DeploymentEnvironment) bool { return e.Slug == slug }) {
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
	index := slices.IndexFunc(repository.environments, func(e models.DeploymentEnvironment) bool {
		return strings.EqualFold(e.UUID, r.PathValue("environment_uuid"))
	})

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

// handleListEnvironments lists the repository's environments, the hidden ones included, in the order the
// fake stored them.
func (s *Server) handleListEnvironments(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	items := make([]any, 0, len(repository.environments))
	for _, environment := range repository.environments {
		items = append(items, environment)
	}

	writePage(w, r, items, environmentsDefaultPage, environmentsLargestPage)
}

// handleChangeEnvironment changes the environment's name or restrictions and answers 202 without a body,
// as Bitbucket does, refusing any other field or none. A missing environment, and a name whose slug
// another environment has, answer 501: the fake has no recorded answer for them.
func (s *Server) handleChangeEnvironment(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index := slices.IndexFunc(repository.environments, func(e models.DeploymentEnvironment) bool {
		return strings.EqualFold(e.UUID, r.PathValue("environment_uuid"))
	})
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
	decoder := json.NewDecoder(bytes.NewReader(body.Change))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&change) != nil || (change.Name == nil && change.Restrictions == nil) {
		writeSample(w, environmentChangeNotSupportedSample)
		return
	}

	environment := &repository.environments[index]
	if change.Name != nil {
		slug := models.DeploymentEnvironmentSlug(*change.Name)
		taken := slices.ContainsFunc(repository.environments, func(e models.DeploymentEnvironment) bool {
			return e.Slug == slug && e.UUID != environment.UUID
		})
		if taken {
			handleNoRecordedAnswer(w, r, "a new name whose slug another environment has")
			return
		}

		environment.Name = *change.Name
		environment.Slug = slug
		environment.Category.Name = capitalised(*change.Name)
	}

	if change.Restrictions != nil {
		environment.Restrictions.AdminOnly = change.Restrictions.AdminOnly
	}

	w.WriteHeader(http.StatusAccepted)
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
