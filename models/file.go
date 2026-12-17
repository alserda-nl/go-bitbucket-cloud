package models

import (
	"crypto/md5" //nolint:gosec // Bitbucket's entity tag, not a security use
	"encoding/hex"
)

// File is a file's content as the src endpoint answers it.
type File struct {
	// Content is the file's content; nil when NotModified.
	Content []byte
	// ETag is the answer's entity tag, quoted: FileETag's for a read on a branch, "cset:1:" and a
	// hash for a read at a commit.
	ETag string
	// NotModified is true when Bitbucket answered 304 to the entity tag the read sent.
	NotModified bool
}

// FileETag returns the entity tag Bitbucket gives a file read on a branch: its content's MD5, quoted.
func FileETag(content []byte) string {
	sum := md5.Sum(content) //nolint:gosec // Bitbucket's entity tag, not a security use

	return `"` + hex.EncodeToString(sum[:]) + `"`
}
