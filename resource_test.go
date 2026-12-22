package signsecure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// resClient builds a client pointed at srv with retries disabled so tests
// assert a single request per call. (newTestClient in transport_test.go takes a
// base URL; this wrapper adapts a test server and pins maxRetries=0.)
func resClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return newTestClient(t, srv.URL, WithMaxRetries(0))
}

func TestHealthCheckSkipsAuth(t *testing.T) {
	var gotAuth string
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		_, _ = io.WriteString(w, `{"status":"healthy","timestamp":"t","version":"1.0.0"}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	h, err := c.Health.Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if gotAuth != "" {
		t.Errorf("health.Check sent Authorization header %q; want none", gotAuth)
	}
	if gotPath != "/health" {
		t.Errorf("path = %q; want /health", gotPath)
	}
	if h.Status != "healthy" {
		t.Errorf("status = %q; want healthy", h.Status)
	}
}

func TestHealthInfoRequiresAuth(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		_, _ = io.WriteString(w, `{"name":"SignSecure","version":"v1","endpoints":{},"documentation":"https://docs"}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	if _, err := c.Health.Info(context.Background()); err != nil {
		t.Fatalf("Info: %v", err)
	}
	if gotAuth != "Bearer signsecure_test_key" {
		t.Errorf("Authorization = %q; want Bearer signsecure_test_key", gotAuth)
	}
	if gotPath != "/" {
		t.Errorf("path = %q; want /", gotPath)
	}
}

func TestEnvelopesCreatePostsBody(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"env_1","title":"T","fileName":"c.pdf","status":"draft","upload":{"url":"https://s3","fields":{"key":"k"}},"expiresIn":3600,"maxFileSize":10485760}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	out, err := c.Envelopes.Create(context.Background(), CreateEnvelopeRequest{FileName: "c.pdf", Title: "T"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/envelopes" {
		t.Errorf("got %s %s; want POST /envelopes", gotMethod, gotPath)
	}
	if gotBody["fileName"] != "c.pdf" {
		t.Errorf("body fileName = %v; want c.pdf", gotBody["fileName"])
	}
	if out.ID != "env_1" || out.Upload.URL != "https://s3" {
		t.Errorf("unexpected response: %+v", out)
	}
}

func TestEnvelopesListSendsQuery(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = io.WriteString(w, `{"items":[{"id":"env_1"}],"pageInfo":{"page":2,"limit":10,"total":1,"totalPages":1,"hasNext":false,"hasPrevious":true}}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	page, err := c.Envelopes.List(context.Background(), &ListEnvelopesParams{
		ListParams: ListParams{Page: 2, Limit: 10},
		Status:     EnvelopeStatusPending,
		Search:     "acme",
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, want := range []string{"page=2", "limit=10", "status=pending", "search=acme"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q missing %q", gotQuery, want)
		}
	}
	if len(page.Items) != 1 || page.PageInfo.Page != 2 {
		t.Errorf("unexpected page: %+v", page)
	}
}

func TestEnvelopesGetEscapesPath(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_, _ = io.WriteString(w, `{"id":"env 1","title":"T","status":"draft"}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	if _, err := c.Envelopes.Get(context.Background(), "env 1"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if gotPath != "/envelopes/env%201" {
		t.Errorf("escaped path = %q; want /envelopes/env%%201", gotPath)
	}
}

func TestEscapePathRejectsUnsafeSegments(t *testing.T) {
	if got := escapePath("a/b ?"); got != "a%2Fb%20%3F" {
		t.Fatalf("escapePath = %q; want a%%2Fb%%20%%3F", got)
	}
	for _, value := range []string{"", " \t", ".", "..", "a\rb", "a\nb", "a\x00b"} {
		t.Run(fmt.Sprintf("%q", value), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("escapePath(%q) did not reject unsafe value", value)
				}
			}()
			escapePath(value)
		})
	}
}

func TestDefaultBaseURLUsesProductionAPIHost(t *testing.T) {
	if DefaultBaseURL != "https://api.signpad.signsecure.in/api/v1" {
		t.Fatalf("DefaultBaseURL = %q", DefaultBaseURL)
	}
}

