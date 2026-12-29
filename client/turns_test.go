package client

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// answerTime is how long clockedBitbucket takes for an answer.
const answerTime = 100 * time.Millisecond

func TestRateLimit_SendsEightRequestsASecondByDefault(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(alwaysOK)
		client := newClockedClient(t, bitbucket)

		callAll(t, client, "a", "b", "c")

		assert.Equal(t, []time.Duration{0, 125 * time.Millisecond, 250 * time.Millisecond}, bitbucket.times)

		// A quiet minute saves no turns up for later.
		time.Sleep(time.Minute)
		bitbucket.restart()

		callAll(t, client, "d", "e")

		assert.Equal(t, []time.Duration{0, 125 * time.Millisecond}, bitbucket.times)
	})
}

func TestWithRateLimit_SetsHowManyRequestsGoASecond(t *testing.T) {
	cases := []struct {
		name      string
		perSecond int
		expected  []time.Duration
	}{
		{
			name:      "two a second",
			perSecond: 2,
			expected:  []time.Duration{0, 500 * time.Millisecond, time.Second},
		},
		{
			name:      "no limit, each as it comes",
			perSecond: 0,
			expected:  []time.Duration{0, time.Millisecond, 2 * time.Millisecond},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bitbucket := newClockedBitbucket(alwaysOK)
				client := newClockedClient(t, bitbucket, WithRateLimit(testCase.perSecond))

				callAll(t, client, "a", "b", "c")

				assert.Equal(t, testCase.expected, bitbucket.times, "WithRateLimit(%d)", testCase.perSecond)
			})
		})
	}
}

func TestRateLimit_ARefusedRequestIsTriedAgainAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(refuses("/2.0/a", 3))
		client := newClockedClient(t, bitbucket)

		callAll(t, client, "a", "b", "c", "d")

		// b was next when a was refused; c and d wait until Bitbucket answers a.
		assert.Equal(t, []string{"/2.0/a", "/2.0/b", "/2.0/a", "/2.0/a", "/2.0/a", "/2.0/c", "/2.0/d"}, bitbucket.paths)
		assert.Equal(t, []time.Duration{
			0,
			125 * time.Millisecond,
			1125 * time.Millisecond,
			3225 * time.Millisecond,
			7325 * time.Millisecond,
			7450 * time.Millisecond,
			7575 * time.Millisecond,
		}, bitbucket.times, "the waits should be 1, 2 and 4 seconds")
	})
}

func TestRateLimit_ATryAfterA429KeepsToTheRate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(refuses("/2.0/a", 1))
		client := newClockedClient(t, bitbucket, WithRateLimit(1))
		// The shortest wait, 800 milliseconds, ends before the next second does.
		client.httpClient.Transport.(*retryTransport).randFloat = func() float64 { return 0 }

		callAll(t, client, "a", "b")

		assert.Equal(t, []string{"/2.0/a", "/2.0/b", "/2.0/a"}, bitbucket.paths)
		assert.Equal(t, []time.Duration{0, time.Second, 2 * time.Second}, bitbucket.times)
	})
}

func TestRateLimit_RefusedRequestsGoBeforeTheOnesNotSentYet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(path string, nth int) *http.Response {
			if nth == 1 && (path == "/2.0/a" || path == "/2.0/b" || path == "/2.0/c") {
				return refusal()
			}

			return stubResponse(http.StatusOK, nil, "{}")
		})
		client := newClockedClient(t, bitbucket, WithRateLimit(75))

		callAll(t, client, "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l")

		// a to h went before the first 429 came. i was next in line then, and j when b's came.
		require.Len(t, bitbucket.paths, 15)
		assert.Equal(t, []string{"/2.0/i", "/2.0/a", "/2.0/j", "/2.0/b", "/2.0/c", "/2.0/k", "/2.0/l"}, bitbucket.paths[8:])
	})
}

