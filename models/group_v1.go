package models

// GroupV1 is a workspace's group as Bitbucket's 1.0 group API answers it: its settings and, in some
// answers, its members. Group is the shorter form the 2.0 permission calls embed.
type GroupV1 struct {
	// AutoAdd is the group's auto_add setting, which Bitbucket no longer takes as true.
	AutoAdd bool `json:"auto_add"`
	// EmailForwardingDisabled is true when the group turns email forwarding to its members off. A new
	// group has none until its first update, and an update that leaves it out sets false.
	EmailForwardingDisabled *bool `json:"email_forwarding_disabled"`
	// Members are the group's members, in the answers of the list, a create and an update only.
	Members []AccountV1 `json:"members"`
	// Name is the group's name.
	Name string `json:"name"`
	// Owner is the group's workspace, as a team.
	Owner AccountV1 `json:"owner"`
	// Permission is the permission Bitbucket gives the group on each new repository, nil for none;
	// Bitbucket no longer takes one.
	Permission *string `json:"permission"`
	// Slug names the group in its calls. A new name gives the group a new slug.
	Slug string `json:"slug"`
}

// GroupV1Request is the body of a group's update. Both fields are always sent, as Bitbucket sets an
// email forwarding setting the body leaves out to false.
type GroupV1Request struct {
	// EmailForwardingDisabled turns email forwarding to the group's members off.
	EmailForwardingDisabled bool `json:"email_forwarding_disabled"`
	// Name is the group's name.
	Name string `json:"name"`
}

// AccountV1 is an account as Bitbucket's 1.0 API answers it: a group's member, or its owner, a team.
type AccountV1 struct {
	// AccountID is a user's Atlassian account ID; a team has none.
	AccountID string `json:"account_id"`
	// Avatar is the address of the account's picture.
	Avatar string `json:"avatar"`
	// DisplayName is the account's name as Bitbucket shows it.
	DisplayName string `json:"display_name"`
	// IsActive is the account's is_active flag; a group's owner has it only in a create's and an update's
	// answer.
	IsActive bool `json:"is_active"`
	// IsStaff is the account's is_staff flag; a group's owner has it only in a create's and an update's
	// answer.
	IsStaff bool `json:"is_staff"`
	// IsTeam is true for a team, such as a group's owner.
	IsTeam bool `json:"is_team"`
	// Nickname is the name a user chose, or a team's name, which can differ from its workspace's slug.
	Nickname string `json:"nickname"`
	// ResourceURI is the account's path in the 1.0 API, its UUID escaped; some answers start it with /api.
	ResourceURI string `json:"resource_uri"`
	// UUID is the account's UUID in braces, which never changes.
	UUID UUID `json:"uuid"`
}
