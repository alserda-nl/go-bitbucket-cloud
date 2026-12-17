package e2e

import "testing"

func TestSource_ACommittedFileReadsBackAndIsNotSentAgainWhileUnchanged(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository()

	when.the_file_is_committed("README.md", "# Website\n").
		and().the_file_is_read_on_the_main_branch("README.md")

	then.the_commit_has_a_hash().
		and().the_file_holds("# Website\n")

	// The tag of the content the read already has answers 304.
	when.the_file_is_read_with_the_tag_of("README.md", "# Website\n")

	then.the_file_is_not_modified()
}

func TestSource_AFileInADirectoryReadsBack(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("docs/guide/README.md", "# Guide\n")

	when.the_file_is_read_on_the_main_branch("docs/guide/README.md")

	then.the_file_holds("# Guide\n")
}

func TestSource_ACommitToANewBranchStartsItAtTheMainBranch(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n")

	when.the_file_is_committed_to_the_branch("develop", "CHANGELOG.md", "# Changes\n").
		and().the_file_is_read_on("develop", "README.md")

	then.the_file_holds("# Website\n")
}

func TestSource_AFileOnABranchWithASlashIsReadAtTheBranchsHeadCommit(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n").
		and().a_commit_on_the_branch_of("feature/login", "login.txt", "log in\n")

	when.the_file_is_read_on("feature/login", "login.txt")

	then.the_read_is_refused_before_it_is_sent()

	when.the_branch_is_read("feature/login").
		and().the_file_is_read_at_the_commit("login.txt")

	then.the_file_holds_at_the_commit("log in\n")
}

func TestSource_AMissingFileAndAMissingBranchAreNotFound(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n")

	when.the_file_is_read_on_the_main_branch("nothing.txt")

	then.it_is_not_found()

	when.the_file_is_read_on("nothing-here", "README.md")

	then.it_is_not_found()
}

func TestSource_APushRestrictionRefusesTheCommit(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n").
		and().a_restriction_on("push", "release/*")

	when.the_file_is_committed_to_the_branch("release/1.0", "README.md", "# Release\n")

	then.the_call_is_refused_with(400)
}

func TestRefs_ABranchIsCreatedReadAndDeleted(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n")

	when.a_branch_is_created_at_the_main_branch("develop")

	then.the_branch_is_at_the_last_commit()

	when.the_branch_is_read("develop")

	then.the_branch_is_at_the_last_commit()

	// Deleted, the branch is not found any more.
	when.the_branch_is_deleted("develop").
		and().the_branch_is_read("develop")

	then.it_is_not_found()
}

func TestRefs_ABranchTheRepositoryHasIsNotCreatedAgain(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n").
		and().a_commit_on_the_branch_of("develop", "CHANGELOG.md", "# Changes\n")

	when.a_branch_is_created_at_the_main_branch("develop")

	then.the_call_is_refused_with(400)
}

func TestRefs_TheMainBranchAndAProtectedBranchAreNotDeleted(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n").
		and().a_commit_on_the_branch_of("release/1.0", "README.md", "# Release\n").
		and().a_restriction_on("delete", "release/*")

	when.the_main_branch_is_deleted()

	then.the_call_is_refused_with(400)

	// Bitbucket answers 500 for a branch a delete restriction protects.
	when.the_branch_is_deleted("release/1.0")

	then.the_call_is_refused_with(500)
}

func TestCommits_ABranchTheMainBranchHoldsLacksNothing(t *testing.T) {
	given, when, then := newSourceStage(t)

	given.a_repository().
		and().a_commit_of("README.md", "# Website\n").
		and().a_commit_on_the_branch_of("feature/login", "login.txt", "log in\n").
		and().a_commit_of("README.md", "# Website, merged\n")

	when.the_commits_the_main_branch_lacks_are_listed("feature/login")

	then.n_commits_are_missing(1)

	// The main branch moving past a branch it holds leaves nothing missing.
	when.a_branch_is_created_at_the_main_branch("feature/merged").
		and().the_commits_the_main_branch_lacks_are_listed("feature/merged")

	then.n_commits_are_missing(0)

	when.the_commits_the_main_branch_lacks_are_listed("nothing-here")

	then.it_is_not_found()
}
