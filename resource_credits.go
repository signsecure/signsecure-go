package signsecure

import (
	"context"
	"net/http"
	"net/url"
)

// CreditsClient groups the credit operations: get the balance, list ledger
// transactions, and read usage over a date range. Access it via Client.Credits.
type CreditsClient struct {
	client *Client
}

// ListTransactionsParams are the optional filters and pagination controls for
// Credits.ListTransactions. All fields are optional; zero values are omitted.
type ListTransactionsParams struct {
	ListParams
	// Type filters to transactions of the given type (consume, add, refund).
	Type CreditTransactionType
}

func (p *ListTransactionsParams) query() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	p.applyTo(q)
	if p.Type != "" {
		q.Set("type", string(p.Type))
	}
	return q
}

// UsageParams are the optional date-range filters for Credits.GetUsage. Dates
// are YYYY-MM-DD strings; leave a field empty to use the server default range.
type UsageParams struct {
	// StartDate is the inclusive start of the range (YYYY-MM-DD).
	StartDate string
	// EndDate is the inclusive end of the range (YYYY-MM-DD).
	EndDate string
}

func (p *UsageParams) query() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	if p.StartDate != "" {
		q.Set("startDate", p.StartDate)
	}
	if p.EndDate != "" {
		q.Set("endDate", p.EndDate)
	}
	return q
}

// GetBalance returns the current credit balance for the API key. It calls
// GET /credits/balance. The response shape varies by the key's context (personal
// vs. organization owner/member); inspect CreditBalance.Context and the
// IsPersonal / IsOrganizationOwner / IsOrganizationMember helpers to interpret it.
//
// It returns the decoded *CreditBalance. It may raise the standard
// auth/rate-limit/server/transport errors.
func (r *CreditsClient) GetBalance(ctx context.Context) (*CreditBalance, error) {
	var out CreditBalance
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/credits/balance",
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTransactions returns a single page of credit ledger transactions matching
// params. It calls GET /credits/transactions. Pass nil for params to fetch the
// first page with defaults.
//
// It returns a *Page[CreditTransaction]. To walk every page automatically, use
// ListTransactionsPager. It may raise ValidationError (400/422) and the standard
// auth/rate-limit/server/transport errors.
func (r *CreditsClient) ListTransactions(ctx context.Context, params *ListTransactionsParams) (*Page[CreditTransaction], error) {
	var page Page[CreditTransaction]
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/credits/transactions",
		query:  params.query(),
	}, &page)
	if err != nil {
		return nil, err
	}
	return &page, nil
}

// ListTransactionsPager returns an auto-pager that transparently walks every
// page of credit transactions matching params, starting at params.Page (default
// 1). Pass nil for params to iterate all transactions with defaults. See Pager
// for usage.
func (r *CreditsClient) ListTransactionsPager(ctx context.Context, params *ListTransactionsParams) *Pager[CreditTransaction] {
	start := 1
	if params != nil && params.Page > 0 {
		start = params.Page
	}
	return newPager(ctx, start, func(ctx context.Context, page int) (*Page[CreditTransaction], error) {
		p := cloneTransactionParams(params)
		p.Page = page
		return r.ListTransactions(ctx, p)
	})
}

func cloneTransactionParams(p *ListTransactionsParams) *ListTransactionsParams {
	if p == nil {
		return &ListTransactionsParams{}
	}
	cp := *p
	return &cp
}

// GetUsage returns credit usage totals and a per-category breakdown over a date
// range. It calls GET /credits/usage. Pass nil for params to use the server's
// default range.
//
// It returns the decoded *CreditUsage. It may raise ValidationError (400/422,
// e.g. malformed dates) and the standard auth/rate-limit/server/transport errors.
func (r *CreditsClient) GetUsage(ctx context.Context, params *UsageParams) (*CreditUsage, error) {
	var out CreditUsage
	err := r.client.transport.do(ctx, request{
		method: http.MethodGet,
		path:   "/credits/usage",
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
