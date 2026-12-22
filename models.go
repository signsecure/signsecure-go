package signsecure

import "encoding/json"

// This file defines typed Go structs for every schema in the SignSecure API.
//
// Conventions:
//   - JSON wire keys are camelCase and match the OpenAPI spec exactly via struct tags.
//   - Optional request fields use pointer or omitempty tags so they are omitted when unset.
//   - Optional/absent fields that must round-trip a false/zero/null distinction use pointers.
//   - `any`-typed JSON values use json.RawMessage or the empty interface as noted.

// ---------------------------------------------------------------------------
// Pagination
// ---------------------------------------------------------------------------

// PageInfo describes the pagination state returned by list endpoints.
type PageInfo struct {
	// Page is the current 1-indexed page number.
	Page int `json:"page"`
	// Limit is the number of items requested per page.
	Limit int `json:"limit"`
	// Total is the total number of items across all pages.
	Total int `json:"total"`
	// TotalPages is the total number of pages available.
	TotalPages int `json:"totalPages"`
	// HasNext is true when a subsequent page exists.
	HasNext bool `json:"hasNext"`
	// HasPrevious is true when a preceding page exists.
	HasPrevious bool `json:"hasPrevious"`
}

// ---------------------------------------------------------------------------
// Signature placement (discriminated union on `type`)
// ---------------------------------------------------------------------------

// Position is a single coordinate-based signature rectangle on a PDF page.
type Position struct {
	// PageNumber is the 1-indexed page the signature is placed on.
	PageNumber int `json:"pageNumber"`
	// X is the horizontal offset in PDF points from the left edge.
	X float64 `json:"x"`
	// Y is the vertical offset in PDF points from the top edge.
	Y float64 `json:"y"`
	// Width is the signature width in PDF points.
	Width float64 `json:"width"`
	// Height is the signature height in PDF points.
	Height float64 `json:"height"`
}

// SignaturePlacement defines where a recipient's signature appears on the PDF.
// It is a discriminated union on the Type field: exactly one of the text-based
// fields (SearchText, ...) or the coordinate-based field (Positions) applies.
//
// Use NewTextPlacement or NewCoordinatePlacement to construct a valid value.
// Text placement (Type == "text") works with the electronic and aadhaar_otp
// methods; coordinate placement (Type == "coordinates") works with all methods.
type SignaturePlacement struct {
	// Type is the discriminator: "text" or "coordinates".
	Type string `json:"type"`

	// --- text placement fields (Type == "text") ---

	// SearchText is the string to search for inside the PDF. Required for text placement.
	SearchText string `json:"searchText,omitempty"`
	// Pages restricts the text search to specific pages. Omit / nil / [0] searches all pages.
	Pages []int `json:"pages,omitempty"`
	// Position places the signature above or below the matched text (default below).
	Position TextPlacementPosition `json:"position,omitempty"`
	// Gap is the gap in PDF points between the matched text and the signature.
	Gap *float64 `json:"gap,omitempty"`
	// Width is the signature width in PDF points (text placement; default 200).
	Width *float64 `json:"width,omitempty"`
	// Height is the signature height in PDF points (text placement; default 50).
	Height *float64 `json:"height,omitempty"`

	// --- coordinate placement fields (Type == "coordinates") ---

	// Positions is the list of exact page rectangles. Required for coordinate placement.
	Positions []Position `json:"positions,omitempty"`
}

// NewTextPlacement builds a text-anchored SignaturePlacement that searches the
// PDF for searchText.
func NewTextPlacement(searchText string) *SignaturePlacement {
	return &SignaturePlacement{Type: "text", SearchText: searchText}
}

// NewCoordinatePlacement builds a coordinate-anchored SignaturePlacement at the
// given page positions.
func NewCoordinatePlacement(positions ...Position) *SignaturePlacement {
	return &SignaturePlacement{Type: "coordinates", Positions: positions}
}

// ---------------------------------------------------------------------------
// Recipients & workflow
// ---------------------------------------------------------------------------

// RecipientInput describes a recipient to add to an envelope or template. A
// recipient needs a Name plus at least one of Email or Phone.
type RecipientInput struct {
	// Name is the recipient's display name. Required.
	Name string `json:"name"`
	// Email is the recipient's email address. Optional when Phone is provided.
	Email string `json:"email,omitempty"`
	// Phone is the recipient's E.164 phone (e.g. +14155552671) for WhatsApp delivery.
	Phone string `json:"phone,omitempty"`
	// Order is the recipient's position in a sequential workflow.
	Order *int `json:"order,omitempty"`
	// Role is the recipient's role (signer, approver, cc).
	Role RecipientRole `json:"role,omitempty"`
	// SignatureMethod is the method the recipient must use to sign.
	SignatureMethod SignatureMethod `json:"signatureMethod,omitempty"`
	// VerificationMethod is how the recipient's identity is verified.
	VerificationMethod VerificationMethod `json:"verificationMethod,omitempty"`
	// SignaturePlacement defines where the recipient's signature is placed.
	SignaturePlacement *SignaturePlacement `json:"signaturePlacement,omitempty"`
	// ID is an optional placeholder identifier used only in template context.
	ID string `json:"id,omitempty"`
}

