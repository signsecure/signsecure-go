package signsecure

import (
	"context"
	"net/http"
)

// FormFieldsClient groups the form-field operations for an envelope: save, list,
// delete all, delete one, and read filled values. Access it via
// Client.FormFields.
type FormFieldsClient struct {
	client *Client
}

// Save writes the form fields on an envelope. It calls
// POST /envelopes/{envelopeId}/fields with a SaveFieldsRequest. Note that
// ReplaceExisting defaults to true on the server: unless you set it to false,
// the supplied fields replace the current set.
//
// It returns the decoded *SaveFieldsResponse (the saved fields with
// server-assigned IDs and a total). It may raise ValidationError (e.g.
// BAD_REQUEST with invalidRecipientIds, INVALID_STATUS), NotFoundError (404),
// and the standard auth/rate-limit/server/transport errors.
func (r *FormFieldsClient) Save(ctx context.Context, envelopeID string, body SaveFieldsRequest) (*SaveFieldsResponse, error) {
	var out SaveFieldsResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes/" + escapePath(envelopeID) + "/fields",
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the form fields on an envelope. It calls
// GET /envelopes/{envelopeId}/fields. This endpoint returns a flat
// { items, total } list (a count, not a PageInfo) and is not auto-paged.
//
// It returns a *List[FormField]. It may raise NotFoundError (404) and the
// standard auth/rate-limit/server/transport errors.
func (r *FormFieldsClient) List(ctx context.Context, envelopeID string) (*List[FormField], error) {
	var out List[FormField]
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes/" + escapePath(envelopeID) + "/fields",
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteAll removes every form field from an envelope. It calls
// DELETE /envelopes/{envelopeId}/fields and expects 204 No Content.
//
// It returns nil on success. It may raise NotFoundError (404), ValidationError
// (e.g. INVALID_STATUS), and the standard auth/rate-limit/server/transport
// errors.
func (r *FormFieldsClient) DeleteAll(ctx context.Context, envelopeID string) error {
	return r.client.transport.do(ctx, request{
		method: http.MethodDelete,
		path:   "/envelopes/" + escapePath(envelopeID) + "/fields",
	}, nil)
}

// Delete removes a single form field from an envelope. It calls
// DELETE /envelopes/{envelopeId}/fields/{fieldId} and expects 204 No Content.
//
// It returns nil on success. It may raise NotFoundError (404), ValidationError
// (e.g. INVALID_STATUS), and the standard auth/rate-limit/server/transport
// errors.
func (r *FormFieldsClient) Delete(ctx context.Context, envelopeID, fieldID string) error {
	return r.client.transport.do(ctx, request{
		method: http.MethodDelete,
		path:   "/envelopes/" + escapePath(envelopeID) + "/fields/" + escapePath(fieldID),
	}, nil)
}

// GetValues returns the values recipients have filled into the envelope's form
// fields. It calls GET /envelopes/{envelopeId}/fields/values. Like List, it
// returns a flat { items, total } list and is not auto-paged; each value is
// untyped (string, number, boolean, etc.).
//
// It returns a *List[FilledValue]. It may raise NotFoundError (404) and the
// standard auth/rate-limit/server/transport errors.
func (r *FormFieldsClient) GetValues(ctx context.Context, envelopeID string) (*List[FilledValue], error) {
	var out List[FilledValue]
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes/" + escapePath(envelopeID) + "/fields/values",
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
