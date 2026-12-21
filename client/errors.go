package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// jsonMediaType is the media type of the bodies the API takes and gives.
const jsonMediaType = "application/json"

// textShown is how many characters of an answer that is not JSON an error's text shows: some, such
// as a 402 for a repository's downloads, are a whole HTML page.
const textShown = 300

// repositoryNotAvailable is Bitbucket's message in the 403 a new fork answers for a few seconds.
const repositoryNotAvailable = "Repository currently not available."

// The errors to match with errors.Is.
var (
	// ErrInvalidConfig is New's error for a credential with an empty part or an option it cannot use.
	ErrInvalidConfig = errors.New("bitbucket: invalid client configuration")
	// ErrInvalidOption is the error of a call, or of Verify, given an option out of range, such as
	// WithLimit(0), or a path part it cannot send, such as an empty project key; no request is sent.
	ErrInvalidOption = errors.New("bitbucket: invalid option")
	// ErrNotFound matches every 404, whatever its shape, and the 400 Groups.Get gets for a group that is
	// not there. Another "not found" that Bitbucket answers with 400, such as stopping a pipeline run
	// that does not exist, does not match it.
	ErrNotFound = errors.New("bitbucket: not found")
	// ErrNotAvailableYet matches the 403 "Repository currently not available." that a new fork answers
	// for a few seconds after its create; a later call reaches the fork.
	ErrNotAvailableYet = errors.New("bitbucket: not available yet")
	// ErrGroupsReadOnly matches a group write's 405: in a workspace administered at admin.atlassian.com,
	// Bitbucket's 1.0 group API refuses every write.
	ErrGroupsReadOnly = errors.New("bitbucket: the workspace's groups are managed in Atlassian Administration " +
		"(admin.atlassian.com), and Bitbucket's 1.0 API takes no writes to them")
	// ErrLogin is a call's error when its OAuth consumer gets no access token. It never matches
	// ErrNotFound: a 404 from the token address says nothing about the object a call asked for.
	ErrLogin = errors.New("logging in with the OAuth consumer failed")
)

// APIError is Bitbucket's answer to a call when its status is 400 or above; errors.As finds it in
// a call's error. Bitbucket's error answers differ with the service behind the endpoint, and
// APIError keeps what a caller can use from each.
type APIError struct {
	// Method is the call's HTTP method.
	Method string
	// Path is the call's path, without its query.
	Path string
	// StatusCode is the HTTP status.
	StatusCode int
	// Message is Bitbucket's own words for the error.
	Message string
	// Detail is the detail Bitbucket gave as text.
	Detail string
	// Fields names the fields a 400 refused, with what is wrong with each.
	Fields map[string][]string
	// Key names the error of a branch and of the Pipelines, deployment and runner services:
	// "variable-service.variable.duplicate", "agent-service.runner.not-found".
	Key string
	// Arguments are the values that go with Key, such as the UUID a duplicate variable's error names.
	Arguments map[string]any
	// ID identifies a 500 for Atlassian's support.
	ID string
	// Attempts is how often the call was sent, retries included.
	Attempts int
	// RequiredScopes are the scopes the call needs, given with a 403 for a missing scope.
	RequiredScopes []string
	// GrantedScopes are the scopes the credential has, given with the same 403.
	GrantedScopes []string
	// Text is the answer when it is not JSON, such as a text/plain 400 or a text/html 402.
	Text string
}

// Error describes the call and Bitbucket's answer in one line: the status, Bitbucket's words
// unless they only repeat it, the fields, key and arguments, the scopes a 403 says the credential
// misses, a 500's error ID and the attempts when there was more than one:
// "bitbucket: GET /2.0/workspaces/acme: 503 Service Unavailable (after 4 attempts)".
func (e *APIError) Error() string {
	return fmt.Sprintf("bitbucket: %s", e.describe())
}

