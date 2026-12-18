package e2e

import (
	"net/http"
	"testing"
)

func TestSchedules_AScheduleIsCreatedReadDisabledAndDeleted(t *testing.T) {
	given, when, then := newScheduleStage(t)

	given.a_repository()

	when.a_schedule_of_the_custom_pipeline_is_created("nightly", "0 0 3 * * ? *").
		and().the_schedule_is_read()

	then.the_schedule_runs_the_custom_pipeline_at("nightly", "0 0 3 * * ? *").
		and().the_schedule_is_enabled(true)

	when.the_schedule_is_disabled().
		and().the_schedule_is_read()

	then.the_schedule_is_enabled(false)

	// Deleted, the schedule is not found any more; a second delete still succeeds.
	when.the_schedule_is_deleted().
		and().the_schedule_is_read()

	then.the_schedule_is_not_found()

	when.the_schedule_is_deleted()

	then.the_call_succeeded()
}

func TestSchedules_ATargetThatIsNotABranchIsRefused(t *testing.T) {
	given, when, then := newScheduleStage(t)

	given.a_repository()

	when.a_schedule_of_the_tag_is_created("v1")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestSchedules_ACronPatternWithoutAQuestionMarkIsRefused(t *testing.T) {
	given, when, then := newScheduleStage(t)

	given.a_repository()

	when.a_schedule_of_the_custom_pipeline_is_created("nightly", "0 0 3 * * * *")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestSchedules_ARepositoryHoldsAtMostAHundredSchedules(t *testing.T) {
	given, when, then := newScheduleStage(t)

	given.a_repository().
		and().n_schedules_in_the_repository(100)

	when.a_schedule_of_the_custom_pipeline_is_created("nightly", "0 0 3 * * ? *")

	then.the_call_is_refused_with(http.StatusForbidden)
}

func TestSchedules_AListPagesThroughEverySchedule(t *testing.T) {
	given, when, then := newScheduleStage(t)

	given.a_repository().
		and().n_schedules_in_the_repository(5)

	when.the_schedules_are_listed_two_a_page()

	then.n_schedules_are_listed(5).
		and().the_list_took_n_pages(3)
}
