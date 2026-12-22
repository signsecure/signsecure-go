package signsecure

// This file defines every enumerated type in the SignSecure API as an idiomatic
// Go typed-string constant. Enums are forward-compatible: an unrecognized value
// received from the server is preserved verbatim (it is simply stored as the
// underlying string) rather than causing a decode error. Callers should compare
// against the exported constants but must tolerate unknown values on the wire.

// EnvelopeStatus is the lifecycle state of an envelope.
type EnvelopeStatus string

const (
	// EnvelopeStatusDraft means the envelope is being prepared and has not been sent.
	EnvelopeStatusDraft EnvelopeStatus = "draft"
	// EnvelopeStatusEstamping means an e-stamp is being prepared.
	EnvelopeStatusEstamping EnvelopeStatus = "estamping"
	// EnvelopeStatusPending means the envelope has been sent and is awaiting signatures.
	EnvelopeStatusPending EnvelopeStatus = "pending"
	// EnvelopeStatusCompleted means all recipients have completed their actions.
	EnvelopeStatusCompleted EnvelopeStatus = "completed"
	// EnvelopeStatusRejected means the envelope was cancelled or rejected by a recipient.
	EnvelopeStatusRejected EnvelopeStatus = "rejected"
	// EnvelopeStatusExpired means the signing deadline has passed.
	EnvelopeStatusExpired EnvelopeStatus = "expired"
	// EnvelopeStatusFailed means the signing workflow failed to complete.
	EnvelopeStatusFailed EnvelopeStatus = "failed"
)

// RecipientRole is the part a recipient plays in the signing workflow.
type RecipientRole string

const (
	// RecipientRoleSigner is a recipient who must sign the document.
	RecipientRoleSigner RecipientRole = "signer"
	// RecipientRoleApprover is a recipient who must approve (but not sign) the document.
	RecipientRoleApprover RecipientRole = "approver"
	// RecipientRoleCC is a recipient who receives a copy but takes no action.
	RecipientRoleCC RecipientRole = "cc"
)

// SignatureMethod is the mechanism a recipient uses to sign.
type SignatureMethod string

const (
	// SignatureMethodElectronic is a standard electronic signature.
	SignatureMethodElectronic SignatureMethod = "electronic"
	// SignatureMethodDSCUSB is a hardware USB-token digital signature certificate.
	SignatureMethodDSCUSB SignatureMethod = "dsc_usb"
	// SignatureMethodAadhaarOTP is an Aadhaar eSign (OTP-based) signature.
	SignatureMethodAadhaarOTP SignatureMethod = "aadhaar_otp"
	// SignatureMethodAll lets the signer choose their method at signing time.
	SignatureMethodAll SignatureMethod = "all"
)

// VerificationMethod controls how a recipient's identity is verified before signing.
type VerificationMethod string

const (
	// VerificationMethodLinkOnly requires only the unique signing link.
	VerificationMethodLinkOnly VerificationMethod = "link_only"
	// VerificationMethodEmailVerification requires an email verification step.
	VerificationMethodEmailVerification           VerificationMethod = "email_verification"
	VerificationMethodWhatsappVerification        VerificationMethod = "whatsapp_verification"
	VerificationMethodEmailOrWhatsappVerification VerificationMethod = "email_or_whatsapp_verification"
)

// WorkflowMode controls the order in which recipients are asked to act.
type WorkflowMode string

const (
	// WorkflowModeSequential asks recipients to act one after another, in order.
	WorkflowModeSequential WorkflowMode = "sequential"
	// WorkflowModeParallel asks all recipients to act at the same time.
	WorkflowModeParallel WorkflowMode = "parallel"
)

// EmailNotificationPreference controls when email notifications are sent to recipients.
type EmailNotificationPreference string

const (
	// EmailNotificationAll sends emails at every step (default).
	EmailNotificationAll EmailNotificationPreference = "all"
	// EmailNotificationCompletionOnly emails only when the envelope is fully completed.
	EmailNotificationCompletionOnly EmailNotificationPreference = "completion_only"
	// EmailNotificationNone sends no email notifications to recipients.
	EmailNotificationNone EmailNotificationPreference = "none"
)

// WhatsappNotificationPreference controls when WhatsApp notifications are sent.
// Messages are only delivered to recipients that have a phone number set.
type WhatsappNotificationPreference string

const (
	// WhatsappNotificationAll sends WhatsApp messages at every step.
	WhatsappNotificationAll WhatsappNotificationPreference = "all"
	// WhatsappNotificationCompletionOnly messages only when the envelope is fully completed.
	WhatsappNotificationCompletionOnly WhatsappNotificationPreference = "completion_only"
	// WhatsappNotificationNone sends no WhatsApp notifications (default).
	WhatsappNotificationNone WhatsappNotificationPreference = "none"
)

// FieldType is the kind of interactive form field placed on an envelope.
type FieldType string

const (
	// FieldTypeText is a single-line text field.
	FieldTypeText FieldType = "text"
	// FieldTypeTextarea is a multi-line text field.
	FieldTypeTextarea FieldType = "textarea"
	// FieldTypeEmail is a text field validated as an email address.
	FieldTypeEmail FieldType = "email"
	// FieldTypeNumber is a numeric field.
	FieldTypeNumber FieldType = "number"
	// FieldTypeDate is a date field.
	FieldTypeDate FieldType = "date"
	// FieldTypeCheckbox is a single checkbox.
	FieldTypeCheckbox FieldType = "checkbox"
	// FieldTypeRadio is a radio-button group (configured via RadioGroupConfig).
	FieldTypeRadio FieldType = "radio"
	// FieldTypeDropdown is a single-select dropdown (choices in Options).
	FieldTypeDropdown FieldType = "dropdown"
	// FieldTypeSignature is a signature field.
	FieldTypeSignature FieldType = "signature"
	FieldTypeImage     FieldType = "image"
	FieldTypeStamp     FieldType = "stamp"
)

