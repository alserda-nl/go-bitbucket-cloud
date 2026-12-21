package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"
	"slices"
	"time"
	"unicode/utf16"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The runner service's refusals: a runner it does not have, and a runner's name or labels.
var (
	//go:embed samples/errors/runner-not-found.json
	runnerNotFoundSample []byte
	//go:embed samples/errors/runner-name-missing.json
	runnerNameMissingSample []byte
	//go:embed samples/errors/runner-name-empty.json
	runnerNameEmptySample []byte
	//go:embed samples/errors/runner-name-too-long.json
	runnerNameTooLongSample []byte
	//go:embed samples/errors/runner-label-not-allowed.json
	runnerLabelNotAllowedSample []byte
	//go:embed samples/errors/runner-platform-labels.json
	runnerPlatformLabelsSample []byte
	//go:embed samples/errors/runner-custom-labels.json
	runnerCustomLabelsSample []byte
	//go:embed samples/errors/repository-runner-name-missing.json
	repositoryRunnerNameMissingSample []byte
)

// repositoryRunnersNotFoundSample is Bitbucket's own 404 to a runner path of a repository that is not there.
//
//go:embed samples/errors/repository-runners-not-found.json
var repositoryRunnersNotFoundSample []byte

// A runner's limits, the name's counted in UTF-16 units, and the labels Bitbucket adds.
const (
	runnerNameLength      = 50
	runnerCustomLabels    = 10
	runnerSelfHosted      = "self.hosted"
	runnerDefaultPlatform = "linux"
)

// runnerRequest is the body of a runner's create and update; Name is nil when the body leaves it out.
type runnerRequest struct {
	// Name is the runner's name.
	Name *string `json:"name"`
	// Labels are the runner's labels.
	Labels []string `json:"labels"`
}

// runnerRoutes returns the routes of a workspace's runners and of a repository's.
func (s *Server) runnerRoutes() map[string]http.HandlerFunc {
	const (
		runners           = "/2.0/workspaces/{workspace}/pipelines-config/runners"
		runner            = runners + "/{runner_uuid}"
		repositoryRunners = "/2.0/repositories/{workspace}/{repo_slug}/pipelines-config/runners"
		repositoryRunner  = repositoryRunners + "/{runner_uuid}"
	)

	return map[string]http.HandlerFunc{
		"GET " + runners:             s.workspaceRoute(s.handleListRunners),
		"POST " + runners:            s.workspaceRoute(s.handleCreateRunner),
		"GET " + runner:              s.workspaceRoute(s.handleRunner),
		"PUT " + runner:              s.workspaceRoute(s.handleRunner),
		"DELETE " + runner:           s.workspaceRoute(s.handleRunner),
		"GET " + repositoryRunners:   s.repositoryRoute(repositoryRunnersNotFoundSample, handleListRepositoryRunners),
		"POST " + repositoryRunners:  s.repositoryRoute(repositoryRunnersNotFoundSample, handleCreateRepositoryRunner),
		"GET " + repositoryRunner:    s.repositoryRoute(repositoryRunnersNotFoundSample, handleRepositoryRunner),
		"PUT " + repositoryRunner:    s.repositoryRoute(repositoryRunnersNotFoundSample, handleRepositoryRunner),
		"DELETE " + repositoryRunner: s.repositoryRoute(repositoryRunnersNotFoundSample, handleRepositoryRunner),
	}
}

// handleCreateRunner creates a runner in the workspace.
func (s *Server) handleCreateRunner(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	s.runners[workspace.UUID] = createRunner(w, r, s.runners[workspace.UUID], runnerNameMissingSample)
}

// handleRunner serves a read, an update and a delete of a workspace's runner.
func (s *Server) handleRunner(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	s.runners[workspace.UUID] = serveRunner(w, r, s.runners[workspace.UUID], runnerNameMissingSample)
}

// handleCreateRepositoryRunner creates a runner in the repository, whose delete takes it along.
func handleCreateRepositoryRunner(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	repository.runners = createRunner(w, r, repository.runners, repositoryRunnerNameMissingSample)
}

// handleRepositoryRunner serves a read, an update and a delete of a repository's runner.
func handleRepositoryRunner(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	repository.runners = serveRunner(w, r, repository.runners, repositoryRunnerNameMissingSample)
}

// handleListRepositoryRunners lists a repository's runners, which the workspace's list leaves out.
func handleListRepositoryRunners(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	listRunners(w, r, repository.runners)
}

