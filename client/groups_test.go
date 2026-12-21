package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroupsCreate_RefusesAnEmptyWorkspaceBeforeACall(t *testing.T) {
	transport := &recordingTransport{}

	_, err := newTestClient(t, transport).Groups.Create(t.Context(), "", "developers")

	assert.ErrorIs(t, err, ErrInvalidOption)
	assert.Empty(t, transport.requests, "no call may be sent")
}
