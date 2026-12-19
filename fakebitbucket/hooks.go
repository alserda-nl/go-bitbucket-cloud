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

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The samples NewWebhook and NewRepositoryWebhook start from: Bitbucket's answers for a workspace's
// webhook and for a repository's.
var (
	//go:embed samples/webhook.json
	webhookSample []byte
	//go:embed samples/repository-webhook.json
	repositoryWebhookSample []byte
)

// The error answers of the webhook endpoints, a workspace's and a repository's alike.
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

// The event lists Bitbucket answers for a repository's webhooks and for a workspace's, and its refusals
// of a list asked with a credential or for another subject type.
var (
	//go:embed samples/hook-events-repository.json
	repositoryHookEventsSample []byte
	//go:embed samples/hook-events-workspace.json
	workspaceHookEventsSample []byte
	//go:embed samples/errors/hook-events-token-refused.json
	hookEventsTokenRefusedSample []byte
	//go:embed samples/errors/hook-events-subject-unknown.json
	hookEventsSubjectUnknownSample []byte
)

// The page sizes of the webhooks lists: Bitbucket refuses a page size of 101 with 400.
const (
	hooksDefaultPage = 10
	hooksLargestPage = 100
)

// The page sizes of the webhook event lists: Bitbucket refuses a page size of 101 with 400.
const (
	hookEventsDefaultPage = 30
	hookEventsLargestPage = 100
)

// The subject types of a webhook, the kind of thing it belongs to.
const (
	workspaceSubject  = "workspace"
	repositorySubject = "repository"
)

// longestWebhookSecret is the most bytes in UTF-8 Bitbucket takes in a webhook's secret.
const longestWebhookSecret = 128

// storedWebhook is a webhook and its secret, which the fake never answers.
type storedWebhook struct {
	// hook is the webhook without its address, subject and secret_set, which webhooks.answer fills.
	hook models.WebhookSubscription
	// secret is the webhook's secret, empty for none.
	secret string
}

