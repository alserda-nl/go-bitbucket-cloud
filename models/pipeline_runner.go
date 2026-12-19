package models

import "time"

// PipelineRunner is a self-hosted runner of a workspace or a repository: a machine of its owner's that runs
// the pipeline steps whose runs-on labels it has.
type PipelineRunner struct {
	// CreatedOn is when the runner was created.
	CreatedOn time.Time `json:"created_on"`
	// Labels are the runner's labels: Bitbucket adds self.hosted, and linux when no platform label is
	// given, drops a repeated one and orders them its own way.
	Labels []string `json:"labels"`
	// Name is the runner's name.
	Name string `json:"name"`
	// OAuthClient is how the runner logs in to Bitbucket.
	OAuthClient PipelineRunnerOAuthClient `json:"oauth_client"`
	// State is the runner's state as Bitbucket last saw it.
	State PipelineRunnerState `json:"state"`
	// UpdatedOn is when the runner last changed.
	UpdatedOn time.Time `json:"updated_on"`
	// UUID is the runner's UUID.
	UUID UUID `json:"uuid"`
}

// PipelineRunnerOAuthClient is the OAuth client a runner logs in with.
type PipelineRunnerOAuthClient struct {
	// Audience is the audience its tokens are for.
	Audience string `json:"audience"`
	// ID is the client's ID.
	ID string `json:"id"`
	// Secret is the client's secret, only in a runner's create answer.
	Secret string `json:"secret,omitempty"`
	// TokenEndpoint is where the runner gets its tokens.
	TokenEndpoint string `json:"token_endpoint"`
}

// PipelineRunnerState is a runner's state.
type PipelineRunnerState struct {
	// Cordoned is true when the runner takes no new steps.
	Cordoned bool `json:"cordoned"`
	// Status is the runner's status, such as "UNREGISTERED" before it first connects, or "ONLINE".
	Status string `json:"status"`
	// UpdatedOn is when the state last changed.
	UpdatedOn time.Time `json:"updated_on"`
	// Version is the runner's software version: a read always holds it, the list and an update's answer
	// only once a runner process registered, and then with Current alone.
	Version *PipelineRunnerVersion `json:"version,omitempty"`
}

// PipelineRunnerVersion is a runner's software version.
type PipelineRunnerVersion struct {
	// Version is the version Bitbucket names, such as "8.0.0".
	Version string `json:"version,omitempty"`
	// Current is the version the registered runner process runs.
	Current string `json:"current,omitempty"`
}

// PipelineRunnerRequest is what a runner's create and update send.
type PipelineRunnerRequest struct {
	// Name is the runner's name, 1 to 50 UTF-16 code units, as Bitbucket counts: a character beyond
	// U+FFFF, as most emoji are, counts as two.
	Name string `json:"name"`
	// Labels take one platform label and at most 10 custom labels of lowercase letters, digits and dots.
	// Bitbucket adds self.hosted, and linux when no platform label is given; an update without labels
	// resets them.
	Labels []string `json:"labels,omitempty"`
}