// WorkflowConfig configures the signing workflow for an envelope or template.
type WorkflowConfig struct {
	// Mode is the ordering mode (sequential or parallel).
	Mode WorkflowMode `json:"mode,omitempty"`
	// VerificationMethod is the default recipient verification method.
	VerificationMethod VerificationMethod `json:"verificationMethod,omitempty"`
	// Message is an optional message shown to recipients.
	Message string `json:"message,omitempty"`
	// RedirectURL is where signers/approvers are sent after completing. Query
	// params (envelopeId, signerEmail, role, status, event) are appended automatically.
	RedirectURL string `json:"redirectUrl,omitempty"`
	// EmailNotifications controls email notifications (default all).
	EmailNotifications EmailNotificationPreference `json:"emailNotifications,omitempty"`
	// WhatsappNotifications controls WhatsApp notifications (default none).
	WhatsappNotifications WhatsappNotificationPreference `json:"whatsappNotifications,omitempty"`
}

// Recipient is a recipient as returned by the API.
type Recipient struct {
	// ID is the recipient's unique identifier.
	ID string `json:"id"`
	// Name is the recipient's display name.
	Name string `json:"name"`
	// Email is the recipient's email; empty string for phone-only recipients.
	Email string `json:"email"`
	// Phone is the recipient's E.164 phone, or nil when no phone is set.
	Phone *string `json:"phone"`
	// Role is the recipient's role.
	Role RecipientRole `json:"role"`
	// Order is the recipient's position in the workflow.
	Order int `json:"order"`
	// Status is the recipient's action status.
	Status RecipientStatus `json:"status"`
	// SignatureMethod is the method the recipient uses to sign.
	SignatureMethod SignatureMethod `json:"signatureMethod"`
}

// AddRecipientsRequest is the body for adding recipients to an envelope.
type AddRecipientsRequest struct {
	// Recipients is the list of recipients to add. Required.
	Recipients []RecipientInput `json:"recipients"`
	// ReplaceExisting replaces the current recipient set when true (default false).
	ReplaceExisting *bool `json:"replaceExisting,omitempty"`
}

// ---------------------------------------------------------------------------
// Form fields
// ---------------------------------------------------------------------------

// FieldValidationRules describes optional validation applied to a form field.
type FieldValidationRules struct {
	// Min is the minimum numeric value (number fields).
	Min *float64 `json:"min,omitempty"`
	// Max is the maximum numeric value (number fields).
	Max *float64 `json:"max,omitempty"`
	// Pattern is a regular expression the value must match.
	Pattern string `json:"pattern,omitempty"`
	// MinLength is the minimum text length.
	MinLength *int `json:"minLength,omitempty"`
	// MaxLength is the maximum text length (enforced by the PDF engine).
	MaxLength *int `json:"maxLength,omitempty"`
}

// RadioOption is a single choice within a radio-button group.
type RadioOption struct {
	// Value is the value stored when this option is selected. Required.
	Value string `json:"value"`
	// Label is the text rendered next to the button (defaults to Value).
	Label string `json:"label,omitempty"`
	// PageNumber positions the option (MANUAL layout only).
	PageNumber *int `json:"pageNumber,omitempty"`
	// X positions the option horizontally in PDF points (MANUAL layout only).
	X *float64 `json:"x,omitempty"`
	// Y positions the option vertically in PDF points (MANUAL layout only).
	Y *float64 `json:"y,omitempty"`
	// Width is the option width in PDF points (MANUAL layout only).
	Width *float64 `json:"width,omitempty"`
	// Height is the option height in PDF points (MANUAL layout only).
	Height *float64 `json:"height,omitempty"`
}

// RadioGroupConfig configures a radio field's options and layout.
type RadioGroupConfig struct {
	// Options is the list of selectable options. Required.
	Options []RadioOption `json:"options"`
	// Layout is AUTO (default) or MANUAL.
	Layout RadioLayout `json:"layout,omitempty"`
	// Direction is the stacking direction for AUTO layout.
	Direction RadioDirection `json:"direction,omitempty"`
	// Spacing is the origin-to-origin stride between options in PDF points.
	Spacing *float64 `json:"spacing,omitempty"`
	// RadioSize is the button diameter in PDF points.
	RadioSize *float64 `json:"radioSize,omitempty"`
	// LabelFontSize is the font size for option labels.
	LabelFontSize *float64 `json:"labelFontSize,omitempty"`
}

