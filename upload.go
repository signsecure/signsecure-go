package signsecure

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// This file implements the presigned multipart POST upload flow (SPEC §8) and
// the createAndUpload convenience helpers.

// UploadFile is the PDF payload for the createAndUpload helpers. Construct one
// with FileFromPath, FileFromReader, or FileFromBytes. It carries the raw bytes
// (read eagerly so the upload can be retried) and a file name.
type UploadFile struct {
	// Name is the file name reported to S3 (e.g. "contract.pdf"). It is used to
	// derive CreateEnvelopeRequest.FileName / CreateTemplateRequest.FileName when
	// that field is empty.
	Name string
	// Data is the file's raw content.
	Data []byte
}

// FileFromPath reads the file at path into an UploadFile, using the base name of
// the path as the file name. It returns an error if the file cannot be read.
func FileFromPath(path string) (*UploadFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("signsecure: failed to read upload file %q: %w", path, err)
	}
	return &UploadFile{Name: filepath.Base(path), Data: data}, nil
}

// FileFromReader reads all bytes from r into an UploadFile with the given name.
// It returns an error if r cannot be fully read.
func FileFromReader(name string, r io.Reader) (*UploadFile, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("signsecure: failed to read upload data: %w", err)
	}
	return &UploadFile{Name: name, Data: data}, nil
}

// FileFromBytes wraps in-memory bytes as an UploadFile with the given name.
func FileFromBytes(name string, data []byte) *UploadFile {
	return &UploadFile{Name: name, Data: data}
}

// UploadError is returned when the presigned S3 upload fails after a resource
// (envelope or template) was already created. The draft still exists
// server-side, so the caller can re-mint the URL (Envelopes.GenerateUploadURL)
// and retry the upload without recreating the resource.
type UploadError struct {
	baseError
	// Message describes the failure.
	Message string
	// StatusCode is the S3 HTTP status code, or 0 for a transport failure.
	StatusCode int
	// ResourceID is the created envelope or template ID (which still exists).
	ResourceID string
	// Body is the S3 response body (often an XML error), truncated.
	Body string
	// Err is the wrapped transport error, if any.
	Err error
}

