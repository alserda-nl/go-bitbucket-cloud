package client

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// New's defaults.
const (
	defaultEndpoint      = "https://api.bitbucket.org"
	defaultOAuthTokenURL = "https://bitbucket.org/site/oauth2/access_token" //nolint:gosec // an address, not a credential
	defaultMaxRetries    = 3
	defaultRetryWait     = 200 * time.Millisecond
	// defaultRateLimitTimeout is a chosen number, not one of Bitbucket's.
	defaultRateLimitTimeout = 5 * time.Minute
	// defaultRateLimit stays under Bitbucket's limit on bursts, which Atlassian does not document:
	// about 600 requests a minute.
	defaultRateLimit = 8
	// headerTimeout is how long one attempt waits for the answer's headers: a chosen number, not a
	// measured one. A whole request has no limit, since a step log can be large; the caller's context
	// sets the deadline.
	headerTimeout = 60 * time.Second
	// pingWait is how long an HTTP/2 connection may bring nothing before a ping checks it, and how long
	// that ping may go without an answer before the connection is closed and the next attempt uses another.
	pingWait = 15 * time.Second
)

// Client calls Bitbucket Cloud's REST API, with its calls grouped per area as Atlassian's API
// reference groups them: c.Projects.Get, c.Workspaces.ListProjects. A Client is safe for
// concurrent use, and all its calls share its rate limit.
type Client struct {
	// BranchRestrictions holds the calls of the Branch restrictions group.
	BranchRestrictions *BranchRestrictionsArea
	// BranchingModel holds the calls of the Branching model group.
	BranchingModel *BranchingModelArea
	// Commits holds the calls of the Commits group.
	Commits *CommitsArea
	// Deployments holds the calls of the Deployments group.
	Deployments *DeploymentsArea
	// Groups holds the calls of Bitbucket's 1.0 group API: a workspace's groups and their members.
	Groups *GroupsArea
	// Pipelines holds the calls of the Pipelines group.
	Pipelines *PipelinesArea
	// Projects holds the calls of the Projects group.
	Projects *ProjectsArea
	// PullRequests holds the calls of the Pullrequests group: a repository's default reviewers.
	PullRequests *PullRequestsArea
	// Refs holds the calls of the Refs group: a repository's branches.
	Refs *RefsArea
	// Repositories holds the calls of the Repositories group.
	Repositories *RepositoriesArea
	// Source holds the calls of the Source group: commits of files and file reads.
	Source *SourceArea
	// SSH holds the calls of the SSH group: an account's SSH keys.
	SSH *SSHArea
	// Users holds the calls of the Users group: the credential's own account and a user's lookup.
	Users *UsersArea
	// Webhooks holds the calls of the Webhooks group.
	Webhooks *WebhooksArea
	// Workspaces holds the calls of the Workspaces group.
	Workspaces *WorkspacesArea

	// httpClient sends every request through the login, the retries and the log.
	httpClient *http.Client
	// endpoint is the API's address, without a trailing slash.
	endpoint *url.URL
}

// Option changes how New makes a Client.
type Option func(*config)

// config is what the options set.
type config struct {
	// endpoint is the API's address, set by WithEndpoint.
	endpoint string
	// oauthTokenURL is where an OAuth consumer asks for its access token, set by WithOAuthTokenURL.
	oauthTokenURL string
	// httpClient is the client whose transport the Client wraps, set by WithHTTPClient.
	httpClient *http.Client
	// maxRetries is how often a call is tried again after a 5xx or no answer, set by WithMaxRetries.
	maxRetries int
	// retryWait is the wait after the first 5xx or missing answer, set by WithRetryWait.
	retryWait time.Duration
	// rateLimit is how many requests go a second at most, set by WithRateLimit; 0 is no limit.
	rateLimit int
	// rateLimitTimeout is how long refused requests are tried again, set by WithRateLimitTimeout.
	rateLimitTimeout time.Duration
	// logger gets one line per attempt and per wait after a 429, set by WithLogger; nil logs nothing.
	logger *slog.Logger
}

// check refuses the settings New cannot use, but for the addresses, which New reads itself.
func (c *config) check() error {
	if c.httpClient == nil {
		return fmt.Errorf("%w: the HTTP client cannot be nil", ErrInvalidConfig)
	}
	if c.maxRetries < 0 || c.retryWait < 0 {
		return fmt.Errorf("%w: retries %d and retry wait %s cannot be negative", ErrInvalidConfig, c.maxRetries, c.retryWait)
	}
	if c.rateLimit < 0 {
		return fmt.Errorf("%w: a rate limit of %d requests a second cannot be negative", ErrInvalidConfig, c.rateLimit)
	}
	if c.rateLimitTimeout < 0 {
		return fmt.Errorf("%w: a rate limit timeout of %s cannot be negative", ErrInvalidConfig, c.rateLimitTimeout)
	}

	return nil
}

// WithEndpoint sets the API's address, without "/2.0": https://api.bitbucket.org by default. Tests
// point it at the fake: WithEndpoint(fake.URL).
func WithEndpoint(endpoint string) Option {
	return func(c *config) { c.endpoint = endpoint }
}

