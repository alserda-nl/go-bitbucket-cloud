package fakebitbucket

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// repositoryWebhookSample is Bitbucket's answer for a repository's webhook, which NewRepositoryWebhook
// starts from.
//
//go:embed samples/repository-webhook.json
var repositoryWebhookSample []byte

// The error answers of a repository's webhook endpoints.
var (
	//go:embed samples/errors/hook-not-found.json
	hookNotFoundSample []byte
	//go:embed samples/errors/hook-events-none.json
	hookEventsNoneSample []byte
	//go:embed samples/errors/hook-event-unknown.json
	hookEventUnknownSample []byte
	//go:embed samples/errors/hook-event-not-for-repositories.json
	hookEventNotForRepositoriesSample []byte
	//go:embed samples/errors/hook-url-unparsable.json
	hookURLUnparsableSample []byte
	//go:embed samples/errors/hook-url-not-public.json
	hookURLNotPublicSample []byte
	//go:embed samples/errors/hook-secret-too-long.json
	hookSecretTooLongSample []byte
)

// The events Bitbucket lists for a repository's webhooks, and those it lists for a workspace's only,
// which a repository's webhook refuses by name.
const (
	repositoryWebhookEvents = `repo:push repo:fork repo:updated repo:commit_comment_created
		repo:commit_status_created repo:commit_status_updated pullrequest:created pullrequest:push
		pullrequest:updated pullrequest:approved pullrequest:unapproved pullrequest:changes_request_created
		pullrequest:changes_request_removed pullrequest:fulfilled pullrequest:rejected
		pullrequest:comment_created pullrequest:comment_updated pullrequest:comment_deleted
		pullrequest:comment_resolved pullrequest:comment_reopened issue:created issue:updated
		issue:comment_created pipeline:span_created`
	workspaceOnlyWebhookEvents = "project:updated repo:created repo:deleted repo:imported repo:transfer"
)

// longestWebhookSecret is the most characters Bitbucket takes in a webhook's secret.
const longestWebhookSecret = 128

// storedWebhook is a repository's webhook and its secret, which the fake never answers.
type storedWebhook struct {
	// hook is the webhook without its address, subject and secret_set, which hookAnswer fills.
	hook models.WebhookSubscription
	// secret is the webhook's secret, empty for none.
	secret string
}

// hookRequest is the body of a webhook's create and update.
type hookRequest struct {
	// Active is false for a webhook that sends nothing, and when the body leaves it out.
	Active bool `json:"active"`
	// Description is the webhook's title.
	Description string `json:"description"`
	// Events are the events the webhook sends a request for.
	Events []string `json:"events"`
	// Secret is the webhook's secret, or empty to remove it.
	Secret sentText `json:"secret"`
	// SkipCertVerification sends the requests without checking the URL's certificate.
	SkipCertVerification bool `json:"skip_cert_verification"`
	// URL is where the webhook sends its requests.
	URL string `json:"url"`
}

// sentText is a body's text that tells a field the body leaves out from one it sends; null reads as "".
type sentText struct {
	// text is what the body sent.
	text string
	// sent is true when the body has the field, null included.
	sent bool
}

// UnmarshalJSON reads the field's text, which encoding/json calls for null too.
func (t *sentText) UnmarshalJSON(data []byte) error {
	t.sent = true
	if string(data) == jsonNull {
		return nil
	}

	return json.Unmarshal(data, &t.text)
}

// NewRepositoryWebhook returns a repository's webhook as Bitbucket answers one, with a UUID no other
// builder call returns. It stores nothing: SeedRepositoryWebhook puts it in a repository.
func NewRepositoryWebhook() models.WebhookSubscription {
	var hook models.WebhookSubscription
	decodeSample(repositoryWebhookSample, &hook)

	hook.UUID = uuidFor(nextID())

	return hook
}

