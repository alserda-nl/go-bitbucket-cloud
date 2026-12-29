package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type groupsStage struct {
	stage

	client *client.Client

	member  models.Account
	group   *models.GroupV1
	groups  []models.GroupV1
	added   *models.AccountV1
	members []models.AccountV1
	err     error
	// errs holds the error of each call a step made, by the call's name.
	errs map[string]error
}

func newGroupsStage(t *testing.T) (*groupsStage, *groupsStage, *groupsStage) {
	s := &groupsStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *groupsStage) and() *groupsStage { return s }

func (s *groupsStage) a_workspace() *groupsStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	return s
}

func (s *groupsStage) a_workspace_administered_at_atlassian() *groupsStage {
	s.workspace = seedWorkspace(s.fake, "acme")
	s.fake.AdministerAtAtlassian(s.workspace)
	return s
}

func (s *groupsStage) a_member() *groupsStage {
	s.member = s.fake.SeedWorkspaceMember(s.workspace, fakebitbucket.NewAccount())
	return s
}

// a_group stores a group whose slug is its name, as the 1.0 create makes it.
func (s *groupsStage) a_group(name string) *groupsStage {
	s.fake.SeedGroup(fakebitbucket.NewGroup(
		fakebitbucket.Group.WithWorkspace(s.workspace),
		fakebitbucket.Group.WithName(name),
		fakebitbucket.Group.WithSlug(name),
	))
	return s
}

func (s *groupsStage) a_group_with_the_default_permission(name, permission string) *groupsStage {
	s.fake.SeedGroup(fakebitbucket.NewGroup(
		fakebitbucket.Group.WithWorkspace(s.workspace),
		fakebitbucket.Group.WithName(name),
		fakebitbucket.Group.WithSlug(name),
		fakebitbucket.Group.WithDefaultPermission(permission),
	))
	return s
}

func (s *groupsStage) a_group_is_created(name string) *groupsStage {
	s.group, s.err = s.client.Groups.Create(s.t.Context(), s.workspace.Slug, name)
	return s
}

func (s *groupsStage) the_group_is_read(slug string) *groupsStage {
	s.group, s.err = s.client.Groups.Get(s.t.Context(), s.workspace.Slug, slug)
	return s
}

func (s *groupsStage) bitbucket_answers_the_next_request_with(status int) *groupsStage {
	s.fake.FailNext(status, 1)
	return s
}

func (s *groupsStage) the_group_is_updated(slug, name string, emailForwardingDisabled bool) *groupsStage {
	s.group, s.err = s.client.Groups.Update(s.t.Context(), s.workspace.Slug, slug, models.GroupV1Request{
		EmailForwardingDisabled: emailForwardingDisabled,
		Name:                    name,
	})
	return s
}

func (s *groupsStage) the_group_is_deleted(slug string) *groupsStage {
	s.err = s.client.Groups.Delete(s.t.Context(), s.workspace.Slug, slug)
	return s
}

func (s *groupsStage) the_groups_are_listed() *groupsStage {
	s.groups, s.err = s.client.Groups.List(s.t.Context(), s.workspace.Slug)
	return s
}

func (s *groupsStage) the_groups_are_listed_by_the_workspaces_uuid() *groupsStage {
	s.groups, s.err = s.client.Groups.List(s.t.Context(), s.workspace.UUID)
	return s
}

func (s *groupsStage) the_groups_of_a_workspace_that_is_not_there_are_listed() *groupsStage {
	s.groups, s.err = s.client.Groups.List(s.t.Context(), "nosuchworkspace")
	return s
}

func (s *groupsStage) a_group_of_a_workspace_that_is_not_there_is_read() *groupsStage {
	s.group, s.err = s.client.Groups.Get(s.t.Context(), "nosuchworkspace", "developers")
	return s
}

func (s *groupsStage) the_member_is_added_to(slug string) *groupsStage {
	s.added, s.err = s.client.Groups.AddMember(s.t.Context(), s.workspace.Slug, slug, s.member.UUID)
	return s
}

