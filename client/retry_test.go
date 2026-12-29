package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryTransport_TriesAgainWhatTheAnswerAllows(t *testing.T) {
	cases := []struct {
		name             string
		method           string
		repeatable       bool
		unrepeatable     bool
		statuses         []int
		expectedStatus   int
		expectedAttempts int
	}{
		{
			name:             "a GET after 500, 502, 503 and 504",
			method:           http.MethodGet,
			statuses:         []int{500, 502, 503, 504, 200},
			expectedStatus:   http.StatusOK,
			expectedAttempts: 5,
		},
		{
			name:             "a POST after a 429",
			method:           http.MethodPost,
			statuses:         []int{429, 201},
			expectedStatus:   http.StatusCreated,
			expectedAttempts: 2,
		},
		{
			name:             "a POST not after a 5xx, which can come after Bitbucket did the work",
			method:           http.MethodPost,
			statuses:         []int{500, 201},
			expectedStatus:   http.StatusInternalServerError,
			expectedAttempts: 1,
		},
		{
			name:             "a POST after a 5xx when it can be sent twice, as the token request",
			method:           http.MethodPost,
			repeatable:       true,
			statuses:         []int{503, 200},
			expectedStatus:   http.StatusOK,
			expectedAttempts: 2,
		},
		{
			name:             "a PUT after a 503",
			method:           http.MethodPut,
			statuses:         []int{503, 200},
			expectedStatus:   http.StatusOK,
			expectedAttempts: 2,
		},
		{
			name:             "a PUT that moves its object after a 429",
			method:           http.MethodPut,
			unrepeatable:     true,
			statuses:         []int{429, 200},
			expectedStatus:   http.StatusOK,
			expectedAttempts: 2,
		},
		{
			name:             "a PUT that moves its object not after a 5xx, which would go to the address it left",
			method:           http.MethodPut,
			unrepeatable:     true,
			statuses:         []int{503, 200},
			expectedStatus:   http.StatusServiceUnavailable,
			expectedAttempts: 1,
		},
		{
			name:             "nothing after a 404",
			method:           http.MethodGet,
			statuses:         []int{404, 200},
			expectedStatus:   http.StatusNotFound,
			expectedAttempts: 1,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				responses := make([]*http.Response, 0, len(testCase.statuses))
				for _, status := range testCase.statuses {
					responses = append(responses, stubResponse(status, nil, ""))
				}

				ctx := t.Context()
				if testCase.unrepeatable {
					ctx = withUnrepeatable(ctx)
				}

				next := &recordingTransport{responses: responses}
				request, err := http.NewRequestWithContext(ctx, testCase.method, "https://api.bitbucket.org/2.0/thing", nil)
				require.NoError(t, err)

				retries := newRetries(next, 4)
				retries.repeatable = testCase.repeatable

				response, err := retries.RoundTrip(request)
				require.NoError(t, err)

				assert.Equal(t, testCase.expectedStatus, response.StatusCode, "RoundTrip(%s) answering %v returned the wrong answer", testCase.method, testCase.statuses)
				assert.Len(t, next.requests, testCase.expectedAttempts, "RoundTrip(%s) answering %v sent the wrong number of attempts", testCase.method, testCase.statuses)
			})
		})
	}
}

func TestRetryTransport_A429DoesNotCountAsARetryAfterA5xx(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		responses := make([]*http.Response, 0, 7)
		for _, status := range []int{429, 503, 429, 429, 503, 429, 200} {
			responses = append(responses, stubResponse(status, nil, ""))
		}
		next := &recordingTransport{responses: responses}
		request, err := http.NewRequest(http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
		require.NoError(t, err)

		response, err := newRetries(next, 2).RoundTrip(request)
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, response.StatusCode)
		assert.Len(t, next.requests, 7)
	})
}

