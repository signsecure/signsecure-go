package signsecure

import (
	"encoding/json"
	"errors"
	"fmt"
)

// This file defines the SDK's typed error hierarchy. Every error the SDK
// surfaces satisfies the Error interface (which embeds the standard error
// interface). HTTP error responses are decoded into an *APIError (embedded in a
// specific subclass); transport-level failures surface as *NetworkError or
// *TimeoutError. All types are discoverable with errors.As, e.g.:
//
//	var apiErr *signsecure.APIError
//	if errors.As(err, &apiErr) { ... apiErr.StatusCode ... }
//
//	var rl *signsecure.RateLimitError
//	if errors.As(err, &rl) && rl.StatusCode == 429 { time.Sleep(rl.RetryAfter) }

// Error is the interface implemented by every error the SignSecure SDK returns.
// It embeds the standard error interface and adds a marker method so callers can
// distinguish SignSecure errors from arbitrary errors via errors.As(err, &target)
// with a *signsecure.Error-typed target, or by type-asserting concrete types.
type Error interface {
	error
	// isSignSecureError is an unexported marker so only SDK types satisfy Error.
	isSignSecureError()
}

// baseError is embedded by every concrete SDK error to satisfy the Error marker.
type baseError struct{}

func (baseError) isSignSecureError() {}

// ---------------------------------------------------------------------------
// Configuration error
// ---------------------------------------------------------------------------

// ConfigError is returned by NewClient when the client is misconfigured (for
// example, when no API key is provided and SIGNSECURE_API_KEY is unset).
type ConfigError struct {
	baseError
	// Message describes the misconfiguration.
	Message string
}

// Error implements the error interface.
func (e *ConfigError) Error() string { return "signsecure: configuration error: " + e.Message }

// ---------------------------------------------------------------------------
// API errors (non-2xx HTTP responses)
// ---------------------------------------------------------------------------

// APIError is the base type for any non-2xx HTTP response. It decodes the
// standard SignSecure error envelope { code, message, details, requestId,
// timestamp } and records the HTTP status code. The status-specific subclasses
// (AuthenticationError, PermissionError, etc.) embed an *APIError.
type APIError struct {
	baseError
	// StatusCode is the HTTP status code of the response.
	StatusCode int
	// Code is the machine-readable error code (e.g. "VALIDATION_ERROR").
	Code string `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
	// Details is the raw structured context (shape varies by Code); may be nil.
	Details json.RawMessage `json:"details,omitempty"`
	// RequestID is the unique request identifier for support (e.g. "req_abc123").
	RequestID string `json:"requestId"`
	// Timestamp is the ISO-8601 time the error occurred.
	Timestamp string `json:"timestamp"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("signsecure: API error (HTTP %d, code=%s, requestId=%s): %s",
		e.StatusCode, e.Code, e.RequestID, e.Message)
}

// As lets errors.As find the embedded HTTP error in a status-specific error.
func (e *APIError) As(target any) bool {
	ptr, ok := target.(**APIError)
	if ok {
		*ptr = e
	}
	return ok
}

// AsAPIError extracts the underlying *APIError from any error returned by the
// SDK, whether it is an *APIError itself or one of its subclasses. It returns
// nil, false when err is not an API error (e.g. a NetworkError).
func AsAPIError(err error) (*APIError, bool) {
	var api *APIError
	ok := errors.As(err, &api)
	return api, ok
}

// ValidationDetails is the decoded shape of Details for VALIDATION_ERROR.
type ValidationDetails struct {
	Validation struct {
		// FieldErrors maps a field path to its validation messages.
		FieldErrors map[string][]string `json:"fieldErrors"`
		// FormErrors are form-level (non-field) validation messages.
		FormErrors []string `json:"formErrors"`
		// Issues is the raw list of validation issues.
		Issues []struct {
			Path    string `json:"path"`
			Message string `json:"message"`
			Code    string `json:"code"`
		} `json:"issues"`
	} `json:"validation"`
}

// FieldErrors decodes Details as a VALIDATION_ERROR payload and returns the
// field-error map, or nil if Details is absent or not a validation payload.
func (e *APIError) FieldErrors() map[string][]string {
	if len(e.Details) == 0 {
		return nil
	}
	var d ValidationDetails
	if err := json.Unmarshal(e.Details, &d); err != nil {
		return nil
	}
	return d.Validation.FieldErrors
}

