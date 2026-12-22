package signsecure

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Duration is an alias for time.Duration used throughout the SDK's public API
// for timeouts and retry delays.
type Duration = time.Duration

// transport is the internal HTTP engine shared by every resource client. It
// builds authenticated requests, encodes/decodes JSON, applies the per-request
// timeout, retries retryable failures with exponential backoff + jitter honoring
// Retry-After, and maps error responses into the typed error hierarchy.
//
// Resource method implementations do not touch net/http directly; they
// call transport.do with a small request descriptor and a pointer to decode the
// response into. See the doc comment on do and the package example for the exact
// calling convention.
type transport struct {
	cfg        *config
	httpClient *http.Client
}

// newTransport builds a transport from a resolved config. The per-request
// timeout is applied via context in do, not on the http.Client, so the timeout
// governs each individual attempt rather than the whole retry sequence.
func newTransport(cfg *config) *transport {
	hc := cfg.httpClient
	if hc == nil {
		hc = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	return &transport{cfg: cfg, httpClient: hc}
}

// request describes a single logical API call. Resource methods populate it and
// hand it to do.
type request struct {
	// method is the HTTP method (http.MethodGet, http.MethodPost, ...).
	method string
	// path is the operation path relative to the base URL (e.g. "/envelopes"
	// or "/envelopes/"+id). It must already be percent-encoded where needed.
	path string
	// query holds URL query parameters; nil or empty adds no query string.
	query url.Values
	// body, when non-nil, is JSON-encoded as the request body and sets
	// Content-Type: application/json. Pass nil for bodyless requests.
	body any
	// skipAuth omits the Authorization header (used only by health.Check).
	skipAuth bool
	// raw copies a successful response into a *[]byte instead of JSON decoding.
	raw bool
}

// do executes req end-to-end: it builds and sends the HTTP request (with
// retries), and on a 2xx response decodes the JSON body into out (unless out is
// nil, e.g. for 204 No Content). On any non-2xx response, or on a transport
// failure that survives retries, it returns the appropriate typed error from the
// SDK error hierarchy.
func (t *transport) do(ctx context.Context, req request, out any) error {
	fullURL, err := t.buildURL(req.path, req.query)
	if err != nil {
		return err
	}

	var bodyBytes []byte
	if req.body != nil {
		bodyBytes, err = json.Marshal(req.body)
		if err != nil {
			return fmt.Errorf("signsecure: failed to encode request body: %w", err)
		}
	}

	var lastErr error
	// Total attempts = 1 initial + MaxRetries retries.
	for attempt := 0; attempt <= t.cfg.maxRetries; attempt++ {
		if attempt > 0 {
			// Wait for the computed backoff (or Retry-After) before retrying.
			delay := backoffDelay(attempt, lastErr)
			select {
			case <-ctx.Done():
				return &TimeoutError{Message: "context cancelled during retry backoff", Err: ctx.Err()}
			case <-time.After(delay):
			}
		}

		respErr := t.attempt(ctx, req, fullURL, bodyBytes, out)
		if respErr == nil {
			return nil
		}
		lastErr = respErr
		if req.method != http.MethodGet || !isRetryable(respErr) || attempt == t.cfg.maxRetries {
			return respErr
		}
	}
	return lastErr
}

// attempt performs a single HTTP attempt: it builds the request with a
// per-attempt timeout context, sends it, and translates the outcome into either
// nil (2xx, decoded into out) or a typed error.
func (t *transport) attempt(ctx context.Context, req request, fullURL string, bodyBytes []byte, out any) error {
	attemptCtx, cancel := context.WithTimeout(ctx, t.cfg.timeout)
	defer cancel()

	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	httpReq, err := http.NewRequestWithContext(attemptCtx, req.method, fullURL, bodyReader)
	if err != nil {
		return &NetworkError{Message: "failed to build request", Err: err}
	}
	t.setHeaders(httpReq, req, bodyBytes != nil)

	resp, err := t.httpClient.Do(httpReq)
	if err != nil {
		return classifyTransportError(err, attemptCtx, ctx)
	}
	defer resp.Body.Close()

	respBytes, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		// A read failure mid-response is a transport-level problem.
		return classifyTransportError(readErr, attemptCtx, ctx)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil || len(respBytes) == 0 {
			return nil
		}
		if req.raw {
			target, ok := out.(*[]byte)
			if !ok {
				return fmt.Errorf("signsecure: raw response target must be *[]byte")
			}
			*target = append((*target)[:0], respBytes...)
			return nil
		}
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("signsecure: failed to decode response body: %w", err)
		}
		return nil
	}

	return t.buildAPIError(resp, respBytes)
}

