package e2e

import (
	"net/http"
	"testing"
)

func TestDeployKeys_AKeyIsAddedReadListedAndDeleted(t *testing.T) {
	given, when, then := newDeployKeyStage(t)

	given.a_repository()

	when.a_key_is_added_with_the_comment("ci@example.com").
		and().the_key_is_read()

	then.the_key_is_read_without_its_comment("ci@example.com")

	when.another_key_is_added().
		and().the_keys_are_listed()

	then.the_newest_key_is_listed_first()

	// Deleted, the key is not found any more, and neither is a second delete.
	when.the_key_is_deleted().
		and().the_key_is_read()

	then.the_key_is_not_found()

	when.the_key_is_deleted()

	then.the_key_is_not_found()
}

func TestDeployKeys_AKeyTheRepositoryHasIsRefusedWhateverItsComment(t *testing.T) {
	given, when, then := newDeployKeyStage(t)

	given.a_repository()

	when.a_key_is_added_with_the_comment("ci@example.com").
		and().the_same_key_is_added_with_the_comment("deploy@example.com")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestDeployKeys_AnRSAKeyUnder2048BitsIsRefused(t *testing.T) {
	given, when, then := newDeployKeyStage(t)

	given.a_repository()

	when.an_rsa_key_of_n_bits_is_added(1024)

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.an_rsa_key_of_n_bits_is_added(2048)

	then.the_key_was_added()
}

func TestDeployKeys_TextThatIsNotAKeyIsRefused(t *testing.T) {
	given, when, then := newDeployKeyStage(t)

	given.a_repository()

	when.the_text_is_added_as_a_key("ssh-ed25519 not-base64")

	then.the_call_is_refused_with(http.StatusBadRequest)
}
