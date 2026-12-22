package signsecure

import (
	"context"
	"net/http"
	"net/url"
)

// EnvelopesClient groups the envelope lifecycle operations: create, list, get,
// update, delete, generate an upload URL, get a download URL, send, get signing
// status, and cancel. Access it via Client.Envelopes.
type EnvelopesClient struct {
	client *Client
}

// ListEnvelopesParams are the optional filters and pagination controls for
// Envelopes.List. All fields are optional; zero values are omitted so the server
// applies its defaults (page 1, limit 50).
type ListEnvelopesParams struct {
	ListParams
	// Status filters to envelopes in the given status. Empty means no filter.
	Status EnvelopeStatus
	// Search filters to envelopes whose title matches the query. Empty means no filter.
	Search string
}

func (p *ListEnvelopesParams) query() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	p.applyTo(q)
	if p.Status != "" {
		q.Set("status", string(p.Status))
	}
	if p.Search != "" {
		q.Set("search", p.Search)
	}
	return q
}

// Create creates a draft envelope and returns the presigned upload details for
// its PDF. It calls POST /envelopes with a CreateEnvelopeRequest.
//
// To upload the PDF in one call instead, use CreateAndUpload.
//
// It returns the decoded *CreateEnvelopeResponse (whose Upload field drives the
// S3 upload). It may raise ValidationError (400/422), AuthenticationError (401),
// PermissionError (403), RateLimitError, ServerError, NetworkError, or
// TimeoutError.
func (r *EnvelopesClient) Create(ctx context.Context, body CreateEnvelopeRequest) (*CreateEnvelopeResponse, error) {
	var out CreateEnvelopeResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes",
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a single page of envelope summaries matching params. It calls
// GET /envelopes. Pass nil for params to fetch the first page with defaults.
//
// It returns a *Page[EnvelopeSummary] (Items plus PageInfo). To walk every page
// automatically, use ListPager. It may raise ValidationError (400/422),
// AuthenticationError (401), PermissionError (403), RateLimitError, ServerError,
// NetworkError, or TimeoutError.
func (r *EnvelopesClient) List(ctx context.Context, params *ListEnvelopesParams) (*Page[EnvelopeSummary], error) {
	var page Page[EnvelopeSummary]
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes",
		query:  params.query(),
	}, &page)
	if err != nil {
		return nil, err
	}
	return &page, nil
}

// ListPager returns an auto-pager that transparently walks every page of
// envelope summaries matching params, starting at params.Page (default 1). Pass
// nil for params to iterate all envelopes with defaults.
//
// The pager re-issues List for each page; any page fetch error stops iteration
// and is returned by Pager.Err. See Pager for usage.
func (r *EnvelopesClient) ListPager(ctx context.Context, params *ListEnvelopesParams) *Pager[EnvelopeSummary] {
	start := 1
	if params != nil && params.Page > 0 {
		start = params.Page
	}
	return newPager(ctx, start, func(ctx context.Context, page int) (*Page[EnvelopeSummary], error) {
		p := cloneEnvelopeParams(params)
		p.Page = page
		return r.List(ctx, p)
	})
}

func cloneEnvelopeParams(p *ListEnvelopesParams) *ListEnvelopesParams {
	if p == nil {
		return &ListEnvelopesParams{}
	}
	cp := *p
	return &cp
}

