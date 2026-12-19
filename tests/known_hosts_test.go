package e2e

import (
	"net/http"
	"testing"
)

func TestKnownHosts_AHostIsAddedReadChangedListedAndDeleted(t *testing.T) {
	given, when, then := newKnownHostStage(t)

	given.a_repository()

	when.a_host_is_added("git.example.com").
		and().the_host_is_read()

	then.the_host_is_read_with_its_key_and_fingerprints("git.example.com")

	when.the_host_is_changed_to("[git.example.com]:2222").
		and().another_host_is_added("git2.example.com").
		and().the_hosts_are_listed()

	then.the_oldest_host_is_listed_first("[git.example.com]:2222")

	// Deleted, the host is not found any more, and neither is a second delete.
	when.the_host_is_deleted().
		and().the_host_is_read()

	then.the_host_is_not_found()

	when.the_host_is_deleted()

	then.the_host_is_not_found()
}

func TestKnownHosts_TheHostnamesBitbucketConfiguresAreRefusedAsTheyAreWritten(t *testing.T) {
	given, when, then := newKnownHostStage(t)

	given.a_repository()

	when.a_host_is_added("bitbucket.org")

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.a_host_is_added("github.com")

	then.the_call_is_refused_with(http.StatusBadRequest)

	when.a_host_is_added("GitHub.com")

	then.the_host_was_added()
}

func TestKnownHosts_TheKeysBitbucketConfiguresAreRefusedUnderAnotherHostname(t *testing.T) {
	given, when, then := newKnownHostStage(t)

	given.a_repository()

	when.a_host_is_added_with_the_key("git.example.com", bitbucketOrgEd25519Key)

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestKnownHosts_AHostWithoutAHostnameIsRefused(t *testing.T) {
	given, when, then := newKnownHostStage(t)

	given.a_repository()

	when.a_host_is_added("")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestKnownHosts_AKeyWithItsTypeInFrontIsRefused(t *testing.T) {
	given, when, then := newKnownHostStage(t)

	given.a_repository()

	when.a_host_is_added_with_the_key("git.example.com", "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5")

	then.the_call_is_refused_with(http.StatusBadRequest)
}

func TestKnownHosts_TheSameHostAndKeyAreTakenTwice(t *testing.T) {
	given, when, then := newKnownHostStage(t)

	given.a_repository()

	when.a_host_is_added("git.example.com").
		and().the_same_host_is_added_again()

	then.the_host_was_added()
}
