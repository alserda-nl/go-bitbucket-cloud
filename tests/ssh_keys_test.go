package e2e

import (
	"net/http"
	"testing"
	"time"
)

func TestSSHKeys_AKeyIsAddedReadRelabelledListedAndDeleted(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid()

	when.a_key_is_added_with_the_comment("ci@example.com").
		and().the_key_is_read()

	then.the_key_is_read_without_its_comment("ci@example.com")

	// A new label empties the key's comment.
	when.the_key_is_relabelled("deploy").
		and().the_key_is_read()

	then.the_key_has_the_label_and_no_comment("deploy")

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

func TestSSHKeys_AnAccountIsNamedByItsUUIDOrItsAccountID(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid()

	when.a_key_is_added_with_the_comment("ci@example.com")

	given.the_account_named_by_its_account_id()

	when.the_key_is_read()

	then.the_key_is_read_without_its_comment("ci@example.com")
}

func TestSSHKeys_AnExpiryIsKeptAsAnInstantAndAnsweredInUTC(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid()

	when.a_key_is_added_that_expires_on(time.Date(2099, 1, 31, 23, 59, 59, 789000000, time.FixedZone("", -5*60*60))).
		and().the_key_is_read()

	then.the_key_expires_on_in_utc(time.Date(2099, 2, 1, 4, 59, 59, 789000000, time.UTC))
}

func TestSSHKeys_AnExpiryInThePastIsRefused(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid()

	when.a_key_is_added_that_expires_on(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestSSHKeys_AKeyTheAccountHoldsIsRefusedWhateverItsComment(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid()

	when.a_key_is_added_with_the_comment("ci@example.com").
		and().the_same_key_is_added_with_the_comment("deploy@example.com")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestSSHKeys_AKeyIsEitherAnAccountsOrADeployKey(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid().
		and().a_repository()

	when.a_deploy_key_is_added().
		and().the_deploy_key_is_added_to_the_account()

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.a_key_is_added_with_the_comment("ci@example.com").
		and().the_key_is_added_as_a_deploy_key()

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestSSHKeys_AnRSAKeyUnder2048BitsIsRefused(t *testing.T) {
	given, when, then := newSSHKeyStage(t)

	given.the_account_named_by_its_uuid()

	when.an_rsa_key_of_n_bits_is_added(1024)

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.an_rsa_key_of_n_bits_is_added(2048)

	then.the_key_was_added()
}