// AuthenticationError is returned for HTTP 401 responses.
type AuthenticationError struct{ *APIError }

// PermissionError is returned for HTTP 403 responses that are not usage-limit
// rejections.
type PermissionError struct{ *APIError }

// NotFoundError is returned for HTTP 404 responses.
type NotFoundError struct{ *APIError }

// ValidationError is returned for HTTP 400/422 (bad request / validation)
// responses.
type ValidationError struct{ *APIError }

// ConflictError is returned for HTTP 409 responses.
type ConflictError struct{ *APIError }

// RateLimitError is returned for HTTP 429 responses and for the HTTP 403
// usage-limit-exceeded case. Only 429 responses to GET requests are retried.
// RetryAfter contains the Retry-After header value, or 0 if absent.
type RateLimitError struct {
	*APIError
	// RetryAfter is the server-advised wait before retrying (0 if not provided).
	RetryAfter Duration
}

// ServerError is returned for HTTP 5xx responses. It is retryable on GET requests.
type ServerError struct{ *APIError }

// ---------------------------------------------------------------------------
// Transport errors (no HTTP response)
// ---------------------------------------------------------------------------

// NetworkError is returned when an HTTP request fails at the transport level
// (connection refused, DNS failure, connection reset, etc.) without producing an
// HTTP response. It is retryable on GET requests.
type NetworkError struct {
	baseError
	// Message describes the failure.
	Message string
	// Err is the wrapped underlying transport error.
	Err error
}

// Error implements the error interface.
func (e *NetworkError) Error() string {
	if e.Err != nil {
		return "signsecure: network error: " + e.Message + ": " + e.Err.Error()
	}
	return "signsecure: network error: " + e.Message
}

// Unwrap returns the wrapped transport error for errors.Is/errors.As.
func (e *NetworkError) Unwrap() error { return e.Err }

// TimeoutError is returned when a single HTTP attempt exceeds the configured
// per-request timeout. It is retryable on GET requests.
type TimeoutError struct {
	baseError
	// Message describes the timeout.
	Message string
	// Err is the wrapped underlying timeout/context error.
	Err error
}

// Error implements the error interface.
func (e *TimeoutError) Error() string {
	if e.Err != nil {
		return "signsecure: timeout: " + e.Message + ": " + e.Err.Error()
	}
	return "signsecure: timeout: " + e.Message
}

// Unwrap returns the wrapped error for errors.Is/errors.As.
func (e *TimeoutError) Unwrap() error { return e.Err }

// ---------------------------------------------------------------------------
// Mapping: HTTP status + code + message -> typed error
// ---------------------------------------------------------------------------

// usageLimitMessage identifies an exhausted API-key quota.
const usageLimitMessage = "API key usage limit exceeded"

// classifyAPIError converts a decoded *APIError plus a parsed Retry-After into
// the most specific typed error subclass, following SPEC.md §5.2.
func classifyAPIError(api *APIError, retryAfter Duration) error {
	switch {
	case api.StatusCode == 401:
		return &AuthenticationError{api}
	case api.StatusCode == 403:
		// Keep the RateLimitError type for quota exhaustion, without retrying.
		if api.Message == usageLimitMessage {
			return &RateLimitError{APIError: api, RetryAfter: retryAfter}
		}
		return &PermissionError{api}
	case api.StatusCode == 404:
		return &NotFoundError{api}
	case api.StatusCode == 400 || api.StatusCode == 422:
		return &ValidationError{api}
	case api.StatusCode == 409:
		return &ConflictError{api}
	case api.StatusCode == 429:
		return &RateLimitError{APIError: api, RetryAfter: retryAfter}
	case api.StatusCode >= 500:
		return &ServerError{api}
	default:
		// Unknown 4xx (or any other non-2xx) falls back to the base APIError.
		return api
	}
}

// isRetryable reports whether an error is eligible for a retry under the SDK's
// GET retry policy (429, 5xx, network, and timeout failures).
func isRetryable(err error) bool {
	switch e := err.(type) {
	case *RateLimitError:
		return e.StatusCode == 429
	case *ServerError, *NetworkError, *TimeoutError:
		return true
	default:
		return false
	}
}