// Error implements the error interface.
func (e *UploadError) Error() string {
	msg := "signsecure: upload failed: " + e.Message
	if e.ResourceID != "" {
		msg += fmt.Sprintf(" (resource %s was created; re-mint the upload URL and retry)", e.ResourceID)
	}
	if e.StatusCode != 0 {
		msg += fmt.Sprintf(" [S3 HTTP %d]", e.StatusCode)
	}
	if e.Body != "" {
		msg += ": " + e.Body
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

// Unwrap returns the wrapped transport error for errors.Is/errors.As.
func (e *UploadError) Unwrap() error { return e.Err }

// checkFileSize returns an UploadError if the file exceeds maxFileSize (when a
// positive limit is given). It performs the optional client-side size check
// before POSTing to S3.
func checkFileSize(file *UploadFile, maxFileSize int, resourceID string) error {
	if maxFileSize > 0 && len(file.Data) > maxFileSize {
		return &UploadError{
			Message:    fmt.Sprintf("file is %d bytes, exceeding the %d-byte limit", len(file.Data), maxFileSize),
			ResourceID: resourceID,
		}
	}
	return nil
}

// uploadToPresignedPost performs the presigned S3 multipart POST: it appends
// every entry of upload.Fields (in the order S3 requires the key field first),
// then the file part named "file" last, and POSTs to upload.URL. It sends no
// Authorization header (the request goes to S3, not the SignSecure API) and
// expects a 2xx (S3 returns 204 on success). resourceID is embedded in any
// UploadError so the caller knows the created draft still exists.
func (t *transport) uploadToPresignedPost(ctx context.Context, upload PresignedPostUpload, file *UploadFile, resourceID string) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	// S3 requires "key" to appear before the file part. Write "key" first if
	// present, then the remaining policy fields, then the file part last.
	if key, ok := upload.Fields["key"]; ok {
		if err := w.WriteField("key", key); err != nil {
			return &UploadError{Message: "failed to build multipart form", ResourceID: resourceID, Err: err}
		}
	}
	for k, v := range upload.Fields {
		if k == "key" {
			continue
		}
		if err := w.WriteField(k, v); err != nil {
			return &UploadError{Message: "failed to build multipart form", ResourceID: resourceID, Err: err}
		}
	}

	part, err := w.CreateFormFile("file", file.Name)
	if err != nil {
		return &UploadError{Message: "failed to build file part", ResourceID: resourceID, Err: err}
	}
	if _, err := part.Write(file.Data); err != nil {
		return &UploadError{Message: "failed to write file part", ResourceID: resourceID, Err: err}
	}
	if err := w.Close(); err != nil {
		return &UploadError{Message: "failed to finalize multipart form", ResourceID: resourceID, Err: err}
	}

	ctx, cancel := context.WithTimeout(ctx, t.cfg.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, upload.URL, &buf)
	if err != nil {
		return &UploadError{Message: "failed to build upload request", ResourceID: resourceID, Err: err}
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return &UploadError{Message: "upload request failed", ResourceID: resourceID, Err: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	return &UploadError{
		Message:    "S3 rejected the upload (the presigned URL may have expired; re-mint it with GenerateUploadURL)",
		StatusCode: resp.StatusCode,
		ResourceID: resourceID,
		Body:       string(body),
	}
}

// CreateAndUpload creates an envelope and uploads its PDF in one call. It first
// calls Create, then performs the presigned S3 POST with the returned upload
// details, and on success returns the original *CreateEnvelopeResponse (so the
// caller has the envelope ID, file key, etc.).
//
// If body.FileName is empty it is derived from file.Name. A client-side size
// check against the returned maxFileSize is performed before uploading.
//
// It may raise any error Create can raise (ValidationError, AuthenticationError,
// etc.) during creation, or an *UploadError during the S3 upload — in which case
// the envelope was created and only the file upload failed; re-mint the URL with
// GenerateUploadURL and retry.
func (r *EnvelopesClient) CreateAndUpload(ctx context.Context, file *UploadFile, body CreateEnvelopeRequest) (*CreateEnvelopeResponse, error) {
	if file == nil {
		return nil, &ConfigError{Message: "CreateAndUpload requires a non-nil file"}
	}
	if body.FileName == "" {
		body.FileName = file.Name
	}

	created, err := r.Create(ctx, body)
	if err != nil {
		return nil, err
	}
	if err := checkFileSize(file, created.MaxFileSize, created.ID); err != nil {
		return nil, err
	}
	if err := r.client.transport.uploadToPresignedPost(ctx, created.Upload, file, created.ID); err != nil {
		return nil, err
	}
	return created, nil
}

// CreateAndUpload creates a template and uploads its PDF in one call, mirroring
// EnvelopesClient.CreateAndUpload. It calls Create, performs the presigned S3
// POST, and on success returns the original *CreateTemplateResponse.
//
// If body.FileName is empty it is derived from file.Name. A client-side size
// check against the returned maxFileSize is performed before uploading.
//
// It may raise any error Create can raise during creation, or an *UploadError
// during the S3 upload (the template was created; retry the upload).
func (r *TemplatesClient) CreateAndUpload(ctx context.Context, file *UploadFile, body CreateTemplateRequest) (*CreateTemplateResponse, error) {
	if file == nil {
		return nil, &ConfigError{Message: "CreateAndUpload requires a non-nil file"}
	}
	if body.FileName == "" {
		body.FileName = file.Name
	}

	created, err := r.Create(ctx, body)
	if err != nil {
		return nil, err
	}
	if err := checkFileSize(file, created.MaxFileSize, created.ID); err != nil {
		return nil, err
	}
	if err := r.client.transport.uploadToPresignedPost(ctx, created.Upload, file, created.ID); err != nil {
		return nil, err
	}
	return created, nil
}
