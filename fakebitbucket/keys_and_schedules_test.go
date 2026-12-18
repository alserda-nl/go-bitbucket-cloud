package fakebitbucket_test

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestServer_UpdatesOnlyWhetherAScheduleIsEnabled(t *testing.T) {
	fake, repository := seededRepositoryIn(t, "acme", "website")
	schedule := fake.SeedSchedule(repository, fakebitbucket.NewSchedule())
	path := fmt.Sprintf("/2.0/repositories/acme/website/pipelines_config/schedules/%s", url.PathEscape(schedule.UUID))

	answer := sendBody(t, fake, http.MethodPut, path, `{"cron_pattern": "0 0 4 * * ? *"}`)

	require.Equal(t, http.StatusOK, answer.status)
	assert.Equal(t, schedule.CronPattern, answer.body["cron_pattern"], "an update keeps the cron pattern")
	assert.Equal(t, true, answer.body["enabled"], "an update without enabled keeps it")

	answer = sendBody(t, fake, http.MethodPut, path, `{"enabled": false}`)

	assert.Equal(t, false, answer.body["enabled"])
}

func TestServer_AnswersAnUpdateOfAScheduleItDoesNotHaveWith501(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPut, "/2.0/repositories/acme/website/pipelines_config/schedules/%7Bnobody%7D", `{"enabled": false}`)

	assert.Equal(t, http.StatusNotImplemented, answer.status)
}

func TestServer_CreatesAnEnabledScheduleWhenTheBodyLeavesEnabledOut(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	answer := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/pipelines_config/schedules", `{"cron_pattern": " 0 0 3 ? * MON ", "target": {"ref_name": "main", "ref_type": "branch", "selector": {"type": "default"}}}`)

	require.Equal(t, http.StatusCreated, answer.status)
	assert.Equal(t, true, answer.body["enabled"])
	assert.Equal(t, " 0 0 3 ? * MON ", answer.body["cron_pattern"], "Bitbucket stores the pattern as sent")
}

func TestServer_AnswersADeployKeyIDThatIsNotANumberWith501(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")

	assert.Equal(t, http.StatusNotImplemented, send(t, fake, http.MethodGet, "/2.0/repositories/acme/website/deploy-keys/first").status)
}

func TestServer_RefusesAKeyItCannotRead(t *testing.T) {
	fake, _ := seededRepositoryIn(t, "acme", "website")
	// The type ssh-rsa in the SSH wire format: its length in four bytes, then its name.
	rsaType := append([]byte{0, 0, 0, 7}, "ssh-rsa"...)

	cases := []struct {
		name string
		key  string
	}{
		{
			name: "a type alone",
			key:  "ssh-ed25519",
		},
		{
			name: "base64 that does not decode",
			key:  "ssh-ed25519 AAAA!",
		},
		{
			name: "a length cut short",
			key:  fmt.Sprintf("ssh-ed25519 %s", base64.StdEncoding.EncodeToString([]byte{0, 0, 1})),
		},
		{
			name: "a length past the end",
			key:  fmt.Sprintf("ssh-ed25519 %s", base64.StdEncoding.EncodeToString([]byte{0, 0, 0, 9, 's'})),
		},
		{
			name: "another type inside",
			key:  fmt.Sprintf("ssh-ed25519 %s", base64.StdEncoding.EncodeToString(slices.Concat(rsaType, []byte{0, 0, 0, 1, 1}))),
		},
		{
			name: "an RSA key without its modulus",
			key:  fmt.Sprintf("ssh-rsa %s", base64.StdEncoding.EncodeToString(slices.Concat(rsaType, []byte{0, 0, 0, 3, 1, 0, 1}))),
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := sendBody(t, fake, http.MethodPost, "/2.0/repositories/acme/website/deploy-keys", fmt.Sprintf(`{"key": %q}`, testCase.key))

			assert.Equal(t, http.StatusBadRequest, answer.status)
			assert.Equal(t, "key: That access key is invalid.", answer.body["error"].(map[string]any)["message"])
		})
	}
}

func TestNewRSAKey_RefusesFewerBitsThanCryptoRSAMakes(t *testing.T) {
	assert.Panics(t, func() { fakebitbucket.NewRSAKey(512) })
}

func TestServer_SeedWorkspaceMemberRefusesAWorkspaceItDoesNotHave(t *testing.T) {
	fake := fakebitbucket.New(t)
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("nobody"))

	assert.PanicsWithValue(t, "fakebitbucket: SeedWorkspaceMember: SeedWorkspace stored no workspace nobody", func() {
		fake.SeedWorkspaceMember(workspace, fakebitbucket.NewAccount())
	})
}

// seededRepositoryIn returns a fake with a repository whose workspace and slug are given, in a project WEB.
func seededRepositoryIn(t *testing.T, workspaceSlug, slug string) (*fakebitbucket.Server, models.Repository) {
	t.Helper()

	fake := fakebitbucket.New(t)
	workspace := seededWorkspace(fake, workspaceSlug)
	project := fake.SeedProject(fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB")))

	return fake, seededRepository(fake, workspace, project, slug)
}
