package client

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadingTransport_FailsOnlyWhenA2xxBreaksOff(t *testing.T) {
	cases := []struct {
		name          string
		status        int
		expectedError string
	}{
		{
			name:          "a 200",
			status:        http.StatusOK,
			expectedError: "reading the 200 answer: connection reset by peer",
		},
		{
			name:   "a redirect, whose headers say where to",
			status: http.StatusTemporaryRedirect,
		},
		{
			name:   "a 404",
			status: http.StatusNotFound,
		},
		{
			name:   "a 503, after which a PUT is sent again too",
			status: http.StatusServiceUnavailable,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			reading := &readingTransport{next: &recordingTransport{responses: []*http.Response{brokenResponse(testCase.status)}}}
			request, err := http.NewRequest(http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
			require.NoError(t, err)

			response, err := reading.RoundTrip(request)

			if testCase.expectedError != "" {
				assert.EqualError(t, err, testCase.expectedError, "RoundTrip should fail for %s that breaks off", testCase.name)
				return
			}

			require.NoError(t, err, "RoundTrip should return %s that breaks off", testCase.name)
			assert.Equal(t, testCase.status, response.StatusCode)
		})
	}
}

func TestReadingTransport_PassesAnAnswerWithoutABodyOn(t *testing.T) {
	client := newTestClient(t, &recordingTransport{responses: []*http.Response{{StatusCode: http.StatusNoContent}}})

	err := client.call(t.Context(), http.MethodDelete, []string{"2.0", "thing"}, nil, nil, nil)

	assert.NoError(t, err)
}

func TestReadingTransport_NamesTheCauseOfAContextThatEndsHalfway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := newTestClient(t, roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       unendingBody{ctx: req.Context()},
			}, nil
		}))
		ctx, cancel := context.WithTimeoutCause(t.Context(), time.Minute, errors.New("timeouts.create of 1m ran out"))
		defer cancel()

		err := client.call(ctx, http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

		assert.EqualError(t, err, "bitbucket: GET /2.0/thing: reading the 200 answer: context deadline exceeded: timeouts.create of 1m ran out")
	})
}

func TestReadingTransport_MakesTheLogNameAnAnswerThatBreaksOff(t *testing.T) {
	var log bytes.Buffer
	transport := &recordingTransport{responses: []*http.Response{
		brokenResponse(http.StatusOK),
		stubResponse(http.StatusOK, nil, "{}"),
	}}
	client, err := New(
		nil,
		WithHTTPClient(&http.Client{Transport: transport}),
		WithRetryWait(0),
		WithLogger(slog.New(slog.NewTextHandler(&log, nil))),
	)
	require.NoError(t, err)

	err = client.call(t.Context(), http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

	require.NoError(t, err)
	assert.Contains(t, log.String(), `level=WARN msg="bitbucket request" method=GET path=/2.0/thing attempt=1`)
	assert.Contains(t, log.String(), `error="reading the 200 answer: connection reset by peer"`)
}

// unendingBody is an answer's body that never ends, as long as the request's context does not.
type unendingBody struct {
	ctx context.Context
}

func (b unendingBody) Read([]byte) (int, error) {
	<-b.ctx.Done()

	return 0, b.ctx.Err()
}

func (unendingBody) Close() error {
	return nil
}