func TestEnvelopesDeleteHandles204(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s; want DELETE", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	if err := c.Envelopes.Delete(context.Background(), "env_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestEnvelopesSendPostsEmptyObject(t *testing.T) {
	var gotBody string
	var gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotCT = r.Header.Get("Content-Type")
		_, _ = io.WriteString(w, `{"message":"sent","envelopeId":"env_1","status":"pending","recipients":[]}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	if _, err := c.Envelopes.Send(context.Background(), "env_1", nil); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if strings.TrimSpace(gotBody) != "{}" {
		t.Errorf("send body = %q; want {}", gotBody)
	}
	if !strings.HasPrefix(gotCT, "application/json") {
		t.Errorf("Content-Type = %q; want application/json", gotCT)
	}
}

func TestFormFieldsListReturnsFlatList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/fields") {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"items":[{"id":"f1","type":"text","fieldKey":"k","pageNumber":1,"x":1,"y":2,"width":3,"height":4,"required":false,"readOnly":false}],"total":1}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	list, err := c.FormFields.List(context.Background(), "env_1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != "f1" {
		t.Errorf("unexpected list: %+v", list)
	}
}

func TestTemplatesListSendsSortParams(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = io.WriteString(w, `{"items":[],"pageInfo":{"page":1,"limit":50,"total":0,"totalPages":0,"hasNext":false,"hasPrevious":false}}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	_, err := c.Templates.List(context.Background(), &ListTemplatesParams{
		Status:    TemplateStatusActive,
		SortBy:    TemplateSortByUsageCount,
		SortOrder: SortOrderDesc,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, want := range []string{"status=active", "sortBy=usageCount", "sortOrder=desc"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q missing %q", gotQuery, want)
		}
	}
}

func TestCreditsGetBalanceDecodesContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"context":"personal","balance":42,"totalUsed":8,"totalAdded":50}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	bal, err := c.Credits.GetBalance(context.Background())
	if err != nil {
		t.Fatalf("GetBalance: %v", err)
	}
	if !bal.IsPersonal() || bal.Balance != 42 {
		t.Errorf("unexpected balance: %+v", bal)
	}
}

// TestUploadFlow verifies the presigned multipart POST: fields are written
// first, the file part named "file" is written last, no Authorization header is
// sent to S3, and the create response is returned on success.
func TestCreateAndUpload(t *testing.T) {
	var uploadAuth string
	var fieldOrderKey bool
	var fileName string
	var fileContent string

	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uploadAuth = r.Header.Get("Authorization")
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
			t.Fatalf("bad content type: %q", r.Header.Get("Content-Type"))
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		var names []string
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("read part: %v", err)
			}
			names = append(names, part.FormName())
			if part.FormName() == "file" {
				fileName = part.FileName()
				b, _ := io.ReadAll(part)
				fileContent = string(b)
			}
		}
		// "key" must come before "file".
		if len(names) >= 2 && names[0] == "key" && names[len(names)-1] == "file" {
			fieldOrderKey = true
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer s3.Close()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"id":"env_9","title":"T","fileName":"doc.pdf","status":"draft","fileKey":"fk","upload":{"url":%q,"fields":{"key":"uploads/doc.pdf","policy":"p","x-amz-signature":"s"}},"expiresIn":3600,"maxFileSize":10485760}`, s3.URL)
	}))
	defer api.Close()

	c := resClient(t, api)
	file := FileFromBytes("doc.pdf", []byte("%PDF-1.7 fake"))
	out, err := c.Envelopes.CreateAndUpload(context.Background(), file, CreateEnvelopeRequest{})
	if err != nil {
		t.Fatalf("CreateAndUpload: %v", err)
	}
	if out.ID != "env_9" {
		t.Errorf("returned envelope ID = %q; want env_9", out.ID)
	}
	if uploadAuth != "" {
		t.Errorf("S3 upload sent Authorization %q; want none", uploadAuth)
	}
	if !fieldOrderKey {
		t.Error("key field was not first / file not last in multipart form")
	}
	if fileName != "doc.pdf" {
		t.Errorf("file part name = %q; want doc.pdf", fileName)
	}
	if fileContent != "%PDF-1.7 fake" {
		t.Errorf("file content mismatch: %q", fileContent)
	}
}

// TestCreateAndUploadS3Failure verifies an S3 rejection becomes an *UploadError
// that names the created resource.
func TestCreateAndUploadS3Failure(t *testing.T) {
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `<Error>EntityTooLarge</Error>`)
	}))
	defer s3.Close()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"id":"env_bad","upload":{"url":%q,"fields":{"key":"k"}},"maxFileSize":10485760}`, s3.URL)
	}))
	defer api.Close()

	c := resClient(t, api)
	_, err := c.Envelopes.CreateAndUpload(context.Background(), FileFromBytes("d.pdf", []byte("x")), CreateEnvelopeRequest{})
	upErr, ok := err.(*UploadError)
	if !ok {
		t.Fatalf("err = %T; want *UploadError", err)
	}
	if upErr.ResourceID != "env_bad" || upErr.StatusCode != http.StatusForbidden {
		t.Errorf("unexpected UploadError: %+v", upErr)
	}
}

