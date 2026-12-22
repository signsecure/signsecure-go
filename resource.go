package signsecure

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// This file holds helpers shared by the resource clients: path-segment escaping,
// list-query building, and the flat {items,total} list wrapper used by the two
// non-paginated form-field list endpoints.

// escapePath validates and percent-encodes one path segment (an ID), so values
// containing reserved characters cannot break out of the path or inject a query.
// It panics for empty, dot, or control-character segments.
func escapePath(segment string) string {
	if strings.TrimSpace(segment) == "" || segment == "." || segment == ".." || strings.IndexFunc(segment, unicode.IsControl) >= 0 {
		panic("path segment must be non-empty, non-dot, and contain no control characters")
	}
	return url.PathEscape(segment)
}

// ListParams holds the pagination parameters common to every paginated list
// endpoint (envelopes, templates, credit transactions). Zero values are omitted
// from the request, letting the server apply its defaults (page 1, limit 50).
type ListParams struct {
	// Page is the 1-indexed page to fetch (min 1). Omitted when zero.
	Page int
	// Limit is the number of items per page (min 1, max 100). Omitted when zero.
	Limit int
}

// applyTo writes the pagination params onto q. It is a no-op for zero values.
func (p ListParams) applyTo(q url.Values) {
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
}

// List is a flat, non-paginated list response of the form { items, total }. It
// is returned by FormFields.List and FormFields.GetValues, which report a total
// count but no PageInfo (and are therefore not auto-paged).
type List[T any] struct {
	// Items are the entries in the list.
	Items []T `json:"items"`
	// Total is the total number of items.
	Total int `json:"total"`
}
