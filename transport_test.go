package signsecure

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient builds a Client pointed at a test server URL.
func newTestClient(t *testing.T, baseURL string, opts ...Option) *Client {
	t.Helper()
	all := append([]Option{WithBaseURL(baseURL)}, opts...)
	c, err := NewClient("signsecure_test_key", all...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestNewClientEnvFallback(t *testing.T) {
	t.Setenv(apiKeyEnvVar, "signsecure_from_env")
	c, err := NewClient("")
	if err != nil {
		t.Fatalf("expected env fallback to succeed, got %v", err)
	}
	if c.cfg.apiKey != "signsecure_from_env" {
		t.Fatalf("apiKey = %q, want env value", c.cfg.apiKey)
	}
}

func TestNewClientMissingKey(t *testing.T) {
	t.Setenv(apiKeyEnvVar, "")
	_, err := NewClient("")
	var cfgErr *ConfigError
	if !errors.As(err, &cfgErr) {
		t.Fatalf("expected *ConfigError, got %v", err)
	}
}

func TestDefaultsAndUserAgent(t *testing.T) {
	c, err := NewClient("signsecure_x")
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL() != DefaultBaseURL {
		t.Errorf("BaseURL = %q", c.BaseURL())
	}
	if c.UserAgent() != "signsecure-go/1.0.0" {
		t.Errorf("UserAgent = %q", c.UserAgent())
	}
	if VERSION != "1.0.0" {
		t.Errorf("VERSION = %q", VERSION)
	}
}

func TestTransportGetWithQueryAndHeaders(t *testing.T) {
	var gotAuth, gotUA, gotAccept, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"items":[{"id":"e1"}],"pageInfo":{"page":1,"limit":50,"total":1,"totalPages":1,"hasNext":false,"hasPrevious":false}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	var page Page[EnvelopeSummary]
	q := url.Values{}
	q.Set("page", "1")
	q.Set("status", "draft")
	err := c.transport.do(context.Background(), request{
		method: http.MethodGet,
		path:   "/envelopes",
		query:  q,
	}, &page)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	if gotAuth != "Bearer signsecure_test_key" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotUA != "signsecure-go/1.0.0" {
		t.Errorf("User-Agent = %q", gotUA)
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept = %q", gotAccept)
	}
	if gotQuery != "page=1&status=draft" {
		t.Errorf("query = %q", gotQuery)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "e1" {
		t.Errorf("page = %+v", page)
	}
}

func TestTransportPostWithBody(t *testing.T) {
	var gotCT, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		b := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(b)
		gotBody = string(b)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"id":"env_1","status":"draft"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	var resp CreateEnvelopeResponse
	err := c.transport.do(context.Background(), request{
		method: http.MethodPost,
		path:   "/envelopes",
		body:   CreateEnvelopeRequest{FileName: "contract.pdf"},
	}, &resp)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	if gotCT != "application/json" {
		t.Errorf("Content-Type = %q", gotCT)
	}
	if gotBody != `{"fileName":"contract.pdf"}` {
		t.Errorf("body = %q", gotBody)
	}
	if resp.ID != "env_1" {
		t.Errorf("resp.ID = %q", resp.ID)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status  int
		code    string
		message string
		check   func(error) bool
	}{
		{401, "UNAUTHORIZED", "bad key", func(e error) bool { var x *AuthenticationError; return errors.As(e, &x) }},
		{403, "FORBIDDEN", "no perms", func(e error) bool { var x *PermissionError; return errors.As(e, &x) }},
		{403, "FORBIDDEN", usageLimitMessage, func(e error) bool { var x *RateLimitError; return errors.As(e, &x) }},
		{404, "NOT_FOUND", "nope", func(e error) bool { var x *NotFoundError; return errors.As(e, &x) }},
		{400, "VALIDATION_ERROR", "bad", func(e error) bool { var x *ValidationError; return errors.As(e, &x) }},
		{409, "DUPLICATE_ENTRY", "dupe", func(e error) bool { var x *ConflictError; return errors.As(e, &x) }},
		{429, "RATE_LIMITED", "slow", func(e error) bool { var x *RateLimitError; return errors.As(e, &x) }},
		{500, "INTERNAL_SERVER_ERROR", "boom", func(e error) bool { var x *ServerError; return errors.As(e, &x) }},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.status)+"_"+tc.code, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"code":"` + tc.code + `","message":"` + tc.message + `","requestId":"req_1","timestamp":"2026-01-01T00:00:00Z"}`))
			}))
			defer srv.Close()
			// Disable retries so a single 429/5xx maps immediately.
			c := newTestClient(t, srv.URL, WithMaxRetries(0))
			err := c.transport.do(context.Background(), request{method: http.MethodGet, path: "/x"}, nil)
			if err == nil || !tc.check(err) {
				t.Fatalf("status %d code %s: got %T (%v)", tc.status, tc.code, err, err)
			}
			api, ok := AsAPIError(err)
			if !ok || api.RequestID != "req_1" {
				t.Errorf("AsAPIError failed: ok=%v api=%+v", ok, api)
			}
		})
	}
}

func TestRetryOn503ThenSuccess(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"code":"INTERNAL_SERVER_ERROR","message":"try again","requestId":"r","timestamp":"t"}`))
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"status":"healthy"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL, WithMaxRetries(2))
	var hs HealthStatus
	err := c.transport.do(context.Background(), request{method: http.MethodGet, path: "/health", skipAuth: true}, &hs)
	if err != nil {
		t.Fatalf("expected retry success, got %v", err)
	}
	if hs.Status != "healthy" || atomic.LoadInt32(&calls) != 2 {
		t.Errorf("status=%q calls=%d", hs.Status, calls)
	}
}

