package fakebitbucket

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

// The credentials the fake takes, an API token and an OAuth consumer, such as
// client.APIToken{Email: Email, Token: APIToken}. It refuses any other with 401.
//
//nolint:gosec // the fake's own made-up credentials
const (
	Email       = "someone@example.com"
	APIToken    = "fake-api-token"
	OAuthKey    = "fake-oauth-key"
	OAuthSecret = "fake-oauth-secret"
)

// TokenPath is the token address's path: point client.WithOAuthTokenURL at URL + TokenPath.
const TokenPath = "/site/oauth2/access_token" //nolint:gosec // a path, not a credential

// The addresses Bitbucket's links start with: the API's and the web pages'.
const (
	apiAddress = "https://api.bitbucket.org/2.0"
	webAddress = "https://bitbucket.org"
)

// The kinds of credential a Request can carry, told apart by its Authorization header: none, a
// Bearer token, or any other, such as an API token's Basic authentication.
const (
	CredentialNone   = ""
	CredentialBasic  = "basic"
	CredentialBearer = "bearer"
)

// Request is a request the fake received, without its headers.
type Request struct {
	// Method is the request's HTTP method.
	Method string
	// Path is the escaped path, as it was sent.
	Path string
	// Query is the request's query.
	Query url.Values
	// Credential is one of the Credential constants.
	Credential string
	// Route is the pattern of the route that answered, such as "GET /2.0/workspaces/{workspace}",
	// or "/" for a path the fake has no route for.
	Route string
	// Body is the body as it was sent, nil for none, so a test can check what a write sent.
	Body []byte
}

// Server is the fake Bitbucket, on an httptest.Server whose URL goes to client.WithEndpoint.
type Server struct {
	// Server is the HTTP server the fake runs on.
	*httptest.Server

	// mu guards every field below.
	mu sync.Mutex
	// workspaces holds the seeded workspaces by their slug in lowercase, as Bitbucket's 2.0 API finds
	// a workspace by its slug in any case (the 1.0 API refuses capitals).
	workspaces map[string]models.Workspace
	// projects holds the seeded projects by their workspace's UUID, then by their key, which is
	// case-sensitive.
	projects map[models.UUID]map[string]*storedProject
	// lastSeeded is the number SeedProject gave the project it stored last.
	lastSeeded int
	// repositories holds the repositories by their workspace's UUID, then by their slug.
	repositories map[models.UUID]map[string]*storedRepository
	// workspaceVariables holds the workspaces' pipeline variables by the workspace's UUID.
	workspaceVariables map[models.UUID]*variables
	// newVariablesHiddenLists is how many lists of its parent a new variable stays out of.
	newVariablesHiddenLists int
	// newForkDelay is how many of a new fork's first reads and updates answer 403; DelayNewForks sets it.
	newForkDelay int
	// commitTime is how long a commit through the API takes; SlowCommits sets it.
	commitTime time.Duration
	// hooks holds the workspaces' webhooks by the workspace's UUID; workspaceWebhooks makes an entry.
	hooks map[models.UUID]*[]storedWebhook
	// runners holds the workspaces' runners by the workspace's UUID, oldest first.
	runners map[models.UUID][]models.PipelineRunner
	// members holds the accounts SeedWorkspaceMember made members by the workspace's UUID, oldest first.
	members map[models.UUID][]models.Account
	// groups holds the groups SeedGroup stored and the 1.0 API made, by workspace UUID, oldest first.
	groups map[models.UUID][]models.Group
	// groupStates holds what the 1.0 API keeps of a group, by its workspace's UUID and its slug.
	groupStates map[models.UUID]map[string]*groupState
	// readOnlyGroups holds the workspaces whose groups AdministerAtAtlassian made read-only to the 1.0 API.
	readOnlyGroups map[models.UUID]bool
	// sshKeys holds the SSH keys of the account the fake's credentials belong to, oldest first.
	sshKeys []models.SSHKey
	// emails holds the addresses SeedEmail added to the account the fake's credentials belong to.
	emails []models.Email
	// tokens holds the access tokens the token address issued that have not expired.
	tokens map[string]bool
	// issued counts the access tokens issued, which makes each one unique.
	issued int
	// failures handle the next requests instead of the routes, as FailNext and DropNext asked.
	failures []http.HandlerFunc
	// requests are the requests the fake received, the first first.
	requests []Request
}