// Get retrieves a single envelope by ID. It calls GET /envelopes/{envelopeId}.
//
// It returns the decoded *Envelope. It may raise NotFoundError (404),
// AuthenticationError (401), PermissionError (403), RateLimitError, ServerError,
// NetworkError, or TimeoutError.
func (r *EnvelopesClient) Get(ctx context.Context, envelopeID string) (*Envelope, error) {
	var out Envelope
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes/" + escapePath(envelopeID),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes an envelope's title. It calls PATCH /envelopes/{envelopeId}
// with an UpdateEnvelopeRequest (Title is required).
//
// It returns the decoded *UpdateEnvelopeResponse. It may raise ValidationError
// (400/422), NotFoundError (404), InvalidStatus (as ValidationError), and the
// standard auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) Update(ctx context.Context, envelopeID string, body UpdateEnvelopeRequest) (*UpdateEnvelopeResponse, error) {
	var out UpdateEnvelopeResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPatch,
		path:   "/envelopes/" + escapePath(envelopeID),
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete permanently deletes a draft envelope. It calls
// DELETE /envelopes/{envelopeId} and expects 204 No Content.
//
// It returns nil on success. It may raise NotFoundError (404), ValidationError
// (e.g. INVALID_STATUS when the envelope is not deletable), and the standard
// auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) Delete(ctx context.Context, envelopeID string) error {
	return r.client.transport.do(ctx, request{
		method: http.MethodDelete,
		path:   "/envelopes/" + escapePath(envelopeID),
	}, nil)
}

// GenerateUploadURL mints a fresh presigned upload for an envelope's PDF (for
// example, after an earlier URL expired). It calls
// POST /envelopes/{envelopeId}/uploads with an empty body.
//
// It returns the decoded *GenerateUploadURLResponse (whose Upload drives the S3
// upload; see Upload). It may raise NotFoundError (404) and the standard
// auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) GenerateUploadURL(ctx context.Context, envelopeID string) (*GenerateUploadURLResponse, error) {
	var out GenerateUploadURLResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes/" + escapePath(envelopeID) + "/uploads",
		body:   struct{}{},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDownloadURL returns a presigned URL to download the envelope's (signed or
// original) PDF. It calls GET /envelopes/{envelopeId}/file.
//
// It returns the decoded *DownloadURLResponse. It may raise NotFoundError (404)
// and the standard auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) GetDownloadURL(ctx context.Context, envelopeID string) (*DownloadURLResponse, error) {
	var out DownloadURLResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes/" + escapePath(envelopeID) + "/file",
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Send dispatches the envelope to its recipients and starts the signing
// workflow. It calls POST /envelopes/{envelopeId}/send with an empty body. The
// body argument is accepted for forward compatibility and may be nil.
//
// It returns the decoded *SendEnvelopeResponse (recipient action URLs and the
// resolved workflow). It may raise ValidationError (e.g. NO_RECIPIENTS,
// INVALID_SIGNATURE_PLACEMENT, INVALID_STATUS), NotFoundError (404), and the
// standard auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) Send(ctx context.Context, envelopeID string, body *SendEnvelopeRequest) (*SendEnvelopeResponse, error) {
	var out SendEnvelopeResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes/" + escapePath(envelopeID) + "/send",
		body:   sendBody(body),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// sendBody normalizes an optional *SendEnvelopeRequest to a concrete value so an
// empty JSON object is always sent.
func sendBody(body *SendEnvelopeRequest) SendEnvelopeRequest {
	if body != nil {
		return *body
	}
	return SendEnvelopeRequest{}
}

// GetStatus returns the signing progress for an envelope (overall status,
// completion percentage, and per-recipient state). It calls
// GET /envelopes/{envelopeId}/status. This is the endpoint to poll while waiting
// for signatures.
//
// It returns the decoded *SigningProgress. It may raise NotFoundError (404) and
// the standard auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) GetStatus(ctx context.Context, envelopeID string) (*SigningProgress, error) {
	var out SigningProgress
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes/" + escapePath(envelopeID) + "/status",
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel cancels an in-progress signing workflow, moving the envelope to the
// "rejected" status. It calls POST /envelopes/{envelopeId}/cancel with an empty
// body.
//
// It returns the decoded *CancelSigningResponse. It may raise ValidationError
// (e.g. INVALID_STATUS), NotFoundError (404), and the standard
// auth/rate-limit/server/transport errors.
func (r *EnvelopesClient) Cancel(ctx context.Context, envelopeID string) (*CancelSigningResponse, error) {
	var out CancelSigningResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes/" + escapePath(envelopeID) + "/cancel",
		body:   struct{}{},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
