package client

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// tokenAddress is the token address the tests' OAuth consumers ask, New's default.
const tokenAddress = "https://bitbucket.org/site/oauth2/access_token"

// apiEndpoint is the endpoint the login tests' requests go to.
func apiEndpoint() *url.URL {
	endpoint, _ := url.Parse("https://api.bitbucket.org")

	return endpoint
}

// newTestClient makes a client whose requests go to transport, without a rate limit or retry waits.
func newTestClient(t *testing.T, transport http.RoundTripper) *Client {
	t.Helper()

	client, err := New(nil, WithHTTPClient(&http.Client{Transport: transport}), WithRateLimit(0), WithRetryWait(0))
	require.NoError(t, err)

	return client
}

// newOAuthTestClient makes a client that logs in with an OAuth consumer, sending its token
// requests to tokens and every other request to api, without a rate limit or retry waits.
func newOAuthTestClient(t *testing.T, tokens, api http.RoundTripper) *Client {
	t.Helper()

	route := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() == tokenAddress {
			return tokens.RoundTrip(req)
		}

		return api.RoundTrip(req)
	})

	client, err := New(
		OAuthConsumer{Key: "key", Secret: "secret"},
		WithHTTPClient(&http.Client{Transport: route}),
		WithRateLimit(0),
		WithRetryWait(0),
	)
	require.NoError(t, err)

	return client
}

// newRetries returns the retries around next, without a rate limit, waiting a millisecond after the
// first 5xx and without the jitter.
func newRetries(next http.RoundTripper, maxRetries int) *retryTransport {
	return &retryTransport{
		next:             next,
		turns:            newTurns(0),
		maxRetries:       maxRetries,
		firstWait:        time.Millisecond,
		rateLimitTimeout: defaultRateLimitTimeout,
		randFloat:        midpoint,
	}
}

// midpoint pins the jitter to a factor of exactly 1.0 (0.8 + 0.4 * 0.5).
func midpoint() float64 {
	return 0.5
}

// roundTripFunc lets a function stand in for a transport.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// errConnectionReset is what a request gets instead of an answer when its connection breaks.
var errConnectionReset = errors.New("connection reset by peer")

// recordingTransport answers with its responses in turn, the last one again once they run out,
// and keeps every request and request body it got.
type recordingTransport struct {
	// responses are the answers it gives, in turn; at a nil one the connection breaks.
	responses []*http.Response
	// requests are the requests it got, in the order they came.
	requests []*http.Request
	// bodies are the bodies of the requests that had one.
	bodies []string
}

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		body, _ := io.ReadAll(req.Body)
		r.bodies = append(r.bodies, string(body))
	}
	r.requests = append(r.requests, req)

	response := r.responses[min(len(r.requests), len(r.responses))-1]
	if response == nil {
		return nil, errConnectionReset
	}

	response.Request = req

	return response, nil
}

// stubResponse is an answer with status, header, an empty one when it is nil, and body.
func stubResponse(status int, header http.Header, body string) *http.Response {
	if header == nil {
		header = http.Header{}
	}

	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// longResponse is a 200 whose body holds size zero bytes.
func longResponse(size int64) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(io.LimitReader(zeros{}, size)),
	}
}

// zeros is an endless answer body of zero bytes, made as they are read rather than held.
type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)

	return len(p), nil
}

// failingBody is an answer whose reading breaks off.
type failingBody struct{}

func (failingBody) Read([]byte) (int, error) {
	return 0, errConnectionReset
}

func (failingBody) Close() error {
	return nil
}

// brokenResponse is an answer with status that breaks off once its headers are in.
func brokenResponse(status int) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{},
		Body:       failingBody{},
	}
}

// baseTransport returns the transport that opens the connections of a client without a credential.
func baseTransport(t *testing.T, client *Client) *http.Transport {
	t.Helper()

	retries, ok := client.httpClient.Transport.(*retryTransport)
	require.True(t, ok)
	reading, ok := retries.next.(*readingTransport)
	require.True(t, ok)
	base, ok := reading.next.(*http.Transport)
	require.True(t, ok)

	return base
}

// memoryNetwork joins a transport with an HTTP/2 server that answers every request with an empty
// object, over connections in memory, which a synctest bubble can wait for.
type memoryNetwork struct {
	// dialed are the transport's ends of the connections, in the order they were made.
	dialed []*silenceableConn
	// accepted hands the server's ends to Accept.
	accepted chan net.Conn
}

// newMemoryNetwork puts transport on a network of its own until the test ends.
func newMemoryNetwork(t *testing.T, transport *http.Transport) *memoryNetwork {
	t.Helper()

	network := &memoryNetwork{accepted: make(chan net.Conn, 10)}
	unencrypted := new(http.Protocols)
	unencrypted.SetUnencryptedHTTP2(true)

	server := &http.Server{
		Protocols:         unencrypted,
		ReadHeaderTimeout: headerTimeout,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{}"))
		}),
	}
	go func() { _ = server.Serve(network) }()

	transport.Protocols = unencrypted
	transport.DialContext = network.dial
	t.Cleanup(func() {
		transport.CloseIdleConnections()
		_ = server.Close()
	})

	return network
}

func (n *memoryNetwork) dial(context.Context, string, string) (net.Conn, error) {
	near, far := net.Pipe()
	connection := &silenceableConn{Conn: near}
	n.dialed = append(n.dialed, connection)
	n.accepted <- far

	return connection, nil
}

func (n *memoryNetwork) Accept() (net.Conn, error) {
	connection, open := <-n.accepted
	if !open {
		return nil, net.ErrClosed
	}

	return connection, nil
}

func (n *memoryNetwork) Close() error {
	close(n.accepted)
	return nil
}

func (n *memoryNetwork) Addr() net.Addr {
	return &net.TCPAddr{}
}

// silenceableConn is a connection whose writes get lost once it is silent, so nothing comes back on it.
type silenceableConn struct {
	net.Conn
	silent atomic.Bool
}

func (c *silenceableConn) Write(p []byte) (int, error) {
	if c.silent.Load() {
		return len(p), nil
	}

	return c.Conn.Write(p)
}