// New starts an empty fake Bitbucket that t stops when the test ends; SeedWorkspace and
// SeedProject fill it.
func New(t testing.TB) *Server {
	t.Helper()

	server := &Server{
		workspaces:         map[string]models.Workspace{},
		projects:           map[models.UUID]map[string]*storedProject{},
		repositories:       map[models.UUID]map[string]*storedRepository{},
		workspaceVariables: map[models.UUID]*variables{},
		hooks:              map[models.UUID]*[]storedWebhook{},
		runners:            map[models.UUID][]models.PipelineRunner{},
		members:            map[models.UUID][]models.Account{},
		groups:             map[models.UUID][]models.Group{},
		groupStates:        map[models.UUID]map[string]*groupState{},
		readOnlyGroups:     map[models.UUID]bool{},
		tokens:             map[string]bool{},
	}

	routes := http.NewServeMux()
	for pattern, handler := range server.routes() {
		routes.HandleFunc(pattern, handler)
	}
	routes.HandleFunc("/", handleNoRoute)

	server.Server = httptest.NewServer(server.intercept(routes))
	// Go sends a GET again by itself when a connection it used before breaks, which would hide one of
	// DropNext's drops, so each request gets a connection of its own.
	server.Config.SetKeepAlivesEnabled(false)
	t.Cleanup(server.Close)

	return server
}

// routes returns every route the fake serves, by its pattern. TestAnswers sends each one a request,
// so no route escapes the check TestAnswers' doc describes.
func (s *Server) routes() map[string]http.HandlerFunc {
	// The path patterns several routes share.
	const (
		repository          = repositoryPattern
		environment         = repository + "/environments/{environment_uuid}"
		workspaceVariables  = "/2.0/workspaces/{workspace}/pipelines-config/variables"
		repositoryVariables = repository + "/pipelines_config/variables"
		deploymentVariables = repository + "/deployments_config/environments/{environment_uuid}/variables"
		variable            = "/{variable_uuid}"
	)

	repositoryRoute := func(handle func(http.ResponseWriter, *http.Request, *storedRepository)) http.HandlerFunc {
		return s.repositoryRoute(repositoryNotFoundSample, handle)
	}
	variablesRoute := func(handle func(http.ResponseWriter, *http.Request, *storedRepository)) http.HandlerFunc {
		return s.repositoryRoute(repositoryVariablesNotFoundSample, handle)
	}

	routes := map[string]http.HandlerFunc{
		fmt.Sprintf("POST %s", TokenPath):          s.handleToken,
		"GET /2.0/workspaces/{workspace}":          s.workspaceRoute(handleGetWorkspace),
		"GET /2.0/workspaces/{workspace}/members":  s.workspaceRoute(s.handleListMembers),
		"GET " + workspaceVariables:                s.workspaceRoute(s.handleWorkspaceVariables),
		"POST " + workspaceVariables:               s.workspaceRoute(s.handleWorkspaceVariables),
		"GET " + workspaceVariables + variable:     s.workspaceRoute(s.handleWorkspaceVariable),
		"PUT " + workspaceVariables + variable:     s.workspaceRoute(s.handleWorkspaceVariable),
		"DELETE " + workspaceVariables + variable:  s.workspaceRoute(s.handleWorkspaceVariable),
		"POST " + repository:                       s.workspaceRoute(s.handleCreateRepository),
		"GET " + repository:                        repositoryRoute(s.handleGetRepository),
		"PUT " + repository:                        s.workspaceRoute(s.handleUpdateRepository),
		"DELETE " + repository:                     repositoryRoute(s.handleDeleteRepository),
		"POST " + repository + "/forks":            repositoryRoute(s.handleForkRepository),
		"GET " + repository + "/pipelines_config":  repositoryRoute(s.handlePipelinesConfig),
		"PUT " + repository + "/pipelines_config":  repositoryRoute(s.handlePipelinesConfig),
		"GET " + repository + "/override-settings": repositoryRoute(s.handleOverrideSettings),
		"PUT " + repository + "/override-settings": repositoryRoute(s.handleOverrideSettings),
		"GET " + repository + "/environments":      repositoryRoute(s.handleListEnvironments),
		"POST " + repository + "/environments":     repositoryRoute(s.handleCreateEnvironment),
		"GET " + environment:                       repositoryRoute(s.handleEnvironment),
		"DELETE " + environment:                    repositoryRoute(s.handleEnvironment),
		"POST " + environment + "/changes":         repositoryRoute(s.handleChangeEnvironment),
		"GET " + repositoryVariables:               variablesRoute(s.handleRepositoryVariables),
		"POST " + repositoryVariables:              variablesRoute(s.handleRepositoryVariables),
		"GET " + repositoryVariables + variable:    variablesRoute(s.handleRepositoryVariable),
		"PUT " + repositoryVariables + variable:    variablesRoute(s.handleRepositoryVariable),
		"DELETE " + repositoryVariables + variable: variablesRoute(s.handleRepositoryVariable),
		"GET " + deploymentVariables:               variablesRoute(s.handleDeploymentVariables),
		"POST " + deploymentVariables:              variablesRoute(s.handleDeploymentVariables),
		"GET " + deploymentVariables + variable:    variablesRoute(s.handleDeploymentVariable),
		"PUT " + deploymentVariables + variable:    variablesRoute(s.handleDeploymentVariable),
		"DELETE " + deploymentVariables + variable: variablesRoute(s.handleDeploymentVariable),
	}
	for _, group := range s.routeGroups() {
		maps.Copy(routes, group)
	}

	return routes
}

