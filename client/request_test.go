package client

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIURL_EscapesEachSegment(t *testing.T) {
	client, err := New(nil)
	require.NoError(t, err)

	actual, err := client.apiURL([]string{"2.0", "workspaces", "{11111111-2222-4333-8444-555555555555}", "a/b"}, url.Values{"pagelen": {"100"}})
	require.NoError(t, err)

	assert.Equal(t, "https://api.bitbucket.org/2.0/workspaces/%7B11111111-2222-4333-8444-555555555555%7D/a%2Fb?pagelen=100", actual.String())
}

func TestSend_SendsTheBodyAsJSONAndDecodesTheAnswer(t *testing.T) {
	transport := &recordingTransport{responses: []*http.Response{stubResponse(http.StatusOK, nil, `{"name": "decoded"}`)}}
	client := newTestClient(t, transport)
	var answer struct {
		Name string `json:"name"`
	}

	err := client.call(t.Context(), http.MethodPut, []string{"2.0", "thing"}, nil, map[string]string{"name": "sent"}, &answer)
	require.NoError(t, err)

	assert.Equal(t, "decoded", answer.Name)
	assert.Equal(t, []string{`{"name":"sent"}`}, transport.bodies)
	assert.Equal(t, "application/json", transport.requests[0].Header.Get("Content-Type"))
	assert.Equal(t, "application/json", transport.requests[0].Header.Get("Accept"))
}

func TestSend_IgnoresTheAnswerWithoutAPlaceForIt(t *testing.T) {
	client := newTestClient(t, &recordingTransport{responses: []*http.Response{stubResponse(http.StatusNoContent, nil, "")}})

	err := client.call(t.Context(), http.MethodDelete, []string{"2.0", "thing"}, nil, nil, nil)

	assert.NoError(t, err)
}

func TestSend_Fails(t *testing.T) {
	cases := []struct {
		name      string
		method    string
		body      any
		transport http.RoundTripper
		expected  string
	}{
		{
			name:      "a body that is not JSON",
			method:    http.MethodPost,
			body:      make(chan int),
			transport: &recordingTransport{},
			expected:  "bitbucket: POST /2.0/thing: encoding the body: json: unsupported type: chan int",
		},
		{
			name:      "a method that is not one",
			method:    "NOT A METHOD",
			transport: &recordingTransport{},
			expected:  `bitbucket: NOT A METHOD /2.0/thing: net/http: invalid method "NOT A METHOD"`,
		},
		{
			name:   "a connection that fails, without the address and its query",
			method: http.MethodGet,
			transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("connection refused")
			}),
			expected: "bitbucket: GET /2.0/thing: attempt 4: connection refused",
		},
		{
			name:      "an answer that breaks off each time",
			method:    http.MethodGet,
			transport: &recordingTransport{responses: []*http.Response{brokenResponse(http.StatusOK)}},
			expected:  "bitbucket: GET /2.0/thing: attempt 4: reading the 200 answer: connection reset by peer",
		},
		{
			name:      "an answer to a POST that breaks off",
			method:    http.MethodPost,
			transport: &recordingTransport{responses: []*http.Response{brokenResponse(http.StatusCreated)}},
			expected:  "bitbucket: POST /2.0/thing: reading the 201 answer: connection reset by peer",
		},
		{
			name:      "an answer that is not JSON",
			method:    http.MethodGet,
			transport: &recordingTransport{responses: []*http.Response{stubResponse(http.StatusOK, http.Header{"Content-Type": {"text/html"}}, "<html>")}},
			expected:  "bitbucket: GET /2.0/thing: decoding the 200 answer (text/html): invalid character '<' looking for beginning of value",
		},
		{
			name:   "an answer longer than 32 MiB",
			method: http.MethodGet,
			transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return longResponse(answerLimit + 1), nil
			}),
			expected: "bitbucket: GET /2.0/thing: reading the 200 answer: it is longer than 32 MiB, the most the client reads",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			client := newTestClient(t, testCase.transport)

			var answer map[string]any
			err := client.call(t.Context(), testCase.method, []string{"2.0", "thing"}, url.Values{"signed": {"secret"}}, testCase.body, &answer)

			assert.EqualError(t, err, testCase.expected, "call failed with the wrong error for %s", testCase.name)
		})
	}
}

