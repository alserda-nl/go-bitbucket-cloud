package fakebitbucket

import (
	_ "embed"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// pipelineScheduleSample is Bitbucket's answer for a schedule, which NewSchedule starts from.
//
//go:embed samples/pipeline-schedule.json
var pipelineScheduleSample []byte

// The error answers of the schedule endpoints.
var (
	//go:embed samples/errors/schedule-not-found.json
	scheduleNotFoundSample []byte
	//go:embed samples/errors/schedule-request-invalid.json
	scheduleRequestInvalidSample []byte
	//go:embed samples/errors/schedule-reference-type-unsupported.json
	scheduleReferenceTypeUnsupportedSample []byte
	//go:embed samples/errors/schedule-cron-invalid.json
	scheduleCronInvalidSample []byte
	//go:embed samples/errors/schedule-limit-reached.json
	scheduleLimitReachedSample []byte
	//go:embed samples/errors/schedule-server-error.json
	scheduleServerErrorSample []byte
)

// The number of schedules a repository holds, and the page sizes of their list.
const (
	// schedulesLimit is how many schedules a repository holds at most.
	schedulesLimit = 100
	// schedulesDefaultPage is the list's page size when none is asked, which holds them all.
	schedulesDefaultPage = schedulesLimit
	// schedulesLargestPage is the largest page size the list takes: Bitbucket takes one larger than the
	// schedules a repository holds.
	schedulesLargestPage = math.MaxInt
)

// scheduleTargetType is the type of every schedule's target.
const scheduleTargetType = "pipeline_ref_target"

// NewSchedule returns an enabled schedule of a custom pipeline on main as Bitbucket answers one, with a
// UUID no other builder call returns. It stores nothing: SeedSchedule puts it in a fake.
func NewSchedule() models.PipelineSchedule {
	var schedule models.PipelineSchedule
	decodeSample(pipelineScheduleSample, &schedule)

	schedule.UUID = uuidFor(nextID())

	return schedule
}

// SeedSchedule stores a schedule in a repository, as if it existed in Bitbucket, and returns it. It
// panics when SeedRepository did not store that repository first.
func (s *Server) SeedSchedule(repository models.Repository, schedule models.PipelineSchedule) models.PipelineSchedule {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedSchedule", repository)
	stored.schedules = append(stored.schedules, schedule)

	return schedule
}

// scheduleRequest is the body of a schedule's create and update; a field the body leaves out is nil.
type scheduleRequest struct {
	// CronPattern is the schedule's Quartz cron pattern.
	CronPattern string `json:"cron_pattern"`
	// Enabled turns the schedule on or off.
	Enabled *bool `json:"enabled"`
	// Target is the branch and the pipeline the schedule runs.
	Target *struct {
		// RefName is the branch's name.
		RefName string `json:"ref_name"`
		// RefType is the reference's type.
		RefType string `json:"ref_type"`
		// Selector picks the pipeline.
		Selector *models.PipelineSelector `json:"selector"`
	} `json:"target"`
}

// handleCreateSchedule creates a schedule in the repository the path names and answers 201, an enabled
// one when the body leaves enabled out, as Bitbucket does; scheduleRefusal says what it refuses.
func (s *Server) handleCreateSchedule(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[scheduleRequest](w, r, "schedule")
	if !ok {
		return
	}

	if refusal := scheduleRefusal(body, len(repository.schedules)); refusal != nil {
		writeSample(w, refusal)
		return
	}

	schedule := NewSchedule()
	schedule.CreatedOn = time.Now().UTC()
	schedule.UpdatedOn = schedule.CreatedOn
	schedule.CronPattern = body.CronPattern
	schedule.Enabled = body.Enabled == nil || *body.Enabled
	schedule.Target = models.PipelineScheduleTarget{
		RefName:  body.Target.RefName,
		RefType:  body.Target.RefType,
		Selector: *body.Target.Selector,
		Type:     scheduleTargetType,
	}

	repository.schedules = append(repository.schedules, schedule)

	writeJSON(w, http.StatusCreated, schedule)
}

// scheduleRefusal returns Bitbucket's answer to the create of body in a repository that holds count
// schedules, or nil when it takes it: a target that is not a branch answers 400, one without a
// selector 500.
func scheduleRefusal(body scheduleRequest, count int) []byte {
	switch {
	case body.Target == nil || body.CronPattern == "":
		return scheduleRequestInvalidSample
	case body.Target.RefType != "branch":
		return scheduleReferenceTypeUnsupportedSample
	case body.Target.Selector == nil:
		return scheduleServerErrorSample
	case !quartzPattern(body.CronPattern):
		return scheduleCronInvalidSample
	case count >= schedulesLimit:
		return scheduleLimitReachedSample
	default:
		return nil
	}
}

// quartzPattern reports whether pattern has the form of a Quartz cron pattern, which the fake checks
// only in part: six or seven fields, "?" in exactly one of day-of-month and day-of-week.
func quartzPattern(pattern string) bool {
	fields := strings.Fields(pattern)
	if len(fields) != 6 && len(fields) != 7 {
		return false
	}

	// The fields are seconds, minutes, hours, day-of-month, month, day-of-week and an optional year.
	return (fields[3] == "?") != (fields[5] == "?")
}

// handleGetSchedule answers the schedule the path names.
func (s *Server) handleGetSchedule(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	uuid := r.PathValue("schedule_uuid")
	index := repository.scheduleIndex(uuid)
	if index < 0 {
		writeScheduleNotFound(w, uuid, repository)
		return
	}

	writeJSON(w, http.StatusOK, repository.schedules[index])
}

// handleUpdateSchedule turns the schedule the path names on or off and answers it. Bitbucket answers
// 200 to a new cron pattern or target without storing it, and keeps updated_on at the create's time.
func (s *Server) handleUpdateSchedule(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index := repository.scheduleIndex(r.PathValue("schedule_uuid"))
	if index < 0 {
		handleNoRecordedAnswer(w, r, "an update of a schedule the repository does not have")
		return
	}

	body, ok := decodeBody[scheduleRequest](w, r, "schedule")
	if !ok {
		return
	}

	schedule := &repository.schedules[index]
	if body.Enabled != nil {
		schedule.Enabled = *body.Enabled
	}

	writeJSON(w, http.StatusOK, schedule)
}

// handleDeleteSchedule deletes the schedule the path names and answers 204, for one that is not there
// too, as Bitbucket does.
func (s *Server) handleDeleteSchedule(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if index := repository.scheduleIndex(r.PathValue("schedule_uuid")); index >= 0 {
		repository.schedules = slices.Delete(repository.schedules, index, index+1)
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleListSchedules lists the repository's schedules, the oldest first.
func (s *Server) handleListSchedules(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	writePage(w, r, anys(repository.schedules), schedulesDefaultPage, schedulesLargestPage)
}

// scheduleIndex returns the index of the repository's schedule with uuid, in any case, or -1.
func (r *storedRepository) scheduleIndex(uuid string) int {
	return slices.IndexFunc(r.schedules, func(schedule models.PipelineSchedule) bool {
		return strings.EqualFold(schedule.UUID, uuid)
	})
}

// writeScheduleNotFound answers Bitbucket's 404 for a schedule the repository does not have, which names
// the schedule, the workspace and the repository by their UUIDs.
func writeScheduleNotFound(w http.ResponseWriter, uuid string, repository *storedRepository) {
	writeChangedSample(w, scheduleNotFoundSample, func(body map[string]any) {
		failure := body["error"].(map[string]any)
		failure["data"].(map[string]any)["arguments"] = map[string]any{uuidField: uuid}
		failure["detail"] = fmt.Sprintf("Schedule %s does not exist for account %s, repo %s.", uuid, repository.repository.Workspace.UUID, repository.repository.UUID)
	})
}