func TestRateLimit_AServerErrorKeepsNoOtherRequestBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(path string, nth int) *http.Response {
			if path == "/2.0/a" && nth == 1 {
				return stubResponse(http.StatusServiceUnavailable, nil, "")
			}

			return stubResponse(http.StatusOK, nil, "{}")
		})
		client := newClockedClient(t, bitbucket, WithRetryWait(5*time.Second))

		callAll(t, client, "a", "b", "c")

		assert.Equal(t, []string{"/2.0/a", "/2.0/b", "/2.0/c", "/2.0/a"}, bitbucket.paths)
	})
}

func TestRateLimit_GivesUpAfterFiveMinutesOfRefusals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var refusing atomic.Bool
		refusing.Store(true)
		bitbucket := newClockedBitbucket(func(string, int) *http.Response {
			if refusing.Load() {
				return refusal()
			}

			return stubResponse(http.StatusOK, nil, "{}")
		})
		client := newClockedClient(t, bitbucket)

		err := callOne(t.Context(), client, "a")

		assert.EqualError(t, err, "bitbucket: GET /2.0/a: 429 Too Many Requests: Rate limit for this resource has been exceeded (after 11 attempts)")
		require.Len(t, bitbucket.paths, 11)
		assert.Equal(t, 5*time.Minute+10*answerTime, bitbucket.times[10], "the waits should be 1, 2, 4, 8, 16, 32, three times 60 and 57 seconds")

		// Bitbucket still refuses, so the next request is sent once.
		bitbucket.restart()

		err = callOne(t.Context(), client, "b")

		assert.EqualError(t, err, "bitbucket: GET /2.0/b: 429 Too Many Requests: Rate limit for this resource has been exceeded")
		assert.Len(t, bitbucket.paths, 1)

		// An answer other than a 429 starts the five minutes again.
		refusing.Store(false)
		require.NoError(t, callOne(t.Context(), client, "c"))
		refusing.Store(true)
		time.AfterFunc(3*time.Second, func() { refusing.Store(false) })

		assert.NoError(t, callOne(t.Context(), client, "d"))
	})
}

func TestWithRateLimitTimeout_SetsHowLongARefusedRequestIsTriedAgain(t *testing.T) {
	cases := []struct {
		name             string
		timeout          time.Duration
		expectedAttempts int
	}{
		{
			name:             "none, the first 429 comes back",
			timeout:          0,
			expectedAttempts: 1,
		},
		{
			name:             "less than the first wait",
			timeout:          300 * time.Millisecond,
			expectedAttempts: 2,
		},
		{
			name:             "waits of 1, 2 and 4 seconds, and the last cut from 8 to 3",
			timeout:          10 * time.Second,
			expectedAttempts: 5,
		},
		{
			name:             "waits that add up to it",
			timeout:          7 * time.Second,
			expectedAttempts: 4,
		},
		{
			name:             "longer than the default, a minute at a time",
			timeout:          2 * time.Hour,
			expectedAttempts: 126,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bitbucket := newClockedBitbucket(func(string, int) *http.Response { return refusal() })
				client := newClockedClient(t, bitbucket, WithRateLimitTimeout(testCase.timeout))

				err := callOne(t.Context(), client, "a")

				var apiErr *APIError
				require.ErrorAs(t, err, &apiErr)
				assert.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
				require.Len(t, bitbucket.times, testCase.expectedAttempts, "WithRateLimitTimeout(%s)", testCase.timeout)
				retries := testCase.expectedAttempts - 1
				assert.Equal(t, testCase.timeout+time.Duration(retries)*answerTime, bitbucket.times[retries], "the last try should come when the time is up")
			})
		})
	}
}

