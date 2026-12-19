package e2e

import "testing"

func TestPipelineOIDC_TheConfigurationIsReadWithoutTheCredential(t *testing.T) {
	given, when, then := newOIDCStage(t)

	given.a_workspace("acme")

	when.the_configuration_is_read("acme")

	then.the_configuration_names_the_workspace_by_its_slug().
		and().the_configuration_keeps_the_document_as_sent().
		and().the_requests_carried_no_credential()
}

func TestPipelineOIDC_TheConfigurationNamesTheSlugWhenReadByTheUUIDOrInCapitals(t *testing.T) {
	given, when, then := newOIDCStage(t)

	given.a_workspace("acme")

	when.the_configuration_is_read_by_the_workspaces_uuid()

	then.the_configuration_names_the_workspace_by_its_slug()

	// The slug in capitals, which the issuer still writes in lowercase.
	when.the_configuration_is_read("ACME")

	then.the_configuration_names_the_workspace_by_its_slug()
}

func TestPipelineOIDC_TheKeysAreReadWithoutTheCredential(t *testing.T) {
	given, when, then := newOIDCStage(t)

	given.a_workspace("acme")

	when.the_keys_are_read("acme")

	then.the_keys_hold_a_signing_key().
		and().the_keys_keep_the_key_set_as_sent().
		and().the_requests_carried_no_credential()
}

func TestPipelineOIDC_AWorkspaceThatIsNotThereIsNotFound(t *testing.T) {
	_, when, then := newOIDCStage(t)

	when.the_configuration_is_read("nobody")

	then.the_read_is_not_found()

	// The keys of the same missing workspace.
	when.the_keys_are_read("nobody")

	then.the_read_is_not_found()
}
