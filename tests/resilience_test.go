package e2e

import (
	"net/http"
	"testing"
)

func TestResilience_ServerErrorsAreTriedAgain(t *testing.T) {
	// Three 503s with the default three retries: attempts 1 to 3 fail, attempt 4 succeeds.
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().bitbucket_answers_with_status_n_times(http.StatusServiceUnavailable, 3)

	when.the_project_is_read("ABC")

	then.the_project_is_returned("ABC").
		and().the_project_was_requested_n_times(4)
}

func TestResilience_RateLimitIsTriedAgain(t *testing.T) {
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().bitbucket_answers_with_status_n_times(http.StatusTooManyRequests, 1)

	when.the_project_is_read("ABC")

	then.the_project_is_returned("ABC").
		and().the_project_was_requested_n_times(2)
}

func TestResilience_ExhaustedRetriesReturnBitbucketsAnswer(t *testing.T) {
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().the_client_tries_again_at_most(2).
		and().bitbucket_answers_with_status_n_times(http.StatusServiceUnavailable, 3)

	when.the_project_is_read("ABC")

	then.bitbucket_answer_is_returned(http.StatusServiceUnavailable).
		and().the_project_was_requested_n_times(3)
}

func TestResilience_ABrokenConnectionIsTriedAgain(t *testing.T) {
	// Three broken connections with the default three retries: attempt 4 gets the answer.
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().the_connection_breaks_n_times(3)

	when.the_project_is_read("ABC")

	then.the_project_is_returned("ABC").
		and().the_project_was_requested_n_times(4)
}

func TestResilience_ExhaustedRetriesReturnTheBrokenConnection(t *testing.T) {
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().the_client_tries_again_at_most(2).
		and().the_connection_breaks_n_times(3)

	when.the_project_is_read("ABC")

	then.the_broken_connection_is_returned().
		and().the_project_was_requested_n_times(3)
}

func TestResilience_NotFoundIsNotTriedAgain(t *testing.T) {
	given, when, then := newResilienceStage(t)

	given.the_client_tries_again_at_most(3)

	when.the_project_is_read("ABC")

	then.bitbucket_answer_is_returned(http.StatusNotFound).
		and().the_project_was_requested_n_times(1)
}

func TestResilience_EveryAttemptIsLogged(t *testing.T) {
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().bitbucket_answers_with_status_n_times(http.StatusServiceUnavailable, 1)

	when.the_project_is_read("ABC")

	then.the_log_has_a_line_per_attempt(
		"method=GET path=/2.0/workspaces/acme/projects/ABC attempt=1",
		"method=GET path=/2.0/workspaces/acme/projects/ABC attempt=2",
	)
}

func TestResilience_ABrokenConnectionShowsInTheLog(t *testing.T) {
	// The read succeeds, so the log is the only place that shows its first attempt broke.
	given, when, then := newResilienceStage(t)

	given.a_project("ABC").
		and().the_connection_breaks_n_times(1)

	when.the_project_is_read("ABC")

	then.the_log_has_a_line_per_attempt(
		"level=WARN msg=\"bitbucket request\" method=GET path=/2.0/workspaces/acme/projects/ABC attempt=1",
		"level=DEBUG msg=\"bitbucket request\" method=GET path=/2.0/workspaces/acme/projects/ABC attempt=2",
	)
}

func TestResilience_AWriteIsNotSentAgainAfterAServerError(t *testing.T) {
	// Bitbucket can have made the commit, branch or restriction before it answered the 5xx.
	for _, write := range objectWrites() {
		t.Run(write.name, func(t *testing.T) {
			given, when, then := newResilienceStage(t)

			given.a_repository_with_a_commit("website").
				and().bitbucket_answers_with_status_n_times(http.StatusServiceUnavailable, 1)

			when.the_write_is_sent(write)

			then.bitbucket_answer_is_returned(http.StatusServiceUnavailable).
				and().the_write_was_sent_n_times(write, 1)
		})
	}
}

func TestResilience_AWriteIsNotSentAgainAfterABrokenConnection(t *testing.T) {
	// Bitbucket can have made the commit, branch or restriction before the connection broke.
	for _, write := range objectWrites() {
		t.Run(write.name, func(t *testing.T) {
			given, when, then := newResilienceStage(t)

			given.a_repository_with_a_commit("website").
				and().the_connection_breaks_n_times(1)

			when.the_write_is_sent(write)

			then.the_broken_connection_is_returned().
				and().the_write_was_sent_n_times(write, 1)
		})
	}
}

func TestResilience_AWriteIsSentAgainAfterARateLimit(t *testing.T) {
	for _, write := range objectWrites() {
		t.Run(write.name, func(t *testing.T) {
			given, when, then := newResilienceStage(t)

			given.a_repository_with_a_commit("website").
				and().bitbucket_answers_with_status_n_times(http.StatusTooManyRequests, 1)

			when.the_write_is_sent(write)

			then.the_write_succeeded().
				and().the_write_was_sent_n_times(write, 2)
		})
	}
}