func TestWithRateLimitTimeout_CountsTheWaitsOfRequestsRefusedInARow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(string, int) *http.Response { return refusal() })
		client := newClockedClient(t, bitbucket, WithRateLimitTimeout(10*time.Second))
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		// a waits 1 and 2 seconds, and its context ends in the wait after those.
		require.ErrorIs(t, callOne(ctx, client, "a"), context.DeadlineExceeded)
		bitbucket.restart()

		require.Error(t, callOne(t.Context(), client, "b"))

		assert.Equal(t, []time.Duration{0, 4*time.Second + answerTime, 7*time.Second + 2*answerTime}, bitbucket.times, "b should get the 7 seconds a left")
	})
}

func TestWithRateLimitTimeout_AnAnswerDuringAWaitStartsItAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(path string, _ int) *http.Response {
			if path == "/2.0/slow" {
				time.Sleep(10 * time.Second)
				return stubResponse(http.StatusOK, nil, "{}")
			}

			return refusal()
		})
		client := newClockedClient(t, bitbucket, WithRateLimitTimeout(20*time.Second))

		var slow sync.WaitGroup
		slow.Go(func() { assert.NoError(t, callOne(t.Context(), client, "slow")) })
		synctest.Wait()
		require.Error(t, callOne(t.Context(), client, "a"))
		slow.Wait()

		require.Len(t, bitbucket.times, 9)
		assert.Equal(t, 15*time.Second+125*time.Millisecond+4*answerTime, bitbucket.times[5], "slow should be answered during a's wait of 8 seconds")
		assert.Equal(t, bitbucket.times[5]+12*time.Second+3*answerTime, bitbucket.times[8], "of the 20 seconds only those 8 should count")
	})
}

func TestWithRateLimitTimeout_ARetryAfterBeyondItEndsTheTries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(string, int) *http.Response {
			return stubResponse(http.StatusTooManyRequests, http.Header{"Retry-After": {"30"}}, "")
		})
		client := newClockedClient(t, bitbucket, WithRateLimitTimeout(45*time.Second))

		err := callOne(t.Context(), client, "a")

		assert.EqualError(t, err, "bitbucket: GET /2.0/a: 429 Too Many Requests (after 2 attempts)")
		assert.Equal(t, []time.Duration{0, 30*time.Second + answerTime}, bitbucket.times)
	})
}

func TestRateLimit_RequestsBehindTheOneThatGaveUpFailAfterOneSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(string, int) *http.Response { return refusal() })
		client := newClockedClient(t, bitbucket)

		failed := sendMany(client, 10, 30)

		assert.Equal(t, 30, failed)
		assert.Len(t, bitbucket.paths, 40, "one request should be sent 11 times and the 29 others once")
	})
}

func TestRateLimit_AnAllowanceThatRefillsFailsNoRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		allowance := &refillingAllowance{perHour: 1000, last: time.Now()}
		client, err := New(nil, WithHTTPClient(&http.Client{Transport: allowance}))
		require.NoError(t, err)
		start := time.Now()

		failed := sendMany(client, 10, 300)

		assert.Zero(t, failed, "no request should fail while the allowance refills")
		assert.InDelta(t, 18, time.Since(start).Minutes(), 1, "300 requests take 18 minutes at 1,000 an hour")
	})
}

