package models

import "time"

// User is a user's account as its own address in the API answers it: GET /2.0/user for the account
// a credential belongs to, GET /2.0/users/{selected_user} for any user.
type User struct {
	// AccountID is the user's Atlassian account ID.
	AccountID string `json:"account_id"`
	// AccountStatus is "active", the one value Bitbucket documents, saying more may be added.
	AccountStatus string `json:"account_status"`
	// CreatedOn is when the account was created.
	CreatedOn time.Time `json:"created_on"`
	// DisplayName is the user's name as Bitbucket shows it.
	DisplayName string `json:"display_name"`
	// Has2FAEnabled says whether the user signs in with two-step verification. Only the read of the
	// credential's own account answers it, and it can be null.
	Has2FAEnabled *bool `json:"has_2fa_enabled"`
	// IsStaff is true for an account Bitbucket marks as its staff's.
	IsStaff bool `json:"is_staff"`
	// Links are the user's picture, their page on bitbucket.org and API addresses.
	Links UserLinks `json:"links"`
	// Location is the user's location, which can be null.
	Location *string `json:"location"`
	// Nickname is the name the user chose; it need not be unique.
	Nickname string `json:"nickname"`
	// Type is "user".
	Type string `json:"type"`
	// Username is the user's username, which only the read of the credential's own account answers.
	Username string `json:"username,omitempty"`
	// UUID is the user's UUID, which never changes.
	UUID UUID `json:"uuid"`
}

// UserLinks are a user's "links": user.Links.HTML.Href is their page on bitbucket.org.
type UserLinks struct {
	// Avatar is the address of the user's picture.
	Avatar Link `json:"avatar"`
	// Hooks is the API address of the webhooks of the workspace that has the user's UUID.
	Hooks Link `json:"hooks"`
	// HTML is the user's page on bitbucket.org.
	HTML Link `json:"html"`
	// Repositories is the API address of the repositories of the workspace that has the user's UUID.
	Repositories Link `json:"repositories"`
	// Self is the user's address in the API.
	Self Link `json:"self"`
	// Snippets is the API address of the user's snippets.
	Snippets Link `json:"snippets"`
}

// Email is one of the addresses of the account a credential belongs to.
type Email struct {
	// Email is the address.
	Email string `json:"email"`
	// IsConfirmed is true for an address the user confirmed.
	IsConfirmed bool `json:"is_confirmed"`
	// IsPrimary is true for the account's primary address.
	IsPrimary bool `json:"is_primary"`
	// Links are the address's own address in the API.
	Links SelfLinks `json:"links"`
	// Type is "email".
	Type string `json:"type"`
}