func TestRetryTransport_StopsAfterMaxRetries(t *testing.T) {
	next := &recordingTransport{responses: []*http.Response{stubResponse(http.StatusServiceUnavailable, nil, "")}}
	request, err := http.NewRequest(http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
	require.NoError(t, err)

	response, err := newRetries(next, 2).RoundTrip(request)
	require.NoError(t, err)

	assert.Equal(t, http.StatusServiceUnavailable, response.StatusCode)
	assert.Len(t, next.requests, 3)
}

func TestRetryTransport_NumbersTheAttemptsAndSendsTheBodyAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		next := &recordingTransport{responses: []*http.Response{
			stubResponse(http.StatusTooManyRequests, nil, ""),
			stubResponse(http.StatusServiceUnavailable, nil, ""),
			stubResponse(http.StatusOK, nil, ""),
		}}
		request, err := http.NewRequest(http.MethodPut, "https://api.bitbucket.org/2.0/thing", strings.NewReader(`{"a": 1}`))
		require.NoError(t, err)

		_, err = newRetries(next, 3).RoundTrip(request)
		require.NoError(t, err)

		assert.Equal(t, []string{`{"a": 1}`, `{"a": 1}`, `{"a": 1}`}, next.bodies)
		for i, sent := range next.requests {
			assert.Equal(t, i+1, attemptOf(sent), "the number of attempt %d", i+1)
		}
	})
}

func TestRetryTransport_ReturnsTheAnswerWhenTheBodyCannotBeSentAgain(t *testing.T) {
	cases := []struct {
		name    string
		getBody func() (io.ReadCloser, error)
	}{
		{
			name:    "no way to read it again",
			getBody: nil,
		},
		{
			name: "reading it again fails",
			getBody: func() (io.ReadCloser, error) {
				return nil, errors.New("gone")
			},
		},
	}

	for _, testCase := range cases {
		for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
			t.Run(fmt.Sprintf("%s after a %d", testCase.name, status), func(t *testing.T) {
				next := &recordingTransport{responses: []*http.Response{stubResponse(status, nil, "")}}
				request, err := http.NewRequest(http.MethodPut, "https://api.bitbucket.org/2.0/thing", io.MultiReader(strings.NewReader("{}")))
				require.NoError(t, err)
				request.GetBody = testCase.getBody

				response, err := newRetries(next, 3).RoundTrip(request)
				require.NoError(t, err)

				assert.Equal(t, status, response.StatusCode, "RoundTrip should return the %d at once (%s)", status, testCase.name)
				assert.Len(t, next.requests, 1, "RoundTrip should send one attempt (%s)", testCase.name)
			})
		}
	}
}

func TestRetryTransport_ReturnsTheErrorWhenTheBodyCannotBeSentAgain(t *testing.T) {
	next := &recordingTransport{responses: []*http.Response{nil}}
	request, err := http.NewRequest(http.MethodPost, "https://bitbucket.org/site/oauth2/access_token", io.MultiReader(strings.NewReader("{}")))
	require.NoError(t, err)

	retries := newRetries(next, 3)
	retries.repeatable = true

	_, err = retries.RoundTrip(request)

	assert.Equal(t, errConnectionReset, err)
	assert.Len(t, next.requests, 1)
}

