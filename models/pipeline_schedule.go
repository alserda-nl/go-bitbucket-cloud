package models

import (
	"encoding/json"
	"time"
)

// The types Bitbucket gives a schedule and its target, which a create names too.
const (
	pipelineScheduleType  = "pipeline_schedule"
	pipelineRefTargetType = "pipeline_ref_target"
)

// PipelineSchedule is a repository's schedule, which runs a pipeline of a branch at the times its cron
// pattern names.
type PipelineSchedule struct {
	// CreatedOn is when the schedule was created.
	CreatedOn time.Time `json:"created_on"`
	// CronPattern is the schedule's Quartz cron pattern, kept as it was sent, spaces included.
	CronPattern string `json:"cron_pattern"`
	// Enabled is true while the schedule runs its pipeline.
	Enabled bool `json:"enabled"`
	// Target is the branch and the pipeline the schedule runs.
	Target PipelineScheduleTarget `json:"target"`
	// Type is "pipeline_schedule".
	Type string `json:"type"`
	// UpdatedOn is the create's time: Bitbucket keeps it through every update.
	UpdatedOn time.Time `json:"updated_on"`
	// UUID is the schedule's UUID.
	UUID UUID `json:"uuid"`
}

// PipelineScheduleTarget is the branch and the pipeline a schedule runs. Bitbucket checks neither: it
// takes a branch or a custom pipeline that does not exist.
type PipelineScheduleTarget struct {
	// RefName is the branch's name.
	RefName string `json:"ref_name"`
	// RefType is "branch": Bitbucket refuses a schedule of any other type with 400.
	RefType string `json:"ref_type"`
	// Selector picks the pipeline from the branch's pipelines file.
	Selector PipelineSelector `json:"selector"`
	// Type is "pipeline_ref_target".
	Type string `json:"type"`
}

// PipelineSelector picks a pipeline from a pipelines file: the default one, a custom one by its name,
// or one of the branches section by its pattern.
type PipelineSelector struct {
	// Pattern is the custom pipeline's name or the branches section's pattern; empty for the default.
	Pattern string `json:"pattern,omitempty"`
	// Type is "default", "custom" or "branches".
	Type string `json:"type"`
}

// PipelineScheduleRequest is what a create of a schedule sends. A target without a selector answers 500.
type PipelineScheduleRequest struct {
	// CronPattern is a Quartz cron pattern of six or seven fields, with "?" as exactly one of
	// day-of-month and day-of-week: "0 0 * * * ? *" runs hourly.
	CronPattern string
	// Enabled is always sent: a create without it makes an enabled schedule.
	Enabled bool
	// Target is the branch and the pipeline to run; its Type is filled in.
	Target PipelineScheduleTarget
}

// MarshalJSON sends the request with the schedule's and the target's types.
func (r PipelineScheduleRequest) MarshalJSON() ([]byte, error) {
	target := r.Target
	target.Type = pipelineRefTargetType

	return json.Marshal(struct {
		CronPattern string                 `json:"cron_pattern"`
		Enabled     bool                   `json:"enabled"`
		Target      PipelineScheduleTarget `json:"target"`
		Type        string                 `json:"type"`
	}{
		CronPattern: r.CronPattern,
		Enabled:     r.Enabled,
		Target:      target,
		Type:        pipelineScheduleType,
	})
}

// PipelineScheduleUpdate is what an update of a schedule sends: Bitbucket changes only whether it is
// enabled, and answers 200 to a new cron pattern or target without storing it.
type PipelineScheduleUpdate struct {
	// Enabled turns the schedule on or off.
	Enabled bool `json:"enabled"`
}
