package fakebitbucket

import (
	"cmp"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// commitsSample is Bitbucket's answer for a list of commits, whose author is the account the fake's
// credentials belong to.
//
//go:embed samples/commits.json
var commitsSample []byte

// The error answers of the src endpoint.
var (
	//go:embed samples/errors/no-such-file.json
	noSuchFileSample []byte
	//go:embed samples/errors/revision-not-found.json
	revisionNotFoundSample []byte
	//go:embed samples/errors/push-refused.json
	pushRefusedSample []byte
)

// The fields of a commit's form that are not a file.
const (
	formAuthor  = "author"
	formBranch  = "branch"
	formMessage = "message"
)

// defaultCommitMessage is the message Bitbucket gives a commit that names none.
const defaultCommitMessage = "Edited with Bitbucket\n"

// storedCommit is a commit with the files it holds.
type storedCommit struct {
	// commit is the commit as the fake answers it, without the repository it is in.
	commit models.Commit
	// files holds the content of every file at the commit by its path, without a leading slash.
	files map[string]string
	// number orders the commits: a later commit has a higher one.
	number int64
}

// User returns the account the fake's credentials belong to: it authors a commit that names no
// author, and it is the one user a branch restriction can name.
func User() models.Account {
	var page struct {
		Values []models.Commit `json:"values"`
	}
	decodeSample(commitsSample, &page)

	return *page.Values[0].Author.User
}

// handleCommitFiles commits the files a form names to its branch, or the main branch, and answers 201
// with the commit's address in Location, as Bitbucket does. A missing branch starts at the main
// branch's head; a push restriction on the branch that does not except the fake's account refuses it.
func (s *Server) handleCommitFiles(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType != "application/x-www-form-urlencoded" {
		handleNoRecordedAnswer(w, r, "a commit that is not a URL-encoded form")
		return
	}

	if err := r.ParseForm(); err != nil {
		handleNoRecordedAnswer(w, r, "a form that is not URL-encoded")
		return
	}

	form := map[string]string{}
	for field, values := range r.PostForm {
		form[field] = values[0]
		if field != formBranch && field != formMessage && field != formAuthor {
			form[field] = replaceBytesNotUTF8(values[0])
		}
	}

	// Bitbucket answers a commit with a 500 while another to the same branch is in progress.
	branch := repository.commitBranch(form)
	if repository.committing[branch] {
		writeSample(w, serverErrorSample)
		return
	}

	if s.commitTime > 0 {
		s.awaitCommit(repository, branch)
	}

	commit, refusal := repository.commitFiles(form, true)
	switch {
	case refusal == pushRefused:
		writeSample(w, pushRefusedSample)
	case refusal == directoryRefused:
		writeSample(w, serverErrorSample)
	case refusal != "":
		handleNoRecordedAnswer(w, r, refusal)
	default:
		w.Header().Set("Location", fmt.Sprintf("%s/commit/%s", repository.repository.Links.Self.Href, commit))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
	}
}

// SlowCommits makes each commit through the API take d, during which another commit to the same branch
// answers a 500, as Bitbucket answers one made while another to its branch is in progress.
func (s *Server) SlowCommits(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.commitTime = d
}

// awaitCommit marks branch as being committed to for the commit's time, during which the lock is
// released so other requests are answered; s.mu is held before and after.
func (s *Server) awaitCommit(repository *storedRepository, branch string) {
	repository.committing[branch] = true
	commitTime := s.commitTime
	s.mu.Unlock()

	time.Sleep(commitTime)

	s.mu.Lock()
	delete(repository.committing, branch)
}

// commitBranch returns the branch a commit's form goes to: the one it names, or the main branch.
func (r *storedRepository) commitBranch(form map[string]string) string {
	return cmp.Or(form[formBranch], r.repository.MainBranch.Name)
}

// replaceBytesNotUTF8 replaces each byte of content that is not UTF-8 with U+FFFD, as Bitbucket does to a
// file committed through its API.
func replaceBytesNotUTF8(content string) string {
	var replaced strings.Builder
	for len(content) > 0 {
		character, size := utf8.DecodeRuneInString(content)
		if character == utf8.RuneError && size == 1 {
			replaced.WriteRune(utf8.RuneError)
		} else {
			replaced.WriteString(content[:size])
		}
		content = content[size:]
	}

	return replaced.String()
}

// The refusals commitFiles gives that Bitbucket answers: a push restriction's, and a 500 for a file
// path that ends in a slash.
const (
	pushRefused      = "push refused"
	directoryRefused = "a path that is a directory"
)

// commitFiles makes the commit form asks for and returns its hash, or the case it refuses: pushRefused,
// when checkPush and a push restriction refuses it, directoryRefused, or one the fake has no recorded
// answer for. The lock is held.
func (r *storedRepository) commitFiles(form map[string]string, checkPush bool) (string, string) {
	mainBranch := r.repository.MainBranch.Name
	branch := r.commitBranch(form)

	// Any field but Bitbucket's five names a file; in order, so the same form is refused the same way.
	files := map[string]string{}
	for _, field := range slices.Sorted(maps.Keys(form)) {
		switch field {
		case formBranch, formMessage, formAuthor:
		case "parents", "files":
			return "", fmt.Sprintf("a commit with the field %s", field)
		default:
			path, refusal := committedPath(field)
			if refusal != "" {
				return "", refusal
			}
			if _, taken := files[path]; taken {
				return "", fmt.Sprintf("two files at the path %s", path)
			}

			files[path] = form[field]
		}
	}

	if author := form[formAuthor]; author != "" && !authorShape.MatchString(author) {
		return "", "an author that is not a name and an email in brackets, which Bitbucket refuses"
	}

	head, found := r.branches[branch]
	switch {
	case found:
	case len(branchNameRefusals(branch)) > 0:
		return "", "a commit to a new branch whose name breaks git's rules or Bitbucket's limits"
	case len(r.branches) == 0 && branch != mainBranch:
		return "", "a first commit on a branch other than the main branch"
	default:
		head = r.branches[mainBranch]
	}

	if checkPush && r.restricted(restrictionKindPush, branch) {
		return "", pushRefused
	}

	return r.storeCommit(branch, head, form[formMessage], form[formAuthor], files), ""
}

// authorShape matches a commit's author as Bitbucket takes it: "Name <email>".
var authorShape = regexp.MustCompile(`^[^<>]+ <[^<>@]+@[^<>@]+>$`)

// committedPath returns the path Bitbucket stores a form field's file at, or the case it refuses:
// directoryRefused, or one the fake has no recorded answer for.
func committedPath(field string) (string, string) {
	if strings.HasSuffix(field, "/") {
		return "", directoryRefused
	}

	var parts []string
	for part := range strings.SplitSeq(field, "/") {
		switch {
		// Bitbucket leaves out a leading or repeated slash, and a climb out of the root.
		case part == "" || part == ".." && len(parts) == 0:
		case part == "." || part == "..":
			return "", fmt.Sprintf("the path %s, with a . part or a .. part below the root", field)
		default:
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "", "a file without a path"
	}

	return strings.Join(parts, "/"), ""
}

// storeCommit stores a commit on branch after head, empty for none, with files changed, and moves
// the branch to it; it returns the commit's hash. The lock is held.
func (r *storedRepository) storeCommit(branch, head, message, author string, changed map[string]string) string {
	id := nextID()
	hash := fmt.Sprintf("%040x", id)

	files := map[string]string{}
	var parents []models.Commit
	if parent, found := r.commits[head]; found {
		maps.Copy(files, parent.files)
		parents = []models.Commit{{Hash: head, Type: typeCommit}}
	}
	maps.Copy(files, changed)

	if message == "" {
		message = defaultCommitMessage
	}
	if !strings.HasSuffix(message, "\n") {
		message += "\n"
	}

	r.commits[hash] = &storedCommit{
		commit: models.Commit{
			Author:  authorOf(author),
			Date:    time.Now().UTC().Truncate(time.Second),
			Hash:    hash,
			Message: message,
			Parents: parents,
			Type:    typeCommit,
		},
		files:  files,
		number: id,
	}
	r.branches[branch] = hash

	return hash
}

// authorOf returns a commit's author from the author a form names: the fake's account for none, and
// for one with its email.
func authorOf(author string) models.CommitAuthor {
	user := User()
	if author == "" {
		return models.CommitAuthor{
			Raw:  fmt.Sprintf("%s <%s>", user.DisplayName, Email),
			Type: typeAuthor,
			User: &user,
		}
	}
	if strings.HasSuffix(author, "<"+Email+">") {
		return models.CommitAuthor{
			Raw:  author,
			Type: typeAuthor,
			User: &user,
		}
	}

	return models.CommitAuthor{Raw: author, Type: typeAuthor}
}

// resolve returns the hash of the commit revision names, a branch or a commit's full hash, and
// whether it names a branch; it reports false when it names neither. The lock is held.
func (r *storedRepository) resolve(revision string) (string, bool, bool) {
	if head, found := r.branches[revision]; found {
		return head, true, true
	}
	if _, found := r.commits[revision]; found {
		return revision, false, true
	}

	return "", false, false
}

// handleGetFile answers a file's content at a revision, as Bitbucket does: it ends the revision at its
// first slash, gives a read on a branch the content's MD5 as its ETag and a read at a commit an ETag
// of its own, and answers 304 when If-None-Match sends that ETag.
func (s *Server) handleGetFile(w http.ResponseWriter, r *http.Request, repository *storedRepository) {
	revision, _, _ := strings.Cut(r.PathValue("commit"), "/")
	hash, onBranch, found := repository.resolve(revision)
	if !found {
		writeRevisionNotFound(w, revision)
		return
	}

	commit := repository.commits[hash]
	path := r.PathValue("path")
	content, found := commit.files[path]
	switch {
	case !found && holdsDirectory(commit.files, path):
		handleNoRecordedAnswer(w, r, "a directory")
		return
	case !found:
		writeSampleWithMessage(w, noSuchFileSample, fmt.Sprintf("No such file or directory: %s", path))
		return
	}

	etag := models.FileETag([]byte(content))
	if !onBranch {
		// Bitbucket's tag at a commit is the same for each of its files, and its hash is not the commit's.
		tag := sha256.Sum256([]byte(hash))
		etag = fmt.Sprintf(`"cset:1:%x"`, tag[:20])
	}
	w.Header().Set("ETag", etag)

	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, content)
}

// writeRevisionNotFound answers Bitbucket's 404 for a revision that names no branch or commit, which
// names the revision.
func writeRevisionNotFound(w http.ResponseWriter, revision string) {
	writeChangedSample(w, revisionNotFoundSample, func(body map[string]any) {
		shas := map[string]any{"shas": []string{revision}}
		body["data"] = shas
		body["error"].(map[string]any)["data"] = shas
	})
}

// holdsDirectory reports whether files holds a file under the directory path.
func holdsDirectory(files map[string]string, path string) bool {
	for file := range files {
		if strings.HasPrefix(file, path+"/") {
			return true
		}
	}

	return false
}

// SeedCommit commits files to a stored repository as the commit endpoint would, but without a push
// restriction's check and with bytes that are not UTF-8 kept, and returns the commit's hash. It
// panics on a repository SeedRepository did not store, or on a commit the fake has no answer for,
// such as a first one on a branch other than main.
func (s *Server) SeedCommit(repository models.Repository, commit models.CommitFiles) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.seededRepository("SeedCommit", repository)
	form := map[string]string{
		formAuthor:  commit.Author,
		formBranch:  commit.Branch,
		formMessage: commit.Message,
	}
	for filePath, content := range commit.Files {
		form["/"+strings.TrimPrefix(filePath, "/")] = content
	}

	hash, refusal := stored.commitFiles(form, false)
	if refusal != "" {
		panic(fmt.Sprintf("fakebitbucket: SeedCommit: %s", refusal))
	}

	return hash
}
