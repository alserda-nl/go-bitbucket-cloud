package models

import "time"

// Commit is a git commit. A commit names its parents in a shorter form, with only the hash, the
// links and the type.
type Commit struct {
	// Author is who wrote the commit.
	Author CommitAuthor `json:"author"`
	// Date is when the commit was made.
	Date time.Time `json:"date"`
	// Hash is the commit's full SHA-1 hash.
	Hash string `json:"hash"`
	// Links are the commit's addresses in the API and its page on bitbucket.org.
	Links CommitLinks `json:"links"`
	// Message is the commit's message, with its last newline.
	Message string `json:"message"`
	// Parents are the commits it follows, in the shorter form.
	Parents []Commit `json:"parents"`
	// Rendered is the message as text, markup and HTML; a branch's head commit has none.
	Rendered *CommitRendered `json:"rendered,omitempty"`
	// Repository is the repository the commit is in, in the short form.
	Repository *Repository `json:"repository,omitempty"`
	// Summary is the message as text, markup and HTML; a branch's head commit has none.
	Summary *RenderedText `json:"summary,omitempty"`
	// Type is "commit".
	Type string `json:"type"`
}

// CommitAuthor is a commit's author as git records it and the account Bitbucket matched to it.
type CommitAuthor struct {
	// Raw is the author as git records it, "Name <email>".
	Raw string `json:"raw"`
	// Type is "author".
	Type string `json:"type"`
	// User is the account Bitbucket matched to the author; nil when it matched none.
	User *Account `json:"user,omitempty"`
}

// CommitLinks are a commit's "links": commit.Links.HTML.Href is its page on bitbucket.org.
type CommitLinks struct {
	// Approve is the API address that approves the commit.
	Approve Link `json:"approve"`
	// Comments is the API address of the commit's comments.
	Comments Link `json:"comments"`
	// Diff is the API address of the commit's diff.
	Diff Link `json:"diff"`
	// HTML is the commit's page on bitbucket.org.
	HTML Link `json:"html"`
	// Patch is the API address of the commit's patch.
	Patch Link `json:"patch"`
	// Self is the commit's address in the API.
	Self Link `json:"self"`
	// Statuses is the API address of the commit's build statuses.
	Statuses Link `json:"statuses"`
}

// CommitRendered is a commit's text rendered as markup and HTML.
type CommitRendered struct {
	// Message is the commit's message.
	Message RenderedText `json:"message"`
}

// RenderedText is a text as written and as Bitbucket renders it.
type RenderedText struct {
	// HTML is the text rendered as HTML.
	HTML string `json:"html"`
	// Markup is the markup language the text is written in, such as markdown.
	Markup string `json:"markup"`
	// Raw is the text as written.
	Raw string `json:"raw"`
	// Type is "rendered".
	Type string `json:"type"`
}

// CommitFiles is a commit of files through the src endpoint, which takes it as a form.
type CommitFiles struct {
	// Author is the commit's author as "Name <email>"; empty commits as the credential's account.
	Author string
	// Branch is the branch the commit goes on, made from the main branch's head when it does not
	// exist; empty commits on the main branch.
	Branch string
	// Files maps each file's path to its new content; Bitbucket replaces each byte that is not UTF-8
	// with U+FFFD.
	Files map[string]string
	// Message is the commit's message; empty gives "Edited with Bitbucket".
	Message string
}
