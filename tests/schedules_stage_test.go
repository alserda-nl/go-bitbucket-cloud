package e2e

import (
	"fmt"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type scheduleStage struct {
	stage

	client *client.Client

	repository models.Repository
	schedule   *models.PipelineSchedule
	created    *models.PipelineSchedule
	schedules  []models.PipelineSchedule
	err        error
}

func newScheduleStage(t *testing.T) (*scheduleStage, *scheduleStage, *scheduleStage) {
	s := &scheduleStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *scheduleStage) and() *scheduleStage { return s }

func (s *scheduleStage) a_repository() *scheduleStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

func (s *scheduleStage) n_schedules_in_the_repository(count int) *scheduleStage {
	for range count {
		s.fake.SeedSchedule(s.repository, fakebitbucket.NewSchedule())
	}

	return s
}

func (s *scheduleStage) a_schedule_is_created(cronPattern string, target models.PipelineScheduleTarget) *scheduleStage {
	s.created, s.err = s.client.Pipelines.CreateSchedule(s.t.Context(), s.workspace.Slug, s.repository.Slug, models.PipelineScheduleRequest{
		CronPattern: cronPattern,
		Enabled:     true,
		Target:      target,
	})
	return s
}

func (s *scheduleStage) a_schedule_of_the_custom_pipeline_is_created(pipeline, cronPattern string) *scheduleStage {
	return s.a_schedule_is_created(cronPattern, models.PipelineScheduleTarget{
		RefName: "main",
		RefType: "branch",
		Selector: models.PipelineSelector{
			Pattern: pipeline,
			Type:    "custom",
		},
	})
}

func (s *scheduleStage) a_schedule_of_the_tag_is_created(tag string) *scheduleStage {
	return s.a_schedule_is_created("0 0 3 * * ? *", models.PipelineScheduleTarget{
		RefName: tag,
		RefType: "tag",
		Selector: models.PipelineSelector{
			Pattern: tag,
			Type:    "tags",
		},
	})
}

func (s *scheduleStage) the_schedule_is_read() *scheduleStage {
	s.require.NotNil(s.created, "the schedule's create")
	s.schedule, s.err = s.client.Pipelines.GetSchedule(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.created.UUID)
	return s
}

func (s *scheduleStage) the_schedule_is_disabled() *scheduleStage {
	s.require.NotNil(s.created, "the schedule's create")
	_, s.err = s.client.Pipelines.UpdateSchedule(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.created.UUID, models.PipelineScheduleUpdate{Enabled: false})
	return s
}

func (s *scheduleStage) the_schedule_is_deleted() *scheduleStage {
	s.require.NotNil(s.created, "the schedule's create")
	s.err = s.client.Pipelines.DeleteSchedule(s.t.Context(), s.workspace.Slug, s.repository.Slug, s.created.UUID)
	return s
}

func (s *scheduleStage) the_schedules_are_listed_two_a_page() *scheduleStage {
	s.schedules, s.err = s.client.Pipelines.ListSchedules(s.t.Context(), s.workspace.Slug, s.repository.Slug, client.WithPageSize(2))
	return s
}

func (s *scheduleStage) the_schedule_runs_the_custom_pipeline_at(pipeline, cronPattern string) *scheduleStage {
	s.require.NoError(s.err)
	s.assert.Equal(cronPattern, s.schedule.CronPattern)
	s.assert.Equal(models.PipelineScheduleTarget{
		RefName: "main",
		RefType: "branch",
		Selector: models.PipelineSelector{
			Pattern: pipeline,
			Type:    "custom",
		},
		Type: "pipeline_ref_target",
	}, s.schedule.Target)
	return s
}

func (s *scheduleStage) the_schedule_is_enabled(enabled bool) *scheduleStage {
	s.require.NoError(s.err)
	s.assert.Equal(enabled, s.schedule.Enabled)
	return s
}

func (s *scheduleStage) the_schedule_is_not_found() *scheduleStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *scheduleStage) the_call_succeeded() *scheduleStage {
	s.assert.NoError(s.err)
	return s
}

func (s *scheduleStage) the_call_is_refused_with(status int) *scheduleStage {
	s.checkRefusedWith(s.err, status)
	return s
}

func (s *scheduleStage) n_schedules_are_listed(count int) *scheduleStage {
	s.require.NoError(s.err)
	s.assert.Len(s.schedules, count)
	return s
}

func (s *scheduleStage) the_list_took_n_pages(count int) *scheduleStage {
	s.checkRequestCount(fmt.Sprintf("/2.0/repositories/%s/pipelines_config/schedules", s.repository.FullName), count)
	return s
}
