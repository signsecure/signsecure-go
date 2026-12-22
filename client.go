// Package signsecure is the official Go client SDK for the SignSecure
// e-signature REST API (https://api.signpad.signsecure.in/api/v1).
//
// It provides a fully typed, dependency-free (standard library only) client for
// signing envelopes, recipients, form fields, templates, reusable workflows
// and credits.
//
// # Getting started
//
//	client, err := signsecure.NewClient("")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	credits, err := client.Credits.GetBalance(context.Background())
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(credits.Context, credits.Balance)
//
// An empty key reads SIGNSECURE_API_KEY from the server environment.
//
// # Configuration
//
// The client is configured with functional options:
//
//	client, err := signsecure.NewClient(apiKey,
//	    signsecure.WithBaseURL("http://localhost:3000/api/v1"),
//	    signsecure.WithTimeout(15*time.Second),
//	    signsecure.WithMaxRetries(3),
//	)
//
// # Errors, retries, and pagination
//
// Every error the SDK returns satisfies signsecure.Error and is discoverable via
// errors.As (see the error types in this package). The transport automatically
// retries GET requests on HTTP 429, 5xx, network and timeout errors
// with exponential backoff and jitter,
// honoring Retry-After. Paginated list methods return a *Page[T] and expose a
// *Pager[T] auto-pager.
package signsecure

import (
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	// net/http canonicalizes all keys in the default headers map.
	workspaceHeader = "X-Signsecure-Workspace-Id"
	// DefaultBaseURL is the production base URL, including the /api/v1 prefix.
	DefaultBaseURL = "https://api.signpad.signsecure.in/api/v1"
	// LocalBaseURL is the local development base URL.
	LocalBaseURL = "http://localhost:3000/api/v1"
	// DefaultTimeout is the default per-request timeout.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the default maximum number of retries (up to 3 total attempts).
	DefaultMaxRetries = 2
	// apiKeyEnvVar is the environment variable consulted when no key is passed.
	apiKeyEnvVar = "SIGNSECURE_API_KEY"
	// apiKeyPrefix is the expected prefix of a SignSecure API key.
	apiKeyPrefix = "signsecure_"
)

// config holds the resolved client configuration. It is populated from the
// constructor arguments and functional options, and is immutable after NewClient
// returns. It is unexported; callers configure it exclusively via Option values.
type config struct {
	apiKey         string
	baseURL        string
	timeout        Duration
	maxRetries     int
	userAgent      string
	defaultHeaders map[string]string
	httpClient     *http.Client
}

// Option configures a Client at construction time. Options are applied in order;
// later options override earlier ones. Use the With* constructors to build them.
type Option func(*config)

// WithBaseURL overrides the API base URL (default DefaultBaseURL). The URL must
// include the /api/v1 prefix. A trailing slash is trimmed before joining paths.
func WithBaseURL(baseURL string) Option {
	return func(c *config) { c.baseURL = baseURL }
}

// WithWorkspaceID selects a workspace ID, slug:<slug>, or personal for
// authenticated API requests. Omit to use the API key's default scope.
func WithWorkspaceID(workspaceID string) Option {
	return WithDefaultHeader(workspaceHeader, workspaceID)
}

// WithTimeout sets the per-request timeout applied to each individual HTTP
// attempt (not the whole retry sequence). The default is DefaultTimeout.
func WithTimeout(timeout Duration) Option {
	return func(c *config) { c.timeout = timeout }
}

// WithMaxRetries sets the maximum retries for transient GET failures. The
// default is DefaultMaxRetries. A value of 0 disables retries.
func WithMaxRetries(maxRetries int) Option {
	return func(c *config) { c.maxRetries = maxRetries }
}

// WithHTTPClient injects a custom *http.Client (for custom transports, proxies,
// or testing). The SDK applies its per-request timeout via context regardless of
// any timeout set on the injected client, so leave the client's own Timeout at
// zero unless you intend an additional ceiling.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) { c.httpClient = hc }
}

// WithUserAgent replaces the default User-Agent ("signsecure-go/<VERSION>").
// Prefer WithUserAgentSuffix to append your app's identifier while keeping the
// SDK token.
func WithUserAgent(userAgent string) Option {
	return func(c *config) { c.userAgent = userAgent }
}

// WithUserAgentSuffix appends a space-separated suffix to the default User-Agent,
// keeping the base "signsecure-go/<VERSION>" token, e.g.
// "signsecure-go/1.0.0 my-app/2.1".
func WithUserAgentSuffix(suffix string) Option {
	return func(c *config) {
		suffix = strings.TrimSpace(suffix)
		if suffix != "" {
			c.userAgent = defaultUserAgent + " " + suffix
		}
	}
}

