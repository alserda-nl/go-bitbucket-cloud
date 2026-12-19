package fakebitbucket

import (
	_ "embed"
	"fmt"
	"net/http"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The page sizes of the webhooks and runners lists.
const (
	// hooksDefaultPage and runnersDefaultPage are the lists' page sizes when none is asked.
	hooksDefaultPage   = 10
	runnersDefaultPage = 10
	// hooksLargestPage is the largest page size the webhooks list takes: 101 answers 400.
	hooksLargestPage = 100
	// runnersLargestPage is the largest page size the fake's runners list takes; Bitbucket's takes it too.
	runnersLargestPage = 1000
)

// The samples NewWebhook and NewRunner start from: Bitbucket's answers for a workspace's webhook and
// for a workspace's runner.
var (
	//go:embed samples/webhook.json
	webhookSample []byte
	//go:embed samples/runner.json
	runnerSample []byte
)

// NewWebhook returns a workspace's webhook as Bitbucket answers one, with a UUID no other builder call
// returns. It stores nothing: SeedWorkspaceWebhook puts it in a fake.
func NewWebhook() models.WebhookSubscription {
	var webhook models.WebhookSubscription
	decodeSample(webhookSample, &webhook)

	webhook.UUID = uuidFor(nextID())

	return webhook
}

// NewRunner returns a workspace's runner as Bitbucket answers one, with a name and a UUID no other
// builder call returns. It stores nothing: SeedWorkspaceRunner puts it in a fake.
func NewRunner() models.PipelineRunner {
	var runner models.PipelineRunner
	decodeSample(runnerSample, &runner)

	id := nextID()
	runner.UUID = uuidFor(id)
	runner.Name = fmt.Sprintf("runner-%d", id)

	return runner
}

// SeedWorkspaceWebhook stores a webhook in a workspace, as if it existed in Bitbucket, and returns it. It
// panics when SeedWorkspace did not store that workspace first.
func (s *Server) SeedWorkspaceWebhook(workspace models.Workspace, webhook models.WebhookSubscription) models.WebhookSubscription {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.findWorkspace(workspace.UUID); !found {
		panic(fmt.Sprintf("fakebitbucket: SeedWorkspaceWebhook: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	s.hooks[workspace.UUID] = append(s.hooks[workspace.UUID], webhook)

	return webhook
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

// handleListWebhooks lists a workspace's webhooks, oldest first, without the page number and the size
// Bitbucket leaves out of this list.
func (s *Server) handleListWebhooks(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	writePage(w, r, anys(s.hooks[workspace.UUID]), hooksDefaultPage, hooksLargestPage, "page", "size")
}

// handleListRunners lists a workspace's runners, newest first as Bitbucket does, each without its
// version, which Bitbucket's list holds only for a registered runner.
func (s *Server) handleListRunners(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
	stored := s.runners[workspace.UUID]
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