func TestRetryTransport_TriesAReadAgainThatGotNoAnswer(t *testing.T) {
	cases := []struct {
		name             string
		method           string
		repeatable       bool
		oneAttempt       bool
		maxRetries       int
		expectedAttempts int
		expectedError    string
	}{
		{
			name:             "a GET",
			method:           http.MethodGet,
			maxRetries:       3,
			expectedAttempts: 3,
		},
		{
			name:             "a POST that can be sent twice, as the token request",
			method:           http.MethodPost,
			repeatable:       true,
			maxRetries:       3,
			expectedAttempts: 3,
		},
		{
			name:             "a GET until no retries are left",
			method:           http.MethodGet,
			maxRetries:       1,
			expectedAttempts: 2,
			expectedError:    "attempt 2: connection reset by peer",
		},
		{
			name:             "not a GET of a client that never tries again",
			method:           http.MethodGet,
			maxRetries:       0,
			expectedAttempts: 1,
			expectedError:    "connection reset by peer",
		},
		{
			name:             "not a GET for Verify, which reads again itself",
			method:           http.MethodGet,
			oneAttempt:       true,
			maxRetries:       3,
			expectedAttempts: 1,
			expectedError:    "connection reset by peer",
		},
		{
			name:             "not a POST, which can have started a pipeline",
			method:           http.MethodPost,
			maxRetries:       3,
			expectedAttempts: 1,
			expectedError:    "connection reset by peer",
		},
		{
			name:             "not a PUT",
			method:           http.MethodPut,
			maxRetries:       3,
			expectedAttempts: 1,
			expectedError:    "connection reset by peer",
		},
		{
			name:             "not a DELETE",
			method:           http.MethodDelete,
			maxRetries:       3,
			expectedAttempts: 1,
			expectedError:    "connection reset by peer",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx := t.Context()
			if testCase.oneAttempt {
				ctx = withOneAttempt(ctx)
			}

			next := &recordingTransport{responses: []*http.Response{nil, nil, stubResponse(http.StatusOK, nil, "")}}
			request, err := http.NewRequestWithContext(ctx, testCase.method, "https://api.bitbucket.org/2.0/thing", nil)
			require.NoError(t, err)

			retries := newRetries(next, testCase.maxRetries)
			retries.repeatable = testCase.repeatable

			response, err := retries.RoundTrip(request)

			assert.Len(t, next.requests, testCase.expectedAttempts, "RoundTrip(%s) sent the wrong number of attempts", testCase.method)
			if testCase.expectedError != "" {
				assert.ErrorIs(t, err, errConnectionReset, "RoundTrip(%s) should return the last attempt's error", testCase.method)
				assert.EqualError(t, err, testCase.expectedError, "RoundTrip(%s) should return the last attempt's error", testCase.method)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, response.StatusCode, "RoundTrip(%s) returned the wrong answer", testCase.method)
		})
	}
}

func TestRetryTransport_TriesNoneAgainWhileNothingIsAnswered(t *testing.T) {
	cases := []struct {
		name      string
		responses []*http.Response
		// oneAttempt says the first GET is one of Verify's.
		oneAttempt       bool
		expectedAttempts []int
	}{
		{
			name:             "once a GET used its tries up",
			responses:        []*http.Response{nil},
			expectedAttempts: []int{4, 1, 1},
		},
		{
			name: "until Bitbucket answers one, whatever it says",
			responses: []*http.Response{
				nil, nil, nil, nil,
				stubResponse(http.StatusNotFound, nil, ""),
				nil, stubResponse(http.StatusOK, nil, ""),
			},
			expectedAttempts: []int{4, 1, 2},
		},
		{
			name:             "but does after Verify's read, which is not sent again itself",
			responses:        []*http.Response{nil, nil, stubResponse(http.StatusOK, nil, "")},
			oneAttempt:       true,
			expectedAttempts: []int{1, 2, 1},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			next := &recordingTransport{responses: testCase.responses}
			retries := newRetries(next, 3)

			var attempts []int
			for i := range testCase.expectedAttempts {
				ctx := t.Context()
				if testCase.oneAttempt && i == 0 {
					ctx = withOneAttempt(ctx)
				}
				request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
				require.NoError(t, err)

				before := len(next.requests)
				_, _ = retries.RoundTrip(request)
				attempts = append(attempts, len(next.requests)-before)
			}

			assert.Equal(t, testCase.expectedAttempts, attempts, "the attempts of three GETs in a row (%s)", testCase.name)
		})
	}
}

func TestRetryTransport_WaitsLongerEachTimeNoAnswerComes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		next := &recordingTransport{responses: []*http.Response{nil, nil, nil, stubResponse(http.StatusOK, nil, "")}}
		request, err := http.NewRequest(http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
		require.NoError(t, err)

		retries := newRetries(next, 3)
		retries.firstWait = 200 * time.Millisecond

		start := time.Now()
		_, err = retries.RoundTrip(request)
		require.NoError(t, err)

		assert.Equal(t, 1400*time.Millisecond, time.Since(start), "the waits of 200, 400 and 800 milliseconds together")
	})
}

