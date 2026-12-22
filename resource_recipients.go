package signsecure

import (
	"context"
	"net/http"
)

// RecipientsClient groups the recipient operations for an envelope: add, list,
// remove, and send a reminder. Access it via Client.Recipients.
type RecipientsClient struct {
	client *Client
}

// Add adds recipients to an envelope. It calls
// POST /envelopes/{envelopeId}/recipients with an AddRecipientsRequest. By
// default recipients are appended; set body.ReplaceExisting to true to replace
// the current set.
//
// It returns the decoded *AddRecipientsResponse (the resulting recipient list
// with server-assigned IDs). It may raise ValidationError (e.g.
// DUPLICATE_RECIPIENT, NO_RECIPIENTS, INVALID_STATUS), NotFoundError (404), and
// the standard auth/rate-limit/server/transport errors.
func (r *RecipientsClient) Add(ctx context.Context, envelopeID string, body AddRecipientsRequest) (*AddRecipientsResponse, error) {
	var out AddRecipientsResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes/" + escapePath(envelopeID) + "/recipients",
		body:   body,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the recipients on an envelope. It calls
// GET /envelopes/{envelopeId}/recipients. The response includes PageInfo, though
// recipients are typically returned on a single page.
//
// It returns a *Page[Recipient]. It may raise NotFoundError (404) and the
// standard auth/rate-limit/server/transport errors.
func (r *RecipientsClient) List(ctx context.Context, envelopeID string) (*Page[Recipient], error) {
	var page Page[Recipient]
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/envelopes/" + escapePath(envelopeID) + "/recipients",
	}, &page)
	if err != nil {
		return nil, err
	}
	return &page, nil
}

// Remove deletes a recipient from an envelope. It calls
// DELETE /envelopes/{envelopeId}/recipients/{recipientId} and expects 204 No
// Content.
//
// It returns nil on success. It may raise NotFoundError (404), ValidationError
// (e.g. INVALID_STATUS when the envelope is no longer editable), and the
// standard auth/rate-limit/server/transport errors.
func (r *RecipientsClient) Remove(ctx context.Context, envelopeID, recipientID string) error {
	return r.client.transport.do(ctx, request{
		method: http.MethodDelete,
		path:   "/envelopes/" + escapePath(envelopeID) + "/recipients/" + escapePath(recipientID),
	}, nil)
}

// SendReminder sends a signing reminder to a recipient. It calls
// POST /envelopes/{envelopeId}/recipients/{recipientId}/reminders with an empty
// body.
//
// It returns the decoded *SendReminderResponse (including the running reminder
// count). It may raise ValidationError (e.g. INVALID_STATUS if the recipient has
// already acted), NotFoundError (404), and the standard
// auth/rate-limit/server/transport errors.
func (r *RecipientsClient) SendReminder(ctx context.Context, envelopeID, recipientID string) (*SendReminderResponse, error) {
	var out SendReminderResponse
	err := r.client.transport.do(ctx, request{
		method: http.MethodPost,
		path:   "/envelopes/" + escapePath(envelopeID) + "/recipients/" + escapePath(recipientID) + "/reminders",
		body:   struct{}{},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
