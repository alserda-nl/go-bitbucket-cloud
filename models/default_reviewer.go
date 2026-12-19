package models

// DefaultReviewer is an entry of a project's default reviewers, the user nested in it.
type DefaultReviewer struct {
	// ReviewerType is "project" in a project's list.
	ReviewerType string `json:"reviewer_type"`
	// Type is "default_reviewer".
	Type string `json:"type"`
	// User is the reviewer.
	User Account `json:"user"`
}
