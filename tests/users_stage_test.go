package e2e

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/alserda-nl/go-bitbucket-cloud/client"
	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

type userStage struct {
	stage

	client *client.Client

	member models.Account
	user   *models.User
	emails []models.Email
	err    error
}

func newUserStage(t *testing.T) (*userStage, *userStage, *userStage) {
	s := &userStage{stage: newStage(t)}
	s.client = newClient(t, s.fake, apiToken())

	return s, s, s
}

func (s *userStage) and() *userStage { return s }

func (s *userStage) the_fakes_account_has_more_addresses(count int) *userStage {
	for i := range count {
		s.fake.SeedEmail(models.Email{Email: fmt.Sprintf("other-%d@example.com", i)})
	}

	return s
}

func (s *userStage) a_member_of_a_workspace() *userStage {
	s.member = s.fake.SeedWorkspaceMember(seedWorkspace(s.fake, "acme"), fakebitbucket.NewAccount())
	return s
}

func (s *userStage) the_current_user_is_read() *userStage {
	s.user, s.err = s.client.Users.GetCurrent(s.t.Context())
	return s
}

func (s *userStage) the_addresses_are_listed(opts ...client.ListOption) *userStage {
	s.emails, s.err = s.client.Users.ListCurrentEmails(s.t.Context(), opts...)
	return s
}

func (s *userStage) the_user_is_read(user string) *userStage {
	s.user, s.err = s.client.Users.Get(s.t.Context(), user)
	return s
}

func (s *userStage) the_member_is_read_by_their_uuid() *userStage {
	return s.the_user_is_read(s.member.UUID)
}

func (s *userStage) the_member_is_read_by_their_account_id() *userStage {
	return s.the_user_is_read(s.member.AccountID)
}

func (s *userStage) the_member_is_read_by_their_uuid_without_braces() *userStage {
	return s.the_user_is_read(strings.Trim(s.member.UUID, "{}"))
}

func (s *userStage) the_current_user_is_the_fakes_account_with_a_username() *userStage {
	s.checkTheFakesAccount()
	s.assert.NotEmpty(s.user.Username)
	return s
}

func (s *userStage) the_user_is_the_fakes_account_without_a_username() *userStage {
	s.checkTheFakesAccount()
	s.assert.Empty(s.user.Username)
	return s
}

func (s *userStage) the_member_is_returned_without_a_username() *userStage {
	s.require.NoError(s.err)
	s.assert.Equal(s.member.UUID, s.user.UUID)
	s.assert.Equal(s.member.AccountID, s.user.AccountID)
	s.assert.Equal(s.member.DisplayName, s.user.DisplayName)
	s.assert.Equal(s.member.Nickname, s.user.Nickname)
	s.assert.Empty(s.user.Username)
	return s
}

func (s *userStage) the_addresses_are_listed_with_the_fakes_primary(count int) *userStage {
	s.require.NoError(s.err)
	s.require.Len(s.emails, count)

	primary := slices.IndexFunc(s.emails, func(email models.Email) bool { return email.IsPrimary })
	s.require.NotEqual(-1, primary, "a primary address")
	s.assert.Equal(fakebitbucket.Email, s.emails[primary].Email)
	s.assert.True(s.emails[primary].IsConfirmed)
	return s
}

func (s *userStage) the_addresses_took_n_requests(count int) *userStage {
	s.checkRequestCount("/2.0/user/emails", count)
	return s
}

func (s *userStage) the_user_is_not_found() *userStage {
	s.assert.ErrorIs(s.err, client.ErrNotFound)
	return s
}

func (s *userStage) the_refusal_says(message string) *userStage {
	var apiErr *client.APIError
	s.require.ErrorAs(s.err, &apiErr)
	s.assert.Equal(message, apiErr.Message)
	return s
}

// checkTheFakesAccount checks that the user read is the account the fake's credentials belong to.
func (s *userStage) checkTheFakesAccount() {
	s.require.NoError(s.err)

	self := fakebitbucket.User()
	s.assert.Equal(self.UUID, s.user.UUID)
	s.assert.Equal(self.AccountID, s.user.AccountID)
	s.assert.Equal(self.DisplayName, s.user.DisplayName)
	s.assert.Equal(self.Nickname, s.user.Nickname)
	s.assert.Equal("active", s.user.AccountStatus)
}