// FormFieldInput describes an interactive form field to place on an envelope.
type FormFieldInput struct {
	// Type is the field type. Required.
	Type FieldType `json:"type"`
	// FieldKey is a unique key for the field within the envelope. Required.
	FieldKey string `json:"fieldKey"`
	// PageNumber is the 1-indexed page the field is placed on. Required.
	PageNumber int `json:"pageNumber"`
	// X is the horizontal offset in PDF points from the left edge. Required.
	X float64 `json:"x"`
	// Y is the vertical offset in PDF points from the top edge. Required.
	Y float64 `json:"y"`
	// Width is the field width in PDF points. Required.
	Width float64 `json:"width"`
	// Height is the field height in PDF points. Required.
	Height float64 `json:"height"`
	// Label is the field label (required for checkbox when ShowLabel is true).
	Label string `json:"label,omitempty"`
	// Required marks the field as mandatory (default false).
	Required *bool `json:"required,omitempty"`
	// Placeholder is placeholder text for the field.
	Placeholder string `json:"placeholder,omitempty"`
	// RecipientID assigns the field to a recipient that exists on the envelope.
	RecipientID string `json:"recipientId,omitempty"`
	// DefaultValue is a pre-filled value (string, number, or boolean).
	DefaultValue any `json:"defaultValue,omitempty"`
	// Multiline renders text/textarea fields as multi-line boxes.
	Multiline *bool `json:"multiline,omitempty"`
	// ShowLabel renders a checkbox's label next to it.
	ShowLabel *bool `json:"showLabel,omitempty"`
	// Options is the choice list for dropdown fields.
	Options []string `json:"options,omitempty"`
	// RadioGroup configures a radio field.
	RadioGroup *RadioGroupConfig `json:"radioGroup,omitempty"`
	// Validation holds optional validation rules.
	Validation *FieldValidationRules `json:"validation,omitempty"`
	// ReadOnly marks the field as non-editable (default false).
	ReadOnly *bool `json:"readOnly,omitempty"`
	// FontFamily is the text font family.
	FontFamily FontFamily `json:"fontFamily,omitempty"`
	// FontWeight is the text font weight.
	FontWeight FontWeight `json:"fontWeight,omitempty"`
	// FontStyle is the text font style.
	FontStyle FontStyle `json:"fontStyle,omitempty"`
	// FontSize is the text font size in points (6-72; auto-sized when omitted).
	FontSize *float64 `json:"fontSize,omitempty"`
	// TextColor is the text color as a hex string (e.g. #1a1a1a).
	TextColor string `json:"textColor,omitempty"`
	// CheckboxSize is the checkbox glyph size in PDF points.
	CheckboxSize *float64 `json:"checkboxSize,omitempty"`
	// CheckboxLabelFontSize is the checkbox label font size (8-24).
	CheckboxLabelFontSize *float64 `json:"checkboxLabelFontSize,omitempty"`
}

// FormField is a form field as returned by the API. It mirrors FormFieldInput
// and adds the server-assigned ID.
type FormField struct {
	// ID is the server-assigned field identifier.
	ID string `json:"id"`
	// Type is the field type.
	Type FieldType `json:"type"`
	// FieldKey is the unique key for the field within the envelope.
	FieldKey string `json:"fieldKey"`
	// PageNumber is the 1-indexed page the field is placed on.
	PageNumber int `json:"pageNumber"`
	// X is the horizontal offset in PDF points from the left edge.
	X float64 `json:"x"`
	// Y is the vertical offset in PDF points from the top edge.
	Y float64 `json:"y"`
	// Width is the field width in PDF points.
	Width float64 `json:"width"`
	// Height is the field height in PDF points.
	Height float64 `json:"height"`
	// Label is the field label.
	Label string `json:"label,omitempty"`
	// Required indicates whether the field is mandatory.
	Required bool `json:"required"`
	// ReadOnly indicates whether the field is non-editable.
	ReadOnly bool `json:"readOnly"`
	// RecipientID is the recipient the field is assigned to.
	RecipientID string `json:"recipientId,omitempty"`
	// DefaultValue is the pre-filled value (string, number, or boolean).
	DefaultValue any `json:"defaultValue,omitempty"`
	// Placeholder is the field's placeholder text.
	Placeholder string `json:"placeholder,omitempty"`
	// Options is the choice list for dropdown fields.
	Options []string `json:"options,omitempty"`
	// Validation holds validation rules.
	Validation *FieldValidationRules `json:"validation,omitempty"`
	// Multiline indicates whether the field is multi-line.
	Multiline *bool `json:"multiline,omitempty"`
	// ShowLabel indicates whether a checkbox label is rendered.
	ShowLabel *bool `json:"showLabel,omitempty"`
	// FontFamily is the text font family.
	FontFamily FontFamily `json:"fontFamily,omitempty"`
	// FontWeight is the text font weight.
	FontWeight FontWeight `json:"fontWeight,omitempty"`
	// FontStyle is the text font style.
	FontStyle FontStyle `json:"fontStyle,omitempty"`
	// FontSize is the text font size in points.
	FontSize *float64 `json:"fontSize,omitempty"`
	// TextColor is the text color as a hex string.
	TextColor string `json:"textColor,omitempty"`
	// CheckboxSize is the checkbox glyph size in PDF points.
	CheckboxSize *float64 `json:"checkboxSize,omitempty"`
	// CheckboxLabelFontSize is the checkbox label font size.
	CheckboxLabelFontSize *float64 `json:"checkboxLabelFontSize,omitempty"`
	// RadioGroup configures a radio field.
	RadioGroup *RadioGroupConfig `json:"radioGroup,omitempty"`
}