func TestRateLimit_AContextEndsEveryWait(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		timeout  time.Duration
		expected string
	}{
		{
			name:     "after its own 429",
			path:     "a",
			timeout:  500 * time.Millisecond,
			expected: "bitbucket: GET /2.0/a: waiting 1s to send it again after a 429: context deadline exceeded",
		},
		{
			name:     "for its turn after its own 429, behind another refused request",
			path:     "b",
			timeout:  500 * time.Millisecond,
			expected: "bitbucket: GET /2.0/b: waiting to send it again after a 429: context deadline exceeded",
		},
		{
			name:     "first in line, before the refused request is tried again",
			path:     "d",
			timeout:  500 * time.Millisecond,
			expected: "bitbucket: GET /2.0/d: waiting for its turn while Bitbucket answers 429: context deadline exceeded",
		},
		{
			name:     "further back in line, after it was refused again",
			path:     "e",
			timeout:  2 * time.Second,
			expected: "bitbucket: GET /2.0/e: waiting for its turn while Bitbucket answers 429: context deadline exceeded",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				// a and b go before a's first 429 comes, c is next in line then, and d when b's comes.
				bitbucket := newClockedBitbucket(func(path string, nth int) *http.Response {
					if (path == "/2.0/a" && nth <= 3) || (path == "/2.0/b" && nth == 1) {
						return refusal()
					}

					return stubResponse(http.StatusOK, nil, "{}")
				})
				client := newClockedClient(t, bitbucket, WithRateLimit(15))
				ctx, cancel := context.WithTimeout(t.Context(), testCase.timeout)
				defer cancel()

				paths := []string{"a", "b", "c", "d", "e", "f"}
				errs := make(map[string]error, len(paths))
				var mu sync.Mutex
				var all sync.WaitGroup
				for i, path := range paths {
					all.Go(func() {
						time.Sleep(time.Duration(i) * time.Millisecond)
						callCtx := t.Context()
						if path == testCase.path {
							callCtx = ctx
						}
						err := callOne(callCtx, client, path)

						mu.Lock()
						defer mu.Unlock()
						errs[path] = err
					})
				}
				all.Wait()

				for path, err := range errs {
					if path == testCase.path {
						assert.ErrorIs(t, err, context.DeadlineExceeded, "%s's wait should end with its context", path)
						assert.EqualError(t, err, testCase.expected)
						continue
					}

					assert.NoError(t, err, "%s should go on after %s's context ended", path, testCase.path)
				}
			})
		})
	}
}

func TestRateLimit_AContextEndsTheWaitForTheNextSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// The 429 that a got is over once a is answered, so b's error does not name it.
		client := newClockedClient(t, newClockedBitbucket(refuses("/2.0/a", 1)), WithRateLimit(1))
		require.NoError(t, callOne(t.Context(), client, "a"))
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()

		err := callOne(ctx, client, "b")

		assert.EqualError(t, err, "bitbucket: GET /2.0/b: waiting for its turn: context deadline exceeded")
	})
}

func TestRateLimit_AContextThatEndsTheWaitForATurnAfterA5xxNamesIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(path string, _ int) *http.Response {
			if path == "/2.0/a" {
				return stubResponse(http.StatusServiceUnavailable, nil, "")
			}

			return refusal()
		})
		client := newClockedClient(t, bitbucket)
		go func() { _ = callOne(t.Context(), client, "b") }()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		err := callOne(ctx, client, "a")

		assert.EqualError(t, err, "bitbucket: GET /2.0/a: attempt 2, after a 503: waiting for its turn while Bitbucket answers 429: context deadline exceeded")
	})
}

func TestRateLimit_AContextThatEndsTheWaitForATurnAfterNoAnswerNamesTheBreak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := newClockedClient(t, &recordingTransport{responses: []*http.Response{nil}}, WithRateLimit(1))
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()

		err := callOne(ctx, client, "a")

		assert.EqualError(t, err, "bitbucket: GET /2.0/a: attempt 2, after connection reset by peer: waiting for its turn: context deadline exceeded")
	})
}

func TestRateLimit_WaitsForALongerRetryAfter(t *testing.T) {
	cases := []struct {
		name       string
		retryAfter string
		expected   time.Duration
	}{
		{
			name:       "longer than the wait",
			retryAfter: "30",
			expected:   30 * time.Second,
		},
		{
			name:       "longer than any wait of its own",
			retryAfter: "120",
			expected:   2 * time.Minute,
		},
		{
			name:       "as long as the rate limit timeout",
			retryAfter: "300",
			expected:   5 * time.Minute,
		},
		{
			name:       "shorter than the wait",
			retryAfter: "0",
			expected:   time.Second,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bitbucket := newClockedBitbucket(func(_ string, nth int) *http.Response {
					if nth == 1 {
						return stubResponse(http.StatusTooManyRequests, http.Header{"Retry-After": {testCase.retryAfter}}, "")
					}

					return stubResponse(http.StatusOK, nil, "{}")
				})
				client := newClockedClient(t, bitbucket)

				require.NoError(t, callOne(t.Context(), client, "a"))

				assert.Equal(t, []time.Duration{0, answerTime + testCase.expected}, bitbucket.times, "a Retry-After of %s", testCase.retryAfter)
			})
		})
	}
}