// WithDefaultHeader adds a header sent on every request. It cannot override the
// SDK-controlled headers (Authorization, User-Agent, Accept, Content-Type);
// those always take precedence.
func WithDefaultHeader(key, value string) Option {
	return func(c *config) {
		if c.defaultHeaders == nil {
			c.defaultHeaders = make(map[string]string)
		}
		c.defaultHeaders[http.CanonicalHeaderKey(key)] = value
	}
}

// WithDefaultHeaders adds multiple default headers at once (see WithDefaultHeader).
func WithDefaultHeaders(headers map[string]string) Option {
	return func(c *config) {
		if c.defaultHeaders == nil {
			c.defaultHeaders = make(map[string]string)
		}
		for k, v := range headers {
			c.defaultHeaders[http.CanonicalHeaderKey(k)] = v
		}
	}
}

// Client is the top-level SignSecure API client. Construct it with NewClient.
// It is safe for concurrent use by multiple goroutines.
//
// The API surface is organized into resource accessors, each a pointer field
// on the client:
//
//	client.Health      // GET /health, GET /
//	client.Envelopes   // create/list/get/update/delete/upload/send/status/cancel envelopes
//	client.Recipients  // add/list/remove recipients, send reminders
//	client.FormFields  // save/list/delete form fields, read filled values
//	client.Templates   // create/list/get/update/delete templates, create envelopes from them
//	client.Credits     // balance, transactions, usage
//	client.Workflows   // reusable workflow definitions and launches
type Client struct {
	cfg       *config
	transport *transport

	// Health accesses the health-check and API-info endpoints.
	Health *HealthClient
	// Envelopes accesses the envelope lifecycle operations.
	Envelopes *EnvelopesClient
	// Recipients accesses the recipient operations for an envelope.
	Recipients *RecipientsClient
	// FormFields accesses the form-field operations for an envelope.
	FormFields *FormFieldsClient
	// Templates accesses the reusable-template operations.
	Templates *TemplatesClient
	// Credits accesses the credit balance, transactions, and usage endpoints.
	Credits *CreditsClient
	// Workflows accesses reusable workflow definitions and launches.
	Workflows *WorkflowsClient
}

// NewClient constructs a SignSecure client. The apiKey is required; if it is
// empty, the SIGNSECURE_API_KEY environment variable is used as a fallback. When
// neither is present, NewClient returns a *ConfigError.
//
// Defaults: base URL DefaultBaseURL, timeout DefaultTimeout, maxRetries
// DefaultMaxRetries, User-Agent "signsecure-go/<VERSION>". Override any of these
// with Option values.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	cfg := &config{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		userAgent:  defaultUserAgent,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// Resolve the API key: explicit argument wins, else fall back to the env var.
	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv(apiKeyEnvVar)
	}
	if cfg.apiKey == "" {
		return nil, &ConfigError{Message: "no API key provided: pass one to NewClient or set the " + apiKeyEnvVar + " environment variable"}
	}

	if selector, ok := cfg.defaultHeaders[workspaceHeader]; ok {
		if selector == "" || selector == "slug:" || strings.IndexFunc(selector, func(r rune) bool {
			return r < '!' || r > '~' || r == ','
		}) >= 0 {
			return nil, &ConfigError{Message: "expected a workspace ID, slug:<slug>, or personal"}
		}
	}

	if cfg.baseURL == "" {
		cfg.baseURL = DefaultBaseURL
	}
	if cfg.timeout <= 0 {
		cfg.timeout = DefaultTimeout
	}
	if cfg.maxRetries < 0 {
		cfg.maxRetries = 0
	}
	if cfg.userAgent == "" {
		cfg.userAgent = defaultUserAgent
	}

	c := &Client{cfg: cfg}
	c.transport = newTransport(cfg)

	// Wire the resource accessors. Each holds a back-reference to the client so
	// it can reach the shared transport.
	c.Health = &HealthClient{client: c}
	c.Envelopes = &EnvelopesClient{client: c}
	c.Recipients = &RecipientsClient{client: c}
	c.FormFields = &FormFieldsClient{client: c}
	c.Templates = &TemplatesClient{client: c}
	c.Credits = &CreditsClient{client: c}
	c.Workflows = &WorkflowsClient{client: c}

	return c, nil
}

// BaseURL returns the resolved base URL the client sends requests to.
func (c *Client) BaseURL() string { return c.cfg.baseURL }

// UserAgent returns the User-Agent header the client sends on every request.
func (c *Client) UserAgent() string { return c.cfg.userAgent }
