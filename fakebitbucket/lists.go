package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The page sizes of the runners list.
const (
	// runnersDefaultPage is the list's page size when none is asked.
	runnersDefaultPage = 10
	// runnersLargestPage is the largest page size the fake's runners list takes; Bitbucket's takes it too.
	runnersLargestPage = 1000
)

// runnerSample is Bitbucket's answer for a workspace's runner, which NewRunner starts from.
//
//go:embed samples/runner.json
var runnerSample []byte

// NewRunner returns a runner as Bitbucket answers one, with a name and a UUID no other builder call
// returns. It stores nothing: SeedWorkspaceRunner or SeedRepositoryRunner puts it in a fake.
func NewRunner() models.PipelineRunner {
	var runner models.PipelineRunner
	decodeSample(runnerSample, &runner)

	id := nextID()
	runner.UUID = uuidFor(id)
	runner.Name = fmt.Sprintf("runner-%d", id)

	return runner
}

// SeedWorkspaceRunner stores a runner in a workspace, as if it existed in Bitbucket, and returns it. It
// panics when SeedWorkspace did not store that workspace first.
func (s *Server) SeedWorkspaceRunner(workspace models.Workspace, runner models.PipelineRunner) models.PipelineRunner {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: SeedWorkspaceRunner: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	s.runners[workspace.UUID] = append(s.runners[workspace.UUID], runner)

	return runner
}

// SeedRepositoryRunner stores a runner in a repository, as if it existed in Bitbucket, and returns it. It
// panics when SeedRepository did not store that repository first.
func (s *Server) SeedRepositoryRunner(repository models.Repository, runner models.PipelineRunner) models.PipelineRunner {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedRepositoryRunner", repository)
	stored.runners = append(stored.runners, runner)

	return runner
}

// handleListRunners lists a workspace's runners.
func (s *Server) handleListRunners(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	listRunners(w, r, s.runners[workspace.UUID])
}

// listRunners lists runners newest first, as Bitbucket does, each without its version, which
// Bitbucket's list holds only for a registered runner.
func listRunners(w http.ResponseWriter, r *http.Request, stored []models.PipelineRunner) {
	runners := make([]any, 0, len(stored))
	for i := len(stored) - 1; i >= 0; i-- {
		runner := stored[i]
		runner.State.Version = nil
		runners = append(runners, runner)
	}

	writePage(w, r, runners, runnersDefaultPage, runnersLargestPage)
}

// anys returns items as a list of values, the form writePage takes.
func anys[T any](items []T) []any {
	values := make([]any, len(items))
	for i, item := range items {
		values[i] = item
	}

	return values
}