// WithOAuthTokenURL sets where an OAuth consumer asks for its access token,
// https://bitbucket.org/site/oauth2/access_token by default; tests point it at the fake.
func WithOAuthTokenURL(tokenURL string) Option {
	return func(c *config) { c.oauthTokenURL = tokenURL }
}

// WithHTTPClient makes the Client send through a copy of httpClient, which stays as it is, every
// attempt through its transport, if it has one, and every redirect New does not refuse through
// its CheckRedirect. That transport keeps its own settings, without the 60 seconds an attempt otherwise
// gets to receive the answer's headers or the ping that finds out a dead connection. A Timeout of
// httpClient covers a call's attempts and the waits between them, which after a 429 can take minutes.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *config) { c.httpClient = httpClient }
}

// WithMaxRetries sets how often a call is tried again after a 500, 502, 503 or 504, or a GET after no
// answer, 3 by default. A POST is not, as a 5xx can come after Bitbucket did the work. 0 is for never,
// after a 429 too.
func WithMaxRetries(maxRetries int) Option {
	return func(c *config) { c.maxRetries = maxRetries }
}

// WithRetryWait sets the wait after a call's first 5xx or missing answer, 200 milliseconds by default,
// unless Retry-After says otherwise: up to a minute, as a longer one returns the answer at once.
// It doubles per retry up to 5 seconds, give or take 20 percent, so the defaults wait about 200,
// 400 and 800 milliseconds; 0 tries again at once.
func WithRetryWait(wait time.Duration) Option {
	return func(c *config) { c.retryWait = wait }
}

// WithRateLimit sets how many requests the Client sends a second at most, evenly spaced, 8 by default
// and 0 for no limit. The limit is the Client's own: two with the same credential send twice as many.
func WithRateLimit(perSecond int) Option {
	return func(c *config) { c.rateLimit = perSecond }
}

// WithRateLimitTimeout sets how long the Client waits in all while Bitbucket answers nothing but 429,
// 5 minutes by default, before it returns the 429. 0 returns the first one at once, and a Retry-After
// that asks for more than is left returns its 429 at once too.
func WithRateLimitTimeout(timeout time.Duration) Option {
	return func(c *config) { c.rateLimitTimeout = timeout }
}

// WithLogger turns logging on, off by default: one line per attempt, the token requests included,
// at Warn for no answer, a 429 or a 5xx other than 501 and at Debug for any other, and one at Warn
// per wait after a 429. A line never holds the query, a header or a body, and its duration includes
// reading the answer:
//
//	level=DEBUG msg="bitbucket request" method=GET path=/2.0/workspaces/acme attempt=1 duration=84ms status=200
//	level=WARN msg="bitbucket answered 429, waiting" method=GET path=/2.0/workspaces/acme limit=burst refused=1 wait=1.1s
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) { c.logger = logger }
}

// New makes a Client that logs in with credential, or sends none when it is nil. A credential
// with an empty part or a nil pointer, or an option New cannot use, fails with ErrInvalidConfig,
// such as an http endpoint on another machine, which would send the credential unencrypted. The
// Client refuses a redirect that would send a request's body to another scheme or host.
func New(credential Credential, opts ...Option) (*Client, error) {
	cfg := config{
		endpoint:         defaultEndpoint,
		oauthTokenURL:    defaultOAuthTokenURL,
		httpClient:       &http.Client{},
		maxRetries:       defaultMaxRetries,
		retryWait:        defaultRetryWait,
		rateLimit:        defaultRateLimit,
		rateLimitTimeout: defaultRateLimitTimeout,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	endpoint, err := parseAddress("endpoint", strings.TrimSuffix(cfg.endpoint, "/"))
	if err != nil {
		return nil, err
	}
	if _, err := parseAddress("OAuth token address", cfg.oauthTokenURL); err != nil {
		return nil, err
	}
	if err := cfg.check(); err != nil {
		return nil, err
	}
	if credential != nil {
		if nilPointer(credential) {
			return nil, fmt.Errorf("%w: the credential is a nil %T", ErrInvalidConfig, credential)
		}
		if err := credential.check(); err != nil {
			return nil, err
		}
	}

	httpClient := *cfg.httpClient
	httpClient.Transport = transports(credential, cfg, endpoint)
	httpClient.CheckRedirect = redirectCheck(endpoint, cfg.httpClient.CheckRedirect)

	client := &Client{
		httpClient: &httpClient,
		endpoint:   endpoint,
	}
	client.BranchRestrictions = &BranchRestrictionsArea{client: client}
	client.BranchingModel = &BranchingModelArea{client: client}
	client.Commits = &CommitsArea{client: client}
	client.Deployments = &DeploymentsArea{client: client}
	client.Groups = &GroupsArea{client: client}
	client.Pipelines = &PipelinesArea{client: client}
	client.Projects = &ProjectsArea{client: client}
	client.PullRequests = &PullRequestsArea{client: client}
	client.Refs = &RefsArea{client: client}
	client.Repositories = &RepositoriesArea{client: client}
	client.Source = &SourceArea{client: client}
	client.SSH = &SSHArea{client: client}
	client.Users = &UsersArea{client: client}
	client.Webhooks = &WebhooksArea{client: client}
	client.Workspaces = &WorkspacesArea{client: client}

	return client, nil
}

// transports builds the chain every request goes through: the login, the retries, the log, the reading
// of its answer, then the transport that sends it. The login comes first, so no turn is spent waiting
// for an access token, and a request sent again after a 401 takes a turn and a log line of its own.
func transports(credential Credential, cfg config, endpoint *url.URL) http.RoundTripper {
	base := cfg.httpClient.Transport
	if base == nil {
		base = defaultTransport()
	}

	var logged http.RoundTripper = &readingTransport{next: base}
	if cfg.logger != nil {
		logged = &loggingTransport{
			next:   logged,
			logger: cfg.logger,
		}
	}

	retries := newRetryTransport(logged, cfg.rateLimit, cfg)
	if credential == nil {
		return retries
	}

	// The token request goes to another host, so it has turns of its own. A second client credentials
	// grant only issues another token, so it is tried again as a GET is, though it is a POST.
	tokenRetries := newRetryTransport(logged, 0, cfg)
	tokenRetries.repeatable = true

	return credential.newLogin(loginSettings{
		next:           retries,
		endpoint:       endpoint,
		tokenURL:       cfg.oauthTokenURL,
		tokenTransport: tokenRetries,
	})
}

// maxRedirects is how many redirects a request follows when the caller's http.Client has no
// CheckRedirect of its own, the same as Go's default.
const maxRedirects = 10

// redirectCheck returns the Client's CheckRedirect: it refuses a redirect that would send a
// request's body, as a 307 or 308 does, to another scheme or host than endpoint's, and leaves any
// other to callerCheck, or to Go's default of maxRedirects when that is nil.
func redirectCheck(endpoint *url.URL, callerCheck func(*http.Request, []*http.Request) error) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if req.Body != nil && req.Body != http.NoBody && !onEndpoint(req.URL, endpoint) {
			return fmt.Errorf("a %d would send the request's body to %s://%s, off the client's endpoint", req.Response.StatusCode, req.URL.Scheme, req.URL.Host)
		}
		if callerCheck != nil {
			return callerCheck(req, via)
		}
		if len(via) >= maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}

		return nil
	}
}