// routeGroups returns the routes the fake serves besides the ones routes lists, a map per group.
func (s *Server) routeGroups() []map[string]http.HandlerFunc {
	return []map[string]http.HandlerFunc{
		s.projectRoutes(),
		s.sourceRoutes(),
		s.settingRoutes(),
		s.webhookRoutes(),
		s.runnerRoutes(),
		s.permissionRoutes(),
		s.sshKeyRoutes(),
		s.userRoutes(),
		s.oidcRoutes(),
		s.groupV1Routes(),
	}
}

// projectRoutes returns the routes of a workspace's projects and of their branching models and default
// reviewers.
func (s *Server) projectRoutes() map[string]http.HandlerFunc {
	const (
		projects  = "/2.0/workspaces/{workspace}/projects"
		project   = projects + "/{project_key}"
		model     = project + "/branching-model/settings"
		reviewers = project + "/default-reviewers"
		reviewer  = reviewers + "/{selected_user}"
	)

	return map[string]http.HandlerFunc{
		"GET " + projects:    s.workspaceRoute(s.handleListProjects),
		"POST " + projects:   s.workspaceRoute(s.handleCreateProject),
		"GET " + project:     s.workspaceRoute(s.handleGetProject),
		"PUT " + project:     s.workspaceRoute(s.handleUpdateProject),
		"DELETE " + project:  s.workspaceRoute(s.handleDeleteProject),
		"GET " + model:       s.workspaceRoute(s.handleProjectBranchingModel),
		"PUT " + model:       s.workspaceRoute(s.handleProjectBranchingModel),
		"GET " + reviewers:   s.workspaceRoute(s.handleListProjectDefaultReviewers),
		"GET " + reviewer:    s.workspaceRoute(s.handleProjectDefaultReviewer),
		"PUT " + reviewer:    s.workspaceRoute(s.handleProjectDefaultReviewer),
		"DELETE " + reviewer: s.workspaceRoute(s.handleProjectDefaultReviewer),
	}
}

// sshKeyRoutes returns the routes of the SSH keys of the account the fake's credentials belong to.
func (s *Server) sshKeyRoutes() map[string]http.HandlerFunc {
	const (
		sshKeys = "/2.0/users/{selected_user}/ssh-keys"
		sshKey  = sshKeys + "/{key_id}"
	)

	return map[string]http.HandlerFunc{
		"GET " + sshKeys:   s.sshKeysRoute(s.handleListSSHKeys),
		"POST " + sshKeys:  s.sshKeysRoute(s.handleCreateSSHKey),
		"GET " + sshKey:    s.sshKeysRoute(s.handleSSHKey),
		"PUT " + sshKey:    s.sshKeysRoute(s.handleSSHKey),
		"DELETE " + sshKey: s.sshKeysRoute(s.handleSSHKey),
	}
}

// repositoryPattern is the path pattern of a repository, which its routes start with.
const repositoryPattern = "/2.0/repositories/{workspace}/{repo_slug}"

