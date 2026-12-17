package fakebitbucket

import (
	"cmp"
	_ "embed"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// branchSample is Bitbucket's answer for a branch, whose merge and sync strategies every branch the
// fake answers takes.
//
//go:embed samples/branch.json
var branchSample []byte

// The error answers of the branch endpoints.
var (
	//go:embed samples/errors/branch-create-failed.json
	branchCreateFailedSample []byte
	//go:embed samples/errors/branch-exists.json
	branchExistsSample []byte
	//go:embed samples/errors/branch-name-invalid.json
	branchNameInvalidSample []byte
	//go:embed samples/errors/branch-not-found.json
	branchNotFoundSample []byte
	//go:embed samples/errors/commit-not-found.json
	commitNotFoundSample []byte
	//go:embed samples/errors/main-branch-delete-refused.json
	mainBranchDeleteRefusedSample []byte
	//go:embed samples/errors/server-error.json
	serverErrorSample []byte
)

// The types Bitbucket gives the git objects it answers.
const (
	typeAuthor = "author"
	typeBranch = "branch"
	typeCommit = "commit"
)

// The page sizes of the commits list: Bitbucket's default, which the fake takes as its largest too.
const (
	commitsDefaultPage = 30
	commitsLargestPage = commitsDefaultPage
)

// handleCreateBranch creates the branch a body names at the commit its target names: a branch, a
// commit's full hash, a ref under refs/heads/ or HEAD, the main branch's head. A name Bitbucket
// refuses gets its refusal.
func (s *Server) handleCreateBranch(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	body, ok := decodeBody[models.BranchRequest](w, r, "branch")
	if !ok {
		return
	}

	if refusals := branchNameRefusals(body.Name); len(refusals) > 0 {
		writeBranchNameRefusal(w, r, refusals)
		return
	}
	if _, found := repository.branches[body.Name]; found || body.Name == "HEAD" {
		writeSampleWithMessage(w, branchExistsSample, fmt.Sprintf(`Branch "%s" already exists`, body.Name))
		return
	}

	target := strings.TrimPrefix(body.Target.Hash, "refs/heads/")
	if target == "HEAD" {
		target = repository.repository.MainBranch.Name
	}

	hash, _, found := repository.resolve(target)
	if !found {
		writeChangedSample(w, commitNotFoundSample, func(refusal map[string]any) {
			refusal["error"].(map[string]any)["fields"] = map[string]any{"target.hash": fmt.Sprintf("Commit not found: %s", body.Target.Hash)}
		})
		return
	}

	repository.branches[body.Name] = hash
	writeJSON(w, http.StatusCreated, repository.branchAnswer(body.Name))
}

// The longest branch name Bitbucket makes, in characters, and its longest part between slashes and
// last part, in bytes.
const (
	branchNameLimit     = 244
	branchPartLimit     = 255
	branchLastPartLimit = 250
)

// The reasons to refuse a branch's name that are not the message of a 400.
const (
	// branchNameTooLong is a name past Bitbucket's limits, which it answers with 500.
	branchNameTooLong = "too long"
	// branchNameUnrecorded is a name git refuses where no recorded answer shows Bitbucket's refusal.
	branchNameUnrecorded = "unrecorded"
)

// branchNameRefusals returns why Bitbucket refuses a branch's name: the message of each of git's rules
// it breaks, branchNameTooLong and branchNameUnrecorded.
func branchNameRefusals(name string) []string {
	var refusals []string
	for _, refused := range []string{" ", "~", ":", "?", `\`, "^", "*", "[", ".."} {
		if strings.Contains(name, refused) {
			refusals = append(refusals, fmt.Sprintf("Branch name can't contain '%s'", refused))
		}
	}
	if strings.HasPrefix(name, "-") {
		refusals = append(refusals, "Branch name can't start with '-'")
	}
	if strings.HasSuffix(name, "/") {
		refusals = append(refusals, "Branch name can't end with '/'")
	}

	parts := strings.Split(strings.TrimSuffix(name, "/"), "/")
	if slices.Contains(parts, "") || strings.HasSuffix(name, ".") || strings.Contains(name, "@{") || name == "@" ||
		strings.ContainsFunc(name, func(r rune) bool { return r < ' ' || r == '\x7f' }) {
		refusals = append(refusals, branchNameUnrecorded)
	}
	if slices.ContainsFunc(parts, func(part string) bool { return strings.HasPrefix(part, ".") }) {
		refusals = append(refusals, "Branch name segment can't start with '.'")
	}
	if slices.ContainsFunc(parts, func(part string) bool { return strings.HasSuffix(part, ".lock") }) {
		refusals = append(refusals, "Branch name segment can't end with '.lock'")
	}
	if utf8.RuneCountInString(name) > branchNameLimit || len(parts[len(parts)-1]) > branchLastPartLimit ||
		slices.ContainsFunc(parts, func(part string) bool { return len(part) > branchPartLimit }) {
		refusals = append(refusals, branchNameTooLong)
	}

	return refusals
}

// writeBranchNameRefusal answers Bitbucket's refusal of a branch's name, or a 501 where the fake has no
// recorded answer: for branchNameUnrecorded, and for more than one refusal.
func writeBranchNameRefusal(w http.ResponseWriter, r *http.Request, refusals []string) {
	switch {
	case len(refusals) > 1:
		handleNoRecordedAnswer(w, r, "a branch name Bitbucket refuses for more than one reason")
	case refusals[0] == branchNameUnrecorded:
		handleNoRecordedAnswer(w, r, "a branch name with an empty part, a trailing dot, @{, a control character or only @")
	case refusals[0] == branchNameTooLong:
		writeSample(w, branchCreateFailedSample)
	default:
		writeSampleWithMessage(w, branchNameInvalidSample, refusals[0])
	}
}

// handleGetBranch answers the branch the path names.
func (s *Server) handleGetBranch(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	name := r.PathValue("name")
	if _, found := repository.branches[name]; !found {
		writeSampleWithMessage(w, branchNotFoundSample, name)
		return
	}

	writeJSON(w, http.StatusOK, repository.branchAnswer(name))
}

// handleDeleteBranch deletes the branch the path names, but the main branch, which it refuses with
// 400, and a branch a delete restriction protects, for which it answers 500, as Bitbucket does.
func (s *Server) handleDeleteBranch(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	name := r.PathValue("name")
	switch _, found := repository.branches[name]; {
	case !found:
		writeSampleWithMessage(w, branchNotFoundSample, name)
	case name == repository.repository.MainBranch.Name:
		writeSample(w, mainBranchDeleteRefusedSample)
	case repository.restricted(restrictionKindDelete, name):
		writeSample(w, serverErrorSample)
	default:
		delete(repository.branches, name)
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleListCommits answers the commits the revision the path names reaches and no exclude in the
// query does, the newest first.
func (s *Server) handleListCommits(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	revision := r.PathValue("revision")
	hash, _, found := repository.resolve(revision)
	if !found {
		writeRevisionNotFound(w, revision)
		return
	}

	excluded := map[string]bool{}
	for _, revision := range r.URL.Query()["exclude"] {
		excludedHash, _, found := repository.resolve(revision)
		if !found {
			handleNoRecordedAnswer(w, r, "an exclude that names no branch or commit")
			return
		}

		repository.reach(excludedHash, excluded)
	}

	reached := map[string]bool{}
	repository.reach(hash, reached)

	var commits []*storedCommit
	for reachedHash := range reached {
		if !excluded[reachedHash] {
			commits = append(commits, repository.commits[reachedHash])
		}
	}
	slices.SortFunc(commits, func(a, b *storedCommit) int { return cmp.Compare(b.number, a.number) })

	items := make([]any, len(commits))
	for i, commit := range commits {
		items[i] = repository.commitAnswer(commit, true)
	}

	writePage(w, r, items, commitsDefaultPage, commitsLargestPage, "page", "size")
}

// reach adds hash and every commit before it to reached. The lock is held.
func (r *storedRepository) reach(hash string, reached map[string]bool) {
	for pending := []string{hash}; len(pending) > 0; {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if reached[current] {
			continue
		}

		reached[current] = true
		for _, parent := range r.commits[current].commit.Parents {
			pending = append(pending, parent.Hash)
		}
	}
}

// branchAnswer is a branch as Bitbucket answers it.
type branchAnswer struct {
	// DefaultMergeStrategy is the strategy a pull request from the branch merges with by default.
	DefaultMergeStrategy string `json:"default_merge_strategy"`
	// Links are the branch's commits, page, pull request page and address.
	Links models.BranchLinks `json:"links"`
	// MergeStrategies are the strategies a pull request from the branch may merge with.
	MergeStrategies []string `json:"merge_strategies"`
	// Name is the branch's name.
	Name string `json:"name"`
	// SyncStrategies are the strategies the branch may be synced with.
	SyncStrategies []string `json:"sync_strategies"`
	// Target is the commit at the branch's head.
	Target commitAnswer `json:"target"`
	// Type is "branch".
	Type string `json:"type"`
}

// branchAnswer returns the branch name as Bitbucket answers it. The lock is held.
func (r *storedRepository) branchAnswer(name string) branchAnswer {
	var sample models.Branch
	decodeSample(branchSample, &sample)

	api, web := r.apiBase(), r.webBase()
	escaped := url.PathEscape(name)

	return branchAnswer{
		DefaultMergeStrategy: sample.DefaultMergeStrategy,
		Links: models.BranchLinks{
			Commits:           models.Link{Href: fmt.Sprintf("%s/commits/%s", api, escaped)},
			HTML:              models.Link{Href: fmt.Sprintf("%s/branch/%s", web, escaped)},
			PullRequestCreate: models.Link{Href: fmt.Sprintf("%s/pull-requests/new?source=%s&t=1", web, url.QueryEscape(name))},
			Self:              models.Link{Href: fmt.Sprintf("%s/refs/branches/%s", api, escaped)},
		},
		MergeStrategies: sample.MergeStrategies,
		Name:            name,
		SyncStrategies:  sample.SyncStrategies,
		Target:          r.commitAnswer(r.commits[r.branches[name]], false),
		Type:            typeBranch,
	}
}

// commitAnswer is a commit as Bitbucket answers it, its author's account, parents and repository in
// the short forms Bitbucket embeds.
type commitAnswer struct {
	// Author is who wrote the commit.
	Author authorAnswer `json:"author"`
	// Date is when the commit was made.
	Date time.Time `json:"date"`
	// Hash is the commit's hash.
	Hash string `json:"hash"`
	// Links are the commit's addresses.
	Links models.CommitLinks `json:"links"`
	// Message is the commit's message.
	Message string `json:"message"`
	// Parents are the commits it follows.
	Parents []parentAnswer `json:"parents"`
	// Rendered is the message rendered, in a list only.
	Rendered *models.CommitRendered `json:"rendered,omitempty"`
	// Repository is the repository the commit is in.
	Repository repositoryReference `json:"repository"`
	// Summary is the message rendered, in a list only.
	Summary *models.RenderedText `json:"summary,omitempty"`
	// Type is "commit".
	Type string `json:"type"`
}

// authorAnswer is a commit's author, its account as a user reference.
type authorAnswer struct {
	// Raw is the author as git records it.
	Raw string `json:"raw"`
	// Type is "author".
	Type string `json:"type"`
	// User is the account matched to the author, if any.
	User *userReference `json:"user,omitempty"`
}

// parentAnswer is the short form of a commit that Bitbucket embeds as another's parent.
type parentAnswer struct {
	// Hash is the parent's hash.
	Hash string `json:"hash"`
	// Links are the parent's page and address.
	Links struct {
		// HTML is the parent's page.
		HTML models.Link `json:"html"`
		// Self is the parent's address.
		Self models.Link `json:"self"`
	} `json:"links"`
	// Type is "commit".
	Type string `json:"type"`
}

// userReference is the short form of a user that Bitbucket embeds, such as a commit's author.
type userReference struct {
	// AccountID is the user's Atlassian account ID.
	AccountID string `json:"account_id"`
	// DisplayName is the user's name.
	DisplayName string `json:"display_name"`
	// Links are the user's picture, page and address.
	Links models.AccountLinks `json:"links"`
	// Nickname is the name the user chose.
	Nickname string `json:"nickname"`
	// Type is "user".
	Type string `json:"type"`
	// UUID is the user's UUID.
	UUID models.UUID `json:"uuid"`
}

// userReferenceTo returns account in the short form Bitbucket embeds.
func userReferenceTo(account models.Account) userReference {
	return userReference{
		AccountID:   account.AccountID,
		DisplayName: account.DisplayName,
		Links:       account.Links,
		Nickname:    account.Nickname,
		Type:        "user",
		UUID:        account.UUID,
	}
}

// commitAnswer returns a commit as Bitbucket answers it, rendered as a list item when inList. The
// lock is held.
func (r *storedRepository) commitAnswer(commit *storedCommit, inList bool) commitAnswer {
	answer := commitAnswer{
		Author:     authorAnswer{Raw: commit.commit.Author.Raw, Type: typeAuthor},
		Date:       commit.commit.Date,
		Hash:       commit.commit.Hash,
		Links:      r.commitLinks(commit.commit.Hash),
		Message:    commit.commit.Message,
		Parents:    []parentAnswer{},
		Repository: repositoryReferenceTo(r.repository),
		Type:       typeCommit,
	}
	if user := commit.commit.Author.User; user != nil {
		reference := userReferenceTo(*user)
		answer.Author.User = &reference
	}

	for _, parent := range commit.commit.Parents {
		links := r.commitLinks(parent.Hash)
		reference := parentAnswer{Hash: parent.Hash, Type: typeCommit}
		reference.Links.HTML, reference.Links.Self = links.HTML, links.Self
		answer.Parents = append(answer.Parents, reference)
	}

	if inList {
		rendered := models.RenderedText{
			HTML:   renderedMessage(commit.commit.Message),
			Markup: "markdown",
			Raw:    commit.commit.Message,
			Type:   "rendered",
		}
		answer.Rendered = &models.CommitRendered{Message: rendered}
		answer.Summary = &rendered
	}

	return answer
}

// commitLinks returns the links of the commit hash as Bitbucket writes them.
func (r *storedRepository) commitLinks(hash string) models.CommitLinks {
	api := r.apiBase()
	commit := fmt.Sprintf("%s/commit/%s", api, hash)

	return models.CommitLinks{
		Approve:  models.Link{Href: commit + "/approve"},
		Comments: models.Link{Href: commit + "/comments"},
		Diff:     models.Link{Href: fmt.Sprintf("%s/diff/%s", api, hash)},
		HTML:     models.Link{Href: fmt.Sprintf("%s/commits/%s", r.webBase(), hash)},
		Patch:    models.Link{Href: fmt.Sprintf("%s/patch/%s", api, hash)},
		Self:     models.Link{Href: commit},
		Statuses: models.Link{Href: commit + "/statuses"},
	}
}

// renderedMessage renders a commit's message as Bitbucket's HTML: one paragraph for each part between
// blank lines.
func renderedMessage(message string) string {
	paragraphs := strings.Split(strings.TrimSpace(message), "\n\n")
	for i, paragraph := range paragraphs {
		paragraphs[i] = fmt.Sprintf("<p>%s</p>", html.EscapeString(paragraph))
	}

	return strings.Join(paragraphs, "\n")
}
