package e2e

import (
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type hookStage struct {
	stage

	client *client.Client

	// repository holds the hooks, or the workspace does while it is empty.
	repository models.Repository
	// request is what the last create or update sent, which the next update starts from.
	request models.WebhookSubscriptionRequest
	created *models.WebhookSubscription
	read    *models.WebhookSubscription
	hooks   []models.WebhookSubscription
	// subjectType is what the last event list was for.
	subjectType string
	events      []models.WebhookEvent
	err         error
}

func newWebhookStage(t *testing.T) (*hookStage, *hookStage, *hookStage) {
	s := &hookStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *hookStage) and() *hookStage { return s }

func (s *hookStage) a_workspace() *hookStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	return s
}

func (s *hookStage) a_repository() *hookStage {
	s.a_workspace()
	s.repository = seedRepository(s.fake, s.workspace, "website")
	return s
}

// onTheWorkspace reports whether the hooks are the workspace's, as no repository was given.
func (s *hookStage) onTheWorkspace() bool {
	return s.repository.Slug == ""
}

func (s *hookStage) a_hook_is_created(request models.WebhookSubscriptionRequest) *hookStage {
	ctx := s.t.Context()
	s.request = request
	if s.onTheWorkspace() {
		s.created, s.err = s.client.Webhooks.CreateWorkspaceWebhook(ctx, s.workspace.Slug, request)
	} else {
		s.created, s.err = s.client.Webhooks.CreateRepositoryWebhook(ctx, s.workspace.Slug, s.repository.Slug, request)
	}

	return s
}

func (s *hookStage) a_hook_is_created_with_the_events(events ...string) *hookStage {
	return s.a_hook_is_created(models.WebhookSubscriptionRequest{
		Active:      true,
		Description: "Deploys",
		Events:      events,
		URL:         "https://example.com/hooks/deploy",
	})
}

func (s *hookStage) a_hook_is_created_with_the_secret(secret string) *hookStage {
	return s.a_hook_is_created(models.WebhookSubscriptionRequest{
		Active: true,
		Events: []string{"repo:push"},
		Secret: &secret,
		URL:    "https://example.com/hooks/signed",
	})
}

func (s *hookStage) the_hook_is_updated() *hookStage {
	s.require.NotNil(s.created, "the hook's create")
	ctx := s.t.Context()
	if s.onTheWorkspace() {
		_, s.err = s.client.Webhooks.UpdateWorkspaceWebhook(ctx, s.workspace.Slug, s.created.UUID, s.request)
	} else {
		_, s.err = s.client.Webhooks.UpdateRepositoryWebhook(ctx, s.workspace.Slug, s.repository.Slug, s.created.UUID, s.request)
	}

	return s
}

func (s *hookStage) the_hook_is_updated_with_the_description(description string) *hookStage {
	s.request.Description = description
	return s.the_hook_is_updated()
}

func (s *hookStage) the_hook_is_updated_without_its_secret() *hookStage {
	s.request.Secret = nil
	return s.the_hook_is_updated()
}

func (s *hookStage) the_hook_is_updated_with_an_empty_secret() *hookStage {
	return s.the_hook_is_updated_with_the_secret("")
}

func (s *hookStage) the_hook_is_updated_with_the_secret(secret string) *hookStage {
	s.request.Secret = &secret
	return s.the_hook_is_updated()
}

func (s *hookStage) the_hook_is_read() *hookStage {
	s.require.NotNil(s.created, "the hook's create")
	ctx := s.t.Context()
	if s.onTheWorkspace() {
		s.read, s.err = s.client.Webhooks.GetWorkspaceWebhook(ctx, s.workspace.Slug, s.created.UUID)
	} else {
		s.read, s.err = s.client.Webhooks.GetRepositoryWebhook(ctx, s.workspace.Slug, s.repository.Slug, s.created.UUID)
	}

	return s
}

