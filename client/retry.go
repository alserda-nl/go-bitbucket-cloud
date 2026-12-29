package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

// longestWait caps the doubling wait after a 5xx or no answer.
const longestWait = 5 * time.Second

// How the client rides out a 429: the wait before the refused request is tried again, and what that
// doubles up to while its tries are refused too.
const (
	firstRefusalWait   = time.Second
	longestRefusalWait = time.Minute
)

// attemptKey carries an attempt's number in its request's context, for the log and for
// APIError.Attempts.
type attemptKey struct{}

// oneAttemptKey marks a context whose requests are not sent again after a 5xx or no answer.
type oneAttemptKey struct{}

// withOneAttempt returns a context whose requests are not sent again after a 5xx or no answer, for
// Verify's reads, which Verify's own interval spaces out.
func withOneAttempt(ctx context.Context) context.Context {
	return context.WithValue(ctx, oneAttemptKey{}, true)
}

// unrepeatableKey marks a context whose requests the retries treat as a POST.
type unrepeatableKey struct{}

// withUnrepeatable returns a context whose requests the retries treat as a POST, for an update that
// moves its object: sent again, it would go to the address the object left.
func withUnrepeatable(ctx context.Context) context.Context {
	return context.WithValue(ctx, unrepeatableKey{}, true)
}

// retryTransport sends each request in its turn, and again when the answer allows it. A 429 is tried
// again until Bitbucket answers otherwise, while other requests wait. A 500, 502, 503 or 504, and a
// GET that gets no answer, are tried again at most maxRetries times together.
type retryTransport struct {
	// next sends each attempt.
	next http.RoundTripper
	// turns says when a request may go.
	turns *turns
	// maxRetries is how often a 5xx or no answer is tried again; with 0 a 429 is not either.
	maxRetries int
	// firstWait is the wait after the first 5xx or missing answer, doubled for each one after it.
	firstWait time.Duration
	// rateLimitTimeout is how long refused requests wait together before a 429 is returned.
	rateLimitTimeout time.Duration
	// repeatable says every request through it can be sent twice without harm, as the OAuth token
	// request can: a POST is then tried again after a 5xx or no answer too.
	repeatable bool
	// logger gets a line for each wait after a 429; nil logs nothing.
	logger *slog.Logger
	// randFloat returns a number in [0, 1); tests pin it.
	randFloat func() float64
	// unreachable says a request used its tries up without an answer. Until one is answered again, no
	// other is sent again after no answer, so a run without a connection fails soon.
	unreachable atomic.Bool
}

// sending is a request on its way through the retries.
type sending struct {
	// req is the request, ready to send.
	req *http.Request
	// sent is how often it was sent.
	sent int
	// status is what its last attempt was answered, 0 before the first and after one without an answer.
	status int
	// got is what its last attempt got, for an error's text: "a 503", or why there was no answer.
	got string
	// notBefore is when the Retry-After of its last 429 ends.
	notBefore time.Time
}

// unanswered notes that the last attempt got err instead of an answer, and returns err: a later
// attempt's with its number, and with the status of the attempt before it when that got an answer.
func (s *sending) unanswered(err error) error {
	before := s.status
	// Without its *url.Error, which would make a later withoutURL drop this text with it.
	short := withoutURL(err)
	s.status, s.got = 0, short.Error()

	switch {
	case s.sent == 1:
		return err
	case before == 0:
		return fmt.Errorf("attempt %d: %w", s.sent, short)
	default:
		return fmt.Errorf("attempt %d, after a %d: %w", s.sent, before, short)
	}
}

// sleepBefore waits before again is sent. When again's context ends first it closes again's body and
// fails, naming what the last attempt got.
func (s *sending) sleepBefore(again *http.Request, wait time.Duration) error {
	if err := sleep(again.Context(), wait); err != nil {
		closeBody(again)
		return fmt.Errorf("waiting %s to send it again after %s: %w", wait, s.got, err)
	}

	return nil
}

