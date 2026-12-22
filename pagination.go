package signsecure

import "context"

// This file provides the generic pagination primitives reused by every
// paginated list method (envelopes.List, templates.List, credits.ListTransactions,
// recipients.List). A list method returns a *Page[T] and, via Pager, exposes an
// auto-paging iterator that transparently walks every page.

// Page is a single page of a paginated list response. It carries the decoded
// items plus the PageInfo pagination metadata.
type Page[T any] struct {
	// Items are the entries on this page.
	Items []T `json:"items"`
	// PageInfo is the pagination metadata for this page.
	PageInfo PageInfo `json:"pageInfo"`
}

// HasNext reports whether a subsequent page exists.
func (p *Page[T]) HasNext() bool { return p.PageInfo.HasNext }

// fetchPageFunc fetches the page at the given 1-indexed page number, reusing the
// caller's original filters and limit. Resource list methods supply this closure
// to newPager so the Pager can advance across pages.
type fetchPageFunc[T any] func(ctx context.Context, page int) (*Page[T], error)

// Pager walks every page of a paginated list, starting from the caller's initial
// page and advancing while PageInfo.HasNext is true. It re-issues the underlying
// request (same filters and limit) for each page. Errors from any page fetch are
// surfaced (not swallowed) and stop iteration.
//
// Typical usage:
//
//	pager := client.Envelopes.ListPager(ctx, params)
//	for pager.Next() {
//	    env := pager.Current()
//	    // ...
//	}
//	if err := pager.Err(); err != nil { ... }
type Pager[T any] struct {
	ctx       context.Context
	fetch     fetchPageFunc[T]
	nextPage  int
	page      *Page[T]
	idx       int
	current   T
	err       error
	exhausted bool
}

// newPager builds a Pager that begins at startPage (1-indexed) and uses fetch to
// retrieve each page.
func newPager[T any](ctx context.Context, startPage int, fetch fetchPageFunc[T]) *Pager[T] {
	if startPage < 1 {
		startPage = 1
	}
	return &Pager[T]{ctx: ctx, fetch: fetch, nextPage: startPage}
}

// Next advances the Pager to the next item, fetching the next page as needed. It
// returns true when a new item is available in Current, and false when iteration
// is complete or an error occurred (check Err). Next never returns partial pages:
// it transparently crosses page boundaries.
func (p *Pager[T]) Next() bool {
	if p.err != nil {
		return false
	}
	// Advance within the current page if items remain.
	if p.page != nil && p.idx < len(p.page.Items) {
		p.current = p.page.Items[p.idx]
		p.idx++
		return true
	}
	// Current page exhausted; fetch the next one if available.
	if p.exhausted {
		return false
	}
	if p.page != nil && !p.page.PageInfo.HasNext {
		p.exhausted = true
		return false
	}

	page, err := p.fetch(p.ctx, p.nextPage)
	if err != nil {
		p.err = err
		return false
	}
	p.page = page
	p.idx = 0
	p.nextPage++
	if len(page.Items) == 0 {
		p.exhausted = true
		return false
	}
	p.current = page.Items[p.idx]
	p.idx++
	return true
}

// Current returns the item produced by the most recent successful call to Next.
// It is only valid after Next has returned true.
func (p *Pager[T]) Current() T { return p.current }

// Err returns the first error encountered during iteration, or nil if iteration
// completed without error.
func (p *Pager[T]) Err() error { return p.err }

// All eagerly walks every remaining page and returns all items in one slice. It
// is a convenience over the Next/Current loop; prefer the loop for very large
// result sets to avoid buffering everything in memory.
func (p *Pager[T]) All() ([]T, error) {
	var out []T
	for p.Next() {
		out = append(out, p.Current())
	}
	return out, p.Err()
}
