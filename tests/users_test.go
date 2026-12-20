package e2e

import (
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
)

// unknownUser is a UUID in braces that no account has.
const unknownUser = "{11111111-2222-4333-8444-555555555555}"

func TestUsers_TheCurrentUserIsTheCredentialsOwnAccountWithItsUsername(t *testing.T) {
	_, when, then := newUserStage(t)

	when.the_current_user_is_read()

	then.the_current_user_is_the_fakes_account_with_a_username()
}

func TestUsers_EveryPageOfTheCurrentUsersAddressesIsListed(t *testing.T) {
	given, when, then := newUserStage(t)

	given.the_fakes_account_has_more_addresses(11)

	// Five a page, the twelve addresses take three pages.
	when.the_addresses_are_listed(client.WithPageSize(5))

	then.the_addresses_are_listed_with_the_fakes_primary(12).
		and().the_addresses_took_n_requests(3)
}

func TestUsers_AUserIsReadByTheirUUIDInBracesOrTheirAccountIDWithoutAUsername(t *testing.T) {
	given, when, then := newUserStage(t)

	given.a_member_of_a_workspace()

	when.the_member_is_read_by_their_uuid()

	then.the_member_is_returned_without_a_username()

	// The same member, by their account ID.
	when.the_member_is_read_by_their_account_id()

	then.the_member_is_returned_without_a_username()
}

func TestUsers_TheCredentialsOwnAccountIsReadWithoutItsUsername(t *testing.T) {
	_, when, then := newUserStage(t)

	when.the_user_is_read(fakebitbucket.User().UUID)

	then.the_user_is_the_fakes_account_without_a_username()
}

func TestUsers_AUserNoAccountHasIsNotFoundWithTheIdentifierAsTheMessage(t *testing.T) {
	_, when, then := newUserStage(t)

	when.the_user_is_read(unknownUser)

	then.the_user_is_not_found().
		and().the_refusal_says(unknownUser)
}

func TestUsers_AUUIDWithoutBracesIsNotFound(t *testing.T) {
	given, when, then := newUserStage(t)

	given.a_member_of_a_workspace()

	when.the_member_is_read_by_their_uuid_without_braces()

	then.the_user_is_not_found()
}