// SeedRepositoryWebhook stores a webhook without a secret in a repository, as if it existed in Bitbucket,
// and returns it as the fake answers it. It panics when SeedRepository did not store that repository
// first.
func (s *Server) SeedRepositoryWebhook(repository models.Repository, hook models.WebhookSubscription) models.WebhookSubscription {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedRepositoryWebhook", repository)
	stored.hooks = append(stored.hooks, storedWebhook{hook: hook})

	return hookAnswer(storedWebhook{hook: hook}, stored)
}

// handleCreateRepositoryWebhook creates a webhook in the repository the path names and answers 201,
// ignoring a secret_set the body sends, as Bitbucket does; hookRefused says what it refuses.
func (s *Server) handleCreateRepositoryWebhook(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[hookRequest](w, r, "webhook")
	if !ok || hookRefused(w, r, body) {
		return
	}

	stored := storedWebhook{hook: NewRepositoryWebhook()}
	stored.hook.CreatedAt = time.Now().UTC()
	stored.apply(body)
	repository.hooks = append(repository.hooks, stored)

	writeJSON(w, http.StatusCreated, hookAnswer(stored, repository))
}

// handleGetRepositoryWebhook answers the webhook the path names.
func (s *Server) handleGetRepositoryWebhook(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	uuid := r.PathValue("uid")
	index := repository.hookIndex(uuid)
	if index < 0 {
		writeWebhookNotFound(w, uuid)
		return
	}

	writeJSON(w, http.StatusOK, hookAnswer(repository.hooks[index], repository))
}

// handleUpdateRepositoryWebhook replaces the webhook the path names with the body, as a whole, and answers
// it. A body without a secret keeps the webhook's; an empty or null one removes it.
func (s *Server) handleUpdateRepositoryWebhook(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	index := repository.hookIndex(r.PathValue("uid"))
	if index < 0 {
		handleNoRecordedAnswer(w, r, "an update of a webhook the repository does not have")
		return
	}

	body, ok := decodeBody[hookRequest](w, r, "webhook")
	if !ok || hookRefused(w, r, body) {
		return
	}

	stored := &repository.hooks[index]
	stored.apply(body)

	writeJSON(w, http.StatusOK, hookAnswer(*stored, repository))
}

// handleDeleteRepositoryWebhook deletes the webhook the path names and answers 204.
func (s *Server) handleDeleteRepositoryWebhook(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	uuid := r.PathValue("uid")
	index := repository.hookIndex(uuid)
	if index < 0 {
		writeWebhookNotFound(w, uuid)
		return
	}

	repository.hooks = slices.Delete(repository.hooks, index, index+1)

	w.WriteHeader(http.StatusNoContent)
}

// handleListRepositoryWebhooks lists the repository's webhooks in the order of their UUIDs, as Bitbucket
// does, without the page number and the size it leaves out of this list.
func (s *Server) handleListRepositoryWebhooks(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	hooks := slices.SortedFunc(slices.Values(repository.hooks), func(a, b storedWebhook) int {
		return strings.Compare(a.hook.UUID, b.hook.UUID)
	})

	items := make([]any, 0, len(hooks))
	for _, hook := range hooks {
		items = append(items, hookAnswer(hook, repository))
	}

	writePage(w, r, items, hooksDefaultPage, hooksLargestPage, "page", "size")
}

// apply sets the webhook's fields from a create's or update's body: its events in alphabetical order
// without duplicates, and history_enabled false, as Bitbucket stores it on the Free plan.
func (h *storedWebhook) apply(body hookRequest) {
	h.hook.Active = body.Active
	h.hook.Description = body.Description
	h.hook.Events = slices.Compact(slices.Sorted(slices.Values(body.Events)))
	h.hook.HistoryEnabled = false
	h.hook.SkipCertVerification = body.SkipCertVerification
	h.hook.URL = body.URL

	if body.Secret.sent {
		h.secret = body.Secret.text
	}
}