func TestRateLimit_ARetryAfterCountsFromItsAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(_ string, nth int) *http.Response {
			if nth == 1 {
				return stubResponse(http.StatusTooManyRequests, http.Header{"Retry-After": {"30"}}, "")
			}

			return stubResponse(http.StatusOK, nil, "{}")
		})
		client := newClockedClient(t, bitbucket, WithRateLimit(0))

		callAll(t, client, "a", "b", "c")

		// b and c were refused with a, so their 30 seconds pass while a has the turn.
		assert.Equal(t, []string{"/2.0/a", "/2.0/b", "/2.0/c", "/2.0/a", "/2.0/b", "/2.0/c"}, bitbucket.paths)
		assert.Equal(t, []time.Duration{
			30*time.Second + answerTime,
			31*time.Second + 2*answerTime,
			32*time.Second + 3*answerTime,
		}, bitbucket.times[3:])
	})
}

func TestRateLimit_ClosesARefusedAnswerBeforeItWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		body := &closableBody{Reader: strings.NewReader("too many")}
		bitbucket := newClockedBitbucket(func(_ string, nth int) *http.Response {
			if nth == 1 {
				refused := stubResponse(http.StatusTooManyRequests, nil, "")
				refused.Body = body
				time.AfterFunc(time.Millisecond, func() { assert.True(t, body.closed.Load(), "the connection should be free during the wait") })

				return refused
			}

			return stubResponse(http.StatusOK, nil, "{}")
		})
		client := newClockedClient(t, bitbucket)

		require.NoError(t, callOne(t.Context(), client, "a"))
	})
}

func TestRateLimit_LogsEachWaitWithTheLimitThatAnswered(t *testing.T) {
	cases := []struct {
		name     string
		header   http.Header
		expected string
	}{
		{
			name:     "the burst limit",
			header:   http.Header{"X-Envoy-Ratelimited": {"true"}},
			expected: `level=WARN msg="bitbucket answered 429, waiting" method=GET path=/2.0/a limit=burst refused=1 wait=1s`,
		},
		{
			name:     "the hourly allowance",
			expected: `level=WARN msg="bitbucket answered 429, waiting" method=GET path=/2.0/a limit=hourly refused=1 wait=1s`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var output bytes.Buffer
				bitbucket := newClockedBitbucket(func(_ string, nth int) *http.Response {
					if nth == 1 {
						return stubResponse(http.StatusTooManyRequests, testCase.header, "")
					}

					return stubResponse(http.StatusOK, nil, "{}")
				})
				client := newClockedClient(t, bitbucket, WithLogger(slog.New(slog.NewTextHandler(&output, nil))))

				require.NoError(t, callOne(t.Context(), client, "a"))

				assert.Contains(t, output.String(), testCase.expected, "the log should name %s", testCase.name)
				assert.Equal(t, 1, strings.Count(output.String(), "waiting"), "a wait should be one line")
			})
		})
	}
}

func TestWithRateLimitTimeout_ZeroReturnsA429WithoutATurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(string, int) *http.Response { return refusal() })
		client := newClockedClient(t, bitbucket, WithRateLimitTimeout(0), WithRateLimit(1))

		// b has the turn for the rest of the second when a is refused.
		var next sync.WaitGroup
		next.Go(func() {
			time.Sleep(time.Millisecond)
			assert.Error(t, callOne(t.Context(), client, "b"))
		})
		require.Error(t, callOne(t.Context(), client, "a"))

		assert.Equal(t, answerTime, time.Since(bitbucket.start))
		next.Wait()
	})
}