func TestNoRetryOn400(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"code":"VALIDATION_ERROR","message":"bad","requestId":"r","timestamp":"t"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL, WithMaxRetries(2))
	err := c.transport.do(context.Background(), request{method: http.MethodGet, path: "/x"}, nil)
	var v *ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("want ValidationError, got %v", err)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Errorf("expected exactly 1 call (no retry), got %d", calls)
	}
}

func TestRetryAfterHonored(t *testing.T) {
	if d := parseRetryAfter("2"); d != 2*time.Second {
		t.Errorf("parseRetryAfter(\"2\") = %v", d)
	}
	if d := parseRetryAfter(""); d != 0 {
		t.Errorf("parseRetryAfter(\"\") = %v", d)
	}
}

func TestValidationFieldErrors(t *testing.T) {
	api := &APIError{
		StatusCode: 400,
		Code:       "VALIDATION_ERROR",
		Details:    []byte(`{"validation":{"fieldErrors":{"fileName":["Required"]},"formErrors":[],"issues":[]}}`),
	}
	fe := api.FieldErrors()
	if len(fe["fileName"]) != 1 || fe["fileName"][0] != "Required" {
		t.Errorf("FieldErrors = %+v", fe)
	}
}

func TestPagerWalksAllPages(t *testing.T) {
	// Two pages of 2 items each.
	pages := map[int]string{
		1: `{"items":[{"id":"a"},{"id":"b"}],"pageInfo":{"page":1,"limit":2,"total":3,"totalPages":2,"hasNext":true,"hasPrevious":false}}`,
		2: `{"items":[{"id":"c"}],"pageInfo":{"page":2,"limit":2,"total":3,"totalPages":2,"hasNext":false,"hasPrevious":true}}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if p == 0 {
			p = 1
		}
		_, _ = w.Write([]byte(pages[p]))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	fetch := func(ctx context.Context, page int) (*Page[EnvelopeSummary], error) {
		var pg Page[EnvelopeSummary]
		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		err := c.transport.do(ctx, request{method: http.MethodGet, path: "/envelopes", query: q}, &pg)
		return &pg, err
	}
	pager := newPager(context.Background(), 1, fetch)
	got, err := pager.All()
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(got) != 3 || got[0].ID != "a" || got[2].ID != "c" {
		t.Errorf("items = %+v", got)
	}
}