// sourceRoutes returns the routes of a repository's commits, files, branches, branching model and
// branch restrictions.
func (s *Server) sourceRoutes() map[string]http.HandlerFunc {
	const (
		branches       = repositoryPattern + "/refs/branches"
		branchingModel = repositoryPattern + "/branching-model/settings"
		restrictions   = repositoryPattern + "/branch-restrictions"
	)

	route := func(handle func(http.ResponseWriter, *http.Request, *storedRepository)) http.HandlerFunc {
		return s.repositoryRoute(repositoryNotFoundSample, handle)
	}

	return map[string]http.HandlerFunc{
		"POST " + repositoryPattern + "/src":                   route(s.handleCommitFiles),
		"GET " + repositoryPattern + "/src/{commit}/{path...}": route(s.handleGetFile),
		"GET " + repositoryPattern + "/commits/{revision}":     route(s.handleListCommits),
		"POST " + branches:                  route(s.handleCreateBranch),
		"GET " + branches + "/{name...}":    route(s.handleGetBranch),
		"DELETE " + branches + "/{name...}": route(s.handleDeleteBranch),
		"GET " + branchingModel:             route(s.handleBranchingModel),
		"PUT " + branchingModel:             route(s.handleBranchingModel),
		"GET " + restrictions:               route(s.handleListBranchRestrictions),
		"POST " + restrictions:              route(s.handleCreateBranchRestriction),
		"GET " + restrictions + "/{id}":     route(s.handleBranchRestriction),
		"PUT " + restrictions + "/{id}":     route(s.handleBranchRestriction),
		"DELETE " + restrictions + "/{id}":  route(s.handleBranchRestriction),
	}
}

// settingRoutes returns the routes of what a repository's settings hold besides its variables,
// environments and webhooks: its deploy keys, default reviewers, pipeline schedules and pipeline SSH key
// pair.
func (s *Server) settingRoutes() map[string]http.HandlerFunc {
	const (
		deployKeys = repositoryPattern + "/deploy-keys"
		reviewers  = repositoryPattern + "/default-reviewers"
		reviewer   = reviewers + "/{target_username}"
		schedules  = repositoryPattern + "/pipelines_config/schedules"
		keyPair    = repositoryPattern + "/pipelines_config/ssh/key_pair"
		knownHosts = repositoryPattern + "/pipelines_config/ssh/known_hosts"
		knownHost  = knownHosts + "/{known_host_uuid}"
	)

	route := func(handle func(http.ResponseWriter, *http.Request, *storedRepository)) http.HandlerFunc {
		return s.repositoryRoute(repositoryNotFoundSample, handle)
	}

	return map[string]http.HandlerFunc{
		"GET " + deployKeys:                        route(s.handleListDeployKeys),
		"POST " + deployKeys:                       route(s.handleCreateDeployKey),
		"GET " + deployKeys + "/{key_id}":          route(s.handleGetDeployKey),
		"DELETE " + deployKeys + "/{key_id}":       route(s.handleDeleteDeployKey),
		"GET " + reviewers:                         route(s.handleListDefaultReviewers),
		"GET " + reviewer:                          route(s.handleDefaultReviewer),
		"PUT " + reviewer:                          route(s.handleDefaultReviewer),
		"DELETE " + reviewer:                       route(s.handleDefaultReviewer),
		"GET " + schedules:                         route(s.handleListSchedules),
		"POST " + schedules:                        route(s.handleCreateSchedule),
		"GET " + schedules + "/{schedule_uuid}":    route(s.handleGetSchedule),
		"PUT " + schedules + "/{schedule_uuid}":    route(s.handleUpdateSchedule),
		"DELETE " + schedules + "/{schedule_uuid}": route(s.handleDeleteSchedule),
		"GET " + keyPair:                           route(s.handleGetSSHKeyPair),
		"PUT " + keyPair:                           route(s.handlePutSSHKeyPair),
		"DELETE " + keyPair:                        route(s.handleDeleteSSHKeyPair),
		"GET " + knownHosts:                        route(s.handleListKnownHosts),
		"POST " + knownHosts:                       route(s.handleCreateKnownHost),
		"GET " + knownHost:                         route(s.handleKnownHost),
		"PUT " + knownHost:                         route(s.handleKnownHost),
		"DELETE " + knownHost:                      route(s.handleKnownHost),
	}
}

// webhookRoutes returns the routes of the workspaces' and the repositories' webhooks, and of the events
// Bitbucket lists for them.
func (s *Server) webhookRoutes() map[string]http.HandlerFunc {
	const (
		workspaceHooks  = "/2.0/workspaces/{workspace}/hooks"
		repositoryHooks = repositoryPattern + "/hooks"
		hook            = "/{uid}"
	)

	return map[string]http.HandlerFunc{
		"GET " + workspaceHooks:               s.workspaceWebhooksRoute(handleListWebhooks),
		"POST " + workspaceHooks:              s.workspaceWebhooksRoute(handleCreateWebhook),
		"GET " + workspaceHooks + hook:        s.workspaceWebhooksRoute(handleGetWebhook),
		"PUT " + workspaceHooks + hook:        s.workspaceWebhooksRoute(handleUpdateWebhook),
		"DELETE " + workspaceHooks + hook:     s.workspaceWebhooksRoute(handleDeleteWebhook),
		"GET " + repositoryHooks:              s.repositoryWebhooksRoute(handleListWebhooks),
		"POST " + repositoryHooks:             s.repositoryWebhooksRoute(handleCreateWebhook),
		"GET " + repositoryHooks + hook:       s.repositoryWebhooksRoute(handleGetWebhook),
		"PUT " + repositoryHooks + hook:       s.repositoryWebhooksRoute(handleUpdateWebhook),
		"DELETE " + repositoryHooks + hook:    s.repositoryWebhooksRoute(handleDeleteWebhook),
		"GET /2.0/hook_events/{subject_type}": handleListWebhookEvents,
	}
}

