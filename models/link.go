package models

// Link is one of the addresses in an object's links.
type Link struct {
	// Href is the address itself, such as https://api.bitbucket.org/2.0/workspaces/acme.
	Href string `json:"href"`
}

// AvatarLinks are the links a create or an update sends: only the avatar, as a data URL or, for a
// project, the address of an image Bitbucket downloads. A read answers an address of Bitbucket's instead.
type AvatarLinks struct {
	// Avatar is the image, such as Link{Href: "data:image/png;base64,..."}.
	Avatar Link `json:"avatar"`
}

// SelfLinks are the "links" of an object whose only link is its own address in the API.
type SelfLinks struct {
	// Self is the object's address in the API.
	Self Link `json:"self"`
}