func TestRetryTransport_CountsA5xxAndNoAnswerTogether(t *testing.T) {
	cases := []struct {
		name             string
		responses        []*http.Response
		expectedAttempts int
		expectedError    string
	}{
		{
			name:             "no answer, then a 503",
			responses:        []*http.Response{nil, stubResponse(http.StatusServiceUnavailable, nil, ""), stubResponse(http.StatusOK, nil, "")},
			expectedAttempts: 3,
		},
		{
			name:             "a 503, then no answer",
			responses:        []*http.Response{stubResponse(http.StatusServiceUnavailable, nil, ""), nil, stubResponse(http.StatusOK, nil, "")},
			expectedAttempts: 3,
		},
		{
			name:             "no answer after a 429, which does not count",
			responses:        []*http.Response{stubResponse(http.StatusTooManyRequests, nil, ""), nil, nil, stubResponse(http.StatusOK, nil, "")},
			expectedAttempts: 4,
		},
		{
			name:             "one more than the two retries",
			responses:        []*http.Response{nil, stubResponse(http.StatusServiceUnavailable, nil, ""), nil, stubResponse(http.StatusOK, nil, "")},
			expectedAttempts: 3,
			expectedError:    "attempt 3, after a 503: connection reset by peer",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				next := &recordingTransport{responses: testCase.responses}
				request, err := http.NewRequest(http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
				require.NoError(t, err)

				response, err := newRetries(next, 2).RoundTrip(request)

				assert.Len(t, next.requests, testCase.expectedAttempts, "RoundTrip sent the wrong number of attempts (%s)", testCase.name)
				if testCase.expectedError != "" {
					assert.EqualError(t, err, testCase.expectedError, "RoundTrip should fail after %s", testCase.name)
					return
				}

				require.NoError(t, err)
				assert.Equal(t, http.StatusOK, response.StatusCode, "RoundTrip should get through %s", testCase.name)
			})
		})
	}
}

func TestRetryTransport_DoesNotTryAgainOnceTheContextEnded(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	attempts := 0
	next := roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts++
		cancel()

		return nil, context.Canceled
	})
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
	require.NoError(t, err)

	_, err = newRetries(next, 3).RoundTrip(request)

	assert.Equal(t, context.Canceled, err, "RoundTrip should return the attempt's own error")
	assert.Equal(t, 1, attempts)
}

func TestRetryTransport_StopsWaitingAfterNoAnswerWhenTheContextEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stopped := errors.New("the apply was stopped")
		ctx, cancel := context.WithTimeoutCause(t.Context(), 3*time.Second, stopped)
		defer cancel()
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
		require.NoError(t, err)

		retries := newRetries(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, &url.Error{
				Op:  "Get",
				URL: "https://api.bitbucket.org/2.0/thing?signature=secret",
				Err: errConnectionReset,
			}
		}), 3)
		retries.firstWait = 5 * time.Second

		_, err = retries.RoundTrip(request)

		assert.ErrorIs(t, err, stopped)
		assert.EqualError(t, err, "waiting 5s to send it again after connection reset by peer: the apply was stopped")
	})
}

func TestRetryTransport_StopsWaitingWhenTheContextEnds(t *testing.T) {
	stopped := errors.New("the apply was stopped")
	ctx, cancel := context.WithCancelCause(t.Context())
	next := roundTripFunc(func(*http.Request) (*http.Response, error) {
		cancel(stopped)

		return stubResponse(http.StatusServiceUnavailable, nil, ""), nil
	})
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
	require.NoError(t, err)

	retries := newRetries(next, 3)
	retries.firstWait = time.Hour

	_, err = retries.RoundTrip(request)

	assert.ErrorIs(t, err, stopped)
	assert.EqualError(t, err, "waiting 5s to send it again after a 503: the apply was stopped")
}

