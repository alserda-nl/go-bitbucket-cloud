package models

import (
	"encoding/json"
	"time"
)

// WebhookSubscription is a webhook of a workspace or a repository: Bitbucket sends a request to its URL for each
// of its events.
type WebhookSubscription struct {
	// Active is true when Bitbucket sends the webhook's requests.
	Active bool `json:"active"`
	// CreatedAt is when the webhook was created.
	CreatedAt time.Time `json:"created_at"`
	// Description is the webhook's title.
	Description string `json:"description"`
	// Events are the events the webhook sends a request for, such as "repo:push".
	Events []string `json:"events"`
	// HistoryEnabled is true when Bitbucket keeps the webhook's requests for viewing.
	HistoryEnabled bool `json:"history_enabled"`
	// Links holds the webhook's address in the API.
	Links WebhookSubscriptionLinks `json:"links"`
	// ReadOnly is true for a webhook an app installed, which the API cannot change.
	ReadOnly bool `json:"read_only"`
	// SecretSet is true when the webhook signs its requests with a secret; the secret itself is never answered.
	SecretSet bool `json:"secret_set"`
	// SkipCertVerification is true when Bitbucket sends the requests without checking the URL's certificate.
	SkipCertVerification bool `json:"skip_cert_verification"`
	// Source is left out of Bitbucket's specification and its answers hold null, so its type is
	// unknown and it stays raw JSON.
	Source json.RawMessage `json:"source"`
	// Subject is the workspace or the repository the webhook belongs to, in the short form.
	Subject WebhookSubscriptionSubject `json:"subject"`
	// Type is "webhook_subscription".
	Type string `json:"type"`
	// URL is where Bitbucket sends the requests.
	URL string `json:"url"`
	// UUID is the webhook's UUID.
	UUID UUID `json:"uuid"`
}

// WebhookSubscriptionLinks are a webhook's "links".
type WebhookSubscriptionLinks struct {
	// Self is the webhook's address in the API.
	Self Link `json:"self"`
}

// WebhookSubscriptionSubject is the workspace or the repository a webhook belongs to, in the short form
// Bitbucket embeds.
type WebhookSubscriptionSubject struct {
	// FullName is a repository's workspace and slug, "acme/website"; a workspace has none.
	FullName string `json:"full_name,omitempty"`
	// Links are the subject's picture, its page on bitbucket.org and its address in the API.
	Links AccountLinks `json:"links"`
	// Name is the subject's name.
	Name string `json:"name"`
	// Slug is a workspace's slug; a repository's short form has none.
	Slug string `json:"slug,omitempty"`
	// Type is "workspace" or "repository".
	Type string `json:"type"`
	// UUID is the subject's UUID.
	UUID UUID `json:"uuid"`
}

// WebhookSubscriptionRequest is what a repository webhook's create and update send: the whole
// webhook, as Bitbucket refuses an update without its URL or events.
type WebhookSubscriptionRequest struct {
	// Active is false for a webhook that sends no requests.
	Active bool `json:"active"`
	// Description is the webhook's title.
	Description string `json:"description"`
	// Events are the events to send a request for, at least one, answered each once in Bitbucket's order.
	Events []string `json:"events"`
	// HistoryEnabled keeps the webhook's requests for viewing; Bitbucket stores false on the Free plan.
	HistoryEnabled bool `json:"history_enabled"`
	// Secret signs the requests, at most 128 characters. An update without it keeps the webhook's
	// secret; an empty one removes it.
	Secret *string `json:"secret,omitempty"`
	// SkipCertVerification sends the requests without checking the URL's certificate.
	SkipCertVerification bool `json:"skip_cert_verification"`
	// URL is where Bitbucket sends the requests; it refuses an address that is not publicly routable.
	URL string `json:"url"`
}
