# Changelog

All notable changes to `signsecure-go` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-22

Initial release of the official SignSecure Go SDK.

### Added

- Select a workspace for an All resources key and check the active credit context.
- Create, publish and run reusable workflows. Inspect the run’s dispatch status before retrying.

- **Client foundation.** `signsecure.NewClient(apiKey, ...Option)` with functional
  options: `WithBaseURL`, `WithTimeout`, `WithMaxRetries`, `WithHTTPClient`,
  `WithUserAgent`, `WithUserAgentSuffix`, `WithDefaultHeader`, `WithDefaultHeaders`.
  API key falls back to the `SIGNSECURE_API_KEY` environment variable.
- **Public `VERSION` constant** (`1.0.0`); every request sends
  `User-Agent: signsecure-go/1.0.0`, `Accept: application/json`, and Bearer auth.
- **HTTP transport** (standard library only): request building, JSON encode/decode,
  per-request timeout, and automatic GET retries with exponential backoff + full jitter
  on HTTP 429, 5xx, network, and timeout errors,
  honoring `Retry-After`.
- **Typed error hierarchy:** `Error` (base interface), `APIError`, and the
  subclasses `AuthenticationError`, `PermissionError`, `NotFoundError`,
  `ValidationError`, `ConflictError`, `RateLimitError` (exposes `RetryAfter`),
  and `ServerError`, plus `NetworkError`, `TimeoutError`, and `ConfigError`. All are
  discoverable via `errors.As`; `AsAPIError` extracts the underlying `*APIError`.
- **Pagination:** generic `Page[T]` wrapper and a `Pager[T]` auto-pager that
  transparently walks every page.
- **Fully typed models and enums** for SignPad API v1 (envelopes, recipients, form fields, templates, credits, health), with
  forward-compatible (unknown-value-preserving) typed-string enums.
- **Resource clients**, each accessible as a
  field on the client:
  - `client.Health` — `Check`, `Info`.
  - `client.Envelopes` — `Create`, `List`, `ListPager`, `Get`, `Update`,
    `Delete`, `GenerateUploadURL`, `GetDownloadURL`, `Send`, `GetStatus`,
    `Cancel`, and the `CreateAndUpload` convenience helper.
  - `client.Recipients` — `Add`, `List`, `Remove`, `SendReminder`.
  - `client.FormFields` — `Save`, `List`, `DeleteAll`, `Delete`, `GetValues`.
  - `client.Templates` — `Create`, `List`, `ListPager`, `Get`, `Update`,
    `Delete`, `CreateEnvelope`, `Duplicate`, and the `CreateAndUpload` helper.
  - `client.Credits` — `GetBalance`, `ListTransactions`, `ListTransactionsPager`,
    `GetUsage`.
- **`CreateAndUpload` convenience helpers** (envelopes and templates) that create
  the resource and perform the presigned S3 multipart POST in one call, returning
  the create response. `FileFromPath`, `FileFromReader`, and `FileFromBytes`
  construct the upload payload; upload failures surface as `UploadError` (which
  carries the created `ResourceID` so the file upload can be retried).
- **Typed list parameters** — `ListEnvelopesParams`, `ListTemplatesParams`,
  `ListTransactionsParams`, `UsageParams` — with the shared `ListParams` (page,
  limit) and the `TemplateSortBy` / `SortOrder` enums.

[1.0.0]: https://github.com/signsecure/signsecure-go/releases/tag/v1.0.0
