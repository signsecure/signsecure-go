# SignSecure Go SDK for SignPad

This server-side client targets [REST API v1](https://docs.signpad.signsecure.in/docs/api-reference).
The default base URL is `https://api.signpad.signsecure.in/api/v1`.
Set `SIGNSECURE_API_KEY` in the server environment. Use a key issued for the same
[environment](https://docs.signpad.signsecure.in/docs/api-reference#environments) as the API.

## Install

From a Go 1.21+ project with a `go.mod` file, run

```bash
go get github.com/signsecure/signsecure-go@v1.0.0
```

See the [Go package reference](https://pkg.go.dev/github.com/signsecure/signsecure-go@v1.0.0) for types and methods.

### Install from source

Extract the ZIP and keep the directory name shown in the install command.

[Download Go SDK](https://docs.signpad.signsecure.in/sdks/signsecure-go.zip)

Use Go 1.21 or later. In a project with a `go.mod` file, point the module at the extracted source.

```bash
go mod edit -replace github.com/signsecure/signsecure-go=./signsecure-go
go mod edit -require github.com/signsecure/signsecure-go@v0.0.0
```

## Check your balance

```go
package main

import (
    "context"
    "fmt"
    "log"

    signsecure "github.com/signsecure/signsecure-go"
)

func main() {
    client, err := signsecure.NewClient("")
    if err != nil { log.Fatal(err) }
    credits, err := client.Credits.GetBalance(context.Background())
    if err != nil { log.Fatal(err) }
    fmt.Println(credits.Context, credits.Balance)
}
```

The empty key reads `SIGNSECURE_API_KEY`. Pass `signsecure.WithWorkspaceID("slug:acme")` as the second argument to select a workspace with an All resources key.

An All resources key defaults to personal data. Omit the selector for keys
bound to a single scope. Check `context` for `personal`, `organization` or
`workspace_member` before making changes.

## Send a document

Follow the [full signing example](./examples/full-signing-workflow/main.go) with a test PDF. Set `SIGNER_EMAIL` to an address you control before running it.
Sending can use credits and notify recipients. The upload helper creates a draft,
then posts the signed form and PDF to storage. Send the draft only after the upload succeeds.

[Reusable workflows](https://docs.signpad.signsecure.in/docs/api-reference/reusable-workflows) let you publish a definition and
launch a document from it. Check the run's `dispatch` result to see whether
invitations went out. See the [SDK guide](https://docs.signpad.signsecure.in/docs/api-reference/sdks#coverage-and-retries)
for operations available through REST.

## Per-resource usage

```go
// Health (Check needs no auth; Info does)
status, _ := client.Health.Check(ctx)
info, _   := client.Health.Info(ctx)

// Envelopes
env, _   := client.Envelopes.Get(ctx, envelopeID)
page, _  := client.Envelopes.List(ctx, &signsecure.ListEnvelopesParams{Status: signsecure.EnvelopeStatusPending})
_, _      = client.Envelopes.Update(ctx, envelopeID, signsecure.UpdateEnvelopeRequest{Title: "New Title"})
_         = client.Envelopes.Delete(ctx, envelopeID)

// Recipients
recips, _ := client.Recipients.List(ctx, envelopeID)  // *Page[Recipient]
_          = client.Recipients.Remove(ctx, envelopeID, recipientID)
_, _       = client.Recipients.SendReminder(ctx, envelopeID, recipientID)

// Form fields (List/GetValues return *List[T] with Items + Total, not a page)
fields, _ := client.FormFields.List(ctx, envelopeID)
vals, _   := client.FormFields.GetValues(ctx, envelopeID)
_          = client.FormFields.DeleteAll(ctx, envelopeID)

// Templates
file, _   := signsecure.FileFromPath("nda.pdf")
tmpl, _   := client.Templates.CreateAndUpload(ctx, file, signsecure.CreateTemplateRequest{Name: "NDA", FileName: "nda.pdf"})
_, _       = client.Templates.CreateEnvelope(ctx, tmpl.ID, signsecure.CreateEnvelopeFromTemplateRequest{ /* ... */ })

// Reusable workflows
definitions, err := client.Workflows.List(ctx)

// Credits
bal, _    := client.Credits.GetBalance(ctx)
usage, _  := client.Credits.GetUsage(ctx, &signsecure.UsageParams{StartDate: "2026-06-01", EndDate: "2026-06-30"})
```

## Uploading PDFs

The upload is a presigned S3 multipart POST. The `CreateAndUpload` helpers handle
it for you; build the file with `FileFromPath`, `FileFromReader`, or
`FileFromBytes`:

```go
file, _ := signsecure.FileFromPath("contract.pdf")           // from disk
file    = signsecure.FileFromBytes("contract.pdf", pdfBytes) // from memory

env, err := client.Envelopes.CreateAndUpload(ctx, file, signsecure.CreateEnvelopeRequest{
    Title: "Master Services Agreement", // FileName defaults to file.Name
})
```

If the create succeeds but the S3 upload fails, the helper returns an
`*signsecure.UploadError` whose `ResourceID` is the created envelope/template
(the draft still exists). For an envelope, mint a fresh URL with `Envelopes.GenerateUploadURL` and
retry, or do the two steps manually with `Envelopes.Create` +
`upload.URL`/`upload.Fields`.

## Error handling

Retry guidance below applies only to GET requests. A 403 usage limit requires a quota or key change.

Every error the SDK returns satisfies `signsecure.Error` and is discoverable with
`errors.As`. HTTP errors decode the standard `{ code, message, details,
requestId, timestamp }` envelope.

```go
_, err := client.Envelopes.Get(ctx, "does-not-exist")
if err != nil {
    var notFound *signsecure.NotFoundError
    var rateLimited *signsecure.RateLimitError
    var validation *signsecure.ValidationError

    switch {
    case errors.As(err, &notFound):
        fmt.Println("no such envelope:", notFound.RequestID)
    case errors.As(err, &rateLimited):
        if rateLimited.StatusCode == 403 {
            fmt.Println("API key quota exhausted. Check the key's usage limit.")
        } else if rateLimited.RetryAfter > 0 {
            fmt.Println("Rate limited. Wait", rateLimited.RetryAfter)
        } else {
            fmt.Println("Rate limited. Back off before trying again.")
        }
    case errors.As(err, &validation):
        for field, msgs := range validation.FieldErrors() {
            fmt.Printf("  %s: %v\n", field, msgs)
        }
    default:
        // Or pull the underlying APIError regardless of subclass:
        if api, ok := signsecure.AsAPIError(err); ok {
            fmt.Printf("API error %d %s: %s\n", api.StatusCode, api.Code, api.Message)
        }
    }
}
```

The error hierarchy:

```
Error (interface)
├── APIError                     (any non-2xx; carries StatusCode, Code, Message, Details, RequestID, Timestamp)
│   ├── AuthenticationError      (401)
│   ├── PermissionError          (403, non-usage-limit)
│   ├── NotFoundError            (404)
│   ├── ValidationError          (400/422)
│   ├── ConflictError            (409)
│   ├── RateLimitError           (429, or 403 usage-limit; exposes RetryAfter)
│   └── ServerError              (5xx)                                          [retryable]
├── NetworkError                 (connection failure/DNS/reset)                 [retryable]
├── TimeoutError                 (per-request timeout exceeded)                 [retryable]
├── UploadError                  (presigned S3 upload failed; ResourceID set)
└── ConfigError                  (client misconfiguration at construction)
```

## Pagination

The four list methods — `Envelopes.List`, `Templates.List`,
`Credits.ListTransactions`, and `Recipients.List` — return a
`*signsecure.Page[T]` (with `Items` and `PageInfo`). The first three also expose
a `*Pager[T]` auto-pager (`ListPager` / `ListTransactionsPager`) that walks every
page transparently, re-issuing the request with your filters as it advances:

```go
// A single page:
page, _ := client.Envelopes.List(ctx, nil)
fmt.Println(page.Items, page.PageInfo.HasNext)

// Auto-paging across all pages:
pager := client.Envelopes.ListPager(ctx, &signsecure.ListEnvelopesParams{
    Status: signsecure.EnvelopeStatusPending,
})
for pager.Next() {
    env := pager.Current()
    fmt.Println(env.ID)
}
if err := pager.Err(); err != nil {
    log.Fatal(err)
}

// Or collect everything into a slice:
all, err := client.Templates.ListPager(ctx, nil).All()
```

> `FormFields.List` and `FormFields.GetValues` return a flat
> `*signsecure.List[T]` (`Items` + `Total`, no `PageInfo`) and are not paginated.

## Retries and timeouts

Each attempt has a 30-second timeout by default. The client retries GET requests
up to twice on transient failures such as HTTP 429, 5xx, timeouts or connection
errors. A 403 usage limit stops immediately. Writes and PDF uploads are
attempted once. If a send or launch times out, check for an existing document
before trying again. Keep the API error's `requestId` for support.

## Versioning

This SDK follows [Semantic Versioning](https://semver.org). The current version
is exported as `signsecure.VERSION` (`1.0.0`) and is sent on every request in the
`User-Agent` header. Breaking changes to the public Go API will only occur in a
new major version. See [CHANGELOG.md](./CHANGELOG.md) for release notes.

## License

[MIT](./LICENSE) © SignSecure
