package client

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

// readingTransport reads each answer whole before it passes it on, so one that breaks off halfway is no
// answer to the log and the retries, and no wait of theirs holds its connection.
type readingTransport struct {
	// next sends the request on.
	next http.RoundTripper
}

// RoundTrip sends the request and returns its answer with the body in memory, a byte past answerLimit
// at most, which readAnswer refuses. A 2xx that breaks off fails; any other status says enough
// without the rest of its body.
func (r *readingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	response, err := r.next.RoundTrip(req)
	if err != nil || response.Body == nil {
		return response, err
	}

	content, err := io.ReadAll(io.LimitReader(response.Body, answerLimit+1))
	_ = response.Body.Close()
	if err != nil && response.StatusCode < http.StatusMultipleChoices {
		got := &answer{status: response.StatusCode, header: response.Header}
		return nil, fmt.Errorf("reading %s: %w", got.describe(), err)
	}

	response.Body = io.NopCloser(bytes.NewReader(content))

	return response, nil
}