// FailNext answers the next requests with status, as many as times, before it checks their
// credential, for testing retries: FailNext(503, 2) fails the next two requests with a 503.
func (s *Server) FailNext(status, times int) {
	s.failNext(times, func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, status, "induced failure")
	})
}

// DropNext breaks the connection of the next requests, as many as times, without an answer: their
// client reads "connection reset by peer".
func (s *Server) DropNext(times int) {
	s.failNext(times, breakConnection)
}

// failNext lets failure handle the next requests, as many as times.
func (s *Server) failNext(times int, failure http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.failures = append(s.failures, slices.Repeat([]http.HandlerFunc{failure}, times)...)
}

// Requests returns every request the fake received, in the order they came.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.requests)
}

// intercept records every request, gives the failures FailNext and DropNext asked for and refuses a
// credential the fake does not take, before the routes see the request.
func (s *Server) intercept(routes *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		credential := credentialOf(r)
		_, route := routes.Handler(r)
		s.record(r, credential, route)

		if failure := s.nextFailure(); failure != nil {
			failure(w, r)
			return
		}

		// The token address checks the consumer itself.
		if r.URL.Path != TokenPath && credential != CredentialNone && !s.accepts(r) {
			writeError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		routes.ServeHTTP(w, r)
	})
}

// breakConnection ends the request's connection without an answer. Closed with a linger of 0 it is
// reset, as a broken connection is, where a plain close would end it in order.
func breakConnection(w http.ResponseWriter, _ *http.Request) {
	connection, _, _ := w.(http.Hijacker).Hijack()
	_ = connection.(*net.TCPConn).SetLinger(0)
	_ = connection.Close()
}

// record keeps a request for Requests.
func (s *Server) record(r *http.Request, credential, route string) {
	// The route reads the body again after it.
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	if len(body) == 0 {
		body = nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests = append(s.requests, Request{
		Method:     r.Method,
		Path:       r.URL.EscapedPath(),
		Query:      r.URL.Query(),
		Credential: credential,
		Route:      route,
		Body:       body,
	})
}

// nextFailure takes the next failure FailNext or DropNext asked for, in the order they were asked, or
// returns nil when none is left.
func (s *Server) nextFailure() http.HandlerFunc {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.failures) == 0 {
		return nil
	}

	failure := s.failures[0]
	s.failures = s.failures[1:]

	return failure
}

// accepts reports whether a request's credential is the fake's API token or a token it issued.
func (s *Server) accepts(r *http.Request) bool {
	if email, token, ok := r.BasicAuth(); ok {
		return email == Email && token == APIToken
	}

	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.tokens[token]
}

// credentialOf returns the kind of credential a request carries, one of the Credential constants.
func credentialOf(r *http.Request) string {
	authorization := r.Header.Get("Authorization")
	switch {
	case authorization == "":
		return CredentialNone
	case strings.HasPrefix(authorization, "Bearer "):
		return CredentialBearer
	default:
		return CredentialBasic
	}
}

// visible reports whether a request may see an object: without a credential, Bitbucket shows
// only what is public.
func visible(r *http.Request, isPrivate bool) bool {
	return !isPrivate || credentialOf(r) != CredentialNone
}

// handleNoRoute answers a path the fake has no route for with 501, so a call to a wrong address
// fails instead of looking like a 404.
func handleNoRoute(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, fmt.Sprintf("fakebitbucket has no route for %s %s", r.Method, r.URL.EscapedPath()))
}

// handleNoRecordedAnswer answers 501 for a request on a route the fake has, but in a case it has no
// recorded answer for, which the message names.
func handleNoRecordedAnswer(w http.ResponseWriter, r *http.Request, request string) {
	writeError(w, http.StatusNotImplemented, fmt.Sprintf("fakebitbucket has no recorded answer for %s %s: %s", r.Method, r.URL.EscapedPath(), request))
}
