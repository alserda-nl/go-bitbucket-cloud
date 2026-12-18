package fakebitbucket

import (
	"maps"
	"slices"
)

// Committing reports whether a commit to branch of workspace's repository is in progress.
func Committing(s *Server, workspace, repository, branch string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	found, _ := s.findWorkspace(workspace)
	stored, _ := s.findRepository(found, repository)

	return stored.committing[branch]
}

// RoutePatterns returns the pattern of every route the fake serves, for TestAnswers.
func RoutePatterns(s *Server) []string {
	return slices.Sorted(maps.Keys(s.routes()))
}
