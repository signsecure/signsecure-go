package signsecure

import (
	"context"
	"net/http"
	"net/url"
)

// TemplatesClient groups the reusable-template operations: create, list, get,
// update, delete, create an envelope from a template, and duplicate. The
// CreateAndUpload convenience helper (in the same package) creates a template and
// uploads its PDF in one call. Access this client via Client.Templates.
type TemplatesClient struct {
	client *Client
}

// ListTemplatesParams are the optional filters, sort, and pagination controls
// for Templates.List. All fields are optional; zero values are omitted.
type ListTemplatesParams struct {
	ListParams
	// Status filters to templates in the given status (active or archived).
	Status TemplateStatus
	// Search filters to templates whose name matches the query.
	Search string
	// SortBy chooses the sort field (name, createdAt, usageCount).
	SortBy TemplateSortBy
	// SortOrder chooses the sort direction (asc, desc).
	SortOrder SortOrder
}

func (p *ListTemplatesParams) query() url.Values {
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
	if p.SortBy != "" {
		q.Set("sortBy", string(p.SortBy))
	}
	if p.SortOrder != "" {
		q.Set("sortOrder", string(p.SortOrder))
	}
	return q
}

// Create creates a template and returns the presigned upload details for its
// PDF. It calls POST /templates with a CreateTemplateRequest.
//
// To upload the PDF in one call instead, use CreateAndUpload.
//
// It returns the decoded *CreateTemplateResponse (whose Upload field drives the
// S3 upload). It may raise ValidationError (400/422) and the standard
// auth/rate-limit/server/transport errors.
func (r *TemplatesClient) Create(ctx context.Context, body CreateTemplateRequest) (*CreateTemplateResponse, error) {
	var out CreateTemplateResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/templates",
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a single page of template summaries matching params. It calls
// GET /templates. Pass nil for params to fetch the first page with defaults.
//
// It returns a *Page[TemplateSummary]. To walk every page automatically, use
// ListPager. It may raise ValidationError (400/422) and the standard
// auth/rate-limit/server/transport errors.
func (r *TemplatesClient) List(ctx context.Context, params *ListTemplatesParams) (*Page[TemplateSummary], error) {
	var page Page[TemplateSummary]
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/templates",
		query:  params.query(),
	}, &page)
	if err != nil {
		return nil, err
	}
	return &page, nil
}

// ListPager returns an auto-pager that transparently walks every page of
// template summaries matching params, starting at params.Page (default 1). Pass
// nil for params to iterate all templates with defaults. See Pager for usage.
func (r *TemplatesClient) ListPager(ctx context.Context, params *ListTemplatesParams) *Pager[TemplateSummary] {
	start := 1
	if params != nil && params.Page > 0 {
		start = params.Page
	}
	return newPager(ctx, start, func(ctx context.Context, page int) (*Page[TemplateSummary], error) {
		p := cloneTemplateParams(params)
		p.Page = page
		return r.List(ctx, p)
	})
}

func cloneTemplateParams(p *ListTemplatesParams) *ListTemplatesParams {
	if p == nil {
		return &ListTemplatesParams{}
	}
	cp := *p
	return &cp
}

// Get retrieves a single template by ID, including its recipients and workflow.
// It calls GET /templates/{templateId}.
//
// It returns the decoded *Template. It may raise NotFoundError (404) and the
// standard auth/rate-limit/server/transport errors.
func (r *TemplatesClient) Get(ctx context.Context, templateID string) (*Template, error) {
	var out Template
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/templates/" + escapePath(templateID),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a template's name, description, and/or workflow. It calls
// PATCH /templates/{templateId} with an UpdateTemplateRequest; omitted fields
// are left unchanged.
//
// It returns the decoded *UpdateTemplateResponse. It may raise ValidationError
// (400/422), NotFoundError (404), and the standard
// auth/rate-limit/server/transport errors.
func (r *TemplatesClient) Update(ctx context.Context, templateID string, body UpdateTemplateRequest) (*UpdateTemplateResponse, error) {
	var out UpdateTemplateResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPatch,
		path:   "/templates/" + escapePath(templateID),
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a template. It calls DELETE /templates/{templateId} and expects
// 204 No Content.
//
// It returns nil on success. It may raise NotFoundError (404), ConflictError
// (e.g. if the template is in use), and the standard
// auth/rate-limit/server/transport errors.
func (r *TemplatesClient) Delete(ctx context.Context, templateID string) error {
	return r.client.transport.do(ctx, request{
		method: http.MethodDelete,
		path:   "/templates/" + escapePath(templateID),
	}, nil)
}

// CreateEnvelope creates a draft envelope from a template, mapping the template's
// placeholder recipients to concrete recipients. It calls
// POST /templates/{templateId}/documents with a
// CreateEnvelopeFromTemplateRequest (Title and RecipientMapping are required).
//
// It returns the decoded *CreateEnvelopeFromTemplateResponse (with the new
// envelope ID). It may raise ValidationError (400/422), NotFoundError (404), and
// the standard auth/rate-limit/server/transport errors.
func (r *TemplatesClient) CreateEnvelope(ctx context.Context, templateID string, body CreateEnvelopeFromTemplateRequest) (*CreateEnvelopeFromTemplateResponse, error) {
	var out CreateEnvelopeFromTemplateResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/templates/" + escapePath(templateID) + "/documents",
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Duplicate creates a copy of a template. It calls
// POST /templates/{templateId}/copies. Pass a non-nil body to name the copy;
// pass nil to let the server pick a default name.
//
// It returns the decoded *DuplicateTemplateResponse (the new template's ID and
// name). It may raise NotFoundError (404) and the standard
// auth/rate-limit/server/transport errors.
func (r *TemplatesClient) Duplicate(ctx context.Context, templateID string, body *DuplicateTemplateRequest) (*DuplicateTemplateResponse, error) {
	var out DuplicateTemplateResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/templates/" + escapePath(templateID) + "/copies",
		body:   duplicateBody(body),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// duplicateBody normalizes an optional *DuplicateTemplateRequest so an empty JSON
// object is sent when nil.
func duplicateBody(body *DuplicateTemplateRequest) DuplicateTemplateRequest {
	if body != nil {
		return *body
	}
	return DuplicateTemplateRequest{}
}