// SaveFieldsRequest is the body for saving form fields on an envelope.
type SaveFieldsRequest struct {
	// Fields is the list of form fields to save. Required.
	Fields []FormFieldInput `json:"fields"`
	// ReplaceExisting replaces the current field set when true (default true).
	ReplaceExisting *bool `json:"replaceExisting,omitempty"`
}

// FilledValue is a single filled form-field value returned by GetValues.
type FilledValue struct {
	// ID is the filled-value record identifier.
	ID string `json:"id"`
	// FieldID is the form field the value belongs to.
	FieldID string `json:"fieldId"`
	// RecipientID is the recipient who filled the value.
	RecipientID string `json:"recipientId"`
	// Value is the filled value (untyped; string, number, boolean, etc.).
	Value any `json:"value"`
	// FilledAt is when the value was filled (ISO-8601).
	FilledAt string `json:"filledAt"`
}

// ---------------------------------------------------------------------------
// Envelopes
// ---------------------------------------------------------------------------

// CreateEnvelopeRequest is the body for creating an envelope.
type CreateEnvelopeRequest struct {
	// FileName is the PDF file name (e.g. contract.pdf). Required.
	FileName string `json:"fileName"`
	// Title defaults to FileName when omitted.
	Title string `json:"title,omitempty"`
	// Recipients is an optional initial recipient list.
	Recipients []RecipientInput `json:"recipients,omitempty"`
	// Workflow is the optional workflow configuration.
	Workflow *WorkflowConfig `json:"workflow,omitempty"`
}

// PresignedPostUpload is the presigned S3 POST configuration for uploading a PDF.
type PresignedPostUpload struct {
	// URL is the S3 endpoint to POST the multipart form to.
	URL string `json:"url"`
	// Fields are the form fields to append (in order) before the file part.
	Fields map[string]string `json:"fields"`
}

// CreateEnvelopeResponse is returned by envelopes.Create.
type CreateEnvelopeResponse struct {
	// ID is the created envelope's identifier.
	ID string `json:"id"`
	// Title is the envelope title.
	Title string `json:"title"`
	// FileName is the PDF file name.
	FileName string `json:"fileName"`
	// Status is the initial status (e.g. "draft").
	Status string `json:"status"`
	// FileKey is the storage key for the file.
	FileKey string `json:"fileKey"`
	// Upload is the presigned upload configuration for the PDF.
	Upload PresignedPostUpload `json:"upload"`
	// ExpiresIn is the upload URL lifetime in seconds.
	ExpiresIn int `json:"expiresIn"`
	// MaxFileSize is the maximum upload size in bytes (10485760 = 10MB).
	MaxFileSize int `json:"maxFileSize"`
	// CreatedAt is when the envelope was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
	// RecipientsAdded is the number of recipients created with the envelope.
	RecipientsAdded int `json:"recipientsAdded"`
}

// Envelope is a full envelope as returned by envelopes.Get.
type Envelope struct {
	// ID is the envelope identifier.
	ID string `json:"id"`
	// Title is the envelope title.
	Title string `json:"title"`
	// Status is the envelope status.
	Status EnvelopeStatus `json:"status"`
	// FileKey is the storage key for the file.
	FileKey string `json:"fileKey"`
	// CreatedAt is when the envelope was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the envelope was last updated (ISO-8601).
	UpdatedAt string `json:"updatedAt"`
}

// EnvelopeSummary is a condensed envelope as returned in list results.
type EnvelopeSummary struct {
	// ID is the envelope identifier.
	ID string `json:"id"`
	// Title is the envelope title.
	Title string `json:"title"`
	// Status is the envelope status.
	Status EnvelopeStatus `json:"status"`
	// CreatedAt is when the envelope was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the envelope was last updated (ISO-8601).
	UpdatedAt string `json:"updatedAt"`
	// TotalRecipients is the number of recipients on the envelope.
	TotalRecipients int `json:"totalRecipients"`
	// CompletedActions is the number of recipients who have acted.
	CompletedActions int `json:"completedActions"`
}

// UpdateEnvelopeResponse is returned by envelopes.Update.
type UpdateEnvelopeResponse struct {
	// ID is the envelope identifier.
	ID string `json:"id"`
	// Title is the updated title.
	Title string `json:"title"`
	// UpdatedAt is when the envelope was updated (ISO-8601).
	UpdatedAt string `json:"updatedAt"`
}

// GenerateUploadURLResponse is returned by envelopes.GenerateUploadURL.
type GenerateUploadURLResponse struct {
	// Upload is the presigned upload configuration.
	Upload PresignedPostUpload `json:"upload"`
	// FileKey is the storage key for the file.
	FileKey string `json:"fileKey"`
	// ExpiresIn is the upload URL lifetime in seconds.
	ExpiresIn int `json:"expiresIn"`
	// MaxFileSize is the maximum upload size in bytes.
	MaxFileSize int `json:"maxFileSize"`
}

// DownloadURLResponse is returned by envelopes.GetDownloadURL.
type DownloadURLResponse struct {
	// URL is the presigned download URL.
	URL string `json:"url"`
	// ExpiresIn is the URL lifetime in seconds.
	ExpiresIn int `json:"expiresIn"`
	// FileName is the downloaded file's name.
	FileName string `json:"fileName"`
}