// webhooks are the webhooks of a workspace or a repository, which the routes of either change alike.
type webhooks struct {
	// stored are the webhooks, oldest first.
	stored *[]storedWebhook
	// address is the API address of their workspace or repository, which a webhook's address starts with.
	address string
	// subject is their workspace or repository as a webhook answers it.
	subject models.WebhookSubscriptionSubject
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

// NewWebhook returns a workspace's webhook as Bitbucket answers one, with a UUID no other builder call
// returns. It stores nothing: SeedWorkspaceWebhook puts it in a fake.
func NewWebhook() models.WebhookSubscription {
	var hook models.WebhookSubscription
	decodeSample(webhookSample, &hook)

	hook.UUID = uuidFor(nextID())

	return hook
}

// NewRepositoryWebhook returns a repository's webhook as Bitbucket answers one, with a UUID no other
// builder call returns. It stores nothing: SeedRepositoryWebhook puts it in a repository.
func NewRepositoryWebhook() models.WebhookSubscription {
	var hook models.WebhookSubscription
	decodeSample(repositoryWebhookSample, &hook)

	hook.UUID = uuidFor(nextID())

	return hook
}

// SeedWorkspaceWebhook stores a webhook without a secret in a workspace, as if it existed in Bitbucket,
// and returns it as the fake answers it. It panics when SeedWorkspace did not store that workspace first.
func (s *Server) SeedWorkspaceWebhook(workspace models.Workspace, hook models.WebhookSubscription) models.WebhookSubscription {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored, found := s.findWorkspace(workspace.UUID)
	if !found {
		panic(fmt.Sprintf("fakebitbucket: SeedWorkspaceWebhook: SeedWorkspace stored no workspace %s", workspace.Slug))
	}

	return s.workspaceWebhooks(stored).seed(hook)
}

// SeedRepositoryWebhook stores a webhook without a secret in a repository, as if it existed in Bitbucket,
// and returns it as the fake answers it. It panics when SeedRepository did not store that repository
// first.
func (s *Server) SeedRepositoryWebhook(repository models.Repository, hook models.WebhookSubscription) models.WebhookSubscription {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.seededRepository("SeedRepositoryWebhook", repository).webhooks().seed(hook)
}

// seed stores hook without a secret and returns it as the fake answers it.
func (h webhooks) seed(hook models.WebhookSubscription) models.WebhookSubscription {
	*h.stored = append(*h.stored, storedWebhook{hook: hook})

	return h.answer(storedWebhook{hook: hook})
}

// workspaceWebhooks returns a workspace's webhooks; s.mu is held.
func (s *Server) workspaceWebhooks(workspace models.Workspace) webhooks {
	if s.hooks[workspace.UUID] == nil {
		s.hooks[workspace.UUID] = &[]storedWebhook{}
	}

	return webhooks{
		stored:  s.hooks[workspace.UUID],
		address: fmt.Sprintf("%s/workspaces/%s", apiAddress, workspace.Slug),
		subject: models.WebhookSubscriptionSubject{
			Links: models.AccountLinks{
				Avatar: workspace.Links.Avatar,
				HTML:   workspace.Links.HTML,
				Self:   workspace.Links.Self,
			},
			Name: workspace.Name,
			Slug: workspace.Slug,
			Type: workspaceSubject,
			UUID: workspace.UUID,
		},
	}
}

// webhooks returns the repository's webhooks. The lock is held.
func (r *storedRepository) webhooks() webhooks {
	return webhooks{
		stored:  &r.hooks,
		address: r.apiBase(),
		subject: models.WebhookSubscriptionSubject{
			FullName: r.repository.FullName,
			Links: models.AccountLinks{
				Avatar: r.repository.Links.Avatar,
				HTML:   r.repository.Links.HTML,
				Self:   r.repository.Links.Self,
			},
			Name: r.repository.Name,
			Type: repositorySubject,
			UUID: r.repository.UUID,
		},
	}
}

// workspaceWebhooksRoute serves a route of a workspace's webhooks: handle gets them, with the lock held.
func (s *Server) workspaceWebhooksRoute(handle func(http.ResponseWriter, *http.Request, webhooks)) http.HandlerFunc {
	return s.workspaceRoute(func(w http.ResponseWriter, r *http.Request, workspace models.Workspace) {
		handle(w, r, s.workspaceWebhooks(workspace))
	})
}

// repositoryWebhooksRoute serves a route of a repository's webhooks: handle gets them, with the lock held.
func (s *Server) repositoryWebhooksRoute(handle func(http.ResponseWriter, *http.Request, webhooks)) http.HandlerFunc {
	return s.repositoryRoute(repositoryNotFoundSample, func(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
		handle(w, r, repository.webhooks())
	})
}

// handleCreateWebhook creates a webhook and answers 201, ignoring a secret_set the body sends, as
// Bitbucket does; webhooks.refused says what it refuses.
func handleCreateWebhook(w http.ResponseWriter, r *http.Request, hooks webhooks) {
	body, ok := decodeBody[hookRequest](w, r, "webhook")
	if !ok || hooks.refused(w, r, body) {
		return
	}

	// The answer sets the address and the subject, so a workspace's sample serves both kinds.
	stored := storedWebhook{hook: NewWebhook()}
	stored.hook.CreatedAt = time.Now().UTC()
	stored.apply(body)
	*hooks.stored = append(*hooks.stored, stored)

	writeJSON(w, http.StatusCreated, hooks.answer(stored))
}

// handleGetWebhook answers the webhook the path names.
func handleGetWebhook(w http.ResponseWriter, r *http.Request, hooks webhooks) {
	index, found := hooks.find(w, r)
	if !found {
		return
	}

	writeJSON(w, http.StatusOK, hooks.answer((*hooks.stored)[index]))
}

// handleUpdateWebhook replaces the webhook the path names with the body, as a whole, and answers it. A
// body without a secret keeps the webhook's; an empty or null one removes it.
func handleUpdateWebhook(w http.ResponseWriter, r *http.Request, hooks webhooks) {
	index, found := hooks.find(w, r)
	if !found {
		return
	}

	body, ok := decodeBody[hookRequest](w, r, "webhook")
	if !ok || hooks.refused(w, r, body) {
		return
	}

	stored := &(*hooks.stored)[index]
	stored.apply(body)

	writeJSON(w, http.StatusOK, hooks.answer(*stored))
}

// handleDeleteWebhook deletes the webhook the path names and answers 204.
func handleDeleteWebhook(w http.ResponseWriter, r *http.Request, hooks webhooks) {
	index, found := hooks.find(w, r)
	if !found {
		return
	}

	*hooks.stored = slices.Delete(*hooks.stored, index, index+1)

	w.WriteHeader(http.StatusNoContent)
}

// handleListWebhooks lists the webhooks without the page number and the size Bitbucket leaves out of
// these lists: a workspace's oldest first and a repository's in the order of their UUIDs, as Bitbucket
// does.
func handleListWebhooks(w http.ResponseWriter, r *http.Request, hooks webhooks) {
	listed := *hooks.stored
	if hooks.subject.Type == repositorySubject {
		listed = slices.SortedFunc(slices.Values(listed), func(a, b storedWebhook) int {
			return strings.Compare(a.hook.UUID, b.hook.UUID)
		})
	}

	items := make([]any, 0, len(listed))
	for _, hook := range listed {
		items = append(items, hooks.answer(hook))
	}

	writePage(w, r, items, hooksDefaultPage, hooksLargestPage, "page", "size")
}

// handleListWebhookEvents lists the events Bitbucket lists for the webhooks of the subject type the path
// names. Bitbucket refuses the list to a request with a credential, and a subject type it has no events for.
func handleListWebhookEvents(w http.ResponseWriter, r *http.Request) {
	if credentialOf(r) != CredentialNone {
		writeSample(w, hookEventsTokenRefusedSample)
		return
	}

	subjectType := r.PathValue("subject_type")
	events, found := webhookEvents(subjectType)
	if !found {
		writeSampleWithMessage(w, hookEventsSubjectUnknownSample, fmt.Sprintf("No events for %q", subjectType))
		return
	}

	writePage(w, r, anys(events), hookEventsDefaultPage, hookEventsLargestPage)
}

// webhookEvents returns the events Bitbucket lists for the webhooks of subjectType, and false for a
// subject type it has no events for.
func webhookEvents(subjectType string) ([]models.WebhookEvent, bool) {
	var sample []byte
	switch subjectType {
	case workspaceSubject:
		sample = workspaceHookEventsSample
	case repositorySubject:
		sample = repositoryHookEventsSample
	default:
		return nil, false
	}

	var list struct {
		// Values are the events, all on the sample's one page.
		Values []models.WebhookEvent `json:"values"`
	}
	decodeSample(sample, &list)

	return list.Values, true
}

// listsEvent reports whether events, a list webhookEvents returned, holds event.
func listsEvent(events []models.WebhookEvent, event string) bool {
	return slices.ContainsFunc(events, func(listed models.WebhookEvent) bool { return listed.Event == event })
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

// refused answers Bitbucket's refusal of a webhook's body and reports true, or reports false when the
// body is taken: no events, an event Bitbucket does not list for these webhooks, a URL hookURLRefused
// refuses, and a secret over 128 bytes in UTF-8.
func (h webhooks) refused(w http.ResponseWriter, r *http.Request, body hookRequest) bool {
	if len(body.Events) == 0 {
		writeSample(w, hookEventsNoneSample)
		return true
	}

	ownEvents, _ := webhookEvents(h.subject.Type)
	workspaceEvents, _ := webhookEvents(workspaceSubject)
	for _, event := range body.Events {
		switch {
		case listsEvent(ownEvents, event):
		// A repository's webhook refuses an event only a workspace's take by its name.
		case listsEvent(workspaceEvents, event):
			writeChangedSample(w, hookEventNotForRepositoriesSample, func(answer map[string]any) {
				answer["error"].(map[string]any)["fields"] = map[string]any{
					"events": []string{fmt.Sprintf("%q is not a valid hook event", event)},
				}
			})
			return true
		default:
			writeSample(w, hookEventUnknownSample)
			return true
		}
	}

	if hookURLRefused(w, r, body.URL) {
		return true
	}

	if len(body.Secret.text) > longestWebhookSecret {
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

// answer returns a stored webhook as Bitbucket answers it: with its address, its subject and whether it
// has a secret, never the secret itself.
func (h webhooks) answer(stored storedWebhook) models.WebhookSubscription {
	hook := stored.hook
	hook.Links = models.WebhookSubscriptionLinks{
		Self: models.Link{Href: fmt.Sprintf("%s/hooks/%s", h.address, url.PathEscape(hook.UUID))},
	}
	hook.SecretSet = stored.secret != ""
	hook.Subject = h.subject

	return hook
}

// find returns the index of the webhook the path names, its UUID in any case, or answers Bitbucket's
// 404, whose message names the UUID without braces, and reports false.
func (h webhooks) find(w http.ResponseWriter, r *http.Request) (int, bool) {
	uuid := r.PathValue("uid")
	index := slices.IndexFunc(*h.stored, func(hook storedWebhook) bool {
		return strings.EqualFold(hook.hook.UUID, uuid)
	})
	if index < 0 {
		writeSampleWithMessage(w, hookNotFoundSample, fmt.Sprintf("%s is not a valid hook", strings.Trim(uuid, "{}")))
		return index, false
	}

	return index, true
}
