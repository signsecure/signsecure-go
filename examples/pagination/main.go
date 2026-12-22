// Command pagination demonstrates both pagination styles: fetching a single
// Page[T] and walking every page with the Pager[T] auto-pager.
//
// It expects SIGNSECURE_API_KEY in the environment:
//
//	go run ./examples/pagination
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/signsecure/signsecure-go"
)

func main() {
	client, err := signsecure.NewClient("")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// --- Single page: List returns a *Page[T] with Items and PageInfo. ---
	page, err := client.Envelopes.List(ctx, &signsecure.ListEnvelopesParams{
		ListParams: signsecure.ListParams{Limit: 10},
		Status:     signsecure.EnvelopeStatusPending,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Page %d of %d — %d item(s), hasNext=%v\n",
		page.PageInfo.Page, page.PageInfo.TotalPages, len(page.Items), page.HasNext())
	for _, e := range page.Items {
		fmt.Printf("  %s  %-9s  %s\n", e.ID, e.Status, e.Title)
	}

	// --- Auto-pager: transparently walks every page. ---
	fmt.Println("\nAll envelopes (auto-paged):")
	pager := client.Envelopes.ListPager(ctx, nil)
	count := 0
	for pager.Next() {
		env := pager.Current()
		count++
		fmt.Printf("  %d. %s (%s)\n", count, env.Title, env.Status)
	}
	if err := pager.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total: %d envelope(s)\n", count)

	// --- Or collect everything into a slice with All(). ---
	txns, err := client.Credits.ListTransactionsPager(ctx, nil).All()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nCredit transactions across all pages: %d\n", len(txns))
}
