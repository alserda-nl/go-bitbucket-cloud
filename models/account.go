package models

// Account is a user, an app user or a team as another object embeds it, such as a project's owner.
type Account struct {
	// AccountID is a user's or an app user's Atlassian account ID; a team has none.
	AccountID string `json:"account_id"`
	// DisplayName is the account's name as Bitbucket shows it.
	DisplayName string `json:"display_name"`
	// Email is the account's address; Bitbucket answers it only in a members list filtered by it.
	Email string `json:"email,omitempty"`
	// Links are the account's picture, its page on bitbucket.org and its address in the API.
	Links AccountLinks `json:"links"`
	// Nickname is the name a user chose; it need not be unique, and a team has none.
	Nickname string `json:"nickname"`
	// Type is "team", "user" or "app_user".
	Type string `json:"type"`
	// Username is a team's username, which need not be its workspace's slug. An embedded user has
	// none: only Users.GetCurrent answers one, for the credential's own account.
	Username string `json:"username"`
	// UUID is the account's UUID, which never changes.
	UUID UUID `json:"uuid"`
}

// AccountLinks are an account's "links": account.Links.HTML.Href is its page on bitbucket.org.
type AccountLinks struct {
	// Avatar is the address of the account's picture.
	Avatar Link `json:"avatar"`
	// HTML is the account's page on bitbucket.org.
	HTML Link `json:"html"`
	// Self is the account's address in the API.
	Self Link `json:"self"`
}