func (s *hookStage) the_hooks_are_listed() *hookStage {
	ctx := s.t.Context()
	if s.onTheWorkspace() {
		s.hooks, s.err = s.client.Webhooks.ListWorkspaceWebhooks(ctx, s.workspace.Slug)
	} else {
		s.hooks, s.err = s.client.Webhooks.ListRepositoryWebhooks(ctx, s.workspace.Slug, s.repository.Slug)
	}

	return s
}

func (s *hookStage) the_hook_is_deleted() *hookStage {
	s.require.NotNil(s.created, "the hook's create")
	ctx := s.t.Context()
	if s.onTheWorkspace() {
		s.err = s.client.Webhooks.DeleteWorkspaceWebhook(ctx, s.workspace.Slug, s.created.UUID)
	} else {
		s.err = s.client.Webhooks.DeleteRepositoryWebhook(ctx, s.workspace.Slug, s.repository.Slug, s.created.UUID)
	}

	return s
}

func (s *hookStage) the_events_are_listed_for(subjectType string, opts ...client.ListOption) *hookStage {
	s.subjectType = subjectType
	s.events, s.err = s.client.Webhooks.ListWebhookEvents(s.t.Context(), subjectType, opts...)
	return s
}

func (s *hookStage) the_hook_was_created() *hookStage {
	s.require.NoError(s.err)
	s.assert.Equal("webhook_subscription", s.created.Type)
	return s
}

func (s *hookStage) the_hook_is_read_as_created_with_each_event_once(events ...string) *hookStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.created.UUID, s.read.UUID)
	s.assert.ElementsMatch(events, s.read.Events)
	s.assert.Equal(s.request.URL, s.read.URL)
	s.assert.Equal(s.request.Description, s.read.Description)
	s.assert.True(s.read.Active)
	s.assert.False(s.read.SecretSet)
	if s.onTheWorkspace() {
		s.assert.Equal("workspace", s.read.Subject.Type)
		s.assert.Equal(s.workspace.Slug, s.read.Subject.Slug)
	} else {
		s.assert.Equal(s.repository.FullName, s.read.Subject.FullName)
	}

	return s
}

func (s *hookStage) the_description_is(description string) *hookStage {
	s.require.NoError(s.err)
	s.assert.Equal(description, s.read.Description)
	return s
}

func (s *hookStage) the_hook_is_listed() *hookStage {
	s.require.NoError(s.err)
	s.require.Len(s.hooks, 1)
	s.assert.Equal(s.created.UUID, s.hooks[0].UUID)
	return s
}

func (s *hookStage) the_hook_has_a_secret(expected bool) *hookStage {
	s.require.NoError(s.err)
	s.assert.Equal(expected, s.read.SecretSet)
	return s
}

func (s *hookStage) the_hook_is_not_found() *hookStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *hookStage) the_call_is_refused_with(status int) *hookStage {
	s.checkRefusedWith(s.err, status)
	return s
}

func (s *hookStage) the_refusal_says(message string) *hookStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(message, apiErr.Message)
	return s
}

func (s *hookStage) the_refused_field_is(field, message string) *hookStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(map[string][]string{field: {message}}, apiErr.Fields)
	return s
}

func (s *hookStage) the_refused_field_is_named(field string) *hookStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Contains(apiErr.Fields, field)
	return s
}

func (s *hookStage) the_events_are_listed(count int, event string) *hookStage {
	s.require.NoError(s.err)
	s.require.Len(s.events, count)

	index := slices.IndexFunc(s.events, func(listed models.WebhookEvent) bool { return listed.Event == event })
	s.require.GreaterOrEqual(index, 0, "the event %s", event)
	s.assert.NotEmpty(s.events[index].Category)
	s.assert.NotEmpty(s.events[index].Label)
	return s
}

func (s *hookStage) the_events_took_n_requests(count int) *hookStage {
	s.checkRequestCount(path.Join("/2.0/hook_events", s.subjectType), count)
	return s
}

func (s *hookStage) the_requests_carried_no_credential() *hookStage {
	for _, request := range s.fake.Requests() {
		if strings.HasPrefix(request.Path, "/2.0/hook_events/") {
			s.assert.Equal(fakebitbucket.CredentialNone, request.Credential, "the credential of %s", request.Path)
		}
	}

	return s
}
