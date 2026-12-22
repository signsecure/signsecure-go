package signsecure

import (
	"context"
	"net/http"
)

// HealthClient groups the health-check and API-info operations. Access it via
// Client.Health.
type HealthClient struct {
	client *Client
}

// Check reports server health. It calls GET /health and, uniquely among all
// operations, sends no Authorization header (it works without a configured key).
//
// It returns the decoded *HealthStatus. Because it is unauthenticated it will
// not raise AuthenticationError; it may still raise ServerError (5xx),
// NetworkError, or TimeoutError.
func (r *HealthClient) Check(ctx context.Context) (*HealthStatus, error) {
	var out HealthStatus
	err := r.client.transport.do(ctx, request{
		method:   http.MethodGet,
		path:     "/health",
		skipAuth: true,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Info returns API metadata (name, version, documented endpoint roots, and the
// documentation URL). It calls GET / and, unlike Check, requires authentication.
//
// It returns the decoded *APIInfo. It may raise AuthenticationError (401),
// PermissionError (403), RateLimitError (429/403 usage limit), ServerError
// (5xx), NetworkError, or TimeoutError.
func (r *HealthClient) Info(ctx context.Context) (*APIInfo, error) {
	var out APIInfo
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/",
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
