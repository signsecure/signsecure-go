// Command quickstart shows the 60-second setup: construct a client, verify
// connectivity with an unauthenticated health check, then create a draft
// envelope.
//
// Set SIGNSECURE_API_KEY in your environment before running:
//
//	export SIGNSECURE_API_KEY=signsecure_xxxxx
//	go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/signsecure/signsecure-go"
)

func main() {
	// The API key is read from SIGNSECURE_API_KEY when the first argument is
	// empty. Pass it explicitly to override.
	client, err := signsecure.NewClient("")
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}

	fmt.Println("SignSecure Go SDK", signsecure.VERSION)
	fmt.Println("Base URL:  ", client.BaseURL())
	fmt.Println("User-Agent:", client.UserAgent())

	ctx := context.Background()

	// health.Check needs no API key and is a good connectivity probe.
	health, err := client.Health.Check(ctx)
	if err != nil {
		log.Fatalf("health check failed: %v", err)
	}
	fmt.Printf("Server health: %s (API %s)\n", health.Status, health.Version)

	// Create a draft envelope (does not upload the PDF; see the
	// full-signing-workflow example for the upload step).
	env, err := client.Envelopes.Create(ctx, signsecure.CreateEnvelopeRequest{
		FileName: "contract.pdf",
		Title:    "Q3 Vendor Agreement",
	})
	if err != nil {
		log.Fatalf("create envelope failed: %v", err)
	}
	fmt.Println("Created envelope:", env.ID)
	fmt.Printf("Upload the PDF within %d seconds to %s\n", env.ExpiresIn, env.Upload.URL)
}