// setHeaders applies auth and the standard headers to an outgoing request.
func (t *transport) setHeaders(httpReq *http.Request, req request, hasBody bool) {
	// Merge caller-supplied default headers first so they cannot override the
	// headers the SDK controls (set afterwards).
	for k, v := range t.cfg.defaultHeaders {
		if k == "Authorization" || k == "X-Api-Key" || (req.skipAuth && k == workspaceHeader) {
			continue
		}
		httpReq.Header.Set(k, v)
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", t.cfg.userAgent)
	if hasBody {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	if !req.skipAuth {
		httpReq.Header.Set("Authorization", "Bearer "+t.cfg.apiKey)
	}
}

// buildURL joins the base URL and path and appends the query string. The base
// URL already carries the /api/v1 prefix; paths are joined without inserting or
// stripping a version segment.
func (t *transport) buildURL(path string, query url.Values) (string, error) {
	base := strings.TrimRight(t.cfg.baseURL, "/")
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	full := base + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	// Validate the result so malformed input surfaces as a clear error.
	if _, err := url.Parse(full); err != nil {
		return "", fmt.Errorf("signsecure: invalid request URL %q: %w", full, err)
	}
	return full, nil
}

// buildAPIError decodes an error-envelope body and classifies it into the
// most-specific typed error. If the body is not a valid envelope, a synthetic
// APIError is produced from the status code and raw body.
func (t *transport) buildAPIError(resp *http.Response, body []byte) error {
	api := &APIError{}
	if len(body) > 0 {
		// Best-effort decode; leave fields empty on failure.
		_ = json.Unmarshal(body, api)
	}
	// Retry decisions depend on the HTTP status, even when a gateway
	// supplies a mismatched statusCode field in the JSON body.
	api.StatusCode = resp.StatusCode
	if api.Message == "" {
		api.Message = strings.TrimSpace(string(body))
		if api.Message == "" {
			api.Message = http.StatusText(resp.StatusCode)
		}
	}
	retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
	return classifyAPIError(api, retryAfter)
}

// classifyTransportError decides whether a transport failure is a timeout (the
// per-attempt or caller context expired) or a generic network error.
func classifyTransportError(err error, attemptCtx, callerCtx context.Context) error {
	// A deadline-exceeded from the per-attempt context means the request timed
	// out. A cancellation from the caller's context is surfaced as such.
	if errors.Is(err, context.DeadlineExceeded) || attemptCtx.Err() == context.DeadlineExceeded {
		return &TimeoutError{Message: "request exceeded per-request timeout", Err: err}
	}
	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &TimeoutError{Message: "request timed out", Err: err}
	}
	if errors.Is(err, context.Canceled) || callerCtx.Err() == context.Canceled {
		return &NetworkError{Message: "request cancelled", Err: err}
	}
	return &NetworkError{Message: "request failed", Err: err}
}

// ---------------------------------------------------------------------------
// Retry timing
// ---------------------------------------------------------------------------

const (
	// retryBaseDelay is the base backoff before jitter.
	retryBaseDelay = 500 * time.Millisecond
	// retryMaxDelay caps any single computed backoff.
	retryMaxDelay = 8 * time.Second
)

// backoffDelay computes the wait before the given retry attempt (attempt >= 1),
// using exponential backoff with full jitter. If lastErr is a RateLimitError
// carrying a Retry-After, that value is honored as a lower bound.
func backoffDelay(attempt int, lastErr error) Duration {
	// Exponential window: base * 2^(attempt-1), capped at retryMaxDelay.
	window := retryBaseDelay << (attempt - 1)
	if window > retryMaxDelay || window <= 0 {
		window = retryMaxDelay
	}
	// Full jitter: random in [0, window].
	delay := jitter(window)

	// Honor Retry-After as a floor if present.
	if rl, ok := lastErr.(*RateLimitError); ok && rl.RetryAfter > delay {
		delay = rl.RetryAfter
	}
	return delay
}

// jitter returns a uniformly random duration in [0, max], using crypto/rand and
// falling back to max on the (practically impossible) RNG error.
func jitter(max Duration) Duration {
	if max <= 0 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return max
	}
	return Duration(n.Int64())
}

// parseRetryAfter parses a Retry-After header value, which may be either
// delta-seconds (an integer) or an HTTP-date. It returns 0 when the header is
// absent or unparseable.
func parseRetryAfter(v string) Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0
		}
		return d
	}
	return 0
}
