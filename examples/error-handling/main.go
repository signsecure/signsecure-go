// Command error-handling demonstrates the SDK's typed error hierarchy and how to
// branch on specific error types with errors.As.
//
// It expects SIGNSECURE_API_KEY in the environment, then makes a request that is
// likely to fail (fetching a non-existent envelope) to show the handling pattern:
//
//	go run ./examples/error-handling
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/signsecure/signsecure-go"
)

// handle shows the recommended pattern for reacting to any error returned by a
// resource method: match the most specific type first with errors.As.
func handle(err error) {
	if err == nil {
		fmt.Println("ok")
		return
	}

	var (
		authErr  *signsecure.AuthenticationError
		permErr  *signsecure.PermissionError
		notFound *signsecure.NotFoundError
		valErr   *signsecure.ValidationError
		conflict *signsecure.ConflictError
		rateLim  *signsecure.RateLimitError
		srvErr   *signsecure.ServerError
		netErr   *signsecure.NetworkError
		timeout  *signsecure.TimeoutError
		upErr    *signsecure.UploadError
	)

	switch {
	case errors.As(err, &authErr):
		fmt.Println("auth failed:", authErr.Message)
	case errors.As(err, &permErr):
		fmt.Println("forbidden:", permErr.Message)
	case errors.As(err, &notFound):
		fmt.Printf("not found (requestId=%s): %s\n", notFound.RequestID, notFound.Message)
	case errors.As(err, &valErr):
		fmt.Println("validation failed:")
		for field, msgs := range valErr.FieldErrors() {
			fmt.Printf("  %s: %v\n", field, msgs)
		}
	case errors.As(err, &conflict):
		fmt.Println("conflict:", conflict.Message)
	case errors.As(err, &rateLim):
		if rateLim.StatusCode == 403 {
			fmt.Println("API key quota exhausted. Check the key's usage limit.")
		} else if rateLim.RetryAfter > 0 {
			fmt.Println("Rate limited. Wait", rateLim.RetryAfter)
		} else {
			fmt.Println("Rate limited. Back off before trying again.")
		}
	case errors.As(err, &srvErr):
		fmt.Println("server error:", srvErr.Message)
	case errors.As(err, &upErr):
		fmt.Printf("upload failed for %s: %s\n", upErr.ResourceID, upErr.Message)
	case errors.As(err, &netErr):
		fmt.Println("network error:", netErr.Message)
	case errors.As(err, &timeout):
		fmt.Println("timed out:", timeout.Message)
	default:
		if api, ok := signsecure.AsAPIError(err); ok {
			fmt.Printf("api error %d %s: %s\n", api.StatusCode, api.Code, api.Message)
		} else {
			fmt.Println("unexpected error:", err)
		}
	}
}

func main() {
	client, err := signsecure.NewClient("")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// A real request that should 404 (and therefore return *NotFoundError).
	_, err = client.Envelopes.Get(ctx, "env_does_not_exist")
	handle(err)

	// You can always reach the underlying envelope regardless of subclass.
	if api, ok := signsecure.AsAPIError(err); ok {
		fmt.Printf("requestId for support: %s\n", api.RequestID)
	}
}