// SendEnvelopeRequest is the (empty) body for sending an envelope.
type SendEnvelopeRequest struct{}

// SentRecipient is a recipient entry in SendEnvelopeResponse.
type SentRecipient struct {
	// ID is the recipient identifier.
	ID string `json:"id"`
	// Name is the recipient's name.
	Name string `json:"name"`
	// Email is the recipient's email.
	Email string `json:"email"`
	// Role is the recipient's role.
	Role string `json:"role"`
	// Order is the recipient's order.
	Order int `json:"order"`
	// Status is the recipient's status.
	Status string `json:"status"`
	// ActionURL is the recipient's signing/action link.
	ActionURL string `json:"actionUrl"`
}

// SentWorkflow is the workflow summary in SendEnvelopeResponse.
type SentWorkflow struct {
	// Mode is the workflow ordering mode.
	Mode string `json:"mode"`
	// VerificationMethod is the recipient verification method.
	VerificationMethod string `json:"verificationMethod"`
	// Message is the workflow message.
	Message string `json:"message"`
	// ReminderEveryHours is the reminder cadence in hours.
	ReminderEveryHours float64 `json:"reminderEveryHours"`
	// ExpiresAt is when the workflow expires (ISO-8601).
	ExpiresAt string `json:"expiresAt"`
	// EmailNotifications is the email notification preference.
	EmailNotifications EmailNotificationPreference `json:"emailNotifications"`
	// WhatsappNotifications is the WhatsApp notification preference.
	WhatsappNotifications WhatsappNotificationPreference `json:"whatsappNotifications"`
}

// SendEnvelopeResponse is returned by envelopes.Send.
type SendEnvelopeResponse struct {
	// Message is a human-readable status message.
	Message string `json:"message"`
	// EnvelopeID is the sent envelope's identifier.
	EnvelopeID string `json:"envelopeId"`
	// Status is the envelope status after sending (e.g. "pending").
	Status string `json:"status"`
	// Recipients is the list of recipients with their action URLs.
	Recipients []SentRecipient `json:"recipients"`
	// Workflow is the resolved workflow configuration.
	Workflow *SentWorkflow `json:"workflow,omitempty"`
}

// SigningProgressRecipient is a recipient entry in SigningProgress.
type SigningProgressRecipient struct {
	// Name is the recipient's name.
	Name string `json:"name"`
	// Email is the recipient's email.
	Email string `json:"email"`
	// Status is the recipient's action status.
	Status RecipientStatus `json:"status"`
	// SignedAt is when the recipient signed (ISO-8601), if applicable.
	SignedAt string `json:"signedAt,omitempty"`
	// Order is the recipient's order.
	Order int `json:"order"`
}

// SigningProgress is returned by envelopes.GetStatus.
type SigningProgress struct {
	// EnvelopeID is the envelope identifier.
	EnvelopeID string `json:"envelopeId"`
	// Status is the envelope status.
	Status EnvelopeStatus `json:"status"`
	// TotalRecipients is the number of recipients.
	TotalRecipients int `json:"totalRecipients"`
	// CompletedCount is the number of recipients who have acted.
	CompletedCount int `json:"completedCount"`
	// Percentage is the completion percentage (0-100).
	Percentage float64 `json:"percentage"`
	// Recipients is the per-recipient progress list.
	Recipients []SigningProgressRecipient `json:"recipients"`
}

// CancelSigningResponse is returned by envelopes.Cancel.
type CancelSigningResponse struct {
	// Message is a human-readable status message.
	Message string `json:"message"`
	// EnvelopeID is the envelope identifier.
	EnvelopeID string `json:"envelopeId"`
	// Status is the envelope status after cancellation (always "rejected").
	Status string `json:"status"`
}

// UpdateEnvelopeRequest is the body for updating an envelope title.
type UpdateEnvelopeRequest struct {
	// Title is the new envelope title. Required.
	Title string `json:"title"`
}

// ---------------------------------------------------------------------------
// Recipients (operation responses)
// ---------------------------------------------------------------------------

// AddRecipientsResponse is returned by recipients.Add.
type AddRecipientsResponse struct {
	// Message is a human-readable status message.
	Message string `json:"message"`
	// Recipients is the resulting recipient list.
	Recipients []Recipient `json:"recipients"`
}

// ReminderDelivery reports whether an invitation was queued for a channel.
type ReminderDelivery struct {
	Channel string `json:"channel"`
	Status  string `json:"status"`
}

// SendReminderResponse is returned by recipients.SendReminder.
type SendReminderResponse struct {
	// Message is a human-readable status message.
	Message string `json:"message"`
	// RecipientID is the reminded recipient's identifier.
	RecipientID string `json:"recipientId"`
	// RecipientEmail is the reminded recipient's email.
	RecipientEmail    string             `json:"recipientEmail"`
	RecipientPhone    *string            `json:"recipientPhone"`
	Deliveries        []ReminderDelivery `json:"deliveries"`
	ResendAvailableAt *string            `json:"resendAvailableAt"`
	// RemindersSent counts email reminders queued for this recipient.
	RemindersSent int `json:"remindersSent"`
}