// TestCreateAndUploadSizeCheck verifies the client-side size guard fires before
// any S3 request, and still names the created resource.
func TestCreateAndUploadSizeCheck(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"env_big","upload":{"url":"https://s3.invalid","fields":{}},"maxFileSize":4}`)
	}))
	defer api.Close()

	c := resClient(t, api)
	_, err := c.Envelopes.CreateAndUpload(context.Background(), FileFromBytes("d.pdf", []byte("way too big")), CreateEnvelopeRequest{})
	upErr, ok := err.(*UploadError)
	if !ok {
		t.Fatalf("err = %T; want *UploadError", err)
	}
	if upErr.ResourceID != "env_big" {
		t.Errorf("ResourceID = %q; want env_big", upErr.ResourceID)
	}
}

// TestListPagerWalksAllPages verifies the auto-pager advances across pages and
// re-issues the request with the caller's filters.
func TestListPagerWalksAllPages(t *testing.T) {
	var seenPages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		seenPages = append(seenPages, page)
		if !strings.Contains(r.URL.RawQuery, "status=pending") {
			t.Errorf("filter dropped on page %s: %q", page, r.URL.RawQuery)
		}
		switch page {
		case "1":
			_, _ = io.WriteString(w, `{"items":[{"id":"a"},{"id":"b"}],"pageInfo":{"page":1,"limit":2,"total":3,"totalPages":2,"hasNext":true,"hasPrevious":false}}`)
		default:
			_, _ = io.WriteString(w, `{"items":[{"id":"c"}],"pageInfo":{"page":2,"limit":2,"total":3,"totalPages":2,"hasNext":false,"hasPrevious":true}}`)
		}
	}))
	defer srv.Close()

	c := resClient(t, srv)
	pager := c.Envelopes.ListPager(context.Background(), &ListEnvelopesParams{Status: EnvelopeStatusPending})
	var ids []string
	for pager.Next() {
		ids = append(ids, pager.Current().ID)
	}
	if err := pager.Err(); err != nil {
		t.Fatalf("pager.Err: %v", err)
	}
	if strings.Join(ids, ",") != "a,b,c" {
		t.Errorf("ids = %v; want [a b c]", ids)
	}
	if strings.Join(seenPages, ",") != "1,2" {
		t.Errorf("requested pages = %v; want [1 2]", seenPages)
	}
}

func TestNotFoundErrorIsTyped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":"NOT_FOUND","message":"no such envelope","requestId":"req_1","timestamp":"t"}`)
	}))
	defer srv.Close()

	c := resClient(t, srv)
	_, err := c.Envelopes.Get(context.Background(), "missing")
	if _, ok := err.(*NotFoundError); !ok {
		t.Fatalf("err = %T; want *NotFoundError", err)
	}
}
