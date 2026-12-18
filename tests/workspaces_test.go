package e2e

import "testing"

func TestWorkspaces_ASlugReadsInAnyCase(t *testing.T) {
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme")

	when.the_workspace_is_read("ACME")

	then.the_workspace_is_returned()
}

func TestWorkspaces_AUUIDInBracesReads(t *testing.T) {
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme")

	when.the_workspace_is_read_by_its_uuid()

	then.the_workspace_is_returned()
}

func TestWorkspaces_APrivateWorkspaceReadsWithoutACredential(t *testing.T) {
	// Bitbucket answers even a private workspace's details without a credential.
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme").
		and().the_client_logs_in_with(noCredential())

	when.the_workspace_is_read("acme")

	then.the_workspace_is_returned()
}

func TestWorkspaces_AnUnknownWorkspaceIsNotFound(t *testing.T) {
	_, when, then := newWorkspaceStage(t)

	when.the_workspace_is_read("nobody")

	then.the_workspace_is_not_found()
}

func TestWorkspaces_TheMembersListHoldsEveryMember(t *testing.T) {
	// The fake's own account is a member of every workspace, besides the members seeded.
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme").
		and().n_members_besides_the_fakes_account(120)

	when.the_members_are_listed()

	then.n_members_are_listed(121).
		and().the_list_took_n_pages(2)
}

func TestWorkspaces_TheMembersFilterFindsAMemberByTheirAddressInAnyCase(t *testing.T) {
	// Bitbucket answers the address as the account has it, not as it was asked.
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme").
		and().a_member_with_the_address("jane.doe@example.com").
		and().a_member_with_the_address("john.doe@example.com")

	when.the_members_are_listed_by("JANE.DOE@EXAMPLE.COM", "nobody@example.org")

	then.only_the_member_with_the_address_is_listed("jane.doe@example.com")
}

func TestWorkspaces_TheMembersFilterFindsTheLoginAccountByItsAddress(t *testing.T) {
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme").
		and().n_members_besides_the_fakes_account(2)

	when.the_members_are_listed_by_the_fakes_address()

	then.only_the_fakes_account_is_listed()
}

func TestWorkspaces_TheMembersFilterFindsAnAddressWithAQuoteAndABackslash(t *testing.T) {
	// The filter's strings take a backslash before a double quote and a backslash.
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme").
		and().a_member_with_the_address(`o"brien\jr@example.com`)

	when.the_members_are_listed_by(`o"brien\jr@example.com`)

	then.only_the_member_with_the_address_is_listed(`o"brien\jr@example.com`)
}

func TestWorkspaces_TheMembersFilterRefusesMoreThan90Addresses(t *testing.T) {
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme")

	when.the_members_are_listed_by(addresses(91)...)

	then.the_filter_is_refused_before_any_request()
}

func TestWorkspaces_TheMembersFilterRefusesNoAddress(t *testing.T) {
	given, when, then := newWorkspaceStage(t)

	given.a_private_workspace("acme")

	when.the_members_are_listed_by()

	then.the_filter_is_refused_before_any_request()
}