// ---------------------------------------------------------------------------
// Form fields (operation responses)
// ---------------------------------------------------------------------------

// SaveFieldsResponse is returned by formFields.Save.
type SaveFieldsResponse struct {
	// Message is a human-readable status message.
	Message string `json:"message"`
	// Fields is the saved field list.
	Fields []FormField `json:"fields"`
	// Total is the number of saved fields.
	Total int `json:"total"`
}

// ---------------------------------------------------------------------------
// Templates
// ---------------------------------------------------------------------------

// TemplateFormField uses the API's field keys, including id, fieldKey, and
// assignee. Preserve type-specific options such as radio groups and defaultValue.
type TemplateFormField map[string]any

// CreateTemplateRequest is the body for creating a template.
type CreateTemplateRequest struct {
	// Name is the template name. Required.
	Name string `json:"name"`
	// FileName is the PDF file name (e.g. nda-template.pdf). Required.
	FileName string `json:"fileName"`
	// Description is an optional description.
	Description string `json:"description,omitempty"`
	// Recipients is an optional recipient list.
	Recipients []RecipientInput `json:"recipients,omitempty"`
	// Workflow is the optional workflow configuration.
	Workflow *WorkflowConfig `json:"workflow,omitempty"`
	// FormFields belong to a recipient placeholder or to the sender.
	FormFields []TemplateFormField `json:"formFields,omitempty"`
}

// CreateTemplateResponse is returned by templates.Create.
type CreateTemplateResponse struct {
	// ID is the created template's identifier.
	ID string `json:"id"`
	// Name is the template name.
	Name string `json:"name"`
	// FileName is the PDF file name.
	FileName string `json:"fileName"`
	// FileKey is the storage key for the file.
	FileKey string `json:"fileKey"`
	// Upload is the presigned upload configuration for the PDF.
	Upload PresignedPostUpload `json:"upload"`
	// ExpiresIn is the upload URL lifetime in seconds.
	ExpiresIn int `json:"expiresIn"`
	// MaxFileSize is the maximum upload size in bytes.
	MaxFileSize int `json:"maxFileSize"`
	// CreatedAt is when the template was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
	// RecipientsCount is the number of recipients on the template.
	RecipientsCount int `json:"recipientsCount"`
}

// Template is a full template as returned by templates.Get.
type Template struct {
	// ID is the template identifier.
	ID string `json:"id"`
	// Name is the template name.
	Name string `json:"name"`
	// Description is the template description.
	Description string `json:"description,omitempty"`
	// FileName is the PDF file name.
	FileName string `json:"fileName"`
	// FileSize is the file size in bytes.
	FileSize int `json:"fileSize"`
	// Status is the template status.
	Status     TemplateStatus      `json:"status"`
	FormFields []TemplateFormField `json:"formFields,omitempty"`
	// Recipients is the template recipient list.
	Recipients []Recipient `json:"recipients"`
	// Workflow is the template workflow configuration.
	Workflow *WorkflowConfig `json:"workflow,omitempty"`
	// UsageCount is the number of envelopes created from this template.
	UsageCount int `json:"usageCount"`
	// LastUsedAt is when the template was last used (ISO-8601).
	LastUsedAt string `json:"lastUsedAt,omitempty"`
	// CreatedAt is when the template was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the template was last updated (ISO-8601).
	UpdatedAt string `json:"updatedAt"`
}

// TemplateSummary is a condensed template as returned in list results.
type TemplateSummary struct {
	// ID is the template identifier.
	ID string `json:"id"`
	// Name is the template name.
	Name string `json:"name"`
	// Description is the template description.
	Description string `json:"description,omitempty"`
	// FileName is the PDF file name.
	FileName string `json:"fileName"`
	// Status is the template status.
	Status TemplateStatus `json:"status"`
	// UsageCount is the number of envelopes created from this template.
	UsageCount int `json:"usageCount"`
	// RecipientsCount is the number of recipients on the template.
	RecipientsCount int `json:"recipientsCount"`
	// CreatedAt is when the template was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the template was last updated (ISO-8601).
	UpdatedAt string `json:"updatedAt"`
}

// UpdateTemplateRequest is the body for updating a template.
type UpdateTemplateRequest struct {
	Status TemplateStatus `json:"status,omitempty"`
	// A nil pointer leaves fields unchanged. A pointer to an empty slice clears them.
	FormFields *[]TemplateFormField `json:"formFields,omitempty"`
	Recipients *[]RecipientInput    `json:"recipients,omitempty"`
	// Name is the new template name.
	Name string `json:"name,omitempty"`
	// Description is the new description.
	Description string `json:"description,omitempty"`
	// Workflow is the new workflow configuration.
	Workflow *WorkflowConfig `json:"workflow,omitempty"`
}

// UpdateTemplateResponse is returned by templates.Update.
type UpdateTemplateResponse struct {
	Status          TemplateStatus `json:"status"`
	FormFieldsCount int            `json:"formFieldsCount"`
	// ID is the template identifier.
	ID string `json:"id"`
	// Name is the updated template name.
	Name string `json:"name"`
	// Description is the updated description.
	Description string `json:"description"`
	// RecipientsCount is the number of recipients on the template.
	RecipientsCount int `json:"recipientsCount"`
	// UpdatedAt is when the template was updated (ISO-8601).
	UpdatedAt string `json:"updatedAt"`
}

