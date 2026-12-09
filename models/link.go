package models

// Link is one of the addresses in an object's links.
type Link struct {
	// Href is the address itself, such as https://api.bitbucket.org/2.0/workspaces/acme.
	Href string `json:"href"`
}

// AvatarLinks are the links a create or an update sends: only the picture, as a data URL or, for a
// project, the address of an image Bitbucket downloads. A read answers an address of Bitbucket's instead.
type AvatarLinks struct {
	// Avatar is the picture, such as Link{Href: "data:image/png;base64,..."}.
	Avatar Link `json:"avatar"`
}
