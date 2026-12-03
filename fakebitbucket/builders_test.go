package fakebitbucket_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alserda-nl/go-bitbucket-cloud/fakebitbucket"
	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestNewWorkspace_StartsFromTheRecordedAnswer(t *testing.T) {
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("acme"))

	assert.Equal(t, "acme", workspace.Slug)
	assert.NotEqual(t, workspace.Slug, workspace.Name, "NewWorkspace should give a name of its own")
	assert.Equal(t, "workspace", workspace.Type)
	assert.Equal(t, models.ForkingModeInternalOnly, workspace.ForkingMode)
	assert.True(t, workspace.IsPrivate)
	assert.False(t, workspace.CreatedOn.IsZero())
	assert.Regexp(t, `^\{[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\}$`, workspace.UUID)
	assert.Equal(t, "https://api.bitbucket.org/2.0/workspaces/acme", workspace.Links.Self.Href)
	assert.Equal(t, "https://bitbucket.org/acme/", workspace.Links.HTML.Href)
}

func TestNewProject_StartsFromTheRecordedAnswer(t *testing.T) {
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("acme"))

	project := fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("ABC"))

	assert.Equal(t, "project", project.Type)
	assert.True(t, project.IsPrivate)
	assert.False(t, project.CreatedOn.IsZero())
	assert.Equal(t, workspace, project.Workspace)
	assert.Equal(t, "team", project.Owner.Type)
	assert.Equal(t, workspace.UUID, project.Owner.UUID)
	assert.Equal(t, "https://api.bitbucket.org/2.0/workspaces/acme/projects/ABC", project.Links.Self.Href)
	assert.Equal(t, `https://api.bitbucket.org/2.0/repositories/acme?q=project.key="ABC"`, project.Links.Repositories.Href)
}

func TestBuilders_GiveEveryCallItsOwnIDs(t *testing.T) {
	first := fakebitbucket.NewProject()
	second := fakebitbucket.NewProject()
	firstWorkspace := fakebitbucket.NewWorkspace()
	secondWorkspace := fakebitbucket.NewWorkspace()

	assert.NotEqual(t, first.UUID, second.UUID)
	assert.NotEqual(t, first.Key, second.Key)
	assert.NotEqual(t, first.Name, second.Name)
	assert.NotEqual(t, firstWorkspace.UUID, secondWorkspace.UUID)
	assert.NotEqual(t, firstWorkspace.Slug, secondWorkspace.Slug)
	assert.NotEqual(t, first.UUID, firstWorkspace.UUID)
}

func TestNewProject_OptionsCompose(t *testing.T) {
	project := fakebitbucket.NewProject(
		fakebitbucket.Project.WithKey("ABC"),
		fakebitbucket.Project.WithPrivate(false),
	)

	assert.Equal(t, "ABC", project.Key)
	assert.False(t, project.IsPrivate)
}

func TestNewVariable_StartsFromTheRecordedAnswer(t *testing.T) {
	variable := fakebitbucket.NewVariable(
		fakebitbucket.Variable.WithKey("TOKEN"),
		fakebitbucket.Variable.WithValue("secret"),
		fakebitbucket.Variable.WithSecured(true),
	)

	assert.Equal(t, "TOKEN", variable.Key)
	assert.Equal(t, "secret", variable.Value)
	assert.True(t, variable.Secured)
	assert.Equal(t, "pipeline_variable", variable.Type)
	assert.Regexp(t, `^\{[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\}$`, variable.UUID)
}

func TestNewVariable_TakesTheUUIDAStateFileNames(t *testing.T) {
	variable := fakebitbucket.NewVariable(fakebitbucket.Variable.WithUUID("{11111111-2222-4333-8444-555555555555}"))

	assert.Equal(t, "{11111111-2222-4333-8444-555555555555}", variable.UUID)
}

func TestNewRepository_StartsFromTheRecordedAnswer(t *testing.T) {
	workspace := fakebitbucket.NewWorkspace(fakebitbucket.Workspace.WithSlug("acme"))
	project := fakebitbucket.NewProject(fakebitbucket.Project.WithWorkspace(workspace), fakebitbucket.Project.WithKey("WEB"))

	repository := fakebitbucket.NewRepository(
		fakebitbucket.Repository.WithWorkspace(workspace),
		fakebitbucket.Repository.WithProject(project),
		fakebitbucket.Repository.WithSlug("website"),
	)

	assert.Equal(t, "website", repository.Name)
	assert.Equal(t, "acme/website", repository.FullName)
	assert.True(t, repository.IsPrivate)
	assert.Equal(t, "git", repository.SCM)
	assert.Equal(t, "WEB", repository.Project.Key)
	assert.Equal(t, project.UUID, repository.Project.UUID)
	assert.Equal(t, workspace.UUID, repository.Owner.UUID)
	assert.Equal(t, "https://api.bitbucket.org/2.0/repositories/acme/website", repository.Links.Self.Href)
}

func TestNewEnvironment_MakesItsSlugCategoryAndRankFromItsNameAndType(t *testing.T) {
	environment := fakebitbucket.NewEnvironment(
		fakebitbucket.Environment.WithName("my review app"),
		fakebitbucket.Environment.WithType(models.DeploymentEnvironmentTypeProduction),
	)

	assert.Equal(t, "my-review-app", environment.Slug)
	assert.Equal(t, "My review app", environment.Category.Name)
	assert.Equal(t, int64(2), environment.EnvironmentType.Rank)
	assert.Equal(t, "deployment_environment", environment.Type)
}

func TestNewEnvironment_CapitalisesTheFirstLetterOfItsCategory(t *testing.T) {
	cases := []struct {
		name             string
		environment      string
		expectedCategory string
	}{
		{
			name:             "a letter outside ASCII",
			environment:      "ünstable",
			expectedCategory: "Ünstable",
		},
		{
			name:             "no name",
			environment:      "",
			expectedCategory: "",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			environment := fakebitbucket.NewEnvironment(fakebitbucket.Environment.WithName(testCase.environment))

			assert.Equal(t, testCase.expectedCategory, environment.Category.Name)
		})
	}
}

func TestNewWebhookAndNewRunner_StartFromTheRecordedAnswers(t *testing.T) {
	webhook := fakebitbucket.NewWebhook()
	runner := fakebitbucket.NewRunner()

	assert.Equal(t, "webhook_subscription", webhook.Type)
	assert.NotEmpty(t, webhook.Events)
	assert.NotEmpty(t, runner.Labels)
	assert.NotEqual(t, webhook.UUID, runner.UUID)
	assert.NotEqual(t, fakebitbucket.NewRunner().Name, runner.Name)
}