func TestRetryTransport_WaitsWhatTheAnswerAsksFor(t *testing.T) {
	next := &recordingTransport{responses: []*http.Response{
		stubResponse(http.StatusServiceUnavailable, http.Header{"Retry-After": {"0"}}, ""),
		stubResponse(http.StatusOK, nil, ""),
	}}
	// The doubling wait would be 5 seconds: only the Retry-After's 0 fits the deadline.
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
	require.NoError(t, err)

	retries := newRetries(next, 3)
	retries.firstWait = time.Hour

	response, err := retries.RoundTrip(request)
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Len(t, next.requests, 2)
}

func TestRetryTransport_ReturnsTheAnswerAtOnceAfterALongRetryAfter(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		retryAfter string
	}{
		{
			name:       "a 503 with 61 seconds",
			status:     http.StatusServiceUnavailable,
			retryAfter: "61",
		},
		{
			name:       "a 503 with more seconds than a time.Duration holds",
			status:     http.StatusServiceUnavailable,
			retryAfter: "9223372037",
		},
		{
			name:       "a 503 with a date two minutes away",
			status:     http.StatusServiceUnavailable,
			retryAfter: time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat),
		},
		{
			name:       "a 429 with a second more than the rate limit timeout",
			status:     http.StatusTooManyRequests,
			retryAfter: "301",
		},
		{
			name:       "a 429 with more seconds than a time.Duration holds",
			status:     http.StatusTooManyRequests,
			retryAfter: "9223372037",
		},
		{
			name:       "a 429 with a date six minutes away",
			status:     http.StatusTooManyRequests,
			retryAfter: time.Now().Add(6 * time.Minute).UTC().Format(http.TimeFormat),
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			next := &recordingTransport{responses: []*http.Response{
				stubResponse(testCase.status, http.Header{"Retry-After": {testCase.retryAfter}}, ""),
				stubResponse(http.StatusOK, nil, ""),
			}}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
			require.NoError(t, err)

			response, err := newRetries(next, 3).RoundTrip(request)
			require.NoError(t, err)

			assert.Equal(t, testCase.status, response.StatusCode, "RoundTrip should return %s at once", testCase.name)
			assert.Len(t, next.requests, 1, "RoundTrip should send one attempt after %s", testCase.name)
		})
	}
}

func TestRetryTransport_WaitsARetryAfterOfAMinute(t *testing.T) {
	next := &recordingTransport{responses: []*http.Response{
		stubResponse(http.StatusServiceUnavailable, http.Header{"Retry-After": {"60"}}, ""),
	}}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bitbucket.org/2.0/thing", nil)
	require.NoError(t, err)

	_, err = newRetries(next, 3).RoundTrip(request)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.EqualError(t, err, "waiting 1m0s to send it again after a 503: context deadline exceeded")
}

func TestRetryTransport_NamesALaterAttemptThatGotNoAnswer(t *testing.T) {
	cases := []struct {
		name          string
		answers       []int
		expectedError string
	}{
		{
			name:          "right after a 503",
			answers:       []int{http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusServiceUnavailable},
			expectedError: "bitbucket: GET /2.0/thing: attempt 4, after a 503: EOF",
		},
		{
			name:          "after others without one, whatever the first got",
			answers:       []int{http.StatusServiceUnavailable},
			expectedError: "bitbucket: GET /2.0/thing: attempt 4: EOF",
		},
		{
			name:          "after a 429, which does not count as a retry",
			answers:       []int{http.StatusTooManyRequests},
			expectedError: "bitbucket: GET /2.0/thing: attempt 5: EOF",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				attempts := 0
				client := newTestClient(t, roundTripFunc(func(req *http.Request) (*http.Response, error) {
					attempts++
					if attempts <= len(testCase.answers) {
						return stubResponse(testCase.answers[attempts-1], nil, ""), nil
					}

					// A transport that is an http.Client of its own wraps its error in a *url.Error.
					return nil, &url.Error{
						Op:  "Get",
						URL: req.URL.String(),
						Err: io.EOF,
					}
				}))

				err := client.call(t.Context(), http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

				assert.ErrorIs(t, err, io.EOF)
				assert.EqualError(t, err, testCase.expectedError)
			})
		})
	}
}