func (s *groupsStage) the_member_is_added_by_its_uuid_without_braces_to(slug string) *groupsStage {
	s.added, s.err = s.client.Groups.AddMember(s.t.Context(), s.workspace.Slug, slug, strings.Trim(s.member.UUID, "{}"))
	return s
}

func (s *groupsStage) the_member_is_added_by_account_id_to(slug string) *groupsStage {
	s.added, s.err = s.client.Groups.AddMember(s.t.Context(), s.workspace.Slug, slug, s.member.AccountID)
	return s
}

func (s *groupsStage) the_member_is_removed_from(slug string) *groupsStage {
	s.err = s.client.Groups.RemoveMember(s.t.Context(), s.workspace.Slug, slug, s.member.UUID)
	return s
}

func (s *groupsStage) the_members_of_the_group_are_listed(slug string) *groupsStage {
	s.members, s.err = s.client.Groups.ListMembers(s.t.Context(), s.workspace.Slug, slug)
	return s
}

func (s *groupsStage) every_call_is_made_for_the_group(slug string) *groupsStage {
	ctx := s.t.Context()
	update := models.GroupV1Request{Name: slug}
	_, getErr := s.client.Groups.Get(ctx, s.workspace.Slug, slug)
	_, updateErr := s.client.Groups.Update(ctx, s.workspace.Slug, slug, update)
	_, listMembersErr := s.client.Groups.ListMembers(ctx, s.workspace.Slug, slug)
	_, addMemberErr := s.client.Groups.AddMember(ctx, s.workspace.Slug, slug, s.member.UUID)

	s.errs = map[string]error{
		"Get":          getErr,
		"Update":       updateErr,
		"ListMembers":  listMembersErr,
		"AddMember":    addMemberErr,
		"RemoveMember": s.client.Groups.RemoveMember(ctx, s.workspace.Slug, slug, s.member.UUID),
		"Delete":       s.client.Groups.Delete(ctx, s.workspace.Slug, slug),
	}
	return s
}

func (s *groupsStage) every_write_is_made_to_the_group(slug string) *groupsStage {
	ctx := s.t.Context()
	_, createErr := s.client.Groups.Create(ctx, s.workspace.Slug, "maintainers")
	_, updateErr := s.client.Groups.Update(ctx, s.workspace.Slug, slug, models.GroupV1Request{Name: slug})
	_, addMemberErr := s.client.Groups.AddMember(ctx, s.workspace.Slug, slug, s.member.UUID)

	s.err = createErr
	s.errs = map[string]error{
		"Create":       createErr,
		"Update":       updateErr,
		"AddMember":    addMemberErr,
		"RemoveMember": s.client.Groups.RemoveMember(ctx, s.workspace.Slug, slug, s.member.UUID),
		"Delete":       s.client.Groups.Delete(ctx, s.workspace.Slug, slug),
	}
	return s
}

func (s *groupsStage) the_group_is_answered_as(name, slug string) *groupsStage {
	s.require.NoError(s.err)
	s.assert.Equal(name, s.group.Name)
	s.assert.Equal(slug, s.group.Slug)
	s.assert.Equal(s.workspace.UUID, s.group.Owner.UUID, "the group's owner is its workspace")
	return s
}

func (s *groupsStage) the_group_has_no_email_forwarding_setting_yet() *groupsStage {
	s.assert.Nil(s.group.EmailForwardingDisabled)
	return s
}

func (s *groupsStage) email_forwarding_is_disabled(disabled bool) *groupsStage {
	s.require.NoError(s.err)
	s.require.NotNil(s.group.EmailForwardingDisabled)
	s.assert.Equal(disabled, *s.group.EmailForwardingDisabled)
	return s
}

func (s *groupsStage) the_group_reaches_new_repositories_with(permission string) *groupsStage {
	s.require.NoError(s.err)
	s.require.NotNil(s.group.Permission)
	s.assert.Equal(permission, *s.group.Permission)
	s.assert.True(s.group.AutoAdd)
	return s
}