func TestSend_ReadsAnAnswerOfExactly32MiB(t *testing.T) {
	client := newTestClient(t, roundTripFunc(func(*http.Request) (*http.Response, error) {
		return longResponse(answerLimit), nil
	}))

	err := client.call(t.Context(), http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

	assert.NoError(t, err)
}

func TestSend_TurnsAnErrorStatusIntoAnAPIError(t *testing.T) {
	header := http.Header{"Content-Type": {"application/json"}}
	client := newTestClient(t, &recordingTransport{responses: []*http.Response{stubResponse(http.StatusNotFound, header, `{"type": "error", "error": {"message": "gone"}}`)}})

	err := client.call(t.Context(), http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "gone", apiErr.Message)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCall_RefusesAPathPartThatWouldAskForAnotherPath(t *testing.T) {
	cases := []struct {
		name    string
		segment string
	}{
		{
			name:    "an empty part",
			segment: "",
		},
		{
			name:    "a dot",
			segment: ".",
		},
		{
			name:    "two dots",
			segment: "..",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			transport := &recordingTransport{}
			client := newTestClient(t, transport)

			err := client.call(t.Context(), http.MethodGet, []string{"2.0", "workspaces", "acme", "projects", testCase.segment}, nil, nil, nil)

			assert.EqualError(t, err, fmt.Sprintf(`bitbucket: invalid option: the path /2.0/workspaces/acme/projects/%s has a part that is empty, "." or ".."`, testCase.segment), "call should refuse %s", testCase.name)
			assert.ErrorIs(t, err, ErrInvalidOption, "call should refuse %s as an invalid option", testCase.name)
			assert.Empty(t, transport.requests, "call should send no request for %s", testCase.name)
		})
	}
}

func TestSend_SaysHowOftenAFailedCallWasSent(t *testing.T) {
	transport := &recordingTransport{responses: []*http.Response{stubResponse(http.StatusServiceUnavailable, nil, "")}}
	client := newTestClient(t, transport)

	err := client.call(t.Context(), http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

	assert.EqualError(t, err, "bitbucket: GET /2.0/thing: 503 Service Unavailable (after 4 attempts)")
}

// A transport of the caller's may leave an answer's request out; the error then names no attempts.
func TestSend_TakesAnAnswerWithoutItsRequest(t *testing.T) {
	client := newTestClient(t, roundTripFunc(func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusNotFound, nil, ""), nil
	}))

	err := client.call(t.Context(), http.MethodGet, []string{"2.0", "thing"}, nil, nil, nil)

	assert.EqualError(t, err, "bitbucket: GET /2.0/thing: 404 Not Found")
}

// TestSend_NamesTheCauseOfAContextThatEndedOverHTTP2 runs over HTTP/2, as Bitbucket's API answers:
// Go's HTTP/2 transport fails a request whose context ended with the context's error, without its cause.
func TestSend_NamesTheCauseOfAContextThatEndedOverHTTP2(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/opened") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{}"))
			return
		}

		<-r.Context().Done()
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)

	client, err := New(nil, WithEndpoint(server.URL), WithHTTPClient(server.Client()), WithRateLimit(0))
	require.NoError(t, err)

	// A first request opens the connection, so the deadline can only end inside the HTTP/2 round trip.
	_, err = client.Workspaces.Get(t.Context(), "opened")
	require.NoError(t, err)

	cause := errors.New("timeouts.create of 50ms ran out")
	ctx, cancel := context.WithTimeoutCause(t.Context(), 50*time.Millisecond, cause)
	defer cancel()

	_, err = client.Workspaces.Get(ctx, "acme")

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.ErrorIs(t, err, cause)
	assert.Equal(t, "bitbucket: GET /2.0/workspaces/acme: context deadline exceeded: timeouts.create of 50ms ran out", err.Error())
}

// TestSend_TriesAGETAgainWhenItsHTTP2ConnectionBreaks runs over HTTP/2, as Bitbucket's API answers: when
// a connection it used before breaks, Go sends a GET again by itself over HTTP/1.1, but not over HTTP/2.
func TestSend_TriesAGETAgainWhenItsHTTP2ConnectionBreaks(t *testing.T) {
	cases := []struct {
		name string
		// breakOff ends the connection under the second request; headersCame tells of each answer's start.
		breakOff func(w http.ResponseWriter, connection *net.TCPConn, headersCame <-chan struct{})
	}{
		{
			name: "before its answer",
			breakOff: func(_ http.ResponseWriter, connection *net.TCPConn, _ <-chan struct{}) {
				// Closed with a linger of 0, the connection is reset.
				_ = connection.SetLinger(0)
				_ = connection.Close()
			},
		},
		{
			name: "halfway through its answer",
			breakOff: func(w http.ResponseWriter, connection *net.TCPConn, headersCame <-chan struct{}) {
				_, _ = w.Write([]byte(`{"slug":`))
				_ = http.NewResponseController(w).Flush()
				<-headersCame
				_ = connection.Close()
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			type connectionKey struct{}
			headersCame := make(chan struct{}, 4)
			var requests atomic.Int32
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "HTTP/2.0", r.Proto)
				if requests.Add(1) == 2 {
					testCase.breakOff(w, r.Context().Value(connectionKey{}).(*tls.Conn).NetConn().(*net.TCPConn), headersCame)
					return
				}

				_, _ = w.Write([]byte("{}"))
			}))
			server.Config.ConnContext = func(ctx context.Context, connection net.Conn) context.Context {
				return context.WithValue(ctx, connectionKey{}, connection)
			}
			server.EnableHTTP2 = true
			server.StartTLS()
			t.Cleanup(server.Close)

			client, err := New(nil, WithEndpoint(server.URL), WithHTTPClient(server.Client()), WithRateLimit(0), WithRetryWait(0))
			require.NoError(t, err)

			// A first request opens the connection that breaks under the second.
			_, err = client.Workspaces.Get(t.Context(), "opened")
			require.NoError(t, err)

			_, err = client.Workspaces.Get(httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{
				GotFirstResponseByte: func() { headersCame <- struct{}{} },
			}), "acme")

			require.NoError(t, err, "a GET whose connection breaks %s should be sent again", testCase.name)
			assert.EqualValues(t, 3, requests.Load())
		})
	}
}
