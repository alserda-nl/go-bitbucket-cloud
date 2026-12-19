package e2e

import (
	"net/http"
	"testing"
)

func TestSSHKeyPairs_APairIsPutReadReplacedAndDeleted(t *testing.T) {
	given, when, then := newKeyPairStage(t)

	given.a_repository()

	// A new repository has no key pair.
	when.the_pair_is_read()

	then.the_pair_is_not_found()

	when.a_pair_is_put().
		and().the_pair_is_read()

	then.the_public_key_is_read_as_sent()

	when.a_pair_is_put().
		and().the_pair_is_read()

	then.the_public_key_is_read_as_sent()

	// Deleted, the pair is not found any more, and neither is a second delete.
	when.the_pair_is_deleted().
		and().the_pair_is_read()

	then.the_pair_is_not_found()

	when.the_pair_is_deleted()

	then.the_pair_is_not_found()
}

func TestSSHKeyPairs_APublicKeyIsKeptWithItsCommentAndLineBreak(t *testing.T) {
	given, when, then := newKeyPairStage(t)

	given.a_repository()

	when.a_pair_is_put_with_the_public_key_ending_in(" ci@example.com\n").
		and().the_pair_is_read()

	then.the_public_key_is_read_as_sent()
}

func TestSSHKeyPairs_APairWithoutAPrivateKeyIsRefused(t *testing.T) {
	given, when, then := newKeyPairStage(t)

	given.a_repository()

	when.a_pair_without_its_private_key_is_put()

	then.the_call_is_refused_with(http.StatusBadRequest)
}
