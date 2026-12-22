package signsecure

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestWorkspaceSelectorAndRetries(t *testing.T) {
	const header = "X-SignSecure-Workspace-Id"
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /api/v1/health":
			if r.Header.Get(header) != "" || r.Header.Get("Authorization") != "" || r.Header.Get("X-API-Key") != "" {
				t.Error("health check received credentials or a workspace selector")
			}
			if n == 2 {
				_, _ = w.Write([]byte("{}"))
				return
			}
		case "POST /api/v1/templates/tpl/documents":
			if values := r.Header.Values(header); len(values) != 1 || values[0] != "slug:acme" {
				t.Errorf("unexpected workspace values: %v", values)
			}
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL+"/api/v1", WithMaxRetries(1),
		WithDefaultHeaders(map[string]string{"x-signsecure-workspace-id": "old", "x-api-key": "ignored"}),
		WithWorkspaceID("slug:acme"))
	if _, err := client.Health.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, err := client.Templates.CreateEnvelope(context.Background(), "tpl", CreateEnvelopeFromTemplateRequest{Title: "Offer"})
	var failure *ServerError
	if !errors.As(err, &failure) || atomic.LoadInt32(&attempts) != 3 {
		t.Fatalf("expected two health GETs and one failed POST, got %d attempts and %v", attempts, err)
	}
}

func TestQuotaExhaustionDoesNotRetry(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"statusCode":429,"code":"FORBIDDEN","message":"API key usage limit exceeded"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL+"/api/v1", WithMaxRetries(1))
	_, err := client.Health.Info(context.Background())
	var quota *RateLimitError
	if !errors.As(err, &quota) || isRetryable(err) || atomic.LoadInt32(&attempts) != 1 {
		t.Fatalf("expected a single non-retryable quota failure, got %d attempts and %v", attempts, err)
	}
	wrapped := fmt.Errorf("querying API info: %w", err)
	if api, ok := AsAPIError(wrapped); !ok || api.StatusCode != http.StatusForbidden {
		t.Fatalf("expected the original quota response, got %v", api)
	}
}

func TestRejectInvalidWorkspaceSelector(t *testing.T) {
	for _, selector := range []string{"", " ", "slug:", "a\r\nb", "a,b"} {
		if _, err := NewClient("test", WithWorkspaceID(selector)); err == nil {
			t.Errorf("accepted invalid selector %q", selector)
		}
	}
}