// hookRefused answers Bitbucket's refusal of a webhook's body and reports true, or reports false when
// the body is taken: no events, an event Bitbucket does not know or lists for a workspace's webhooks
// only, a URL hookURLRefused refuses, and a secret over 128 characters.
func hookRefused(w http.ResponseWriter, r *http.Request, body hookRequest) bool {
	if len(body.Events) == 0 {
		writeSample(w, hookEventsNoneSample)
		return true
	}

	for _, event := range body.Events {
		switch {
		case slices.Contains(strings.Fields(workspaceOnlyWebhookEvents), event):
			writeChangedSample(w, hookEventNotForRepositoriesSample, func(answer map[string]any) {
				answer["error"].(map[string]any)["fields"] = map[string]any{
					"events": []string{fmt.Sprintf("%q is not a valid hook event", event)},
				}
			})
			return true
		case !slices.Contains(strings.Fields(repositoryWebhookEvents), event):
			writeSample(w, hookEventUnknownSample)
			return true
		}
	}

	if hookURLRefused(w, r, body.URL) {
		return true
	}

	if utf8.RuneCountInString(body.Secret.text) > longestWebhookSecret {
		writeSample(w, hookSecretTooLongSample)
		return true
	}

	return false
}

// hookURLRefused answers Bitbucket's refusal of a webhook's URL that does not parse or names a private
// address, or 501 for one the fake has no recorded answer for, and reports true; it reports false for a
// URL with a host name.
func hookURLRefused(w http.ResponseWriter, r *http.Request, text string) bool {
	if text == "" {
		handleNoRecordedAnswer(w, r, "a webhook without a URL")
		return true
	}

	address, err := url.Parse(text)
	if err != nil || address.Scheme == "" || address.Host == "" {
		writeSample(w, hookURLUnparsableSample)
		return true
	}

	if address.Scheme != "http" && address.Scheme != "https" {
		handleNoRecordedAnswer(w, r, "a webhook URL that is not HTTP")
		return true
	}

	host, err := netip.ParseAddr(address.Hostname())
	switch {
	case err != nil:
		return false
	case host.IsPrivate():
		writeSample(w, hookURLNotPublicSample)
		return true
	default:
		handleNoRecordedAnswer(w, r, "a webhook URL to an IP address that is not private")
		return true
	}
}

// hookAnswer returns a stored webhook as Bitbucket answers it: with its address, its repository as its
// subject and whether it has a secret, never the secret itself.
func hookAnswer(stored storedWebhook, repository *storedRepository) models.WebhookSubscription {
	hook := stored.hook
	hook.Links = models.WebhookSubscriptionLinks{
		Self: models.Link{Href: fmt.Sprintf("%s/hooks/%s", repository.apiBase(), url.PathEscape(hook.UUID))},
	}
	hook.SecretSet = stored.secret != ""
	hook.Subject = models.WebhookSubscriptionSubject{
		FullName: repository.repository.FullName,
		Links: models.AccountLinks{
			Avatar: repository.repository.Links.Avatar,
			HTML:   repository.repository.Links.HTML,
			Self:   repository.repository.Links.Self,
		},
		Name: repository.repository.Name,
		Type: "repository",
		UUID: repository.repository.UUID,
	}

	return hook
}

// writeWebhookNotFound answers Bitbucket's 404 for the webhook with uuid, which its message names without
// braces.
func writeWebhookNotFound(w http.ResponseWriter, uuid string) {
	writeSampleWithMessage(w, hookNotFoundSample, fmt.Sprintf("%s is not a valid hook", strings.Trim(uuid, "{}")))
}

// hookIndex returns the index of the repository's webhook with uuid, in any case, or -1.
func (r *storedRepository) hookIndex(uuid string) int {
	return slices.IndexFunc(r.hooks, func(hook storedWebhook) bool {
		return strings.EqualFold(hook.hook.UUID, uuid)
	})
}
