package models

import "strings"

// The names of the three types of deployment environment, in rank order.
const (
	DeploymentEnvironmentTypeTest       = "Test"
	DeploymentEnvironmentTypeStaging    = "Staging"
	DeploymentEnvironmentTypeProduction = "Production"
)

// DeploymentEnvironment is a repository's deployment environment, which deployments go to and deployment
// variables belong to.
type DeploymentEnvironment struct {
	// Category is the environment's category, named like the environment with a capital first letter.
	Category DeploymentEnvironmentCategory `json:"category"`
	// DeploymentGateEnabled is true when a deployment to the environment waits for its checks.
	DeploymentGateEnabled bool `json:"deployment_gate_enabled"`
	// EnvironmentLockEnabled is true when one deployment at a time may run to the environment.
	EnvironmentLockEnabled bool `json:"environment_lock_enabled"`
	// EnvironmentType is the environment's type: Test, Staging or Production.
	EnvironmentType DeploymentEnvironmentType `json:"environment_type"`
	// Hidden is true for an environment the repository's deployments page does not show, such as one of
	// the three Bitbucket makes when pipelines are switched on.
	Hidden bool `json:"hidden"`
	// Lock says whether a deployment holds the environment.
	Lock DeploymentEnvironmentLock `json:"lock"`
	// Name is the environment's name, from which Bitbucket makes its slug.
	Name string `json:"name"`
	// Rank orders the repository's environments before their UUIDs: 0 for one made through the API, and
	// 0, 1 and 2 for the hidden Test, Staging and Production Bitbucket makes when pipelines are switched on.
	Rank int64 `json:"rank"`
	// Restrictions says who may deploy to the environment.
	Restrictions DeploymentEnvironmentRestrictions `json:"restrictions"`
	// Slug is the environment's name made into an address part: "My Review App" is my-review-app.
	Slug string `json:"slug"`
	// Type is "deployment_environment".
	Type string `json:"type"`
	// UUID is the environment's UUID, which never changes, not even with its name.
	UUID UUID `json:"uuid"`
}

// DeploymentEnvironmentCategory is an environment's category.
type DeploymentEnvironmentCategory struct {
	// Name is the category's name.
	Name string `json:"name"`
}

// DeploymentEnvironmentType is an environment's type.
type DeploymentEnvironmentType struct {
	// Name is one of [DeploymentEnvironmentTypeTest], [DeploymentEnvironmentTypeStaging] and
	// [DeploymentEnvironmentTypeProduction].
	Name string `json:"name"`
	// Rank is the type's place: 0 for Test, 1 for Staging and 2 for Production.
	Rank int64 `json:"rank"`
	// Type is "deployment_environment_type".
	Type string `json:"type"`
}

// DeploymentEnvironmentLock says whether a deployment holds an environment.
type DeploymentEnvironmentLock struct {
	// Name is "OPEN" when no deployment holds it.
	Name string `json:"name"`
	// Type is the lock's kind, such as "deployment_environment_lock_open".
	Type string `json:"type"`
}

// DeploymentEnvironmentRestrictions says who may deploy to an environment.
type DeploymentEnvironmentRestrictions struct {
	// AdminOnly is true when only the repository's administrators may deploy to it.
	AdminOnly bool `json:"admin_only"`
	// Type is "deployment_restrictions_configuration".
	Type string `json:"type"`
}

// DeploymentEnvironmentRequest is what an environment's create sends, such as a Name of "review" and
// an EnvironmentType of DeploymentEnvironmentTypeName{Name: DeploymentEnvironmentTypeTest}.
type DeploymentEnvironmentRequest struct {
	// Name is the environment's name; the slug Bitbucket makes from it must be new in the repository.
	Name string `json:"name"`
	// EnvironmentType is the environment's type, which a create requires.
	EnvironmentType DeploymentEnvironmentTypeName `json:"environment_type"`
	// Restrictions says who may deploy to the environment; nil lets every member deploy.
	Restrictions *DeploymentEnvironmentRestrictionsRequest `json:"restrictions,omitempty"`
}

// DeploymentEnvironmentTypeName names an environment's type, as a create takes it.
type DeploymentEnvironmentTypeName struct {
	// Name is one of [DeploymentEnvironmentTypeTest], [DeploymentEnvironmentTypeStaging] and
	// [DeploymentEnvironmentTypeProduction].
	Name string `json:"name"`
}

// DeploymentEnvironmentChange is what an environment's change sends; a nil field keeps its value.
// Bitbucket changes only the name and the restrictions, and refuses any other change, an empty one too.
type DeploymentEnvironmentChange struct {
	// Name renames the environment, which moves its slug to the new name's.
	Name *string `json:"name,omitempty"`
	// Restrictions says who may deploy to the environment.
	Restrictions *DeploymentEnvironmentRestrictionsRequest `json:"restrictions,omitempty"`
}

// DeploymentEnvironmentRestrictionsRequest is the restrictions an environment's create or change sends.
type DeploymentEnvironmentRestrictionsRequest struct {
	// AdminOnly lets only the repository's administrators deploy to the environment.
	AdminOnly bool `json:"admin_only"`
}

// DeploymentEnvironmentSlug returns the slug Bitbucket makes from an environment's name: lower case,
// each space a dash. DeploymentEnvironmentSlug("My Review App") is "my-review-app".
func DeploymentEnvironmentSlug(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), " ", "-")
}