// RoundTrip sends the request, again while what it got allows it, and returns the last answer or error;
// a context that ends during a wait fails it. A Retry-After above longestRetryAfter after a 5xx, or
// above what rateLimitTimeout leaves after a 429, returns that answer at once.
func (r *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	s := &sending{req: req, sent: attemptOf(req)}
	if req.Context().Value(oneAttemptKey{}) != nil {
		return r.sendInTurn(s)
	}

	for retry := 1; ; retry++ {
		response, err := r.sendInTurn(s)
		if !r.sendsAgain(req, response, err) {
			return response, err
		}
		if retry > r.maxRetries {
			r.unreachable.Store(err != nil)
			return response, err
		}

		wait := r.waitFor(retry, response)
		if wait > longestRetryAfter {
			return response, err
		}

		// A body that cannot be sent again makes this attempt the last.
		again, bodyErr := rewindRequest(s.req)
		if bodyErr != nil {
			return response, err
		}

		if err := s.sleepBefore(again, wait); err != nil {
			return nil, err
		}

		s.req = again
	}
}

// sendsAgain reports whether the request may be sent again after response, or after err when no answer
// came: a GET after either, a PUT or DELETE after a 5xx only and a POST after neither, as Bitbucket can
// have done the work, and a pipeline started twice runs a deploy twice. A repeatable one always may.
func (r *retryTransport) sendsAgain(req *http.Request, response *http.Response, err error) bool {
	if err != nil {
		return (r.repeatable || req.Method == http.MethodGet) && req.Context().Err() == nil && !r.unreachable.Load()
	}

	switch response.StatusCode {
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return r.repeatable || (req.Method != http.MethodPost && req.Context().Value(unrepeatableKey{}) == nil)
	default:
		return false
	}
}

// sendInTurn sends s when its turn comes and returns the answer. After a 429 it takes the turn and
// keeps it, and tries again until Bitbucket answers otherwise, no answer comes or the client gives up.
func (r *retryTransport) sendInTurn(s *sending) (*http.Response, error) {
	ctx := s.req.Context()
	if err := r.turns.wait(ctx); err != nil {
		closeBody(s.req)
		if s.got != "" {
			err = fmt.Errorf("attempt %d, after %s: %w", s.sent+1, s.got, err)
		}

		return nil, err
	}

	response, err := r.send(s)
	if err != nil || !r.waitsOut(s) {
		return response, err
	}

	if err := r.turns.turn.take(ctx); err != nil {
		return nil, fmt.Errorf("waiting to send it again after a 429: %w", err)
	}
	defer r.turns.turn.release()

	r.turns.kept.Store(true)
	defer r.turns.kept.Store(false)

	for r.waitsOut(s) {
		wait, inTime := r.refusalWait(s.notBefore)
		if !inTime {
			return response, nil
		}

		// A body that cannot be sent again makes this answer the last.
		again, err := rewindRequest(s.req)
		if err != nil {
			return response, nil
		}

		r.logWait(s.req, response, wait)
		if err := s.sleepBefore(again, wait); err != nil {
			return nil, err
		}

		s.req = again
		r.turns.spaceNext()
		if response, err = r.send(s); err != nil {
			return nil, err
		}
		if response.StatusCode == http.StatusTooManyRequests {
			r.turns.refused(wait)
		}
	}

	return response, nil
}

// send sends s once and notes what it got. An answer other than a 429 starts the count of refusals in
// a row again.
func (r *retryTransport) send(s *sending) (*http.Response, error) {
	s.sent++
	response, err := r.next.RoundTrip(withAttempt(s.req, s.sent))
	if err != nil {
		return nil, s.unanswered(err)
	}

	r.unreachable.Store(false)
	s.status = response.StatusCode
	s.got = fmt.Sprintf("a %d", response.StatusCode)
	if response.StatusCode == http.StatusTooManyRequests {
		asked, _ := retryAfter(response.Header.Get("Retry-After"))
		s.notBefore = time.Now().Add(asked)
	} else {
		r.turns.refusals.Store(0)
	}

	return response, nil
}

// withAttempt returns req numbered as its call's attempt.
func withAttempt(req *http.Request, attempt int) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), attemptKey{}, attempt))
}

// waitsOut reports whether s got a 429 to try again: not when the client never tries again, nor when the
// Retry-After asks for more than rateLimitTimeout.
func (r *retryTransport) waitsOut(s *sending) bool {
	if s.status != http.StatusTooManyRequests || r.maxRetries == 0 || r.rateLimitTimeout == 0 {
		return false
	}

	return time.Until(s.notBefore) <= r.rateLimitTimeout
}

// temporary reports whether a status blames Bitbucket or the moment rather than the request: a 429
// or a 5xx other than 501 Not Implemented, which says the address is wrong. The retries try a
// narrower set again.
func temporary(status int) bool {
	return status == http.StatusTooManyRequests || (status >= http.StatusInternalServerError && status != http.StatusNotImplemented)
}

