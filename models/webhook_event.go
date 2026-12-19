package models

// WebhookEvent is an event a webhook can send a request for, as Bitbucket lists them for a repository's
// webhooks or a workspace's.
type WebhookEvent struct {
	// Category groups the event, such as "Repository" or "Pull Request".
	Category string `json:"category"`
	// Description says when the event happens.
	Description string `json:"description"`
	// Event is the event's name in a webhook's events, such as "repo:push".
	Event string `json:"event"`
	// Label is the event's name for people, such as "Push".
	Label string `json:"label"`
}
