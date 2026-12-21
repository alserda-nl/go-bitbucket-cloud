package client

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroupsCreate_RefusesAnEmptyWorkspaceBeforeACall(t *testing.T) {
	transport := &recordingTransport{}

	_, err := newTestClient(t, transport).Groups.Create(t.Context(), "", "developers")

	assert.ErrorIs(t, err, ErrInvalidOption)
	assert.Empty(t, transport.requests, "no call may be sent")
}

func TestAsGroupNotFound_MatchesErrNotFoundForARefusedGroupOnly(t *testing.T) {
	cases := []struct {
		name     string
		refusal  *APIError
		expected bool
	}{
		{
			name: "a 400 that refuses the group",
			refusal: &APIError{
				StatusCode: http.StatusBadRequest,
				Fields:     map[string][]string{"group": {"No group matches the given query"}},
			},
			expected: true,
		},
		{
			name: "a 400 that refuses another field",
			refusal: &APIError{
				StatusCode: http.StatusBadRequest,
				Fields:     map[string][]string{"name": {"A group with that name already exists."}},
			},
			expected: false,
		},
		{
			name:     "a 400 that names no field",
			refusal:  &APIError{StatusCode: http.StatusBadRequest},
			expected: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := errors.Is(asGroupNotFound(testCase.refusal), ErrNotFound)

			assert.Equal(t, testCase.expected, actual, "asGroupNotFound(%v) matching ErrNotFound", testCase.refusal.Fields)
		})
	}
}
