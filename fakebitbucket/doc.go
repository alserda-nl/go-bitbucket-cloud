// Package fakebitbucket is an in-memory Bitbucket Cloud for tests: this module's tests and a
// Terraform provider's run against it in-process, with no network and no real credential. It
// depends on the standard library and net/http/httptest only, so importing it adds no test library
// to a build.
//
// It answers as Bitbucket does, not as a client sends: its routes, statuses, error answers and the
// forms it stores come from answers Bitbucket gave, and each builder starts from one of those
// answers with every name and ID replaced (samples/README.md lists them).
//
//	fake := fakebitbucket.New(t)
//	fake.SeedWorkspace(fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("acme")))
//	c, err := client.New(client.APIToken{Email: fakebitbucket.Email, Token: fakebitbucket.APIToken},
//		client.WithEndpoint(fake.URL))
//	workspace, err := c.Workspaces.Get(ctx, "acme")
//
// Where it knowingly differs from Bitbucket:
//   - A timestamp ends in "Z" where Bitbucket writes "+00:00", and a fraction of a second has no
//     trailing zeros, where Bitbucket writes six digits. A project without a description has "",
//     where Bitbucket answers null for a description that was never set.
//   - A refused credential answers 401 in the repository endpoints' error shape,
//     {"type": "error", "error": {"message": "..."}}, which Bitbucket's own answer to one may not
//     have. The token address answers a refused consumer as RFC 6749, section 5.2, describes.
//   - A list page has no "previous" link, which Bitbucket gives from the second page on, and an
//     avatar link has no "?ts=" query.
//   - A list, a project or a group in a workspace that does not exist answers the workspace's 404,
//     where Bitbucket's own answer may differ.
//   - A path it has no route for answers 501, so a call to a wrong address fails instead of looking
//     like a 404. So does a request it has no recorded answer for, such as a project's new key another
//     project has, or an update at a key or slug the workspace does not have, where Bitbucket creates
//     the project or repository; the answer's message names the case.
//   - A body it cannot read answers 400 in the repository endpoints' error shape.
//   - A create's answer has no Location header, a commit's excepted, and neither has the answer of an
//     update that moves its object to a new key or slug.
//   - The variables of a repository it does not have answer the 404 Bitbucket answers right after a
//     repository's create; the fake has no recorded answer for a repository that does not exist.
//   - In the variables, runners, deployment environments, schedules and known hosts lists, pagelen is
//     the page size, where Bitbucket answers the number of items on the page.
//   - The first switch on of a repository's pipelines makes its hidden environments at once, where
//     Bitbucket takes a few seconds. The fake has no recorded answer for a switch on after a first
//     switch off, which makes them, or for one after every environment was deleted, which does not.
//   - A repository name is refused when it makes the slug of another repository, or of another
//     repository's name; Bitbucket's refusal is known for names that differ in case or a space for a dash.
//   - A workspace's webhooks list answers the oldest first; the fake has no recorded answer that shows
//     Bitbucket's order. The schedules list answers the oldest first too, where Bitbucket's order
//     follows neither their creation nor their UUIDs.
//   - A webhook's URL is refused when it does not parse or names a private IP address, an IPv6 one
//     too, where Bitbucket's refusal is recorded for an IPv4 one. An empty URL, a scheme other than
//     HTTP and any other IP address answer 501; every host name is taken.
//   - A webhook's update is taken as a whole, a field it leaves out as false or empty, as a create
//     takes it; Bitbucket's answer to an update that leaves out a field is recorded for events only.
//   - A webhook's events are answered in alphabetical order without duplicates. Bitbucket answers them
//     without duplicates in an order of its own: issue:created, issue:comment_created, issue:updated.
//   - A key pair is stored as sent, neither half read; one with an empty public key answers 501.
//   - A schedule's cron pattern is refused when it has neither six nor seven fields, or "?" in both or
//     neither of day-of-month and day-of-week; the fake takes the other patterns Quartz refuses.
//   - A deploy key or an account's SSH key is read for its type, its base64 holding a key of that
//     type, and an RSA key's length, no further.
//   - A known host's key is refused as one Bitbucket configures when it is bitbucket.org's or
//     github.com's ed25519 host key; their other keys are taken, which Bitbucket's refusal is not
//     recorded for.
//   - The SSH keys are those of the account the fake's credentials belong to; another account's
//     answer 501.
//   - A fork names its parent as the parent last was, after the parent's delete too; the fake has no
//     recorded answer that shows what Bitbucket names then.
//   - The account the fake's credentials belong to is a member of every workspace, listed first.
//   - A variable's or an environment's UUID in a path matches in any case; Bitbucket's answers write
//     UUIDs in lowercase.
//   - A commit by an author that is not "Name <email>" answers 501, where Bitbucket answers 400. A
//     message that ends in a newline is stored as sent; Bitbucket's added newline is known only for one
//     without.
//   - A file read of a directory answers 501, where Bitbucket answers the directory's listing.
//   - A commit takes no time unless SlowCommits sets one, so commits to one branch at once all succeed,
//     where Bitbucket answers a commit made while another to its branch is in progress with a 500.
//   - The commits list's next link pages by number; Atlassian's reference pages that list by iterator.
//   - A commit has one parent: the fake makes no merge, so it has no branch whose own commits the main
//     branch holds through one.
//   - A branch restriction excepts only the account the fake's credentials belong to; another account
//     gets Bitbucket's 400 for an account it does not know.
//   - A restriction's pattern matches with * as any run of characters, a slash included; the fake has
//     no recorded answer that shows whether Bitbucket's * matches a slash.
//   - A push restriction's refusal is the one recorded, which names the branch main, whatever branch the
//     commit went to.
//   - A repository that follows its project's branching model answers the project's as its settings
//     and keeps Bitbucket's default in force, as Bitbucket's recorded answers do for minutes after the
//     project's model changes. A model's write stops the repository following it, a side effect
//     Atlassian's reference calls deprecated.
//   - A runner's labels are answered without repeats in the order sent, the labels Bitbucket adds
//     coming last; Bitbucket answers them in an order of its own.
//   - A runner's update is answered with the runner as it was, which Bitbucket answers most of the
//     time, though not always.
//   - A runner stays UNREGISTERED, as no runner process registers with the fake.
//   - A group the 1.0 API makes takes a name of lowercase letters, digits and dashes, which becomes its
//     slug; any other name, and a new name that is another group's slug, answers 501.
//   - The group permission calls of projects and repositories take a group's slug only as a UUID, as
//     Bitbucket does in a workspace administered at admin.atlassian.com; they refuse a group the 1.0
//     API made, whose slug is its name.
//   - A new repository's creator always holds admin on it; Bitbucket leaves that permission out now
//     and then.
//   - A group whose slug is a UUID can have a default permission, a fork gets no group's default, and a
//     group keeps its default through a 1.0 update; no recorded answer shows what Bitbucket does there.
//   - A 1.0 group call's 404 or 409 is text/plain in the fake's own words: compare its status, not
//     its text.
//   - A member add takes the account the fake's credentials belong to and the members
//     SeedWorkspaceMember stored; another account answers 501.
package fakebitbucket