// describe says what Error says, without the "bitbucket:" that starts every error of this package.
func (e *APIError) describe() string {
	status := http.StatusText(e.StatusCode)

	// A message that only repeats the status, such as "Conflict" for a 409, adds nothing.
	message := e.Message
	if strings.EqualFold(message, status) {
		message = ""
	}

	parts := []string{fmt.Sprintf("%s %s: %d %s", e.Method, e.Path, e.StatusCode, status)}
	for _, part := range []string{message, e.Detail, shorten(e.Text)} {
		if part != "" {
			parts = append(parts, part)
		}
	}

	text := strings.Join(parts, ": ")
	if len(e.Fields) > 0 {
		text = fmt.Sprintf("%s (%s)", text, describeFields(e.Fields))
	}
	if e.Key != "" {
		text = fmt.Sprintf("%s (%s)", text, e.Key)
	}
	if len(e.Arguments) > 0 {
		text = fmt.Sprintf("%s (%s)", text, describeArguments(e.Arguments))
	}
	if missing := e.MissingScopes(); len(missing) > 0 {
		text = fmt.Sprintf("%s (the credential misses the scopes %s)", text, strings.Join(missing, ", "))
	}
	if e.ID != "" {
		text = fmt.Sprintf("%s (error ID %s)", text, e.ID)
	}
	if e.Attempts > 1 {
		text = fmt.Sprintf("%s (after %d attempts)", text, e.Attempts)
	}

	return text
}

// Is makes errors.Is(err, ErrNotFound) true for every 404, and errors.Is(err, ErrNotAvailableYet) for
// a new fork's 403.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrNotAvailableYet:
		return e.StatusCode == http.StatusForbidden && e.Message == repositoryNotAvailable
	}

	return false
}

// MissingScopes returns the scopes a 403 says the call needs and the credential was not granted,
// such as read:project:bitbucket; for any other answer, none.
func (e *APIError) MissingScopes() []string {
	var missing []string
	for _, scope := range e.RequiredScopes {
		if !slices.Contains(e.GrantedScopes, scope) {
			missing = append(missing, scope)
		}
	}

	return missing
}

// errorAnswer holds every top-level field of Bitbucket's error answers, whose shape differs with
// the service behind the endpoint; the fields an answer lacks stay empty. The six shapes, as JSON:
//   - {"type": "error", "error": {"message", "detail", "fields", "id"}}: the repository endpoints;
//     a branch error adds "data" with its key, in the error and beside it;
//   - {"error": {"message", "detail", "data"}}: the Pipelines services, a deployment environment's
//     variables included, whose data holds their key and arguments;
//   - {"key", "message", "arguments"}: deployments, deployment environments and runners;
//   - {"code", "message"}: a Pipelines 500, whose code repeats its status;
//   - {"message", "status"}: a removed 1.0 path's 410;
//   - {"error", "error_description"}: the token address, in RFC 6749's shape (section 5.2), not
//     one from Bitbucket's answers.
//
// The 1.0 group API's 400, {"name": [{"code", "message"}]}, a list per field it refuses, fills only
// Fields. An answer in text, such as a text/html 402, or without a body keeps its text instead.
type errorAnswer struct {
	// Error is an object in the repository endpoints' and the Pipelines services' shapes, and text
	// in an OAuth refusal (RFC 6749, section 5.2).
	Error json.RawMessage `json:"error"`
	// ErrorDescription is an OAuth refusal's description.
	ErrorDescription string `json:"error_description"`
	// Key is a deployment's, a deployment environment's or a runner's error key.
	Key string `json:"key"`
	// Message is the message of a deployment, deployment environment or runner error, a Pipelines
	// 500 and a 410.
	Message string `json:"message"`
	// Arguments are the arguments of a deployment, deployment environment or runner error.
	Arguments map[string]any `json:"arguments"`
}

// known reports whether the answer has a field of one of the six shapes.
func (a errorAnswer) known() bool {
	return a.Error != nil || a.Message != "" || a.Key != ""
}

// errorObject is the "error" object of the repository endpoints and of the Pipelines services.
type errorObject struct {
	// Message is Bitbucket's own words for the error.
	Message string `json:"message"`
	// Detail is text, or the required and granted scopes on a 403 for a scope.
	Detail json.RawMessage `json:"detail"`
	// Fields maps a field to one complaint or to a list of them.
	Fields map[string]json.RawMessage `json:"fields"`
	// ID identifies a 500 for Atlassian's support.
	ID string `json:"id"`
	// Data holds a branch error's key, or the Pipelines services' key and arguments.
	Data map[string]any `json:"data"`
}

