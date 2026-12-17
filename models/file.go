package models

import (
	"crypto/md5" //nolint:gosec // Bitbucket's entity tag, not a security use
	"encoding/hex"
)

// File is a file's content as the src endpoint answers it.
type File struct {
	// Content is the file's content; nil when NotModified.
	Content []byte
	// ETag is the answer's entity tag, quoted: FileETag's for a read on a branch, and for a read at a
	// commit "cset:1:" and the commit's hash, the same for every file of the commit.
	ETag string
	// NotModified is true when Bitbucket answered 304 to the entity tag the read sent.
	NotModified bool
}

// FileETag returns the entity tag Bitbucket gives a file read on a branch: its content's MD5, quoted,
// which a caller can send as If-None-Match without reading the file first.
func FileETag(content []byte) string {
	sum := md5.Sum(content) //nolint:gosec // Bitbucket's entity tag, not a security use

	return `"` + hex.EncodeToString(sum[:]) + `"`
}