func TestWithMaxRetries_ZeroReturnsA429AtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(refuses("/2.0/a", 1))
		client := newClockedClient(t, bitbucket, WithMaxRetries(0))

		err := callOne(t.Context(), client, "a")

		assert.EqualError(t, err, "bitbucket: GET /2.0/a: 429 Too Many Requests: Rate limit for this resource has been exceeded")
		assert.Len(t, bitbucket.paths, 1)
	})
}

func TestRateLimit_TheTokenRequestTakesNoTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(path string, nth int) *http.Response {
			switch {
			case path != "/site/oauth2/access_token":
				return stubResponse(http.StatusOK, nil, "{}")
			case nth == 1:
				return refusal()
			default:
				return stubResponse(http.StatusOK, nil, `{"access_token": "token", "expires_in": 3600}`)
			}
		})
		client, err := New(OAuthConsumer{Key: "key", Secret: "secret"}, WithHTTPClient(&http.Client{Transport: bitbucket}), WithRateLimit(1))
		require.NoError(t, err)

		require.NoError(t, callOne(t.Context(), client, "a"))

		// The call goes as soon as the token is there, not a second later.
		assert.Equal(t, []string{"/site/oauth2/access_token", "/site/oauth2/access_token", "/2.0/a"}, bitbucket.paths)
		assert.Equal(t, answerTime, bitbucket.times[2]-bitbucket.times[1])
	})
}

func TestRateLimit_ARequestSentAgainAfterA401TakesATurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bitbucket := newClockedBitbucket(func(path string, nth int) *http.Response {
			switch {
			case path == "/site/oauth2/access_token":
				return stubResponse(http.StatusOK, nil, `{"access_token": "token", "expires_in": 3600}`)
			case nth == 1:
				return stubResponse(http.StatusUnauthorized, nil, "")
			default:
				return stubResponse(http.StatusNotFound, nil, "")
			}
		})
		client, err := New(OAuthConsumer{Key: "key", Secret: "secret"}, WithHTTPClient(&http.Client{Transport: bitbucket}), WithRateLimit(1))
		require.NoError(t, err)

		err = callOne(t.Context(), client, "a")

		assert.EqualError(t, err, "bitbucket: GET /2.0/a: 404 Not Found (after 2 attempts)")
		assert.Equal(t, []string{"/site/oauth2/access_token", "/2.0/a", "/site/oauth2/access_token", "/2.0/a"}, bitbucket.paths)
		assert.Equal(t, 2*answerTime, bitbucket.times[2], "the new token should be asked for at once")
		assert.Equal(t, time.Second, bitbucket.times[3]-bitbucket.times[1])
	})
}

// clockedBitbucket answers from memory on a test's virtual clock, each time after answerTime, and
// keeps which request was sent when.
type clockedBitbucket struct {
	// answer returns the answer to a path's nth request, counted from 1.
	answer func(path string, nth int) *http.Response

	mu sync.Mutex
	// start is what times counts from.
	start time.Time
	// counts is how many requests each path got.
	counts map[string]int
	// paths are the requests' paths, in the order they were sent.
	paths []string
	// times are when they were sent.
	times []time.Duration
}

func newClockedBitbucket(answer func(path string, nth int) *http.Response) *clockedBitbucket {
	return &clockedBitbucket{
		answer: answer,
		start:  time.Now(),
		counts: map[string]int{},
	}
}

func (b *clockedBitbucket) RoundTrip(req *http.Request) (*http.Response, error) {
	b.mu.Lock()
	b.paths = append(b.paths, req.URL.Path)
	b.times = append(b.times, time.Since(b.start))
	b.counts[req.URL.Path]++
	nth := b.counts[req.URL.Path]
	b.mu.Unlock()

	time.Sleep(answerTime)
	response := b.answer(req.URL.Path, nth)
	response.Request = req

	return response, nil
}