// RecipientStatus is the per-recipient action state.
type RecipientStatus string

const (
	// RecipientStatusPending means the recipient has not yet acted.
	RecipientStatusPending RecipientStatus = "pending"
	// RecipientStatusSigned means the recipient signed.
	RecipientStatusSigned RecipientStatus = "signed"
	// RecipientStatusApproved means the recipient approved the envelope.
	RecipientStatusApproved RecipientStatus = "approved"
	// RecipientStatusRejected means the recipient rejected the envelope.
	RecipientStatusRejected RecipientStatus = "rejected"
	// RecipientStatusExpired means the deadline passed before this recipient acted.
	RecipientStatusExpired RecipientStatus = "expired"
)

// TemplateStatus is the lifecycle state of a template.
type TemplateStatus string

const (
	// TemplateStatusActive means the template can be used to create envelopes.
	TemplateStatusActive TemplateStatus = "active"
	// TemplateStatusArchived means the template is archived and hidden by default.
	TemplateStatusArchived TemplateStatus = "archived"
)

// CreditTransactionType is the kind of a credit ledger entry.
type CreditTransactionType string

const (
	// CreditTransactionConsume is a debit for consumed credits.
	CreditTransactionConsume CreditTransactionType = "consume"
	// CreditTransactionAdd is a credit for purchased or granted credits.
	CreditTransactionAdd CreditTransactionType = "add"
	// CreditTransactionRefund is a credit refunded to the balance.
	CreditTransactionRefund CreditTransactionType = "refund"
)

// CreditTransactionSource identifies where a credit transaction originated.
type CreditTransactionSource string

const (
	// CreditSourceAPI means the transaction was driven by an API operation.
	CreditSourceAPI CreditTransactionSource = "api"
	// CreditSourceBilling means the transaction was driven by billing.
	CreditSourceBilling   CreditTransactionSource = "billing"
	CreditSourceDashboard CreditTransactionSource = "dashboard"
)

// FontFamily is the font family used to render a text field's value into the PDF.
type FontFamily string

const (
	// FontFamilySansSerif renders with a sans-serif face.
	FontFamilySansSerif FontFamily = "sans-serif"
	// FontFamilySerif renders with a serif face.
	FontFamilySerif FontFamily = "serif"
	// FontFamilyMonospace renders with a monospace face.
	FontFamilyMonospace FontFamily = "monospace"
)

// FontWeight is the weight used to render a text field's value.
type FontWeight string

const (
	// FontWeightNormal renders at normal weight.
	FontWeightNormal FontWeight = "normal"
	// FontWeightBold renders at bold weight.
	FontWeightBold FontWeight = "bold"
)

// FontStyle is the style used to render a text field's value.
type FontStyle string

const (
	// FontStyleNormal renders upright.
	FontStyleNormal FontStyle = "normal"
	// FontStyleItalic renders italicized.
	FontStyleItalic FontStyle = "italic"
)

// RadioLayout controls how radio options are positioned.
type RadioLayout string

const (
	// RadioLayoutAuto lays options out from the field origin using direction/spacing.
	RadioLayoutAuto RadioLayout = "AUTO"
	// RadioLayoutManual uses each option's own page position.
	RadioLayoutManual RadioLayout = "MANUAL"
)

// RadioDirection is the stacking direction for AUTO radio layout.
type RadioDirection string

const (
	// RadioDirectionVertical stacks options top-to-bottom.
	RadioDirectionVertical RadioDirection = "VERTICAL"
	// RadioDirectionHorizontal lays options left-to-right.
	RadioDirectionHorizontal RadioDirection = "HORIZONTAL"
)

// TextPlacementPosition controls whether a text-anchored signature sits above or
// below the matched text.
type TextPlacementPosition string

const (
	// TextPlacementAbove places the signature above the matched text.
	TextPlacementAbove TextPlacementPosition = "above"
	// TextPlacementBelow places the signature below the matched text (default).
	TextPlacementBelow TextPlacementPosition = "below"
)

// TemplateSortBy is the field templates.List sorts by.
type TemplateSortBy string

const (
	// TemplateSortByName sorts templates by name.
	TemplateSortByName TemplateSortBy = "name"
	// TemplateSortByCreatedAt sorts templates by creation time.
	TemplateSortByCreatedAt TemplateSortBy = "createdAt"
	// TemplateSortByUsageCount sorts templates by usage count.
	TemplateSortByUsageCount TemplateSortBy = "usageCount"
)

// SortOrder is the direction of a sorted list.
type SortOrder string

const (
	// SortOrderAsc sorts in ascending order.
	SortOrderAsc SortOrder = "asc"
	// SortOrderDesc sorts in descending order.
	SortOrderDesc SortOrder = "desc"
)

// CreditContext identifies the balance shape returned by CreditBalance.
type CreditContext string

const (
	// CreditContextPersonal is returned for personal API keys.
	CreditContextPersonal CreditContext = "personal"
	// CreditContextOrganization is returned for organization API keys.
	CreditContextOrganization    CreditContext = "organization"
	CreditContextWorkspaceMember CreditContext = "workspace_member"
)