func (s *groupsStage) the_group_reaches_no_new_repository() *groupsStage {
	s.require.NoError(s.err)
	s.assert.Nil(s.group.Permission)
	s.assert.False(s.group.AutoAdd)
	return s
}

func (s *groupsStage) the_group_has_no_members() *groupsStage {
	s.require.NoError(s.err)
	s.assert.NotNil(s.group.Members, "an empty list, not a missing one")
	s.assert.Empty(s.group.Members)
	return s
}

func (s *groupsStage) the_member_is_answered() *groupsStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.member.UUID, s.added.UUID)
	s.assert.Equal(s.member.AccountID, s.added.AccountID)
	return s
}

func (s *groupsStage) the_members_are_the_member() *groupsStage {
	s.require.NoError(s.err)
	s.require.Len(s.members, 1)
	s.assert.Equal(s.member.UUID, s.members[0].UUID)
	return s
}

func (s *groupsStage) no_member_is_listed() *groupsStage {
	s.require.NoError(s.err)
	s.assert.NotNil(s.members, "an empty list, not a missing one")
	s.assert.Empty(s.members)
	return s
}

func (s *groupsStage) the_group_is_listed_with_the_member(slug string) *groupsStage {
	s.require.NoError(s.err)
	for _, group := range s.groups {
		if group.Slug == slug {
			s.require.Len(group.Members, 1)
			s.assert.Equal(s.member.UUID, group.Members[0].UUID)
			return s
		}
	}

	s.t.Errorf("the list has no group %s", slug)
	return s
}

func (s *groupsStage) the_groups_listed_are(slugs ...string) *groupsStage {
	s.require.NoError(s.err)

	listed := make([]string, 0, len(s.groups))
	for _, group := range s.groups {
		listed = append(listed, group.Slug)
	}
	s.assert.Equal(slugs, listed)
	return s
}

func (s *groupsStage) the_call_succeeds() *groupsStage {
	s.assert.NoError(s.err)
	return s
}

func (s *groupsStage) it_is_not_found() *groupsStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *groupsStage) the_call_is_refused_with(status int) *groupsStage {
	s.checkRefusedWith(s.err, status)
	return s
}

func (s *groupsStage) the_update_was_sent_once_to(path string) *groupsStage {
	updates := slices.DeleteFunc(requestsTo(s.fake, path), func(request fakebitbucket.Request) bool {
		return request.Method != http.MethodPut
	})
	s.assert.Len(updates, 1)
	return s
}

func (s *groupsStage) the_refusal_names_the_field(field, complaint string) *groupsStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(map[string][]string{field: {complaint}}, apiErr.Fields)
	return s
}

func (s *groupsStage) every_call_is_not_found() *groupsStage {
	for call, err := range s.errs {
		s.assert.ErrorIs(err, client.ErrNotFound, "%s of a group that is not there", call)
	}
	return s
}

func (s *groupsStage) the_read_fails_with_bitbuckets_400(message string) *groupsStage {
	err := s.errs["Get"]
	s.require.Error(err)
	s.assert.Equal(message, err.Error())

	var apiErr *client.APIError
	s.require.ErrorAs(err, &apiErr)
	s.assert.Equal(http.StatusBadRequest, apiErr.StatusCode)
	return s
}

func (s *groupsStage) every_write_is_refused_as_read_only() *groupsStage {
	for call, err := range s.errs {
		s.assert.ErrorIs(err, client.ErrGroupsReadOnly, "%s in a workspace administered at admin.atlassian.com", call)

		var apiErr *client.APIError
		if s.assert.ErrorAs(err, &apiErr, "%s keeps Bitbucket's answer", call) {
			s.assert.Equal(http.StatusMethodNotAllowed, apiErr.StatusCode, "%s's status", call)
		}
	}
	return s
}

func (s *groupsStage) the_create_fails_saying(message string) *groupsStage {
	s.require.Error(s.err)
	s.assert.Equal(message, s.err.Error())
	return s
}

func (s *groupsStage) the_delete_fails_saying(message string) *groupsStage {
	err := s.errs["Delete"]
	s.require.Error(err)
	s.assert.Equal(message, err.Error())
	return s
}
