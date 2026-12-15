package fakebitbucket

import (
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

	environment.Slug = environmentSlug(environment.Name)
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
// the repository has is refused, as Bitbucket does where its specification documents 409.
func (s *Server) handleCreateEnvironment(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	var body models.DeploymentEnvironmentRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("fakebitbucket cannot read the environment: %v", err))
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "fakebitbucket takes no environment without a name")
		return
	}

	slug := environmentSlug(body.Name)
	if slices.ContainsFunc(repository.environments, func(e models.DeploymentEnvironment) bool { return e.Slug == slug }) {
		writeSample(w, environmentExistsSample)
		return
	}

	environment := NewEnvironment(Environment.WithName(body.Name), Environment.WithType(body.EnvironmentType.Name))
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

// environmentSlug is the slug Bitbucket makes from an environment's name: lowercase, with each space a
// hyphen, so "My Review App" is my-review-app and "Production " is production-.
func environmentSlug(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), " ", "-")
}

// capitalised returns name with its first letter in capitals, as Bitbucket names a category.
func capitalised(name string) string {
	first, size := utf8.DecodeRuneInString(name)
	if size == 0 {
		return name
	}

	return string(unicode.ToUpper(first)) + name[size:]
}
