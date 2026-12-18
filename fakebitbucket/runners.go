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
)

// A runner's limits, its name's in UTF-16 units as Bitbucket counts, and the labels Bitbucket adds.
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

// runnerRoutes returns the routes of a workspace's runners.
func (s *Server) runnerRoutes() map[string]http.HandlerFunc {
	const (
		runners = "/2.0/workspaces/{workspace}/pipelines-config/runners"
		runner  = runners + "/{runner_uuid}"
	)

	return map[string]http.HandlerFunc{
		"GET " + runners:   s.workspaceRoute(s.handleListRunners),
		"POST " + runners:  s.workspaceRoute(s.handleCreateRunner),
		"GET " + runner:    s.workspaceRoute(s.handleRunner),
		"PUT " + runner:    s.workspaceRoute(s.handleRunner),
		"DELETE " + runner: s.workspaceRoute(s.handleRunner),
	}
}

// handleCreateRunner stores a runner with the body's name and labels and answers it with its OAuth
// client's secret, which no other answer holds.
func (s *Server) handleCreateRunner(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	request, ok := decodeBody[runnerRequest](w, r, "runner")
	if !ok {
		return
	}

	labels, refusal := runnerLabels(request)
	if refusal != nil {
		writeSample(w, refusal)
		return
	}

	runner := NewRunner()
	id := nextID()
	now := time.Now().UTC()
	runner.Name = *request.Name
	runner.Labels = labels
	runner.OAuthClient.ID = fmt.Sprintf("client-id-%d", id)
	runner.CreatedOn, runner.UpdatedOn, runner.State.UpdatedOn = now, now, now
	s.runners[workspace.UUID] = append(s.runners[workspace.UUID], runner)

	answer := runner
	answer.OAuthClient.Secret = fmt.Sprintf("fake-runner-secret-%d", id)
	writeJSON(w, http.StatusOK, answer)
}

// handleRunner serves a runner's read, update and delete.
func (s *Server) handleRunner(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	uuid := r.PathValue("runner_uuid")
	runners := s.runners[workspace.UUID]
	index := slices.IndexFunc(runners, func(runner models.PipelineRunner) bool { return runner.UUID == uuid })
	if index < 0 {
		writeChangedSample(w, runnerNotFoundSample, func(body map[string]any) {
			body["message"] = fmt.Sprintf("Runner with the uuid %s not found.", uuid)
		})

		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, runners[index])
	case http.MethodPut:
		updateRunner(w, r, &runners[index])
	default:
		s.runners[workspace.UUID] = slices.Delete(runners, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	}
}

// updateRunner stores the body's name and labels in runner and answers the runner as it was, without
// its version, as Bitbucket often does. A body's state is ignored, as Bitbucket ignores it.
func updateRunner(w http.ResponseWriter, r *http.Request, runner *models.PipelineRunner) {
	request, ok := decodeBody[runnerRequest](w, r, "runner")
	if !ok {
		return
	}

	labels, refusal := runnerLabels(request)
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

// runnerLabels returns the labels Bitbucket stores for a runner's request, without repeats, with
// self.hosted added when missing and linux when no platform is named, or the sample refusing it.
func runnerLabels(request runnerRequest) ([]string, []byte) {
	switch {
	case request.Name == nil:
		return nil, runnerNameMissingSample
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