// createRunner adds a runner with the body's name and labels to runners and answers it with its OAuth
// client's secret, which no other answer holds; a body without a name answers nameMissing.
func createRunner(w http.ResponseWriter, r *http.Request, runners []models.PipelineRunner, nameMissing []byte) []models.PipelineRunner {
	request, ok := decodeBody[runnerRequest](w, r, "runner")
	if !ok {
		return runners
	}

	labels, refusal := checkRunner(request, nameMissing)
	if refusal != nil {
		writeSample(w, refusal)
		return runners
	}

	runner := NewRunner()
	id := nextID()
	now := time.Now().UTC()
	runner.Name = *request.Name
	runner.Labels = labels
	runner.OAuthClient.ID = fmt.Sprintf("client-id-%d", id)
	runner.CreatedOn, runner.UpdatedOn, runner.State.UpdatedOn = now, now, now

	answer := runner
	answer.OAuthClient.Secret = fmt.Sprintf("fake-runner-secret-%d", id)
	writeJSON(w, http.StatusOK, answer)

	return append(runners, runner)
}

// serveRunner serves a read, an update and a delete of the runner the path names among runners, and
// returns runners as they are after it; an update without a name answers nameMissing.
func serveRunner(w http.ResponseWriter, r *http.Request, runners []models.PipelineRunner, nameMissing []byte) []models.PipelineRunner {
	uuid := r.PathValue("runner_uuid")
	index := slices.IndexFunc(runners, func(runner models.PipelineRunner) bool { return runner.UUID == uuid })
	if index < 0 {
		writeChangedSample(w, runnerNotFoundSample, func(body map[string]any) {
			body["message"] = fmt.Sprintf("Runner with the uuid %s not found.", uuid)
		})

		return runners
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, runners[index])
	case http.MethodPut:
		updateRunner(w, r, &runners[index], nameMissing)
	default:
		runners = slices.Delete(runners, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	}

	return runners
}

// updateRunner stores the body's name and labels in runner and answers the runner as it was, without
// its version, as Bitbucket often does. A body's state is ignored, as Bitbucket ignores it.
func updateRunner(w http.ResponseWriter, r *http.Request, runner *models.PipelineRunner, nameMissing []byte) {
	request, ok := decodeBody[runnerRequest](w, r, "runner")
	if !ok {
		return
	}

	labels, refusal := checkRunner(request, nameMissing)
	if refusal != nil {
		writeSample(w, refusal)
		return
	}

	before := *runner
	before.State.Version = nil
	runner.Name = *request.Name
	runner.Labels = labels
	runner.UpdatedOn = time.Now().UTC()
	writeJSON(w, http.StatusOK, before)
}

// checkRunner returns the labels Bitbucket stores for a runner's request, without repeats, with
// self.hosted added when missing and linux when no platform is named, or the sample refusing it:
// nameMissing for a request without a name.
func checkRunner(request runnerRequest, nameMissing []byte) ([]string, []byte) {
	switch {
	case request.Name == nil:
		return nil, nameMissing
	case *request.Name == "":
		return nil, runnerNameEmptySample
	case len(utf16.Encode([]rune(*request.Name))) > runnerNameLength:
		return nil, runnerNameTooLongSample
	}

	labels := []string{}
	platforms, custom := 0, 0
	for _, label := range request.Labels {
		if slices.Contains(labels, label) {
			continue
		}

		labels = append(labels, label)
		switch {
		case label == runnerSelfHosted:
		case isPlatformLabel(label):
			platforms++
		case !customLabelAllowed(label):
			return nil, runnerLabelNotAllowedSample
		default:
			custom++
		}
	}

	switch {
	case platforms > 1:
		return nil, runnerPlatformLabelsSample
	case custom > runnerCustomLabels:
		return nil, runnerCustomLabelsSample
	}

	if !slices.Contains(labels, runnerSelfHosted) {
		labels = append(labels, runnerSelfHosted)
	}

	if platforms == 0 {
		labels = append(labels, runnerDefaultPlatform)
	}

	return labels, nil
}

// isPlatformLabel reports whether label names a runner's platform, of which a runner has one.
func isPlatformLabel(label string) bool {
	return slices.Contains([]string{runnerDefaultPlatform, "linux.shell", "linux.arm64", "windows", "macos"}, label)
}

// customLabelAllowed reports whether a custom label has only lowercase letters, digits and dots.
func customLabelAllowed(label string) bool {
	if label == "" {
		return false
	}

	for _, char := range label {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '.' {
			return false
		}
	}

	return true
}