// newAPIError reads an answer of 400 or above into an APIError, whatever its shape. An answer
// that is not JSON, or JSON in a shape not known here, keeps its text.
func newAPIError(method, path string, status int, contentType string, body []byte) *APIError {
	apiErr := &APIError{
		Method:     method,
		Path:       path,
		StatusCode: status,
	}

	var answer errorAnswer
	mediaType, _, _ := mime.ParseMediaType(contentType)
	if mediaType != jsonMediaType || json.Unmarshal(body, &answer) != nil || !answer.known() {
		if fields := fieldRefusals(mediaType, body); fields != nil {
			apiErr.Fields = fields
			return apiErr
		}

		apiErr.Text = strings.TrimSpace(string(body))
		return apiErr
	}

	apiErr.Message = answer.Message
	apiErr.Key = answer.Key
	apiErr.Arguments = answer.Arguments

	var object errorObject
	if err := json.Unmarshal(answer.Error, &object); err == nil {
		readErrorObject(apiErr, object)
	} else if description := rawText(answer.Error); description != "" {
		// An OAuth refusal: {"error": "invalid_client", "error_description": "..."}.
		apiErr.Message = strings.TrimSuffix(fmt.Sprintf("%s: %s", description, answer.ErrorDescription), ": ")
	}

	return apiErr
}

// readErrorObject copies the "error" object's fields into apiErr.
func readErrorObject(apiErr *APIError, object errorObject) {
	apiErr.Message = object.Message
	apiErr.ID = object.ID
	if object.Data != nil {
		apiErr.Key, _ = object.Data["key"].(string)
		apiErr.Arguments, _ = object.Data["arguments"].(map[string]any)
	}

	var scopes struct {
		Required []string `json:"required"`
		Granted  []string `json:"granted"`
	}
	if err := json.Unmarshal(object.Detail, &scopes); err == nil {
		apiErr.RequiredScopes = scopes.Required
		apiErr.GrantedScopes = scopes.Granted
	} else {
		apiErr.Detail = rawText(object.Detail)
	}

	for field, complaint := range object.Fields {
		if apiErr.Fields == nil {
			apiErr.Fields = map[string][]string{}
		}

		var complaints []string
		if json.Unmarshal(complaint, &complaints) != nil {
			complaints = []string{rawText(complaint)}
		}

		apiErr.Fields[field] = complaints
	}
}

// fieldRefusals reads the 1.0 group API's 400, {"name": [{"code": "", "message": "..."}]}, into the
// messages per field it refused; any other body gives nil.
func fieldRefusals(mediaType string, body []byte) map[string][]string {
	var refusals map[string][]struct {
		Message string `json:"message"`
	}
	if mediaType != jsonMediaType || json.Unmarshal(body, &refusals) != nil || len(refusals) == 0 {
		return nil
	}

	fields := make(map[string][]string, len(refusals))
	for field, complaints := range refusals {
		for _, complaint := range complaints {
			if complaint.Message == "" {
				return nil
			}

			fields[field] = append(fields[field], complaint.Message)
		}

		if len(fields[field]) == 0 {
			return nil
		}
	}

	return fields
}

// rawText returns a JSON string's text, any other JSON value as written, and "" for null or no value.
func rawText(raw json.RawMessage) string {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}

	return string(raw)
}

// describeFields lists refused fields in a stable order: "a: x; b: y, z".
func describeFields(fields map[string][]string) string {
	described := make([]string, 0, len(fields))
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		described = append(described, fmt.Sprintf("%s: %s", name, strings.Join(fields[name], ", ")))
	}

	return strings.Join(described, "; ")
}

// describeArguments lists an error's arguments in a stable order, as describeFields does:
// "environment.environment_type: Property environment_type is required".
func describeArguments(arguments map[string]any) string {
	described := make([]string, 0, len(arguments))
	for _, name := range slices.Sorted(maps.Keys(arguments)) {
		described = append(described, fmt.Sprintf("%s: %v", name, arguments[name]))
	}

	return strings.Join(described, "; ")
}

// shorten cuts text longer than textShown characters to that many, followed by "...".
func shorten(text string) string {
	runes := []rune(text)
	if len(runes) <= textShown {
		return text
	}

	return fmt.Sprintf("%s...", string(runes[:textShown]))
}

// withoutURL drops the address of every *url.Error in err: its query can carry a signed token, as
// a pipeline cache's download address does. A *url.Error without an error of its own leaves its
// operation only: "Get failed".
func withoutURL(err error) error {
	var urlErr *url.Error
	for errors.As(err, &urlErr) {
		if urlErr.Err == nil {
			return fmt.Errorf("%s failed", urlErr.Op)
		}

		err = urlErr.Err
	}

	return err
}