// newRetryTransport returns the retries around next, with turns of their own at perSecond requests a
// second and what cfg sets.
func newRetryTransport(next http.RoundTripper, perSecond int, cfg config) *retryTransport {
	return &retryTransport{
		next:             next,
		turns:            newTurns(perSecond),
		maxRetries:       cfg.maxRetries,
		firstWait:        cfg.retryWait,
		rateLimitTimeout: cfg.rateLimitTimeout,
		logger:           cfg.logger,
		randFloat:        rand.Float64,
	}
}

// defaultTransport returns a copy of http.DefaultTransport whose attempts wait at most
// headerTimeout for the answer's headers and whose silent connections are checked after pingWait, or
// http.DefaultTransport itself when a program replaced it with a transport of another kind.
func defaultTransport() http.RoundTripper {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}

	transport = transport.Clone()
	transport.ResponseHeaderTimeout = headerTimeout
	if transport.HTTP2 == nil {
		transport.HTTP2 = &http.HTTP2Config{}
	}
	transport.HTTP2.SendPingTimeout = pingWait
	transport.HTTP2.PingTimeout = pingWait

	return transport
}

// parseAddress returns address parsed when it is https, or http to this machine, without a user
// or a query, and fails with ErrInvalidConfig otherwise: http elsewhere would carry the credential
// unencrypted, and a user and password would show in every error that names the address. A
// refusal names the address by its scheme, host and path only, or not at all when it does not
// parse.
func parseAddress(name, address string) (*url.URL, error) {
	parsed, err := url.Parse(address)
	if err != nil {
		// url.Parse's own error can quote a piece of a password, which it takes for a port.
		return nil, fmt.Errorf("%w: the %s is not an address", ErrInvalidConfig, name)
	}

	shown := schemeHostAndPath(parsed)
	if parsed.User != nil {
		return nil, fmt.Errorf("%w: the %s %q holds a user or password; give the credential to New instead", ErrInvalidConfig, name, shown)
	}
	if (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.RawQuery != "" {
		return nil, fmt.Errorf("%w: the %s %q is not an http or https address without a query", ErrInvalidConfig, name, shown)
	}
	if parsed.Scheme == "http" && !isLoopback(parsed.Hostname()) {
		return nil, fmt.Errorf("%w: the %s %q would send the credential unencrypted; http is for this machine only", ErrInvalidConfig, name, shown)
	}

	return parsed, nil
}

// schemeHostAndPath returns address without a user, a password, a query or a fragment:
// https://user:secret@example.com/a?token=x gives https://example.com/a.
func schemeHostAndPath(address *url.URL) string {
	shown := url.URL{
		Scheme:  address.Scheme,
		Host:    address.Host,
		Path:    address.Path,
		RawPath: address.RawPath,
	}

	return shown.String()
}

// isLoopback reports whether host is this machine: localhost or a loopback address.
func isLoopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}
