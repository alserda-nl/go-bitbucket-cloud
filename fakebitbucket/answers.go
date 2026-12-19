package fakebitbucket

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"
)

// invalidPagelenSample is Bitbucket's 400 "Invalid pagelen" for a page size a list does not take.
//
//go:embed samples/errors/invalid-pagelen.json
var invalidPagelenSample []byte

// jsonNull is JSON's null, as a body or one of its fields holds it.
const jsonNull = "null"

// writeSample answers with one of the answers in samples/errors: its status, its content type and
// its body.
func writeSample(w http.ResponseWriter, sample []byte) {
	var answer struct {
		Status      int             `json:"status"`
		ContentType string          `json:"content_type"`
		Body        json.RawMessage `json:"body"`
	}
	decodeSample(sample, &answer)

	w.Header().Set("Content-Type", answer.ContentType)
	w.WriteHeader(answer.Status)

	// A sample's body is null for an answer without one, text for one that is not JSON, or JSON.
	if string(answer.Body) == jsonNull {
		return
	}

	var text string
	if json.Unmarshal(answer.Body, &text) == nil {
		_, _ = io.WriteString(w, text)
		return
	}

	_, _ = w.Write(answer.Body)
}

// writeSampleWithMessage answers with one of the answers in samples/errors, its error's message replaced
// by message, as Bitbucket names in it what it refuses.
func writeSampleWithMessage(w http.ResponseWriter, sample []byte, message string) {
	writeChangedSample(w, sample, func(body map[string]any) { body["error"].(map[string]any)["message"] = message })
}

// writeChangedSample answers with one of the answers in samples/errors, its body changed by change.
func writeChangedSample(w http.ResponseWriter, sample []byte, change func(body map[string]any)) {
	var answer struct {
		Status      int            `json:"status"`
		ContentType string         `json:"content_type"`
		Body        map[string]any `json:"body"`
	}
	decodeSample(sample, &answer)
	change(answer.Body)

	w.Header().Set("Content-Type", answer.ContentType)
	w.WriteHeader(answer.Status)
	_ = json.NewEncoder(w).Encode(answer.Body)
}

// writeJSON answers with status and value as a JSON body.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// errorAnswer is the repository endpoints' error answer: {"type": "error", "error": {"message": "..."}}.
type errorAnswer struct {
	// Type is "error".
	Type string `json:"type"`
	// Error holds the error's message.
	Error struct {
		// Message describes the error.
		Message string `json:"message"`
		// Fields maps each field a 400 refuses to why.
		Fields map[string]string `json:"fields,omitempty"`
	} `json:"error"`
}

// writeError answers as Bitbucket's repository endpoints answer an error.
func writeError(w http.ResponseWriter, status int, message string) {
	answer := errorAnswer{Type: "error"}
	answer.Error.Message = message

	writeJSON(w, status, answer)
}

// fieldRefusal is Bitbucket's 400 for a field it refuses, with message under field.
type fieldRefusal struct {
	// field is the refused field, such as development.name.
	field string
	// message is Bitbucket's message for it.
	message string
}

// write answers the refusal.
func (f *fieldRefusal) write(w http.ResponseWriter) {
	answer := errorAnswer{Type: "error"}
	answer.Error.Message = "Bad request"
	answer.Error.Fields = map[string]string{f.field: f.message}

	writeJSON(w, http.StatusBadRequest, answer)
}

// decodeBody reads a request's JSON body as a T. A body it cannot read gets the fake's own 400, whose
// message names it by what.
func decodeBody[T any](w http.ResponseWriter, r *http.Request, what string) (T, bool) {
	var body T
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("fakebitbucket cannot read the %s: %v", what, err))
		return body, false
	}

	return body, true
}

// writePage answers the page of items a request's page and pagelen ask for, defaultPageSize items
// a page when it asks none, as Bitbucket's repository endpoints do: ?pagelen=2&page=2 of 5 items
// answers the third and fourth, with "size": 5 and a next link to page 3. A page size outside 1 to
// largestPage answers 400 "Invalid pagelen". The answer leaves out the fields named left.
func writePage(w http.ResponseWriter, r *http.Request, items []any, defaultPageSize, largestPage int, left ...string) {
	query := r.URL.Query()
	pageSize := defaultPageSize
	if asked := query.Get("pagelen"); asked != "" {
		size, err := strconv.Atoi(asked)
		if err != nil || size < 1 || size > largestPage {
			writeSample(w, invalidPagelenSample)
			return
		}

		pageSize = size
	}

	pageNumber, _ := strconv.Atoi(query.Get("page"))
	pageNumber = max(pageNumber, 1)

	// A page past the last is empty. The page number is compared before it is multiplied, so a huge
	// one cannot overflow into a negative start.
	start := len(items)
	if pageNumber-1 <= len(items)/pageSize {
		start = (pageNumber - 1) * pageSize
	}
	end := min(start+pageSize, len(items))
	answer := map[string]any{
		"page":    pageNumber,
		"pagelen": pageSize,
		"size":    len(items),
		"values":  append([]any{}, items[start:end]...),
	}

	if end < len(items) {
		nextQuery := maps.Clone(query)
		nextQuery.Set("page", strconv.Itoa(pageNumber+1))
		next := *r.URL
		next.Scheme = "http"
		next.Host = r.Host
		next.RawQuery = nextQuery.Encode()
		answer["next"] = next.String()
	}

	for _, field := range left {
		delete(answer, field)
	}

	writeJSON(w, http.StatusOK, answer)
}