// RecipientMapping maps a template recipient to a concrete recipient when
// creating an envelope from a template.
type RecipientMapping struct {
	// TemplateRecipientID is the template's placeholder recipient ID. Required.
	TemplateRecipientID string `json:"templateRecipientId"`
	// Name is the concrete recipient's name. Required.
	Name string `json:"name"`
	// Email is the concrete recipient's email (optional when Phone is set).
	Email string `json:"email,omitempty"`
	// Phone is the concrete recipient's E.164 phone (optional when Email is set).
	Phone string `json:"phone,omitempty"`
}

// TemplatePrefillValue supplies a sender-owned field by its ID and key.
type TemplatePrefillValue struct {
	FieldID  string `json:"fieldId"`
	FieldKey string `json:"fieldKey"`
	// Value is a string, bool, number or []string.
	Value any `json:"value"`
}

// CreateEnvelopeFromTemplateRequest is the body for templates.CreateEnvelope.
type CreateEnvelopeFromTemplateRequest struct {
	// Title is the new envelope title. Required.
	Title string `json:"title"`
	// RecipientMapping maps template recipients to concrete recipients. Required.
	RecipientMapping []RecipientMapping     `json:"recipientMapping"`
	PrefillValues    []TemplatePrefillValue `json:"prefillValues,omitempty"`
	// Workflow is an optional workflow override.
	Workflow *WorkflowConfig `json:"workflow,omitempty"`
}

// CreateEnvelopeFromTemplateResponse is returned by templates.CreateEnvelope.
type CreateEnvelopeFromTemplateResponse struct {
	// EnvelopeID is the created envelope's identifier.
	EnvelopeID string `json:"envelopeId"`
	// Message is a human-readable status message.
	Message string `json:"message"`
	// Status is the created envelope's status.
	Status string `json:"status"`
}

// DuplicateTemplateRequest is the body for templates.Duplicate.
type DuplicateTemplateRequest struct {
	// NewName is an optional name for the copy.
	NewName string `json:"newName,omitempty"`
}

// DuplicateTemplateResponse is returned by templates.Duplicate.
type DuplicateTemplateResponse struct {
	// ID is the new template's identifier.
	ID string `json:"id"`
	// Name is the new template's name.
	Name string `json:"name"`
	// CreatedAt is when the copy was created (ISO-8601).
	CreatedAt string `json:"createdAt"`
}

// ---------------------------------------------------------------------------
// Credits
// ---------------------------------------------------------------------------

// CreditTransaction is a single credit ledger entry.
type CreditTransaction struct {
	// ID is the transaction identifier.
	ID string `json:"id"`
	// Type is the transaction type (consume, add, refund).
	Type CreditTransactionType `json:"type"`
	// Amount is the transaction amount.
	Amount float64 `json:"amount"`
	// BalanceAfter is nil when the workspace balance is hidden.
	BalanceAfter *float64 `json:"balanceAfter"`
	// Reason is a short machine reason for the transaction.
	Reason string `json:"reason,omitempty"`
	// Description is a human-readable description.
	Description string `json:"description,omitempty"`
	DocumentID  string `json:"documentId,omitempty"`
	// EnvelopeID is a compatibility alias for DocumentID.
	EnvelopeID string `json:"-"`
	// SignatureMethod is the associated signature method, if any.
	SignatureMethod string `json:"signatureMethod,omitempty"`
	// Source identifies where the transaction originated (api, billing, dashboard).
	Source CreditTransactionSource `json:"source,omitempty"`
	// CreatedAt is when the transaction occurred (ISO-8601).
	CreatedAt string `json:"createdAt"`
}

