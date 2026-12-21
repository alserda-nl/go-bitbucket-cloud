package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// formMediaType is the media type of a form: a commit through the src endpoint, a group's create.
const formMediaType = "application/x-www-form-urlencoded"

// SourceArea holds the calls of the Source group of Atlassian's API reference.
type SourceArea struct {
	// client sends the calls.
	client *Client
}

// CommitFiles commits files to a branch and returns the new commit's hash; two files at one path fail
// with ErrInvalidOption. A push restriction on the branch refuses it with 400 unless it excepts the
// credential's account. An API token needs write:repository:bitbucket.
func (a *SourceArea) CommitFiles(ctx context.Context, workspace, repoSlug string, commit models.CommitFiles) (string, error) {
	address, err := a.client.apiURL(apiPath("repositories", workspace, repoSlug, "src"), nil)
	if err != nil {
		return "", err
	}

	form := url.Values{}
	for name, value := range map[string]string{"author": commit.Author, "branch": commit.Branch, "message": commit.Message} {
		if value != "" {
			form.Set(name, value)
		}
	}

	// A path goes with a leading slash, so a file named like a field, such as message, stays a file.
	for filePath, content := range commit.Files {
		field := "/" + strings.TrimPrefix(filePath, "/")
		if form.Has(field) {
			return "", fmt.Errorf("%w: two files name the path %q", ErrInvalidOption, field[1:])
		}

		form.Set(field, content)
	}

	got, err := a.client.exchange(ctx, http.MethodPost, address, []byte(form.Encode()), formMediaType, nil)
	if err != nil {
		return "", err
	}

	// The answer has no body: the new commit's address, ending in /commit/ and its hash, is in Location.
	location, err := url.Parse(got.header.Get("Location"))
	var found []string
	if err == nil {
		found = regexp.MustCompile(`/commit/([0-9a-f]{40})$`).FindStringSubmatch(location.Path)
	}
	if found == nil {
		return "", fmt.Errorf("bitbucket: POST %s: %s names no commit in Location", address.EscapedPath(), got.describe())
	}

	return found[1], nil
}

// GetFile reads a file, or a directory's listing as JSON, at a commit's hash or a branch's name, or
// answers NotModified while it matches ifNoneMatch, a tag the same kind of read gave. A revision with a
// slash fails with ErrInvalidOption, a missing file or revision with ErrNotFound. An API token needs
// read:repository:bitbucket.
func (a *SourceArea) GetFile(ctx context.Context, workspace, repoSlug, revision, filePath, ifNoneMatch string) (*models.File, error) {
	if strings.Contains(revision, "/") {
		return nil, fmt.Errorf("%w: the revision %q holds a slash, and Bitbucket ends a revision at its first slash; "+
			"read the file at the branch's head commit, Refs.GetBranch's Target.Hash", ErrInvalidOption, revision)
	}

	segments := append(apiPath("repositories", workspace, repoSlug, "src", revision), strings.Split(filePath, "/")...)
	address, err := a.client.apiURL(segments, nil)
	if err != nil {
		return nil, err
	}

	var header http.Header
	if ifNoneMatch != "" {
		header = http.Header{"If-None-Match": {ifNoneMatch}}
	}

	got, err := a.client.exchange(ctx, http.MethodGet, address, nil, "", header)
	if err != nil {
		return nil, err
	}

	file := &models.File{ETag: got.header.Get("ETag")}
	if got.status == http.StatusNotModified {
		file.NotModified = true
		return file, nil
	}

	file.Content = got.body

	return file, nil
}