func TestRetryTransport_WaitFor(t *testing.T) {
	retries := newRetries(nil, 3)
	retries.firstWait = 200 * time.Millisecond

	cases := []struct {
		name       string
		retry      int
		retryAfter string
		expected   time.Duration
	}{
		{
			name:     "the first wait",
			retry:    1,
			expected: 200 * time.Millisecond,
		},
		{
			name:     "doubled per retry",
			retry:    3,
			expected: 800 * time.Millisecond,
		},
		{
			name:     "capped at five seconds",
			retry:    10,
			expected: 5 * time.Second,
		},
		{
			name:     "capped when the doubling overflows",
			retry:    70,
			expected: 5 * time.Second,
		},
		{
			name:       "Retry-After in seconds wins",
			retry:      1,
			retryAfter: "7",
			expected:   7 * time.Second,
		},
		{
			name:       "a Retry-After date in the past is no wait",
			retry:      1,
			retryAfter: "Wed, 21 Oct 2015 07:28:00 GMT",
			expected:   0,
		},
		{
			name:       "a Retry-After that is neither is ignored",
			retry:      1,
			retryAfter: "soon",
			expected:   200 * time.Millisecond,
		},
		{
			name:       "a Retry-After too long for a time.Duration is its longest",
			retry:      1,
			retryAfter: "9223372037",
			expected:   time.Duration(mostSeconds) * time.Second,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := stubResponse(http.StatusServiceUnavailable, http.Header{"Retry-After": {testCase.retryAfter}}, "")

			actual := retries.waitFor(testCase.retry, response)

			assert.Equal(t, testCase.expected, actual, "waitFor(%d, Retry-After %q)", testCase.retry, testCase.retryAfter)
		})
	}
}

func TestRetryTransport_WaitsNothingWithAZeroFirstWait(t *testing.T) {
	retries := newRetries(nil, 3)
	retries.firstWait = 0
	response := stubResponse(http.StatusServiceUnavailable, nil, "")

	for retry := 1; retry <= 3; retry++ {
		actual := retries.waitFor(retry, response)

		assert.Zero(t, actual, "waitFor(%d) with a zero first wait", retry)
	}
}

func TestRetryTransport_WaitsWithinTwentyPercent(t *testing.T) {
	retries := newRetries(nil, 3)
	retries.firstWait = time.Second
	cases := []struct {
		name string
		wait func() time.Duration
	}{
		{
			name: "after a 503",
			wait: func() time.Duration {
				return retries.waitFor(1, stubResponse(http.StatusServiceUnavailable, nil, ""))
			},
		},
		{
			name: "after a 429",
			wait: func() time.Duration {
				wait, _ := retries.refusalWait(time.Time{})

				return wait
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			retries.randFloat = func() float64 { return 0 }
			shortest := testCase.wait()
			retries.randFloat = func() float64 { return 0.999999 }
			longest := testCase.wait()

			assert.Equal(t, 800*time.Millisecond, shortest, "the shortest first wait %s", testCase.name)
			assert.Equal(t, 1200*time.Millisecond, longest, "the longest first wait %s, in whole milliseconds", testCase.name)
		})
	}
}

func TestRetryAfter_ReadsAFutureDate(t *testing.T) {
	date := time.Now().Add(time.Minute).UTC().Format(http.TimeFormat)

	actual, ok := retryAfter(date)

	assert.True(t, ok)
	assert.InDelta(t, float64(time.Minute), float64(actual), float64(2*time.Second))
}

func TestRetryTransport_CapsALongFirstWait(t *testing.T) {
	retries := newRetries(nil, 3)
	retries.firstWait = 10 * time.Second

	actual := retries.waitFor(1, stubResponse(http.StatusServiceUnavailable, nil, ""))

	assert.Equal(t, 5*time.Second, actual, "waitFor(1) with a first wait of 10 s")
}