// UnmarshalJSON keeps the legacy EnvelopeID accessor in sync.
func (t *CreditTransaction) UnmarshalJSON(data []byte) error {
	type entry CreditTransaction
	var v struct {
		entry
		LegacyID string `json:"envelopeId"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*t = CreditTransaction(v.entry)
	if t.DocumentID == "" {
		t.DocumentID = v.LegacyID
	}
	t.EnvelopeID = t.DocumentID
	return nil
}

// CreditBalance is the balance returned by credits.GetBalance. Its shape varies
// by the API key's Context; use the Context field and the presence of the
// optional fields to interpret it:
//   - Context == "personal":     Balance, TotalUsed, TotalAdded set.
//   - Context == "organization" (owner/admin): OrganizationID, Balance,
//     WalletBalance, TotalUsed, TotalAdded set.
//   - Context == "workspace_member": OrganizationID, Balance,
//     AllocatedCredits, UsedAllocatedCredits, RemainingCredits set.
type CreditBalance struct {
	// Context is personal, organization, or workspace_member.
	Context CreditContext `json:"context"`
	// Balance is the current spendable credit balance (all contexts).
	Balance float64 `json:"balance"`
	// OrganizationID is set for organization contexts.
	OrganizationID string `json:"organizationId,omitempty"`
	// TotalUsed is lifetime consumed credits (personal & org owner/admin).
	TotalUsed *float64 `json:"totalUsed,omitempty"`
	// TotalAdded is lifetime added credits (personal & org owner/admin).
	TotalAdded *float64 `json:"totalAdded,omitempty"`
	// WalletBalance is the org wallet total (org owner/admin only).
	WalletBalance        *float64 `json:"walletBalance,omitempty"`
	AllocatedCredits     *float64 `json:"allocatedCredits,omitempty"`
	UsedAllocatedCredits *float64 `json:"usedAllocatedCredits,omitempty"`
	RemainingCredits     *float64 `json:"remainingCredits,omitempty"`
	// Allocated and Used are compatibility aliases for the member fields.
	Allocated *float64 `json:"-"`
	Used      *float64 `json:"-"`
}

func (b *CreditBalance) UnmarshalJSON(data []byte) error {
	type balance CreditBalance
	var v struct {
		balance
		Allocated *float64 `json:"allocated"`
		Used      *float64 `json:"used"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*b = CreditBalance(v.balance)
	if b.AllocatedCredits == nil {
		b.AllocatedCredits = v.Allocated
	}
	if b.UsedAllocatedCredits == nil {
		b.UsedAllocatedCredits = v.Used
	}
	b.Allocated, b.Used = b.AllocatedCredits, b.UsedAllocatedCredits
	return nil
}

// IsPersonal reports whether the balance is a personal balance.
func (b CreditBalance) IsPersonal() bool { return b.Context == CreditContextPersonal }

// IsOrganizationOwner reports whether the balance is an org owner/admin balance
// (distinguished by the presence of WalletBalance).
func (b CreditBalance) IsOrganizationOwner() bool {
	return b.Context == CreditContextOrganization && b.WalletBalance != nil
}

// IsOrganizationMember reports whether the balance is an org member balance
// (distinguished by the presence of Allocated).
func (b CreditBalance) IsOrganizationMember() bool {
	return b.Context == CreditContextWorkspaceMember || (b.Context == CreditContextOrganization && b.Allocated != nil)
}

// UsagePeriod is the resolved date range in CreditUsage.
type UsagePeriod struct {
	// StartDate is the start of the usage period (ISO-8601).
	StartDate *string `json:"startDate"`
	// EndDate is the end of the usage period (ISO-8601).
	EndDate *string `json:"endDate"`
}

// UsageBreakdown is the per-category usage in CreditUsage.
type UsageBreakdown struct {
	// ByReason includes all server-provided reasons, including new categories.
	ByReason map[string]float64 `json:"-"`
	// DocumentSigning is credits used for document signing.
	DocumentSigning float64 `json:"document_signing"`
	// AadhaarESign is credits used for Aadhaar eSign.
	AadhaarESign float64 `json:"aadhaar_esign"`
}

func (b *UsageBreakdown) UnmarshalJSON(data []byte) error {
	var totals map[string]float64
	if err := json.Unmarshal(data, &totals); err != nil {
		return err
	}
	b.ByReason = totals
	b.DocumentSigning = totals["document_signing"]
	b.AadhaarESign = totals["aadhaar_esign"]
	return nil
}

func (b UsageBreakdown) MarshalJSON() ([]byte, error) {
	if b.ByReason != nil {
		return json.Marshal(b.ByReason)
	}
	type categories UsageBreakdown
	return json.Marshal(categories(b))
}

// CreditUsage is returned by credits.GetUsage.
type CreditUsage struct {
	// TotalUsed is total credits used in the period.
	TotalUsed float64 `json:"totalUsed"`
	// Period is the resolved date range.
	Period UsagePeriod `json:"period"`
	// Breakdown is the per-category usage.
	Breakdown UsageBreakdown `json:"breakdown"`
}

// ---------------------------------------------------------------------------
// Health status & info
// ---------------------------------------------------------------------------

// HealthStatus is returned by health.Check.
type HealthStatus struct {
	// Status is the server health status (e.g. "healthy").
	Status string `json:"status"`
	// Timestamp is the server time (ISO-8601).
	Timestamp string `json:"timestamp"`
	// Version is the API version.
	Version string `json:"version"`
}

// APIInfoEndpoints lists the API's documented endpoint roots.
type APIInfoEndpoints struct {
	// Envelopes is the envelopes endpoint root.
	Envelopes string `json:"envelopes"`
	// Credits is the credits endpoint root.
	Credits string `json:"credits"`
	// Templates is the templates endpoint root.
	Templates string `json:"templates"`
	Estamping string `json:"estamping"`
	Workflows string `json:"workflows"`
	Reports   string `json:"reports"`
	// Webhooks is a legacy field. Webhooks are configured in the dashboard.
	Webhooks string `json:"webhooks,omitempty"`
}

// APIInfo is returned by health.Info.
type APIInfo struct {
	// Name is the API name.
	Name string `json:"name"`
	// Version is the API version.
	Version string `json:"version"`
	// Endpoints lists the documented endpoint roots.
	Endpoints APIInfoEndpoints `json:"endpoints"`
	// Documentation is the API documentation URL.
	Documentation string `json:"documentation"`
}
