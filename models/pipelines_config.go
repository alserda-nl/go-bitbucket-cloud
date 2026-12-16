package models

// PipelinesConfig is a repository's pipelines setting: whether its pipelines run.
type PipelinesConfig struct {
	// Enabled is true when the repository's pipelines run.
	Enabled bool `json:"enabled"`
	// Repository is the repository, in the short form another object embeds.
	Repository Repository `json:"repository"`
	// Type is "repository_pipelines_configuration".
	Type string `json:"type"`
}

// PipelinesConfigRequest is what a change of a repository's pipelines setting sends.
type PipelinesConfigRequest struct {
	// Enabled switches the repository's pipelines on or off.
	Enabled bool `json:"enabled"`
}
