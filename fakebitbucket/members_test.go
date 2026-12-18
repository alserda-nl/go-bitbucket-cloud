package fakebitbucket_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

// filterOf91Addresses returns a members filter of one address more than Bitbucket takes.
func filterOf91Addresses() string {
	return fmt.Sprintf("user.email IN (%s)", strings.TrimSuffix(strings.Repeat(`"a@example.org",`, 91), ","))
}

func TestServer_RefusesAMembersFilterAsBitbucketDoes(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")

	cases := []struct {
		name            string
		filter          string
		expectedStatus  int
		expectedMessage string
	}{
		{
			name:            "= instead of IN",
			filter:          `user.email="someone@example.com"`,
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: `Invalid filter query expression: Email filtering expressions only support "IN" and "NOT IN" operations`,
		},
		{
			name:            "a double quote inside an address",
			filter:          `user.email IN ("no"body@example.org")`,
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: `Invalid filter query expression: Illegal character in input: 'body@example.org")', line: 1, error`,
		},
		{
			name:            "an address without quotes",
			filter:          `user.email IN (someone@example.com)`,
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: `Invalid filter query expression: Illegal character in input: 'someone@example.com)', line: 1, error`,
		},
		{
			name:            "91 addresses",
			filter:          filterOf91Addresses(),
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid filter query expression: Can only filter against a maximum of 90 emails",
		},
		{
			name:            "NOT IN, which the fake has no recorded answer for",
			filter:          `user.email NOT IN ("someone@example.com")`,
			expectedStatus:  http.StatusNotImplemented,
			expectedMessage: `fakebitbucket has no recorded answer for GET /2.0/workspaces/acme/members: the filter "user.email NOT IN (\"someone@example.com\")"`,
		},
		{
			name:            "a quote that is not closed, which the fake has no recorded answer for",
			filter:          `user.email IN ("someone@example.com)`,
			expectedStatus:  http.StatusNotImplemented,
			expectedMessage: `fakebitbucket has no recorded answer for GET /2.0/workspaces/acme/members: the filter "user.email IN (\"someone@example.com)"`,
		},
		{
			name:            "an escape the fake has no recorded answer for",
			filter:          `user.email IN ("tab\there@example.org")`,
			expectedStatus:  http.StatusNotImplemented,
			expectedMessage: `fakebitbucket has no recorded answer for GET /2.0/workspaces/acme/members: the filter "user.email IN (\"tab\\there@example.org\")"`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := send(t, fake, http.MethodGet, fmt.Sprintf("/2.0/workspaces/acme/members?q=%s", url.QueryEscape(testCase.filter)))

			assert.Equal(t, testCase.expectedStatus, actual.status)
			assert.Equal(t, testCase.expectedMessage, errorMessage(actual.body))
		})
	}
}

func TestServer_AddsAMembersAddressOnlyToAListFilteredByIt(t *testing.T) {
	fake := fakebitbucket.New(t)
	seededWorkspace(fake, "acme")

	filter := fmt.Sprintf("q=%s", url.QueryEscape(fmt.Sprintf("user.email IN (%q, \"nobody@example.org\")", fakebitbucket.Email)))
	cases := []struct {
		name          string
		query         string
		expectedEmail any
	}{
		{
			name:          "a filter that asks for the address",
			query:         fmt.Sprintf("%s&fields=%%2Bvalues.user.email", filter),
			expectedEmail: fakebitbucket.Email,
		},
		{
			name:          "a filter that does not ask for it",
			query:         filter,
			expectedEmail: nil,
		},
		{
			name:          "no filter",
			query:         "fields=%2Bvalues.user.email",
			expectedEmail: nil,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := send(t, fake, http.MethodGet, fmt.Sprintf("/2.0/workspaces/acme/members?%s", testCase.query))

			require.Equal(t, http.StatusOK, actual.status)

			values, _ := actual.body["values"].([]any)
			require.Len(t, values, 1)

			user, _ := values[0].(map[string]any)["user"].(map[string]any)
			assert.Equal(t, fakebitbucket.User().UUID, user["uuid"])
			assert.Equal(t, testCase.expectedEmail, user["email"])
		})
	}
}