// waitFor returns the wait before a retry after a 5xx, or after no answer, a nil response: Retry-After
// when the answer has a usable one, otherwise firstWait doubled per retry, capped at longestWait, plus
// or minus 20 percent.
func (r *retryTransport) waitFor(retry int, response *http.Response) time.Duration {
	if response != nil {
		if wait, ok := retryAfter(response.Header.Get("Retry-After")); ok {
			return wait
		}
	}

	return r.jitter(doubled(r.firstWait, longestWait, retry-1))
}

// refusalWait returns the wait before a refused request is tried again, cut to what rateLimitTimeout
// leaves of it, or until notBefore when that is longer, and never less than the rate asks for. It
// reports false when no time is left, or not enough until notBefore. The caller holds the turn.
func (r *retryTransport) refusalWait(notBefore time.Time) (time.Duration, bool) {
	refusals := int(r.turns.refusals.Load())
	left := r.rateLimitTimeout
	if refusals > 0 {
		left -= r.turns.waited
	}

	// Bitbucket asked for it before the request queued for the turn, which may have taken most of it.
	asked := time.Until(notBefore).Round(time.Millisecond)
	if left <= 0 || asked > left {
		return 0, false
	}

	wait := min(r.jitter(doubled(firstRefusalWait, longestRefusalWait, refusals)), left)

	return max(asked, wait, time.Until(r.turns.next)), true
}

// doubled returns first doubled as many times as times says, longest at most.
func doubled(first, longest time.Duration, times int) time.Duration {
	wait := min(first, longest)
	for range times {
		wait = min(2*wait, longest)
	}

	return wait
}

// jitter returns wait plus or minus 20 percent, in whole milliseconds, as errors and the log show it.
func (r *retryTransport) jitter(wait time.Duration) time.Duration {
	return time.Duration(float64(wait) * (0.8 + 0.4*r.randFloat())).Round(time.Millisecond)
}

// logWait says why nothing goes for wait. Only the 429 of Bitbucket's limit on bursts has the header
// X-Envoy-Ratelimited; the other limit is an allowance per hour.
func (r *retryTransport) logWait(req *http.Request, response *http.Response, wait time.Duration) {
	if r.logger == nil {
		return
	}

	limit := "hourly"
	if response.Header.Get("X-Envoy-Ratelimited") != "" {
		limit = "burst"
	}

	r.logger.LogAttrs(
		req.Context(),
		slog.LevelWarn,
		"bitbucket answered 429, waiting",
		slog.String("method", req.Method),
		slog.String("path", req.URL.EscapedPath()),
		slog.String("limit", limit),
		slog.Int("refused", int(r.turns.refusals.Load())+1),
		slog.Duration("wait", wait),
	)
}

// longestRetryAfter is the longest Retry-After the retries after a 5xx wait for. After a longer one the
// answer is returned at once: the wait would hold the call, and sending sooner goes against what
// Bitbucket asked.
const longestRetryAfter = time.Minute

// mostSeconds is the most whole seconds a time.Duration holds.
const mostSeconds = math.MaxInt64 / int64(time.Second)

// retryAfter reads a Retry-After header in either of its forms: "120" is 2 minutes, and an HTTP
// date is the time until then, 0 once it has passed. It reports false for a header it cannot use.
// Seconds beyond a time.Duration's range read as its longest.
func retryAfter(header string) (time.Duration, bool) {
	if seconds, err := strconv.ParseInt(header, 10, 64); err == nil && seconds >= 0 {
		return time.Duration(min(seconds, mostSeconds)) * time.Second, true
	}
	if date, err := http.ParseTime(header); err == nil {
		return max(time.Until(date), 0), true
	}

	return 0, false
}

// sleep waits for wait, or returns ctx's cause when ctx ends first.
func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-timer.C:
		return nil
	}
}

// rewindRequest returns req ready to send again: a copy with its body from the start, or req itself
// when it has no body. It fails when the body cannot be read again.
func rewindRequest(req *http.Request) (*http.Request, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}
	if req.GetBody == nil {
		return nil, errors.New("the request's body cannot be sent again")
	}

	body, err := req.GetBody()
	if err != nil {
		return nil, fmt.Errorf("rewinding the request's body: %w", err)
	}

	again := req.Clone(req.Context())
	again.Body = body

	return again, nil
}

// closeBody closes the body of a request that a RoundTrip does not pass on, as RoundTrip must.
func closeBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}