// restart forgets what was sent and counts the time from now.
func (b *clockedBitbucket) restart() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.start = time.Now()
	b.paths = nil
	b.times = nil
}

// alwaysOK answers every request.
func alwaysOK(string, int) *http.Response {
	return stubResponse(http.StatusOK, nil, "{}")
}

// refusal is a 429 as Bitbucket answers it once the hourly allowance is spent.
func refusal() *http.Response {
	return stubResponse(http.StatusTooManyRequests, http.Header{"Content-Type": {"application/json"}},
		`{"type": "error", "error": {"message": "Rate limit for this resource has been exceeded"}}`)
}

// refuses answers path with a 429 the first times and everything else with a 200.
func refuses(path string, times int) func(string, int) *http.Response {
	return func(sent string, nth int) *http.Response {
		if sent == path && nth <= times {
			return refusal()
		}

		return stubResponse(http.StatusOK, nil, "{}")
	}
}

// refillingAllowance answers 429 while its allowance, empty at first, holds no whole request.
type refillingAllowance struct {
	// perHour is how many requests it gains in an hour.
	perHour float64

	mu sync.Mutex
	// left is what it holds.
	left float64
	// last is when left was counted.
	last time.Time
}

func (a *refillingAllowance) RoundTrip(req *http.Request) (*http.Response, error) {
	time.Sleep(answerTime)

	a.mu.Lock()
	defer a.mu.Unlock()

	now := time.Now()
	a.left = min(a.perHour, a.left+a.perHour*now.Sub(a.last).Hours())
	a.last = now
	response := refusal()
	if a.left >= 1 {
		a.left--
		response = stubResponse(http.StatusOK, nil, "{}")
	}
	response.Request = req

	return response, nil
}

// closableBody remembers that it was closed.
type closableBody struct {
	io.Reader

	closed atomic.Bool
}

func (b *closableBody) Close() error {
	b.closed.Store(true)

	return nil
}

// newClockedClient makes a client whose requests go to bitbucket and whose waits have no jitter; a
// test calls it inside its bubble, as the virtual clock stops for a channel from outside.
func newClockedClient(t *testing.T, bitbucket http.RoundTripper, opts ...Option) *Client {
	t.Helper()

	client, err := New(nil, append([]Option{WithHTTPClient(&http.Client{Transport: bitbucket})}, opts...)...)
	require.NoError(t, err)
	retries, ok := client.httpClient.Transport.(*retryTransport)
	require.True(t, ok)
	retries.randFloat = midpoint

	return client
}

// callOne reads path under /2.0.
func callOne(ctx context.Context, client *Client, path string) error {
	return client.call(ctx, http.MethodGet, []string{"2.0", path}, nil, nil, nil)
}

// callAll reads the paths at the same time, a millisecond apart so that they line up in order.
func callAll(t *testing.T, client *Client, paths ...string) {
	t.Helper()

	var all sync.WaitGroup
	for i, path := range paths {
		all.Go(func() {
			time.Sleep(time.Duration(i) * time.Millisecond)
			assert.NoError(t, callOne(t.Context(), client, path), "reading %s", path)
		})
	}
	all.Wait()
}

// sendMany sends calls from goroutines at once, each the next one when its last is answered, and
// returns how many failed.
func sendMany(client *Client, goroutines, calls int) int {
	var left, failed atomic.Int64
	left.Store(int64(calls))

	var all sync.WaitGroup
	for range goroutines {
		all.Go(func() {
			for left.Add(-1) >= 0 {
				if err := callOne(context.Background(), client, "thing"); err != nil {
					failed.Add(1)
				}
			}
		})
	}
	all.Wait()

	return int(failed.Load())
}
