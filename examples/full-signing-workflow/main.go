// Command full-signing-workflow illustrates the end-to-end signing flow:
// create + upload PDF -> add recipients -> add fields -> send -> poll status ->
// download the signed PDF.
//
// It expects SIGNSECURE_API_KEY and SIGNER_EMAIL in the environment and a path to a PDF as the
// first argument:
//
//	go run ./examples/full-signing-workflow ./contract.pdf
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/signsecure/signsecure-go"
)

func main() {
	pdfPath := "contract.pdf"
	if len(os.Args) > 1 {
		pdfPath = os.Args[1]
	}

	email := os.Getenv("SIGNER_EMAIL")
	if email == "" {
		log.Fatal("Set SIGNER_EMAIL to a test address you control")
	}
	client, err := signsecure.NewClient("")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// 1. Create the envelope AND upload the PDF in one call. The helper performs
	//    the presigned S3 POST for you and returns the created envelope.
	file, err := signsecure.FileFromPath(pdfPath)
	if err != nil {
		log.Fatal(err)
	}
	env, err := client.Envelopes.CreateAndUpload(ctx, file, signsecure.CreateEnvelopeRequest{
		FileName: file.Name,
		Title:    "Master Services Agreement",
		Workflow: &signsecure.WorkflowConfig{
			Mode:                  signsecure.WorkflowModeSequential,
			VerificationMethod:    signsecure.VerificationMethodEmailVerification,
			EmailNotifications:    signsecure.EmailNotificationAll,
			WhatsappNotifications: signsecure.WhatsappNotificationNone,
		},
	})
	if err != nil {
		// An *UploadError means the envelope was created but the file upload
		// failed; you can re-mint the URL with GenerateUploadURL and retry.
		var upErr *signsecure.UploadError
		if errors.As(err, &upErr) {
			log.Fatalf("upload failed for envelope %s: %v", upErr.ResourceID, err)
		}
		log.Fatal(err)
	}
	fmt.Println("Created + uploaded envelope:", env.ID)

	// 2. Add a signer and keep the returned ID for field assignment.
	added, err := client.Recipients.Add(ctx, env.ID, signsecure.AddRecipientsRequest{
		Recipients: []signsecure.RecipientInput{{
			Name:            "Jane Doe",
			Email:           email,
			Role:            signsecure.RecipientRoleSigner,
			SignatureMethod: signsecure.SignatureMethodElectronic,
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	signerID := added.Recipients[0].ID
	fmt.Println("Added signer:", signerID)

	// 3. Place a signature form field on page 1, assigned to that signer.
	if _, err := client.FormFields.Save(ctx, env.ID, signsecure.SaveFieldsRequest{
		Fields: []signsecure.FormFieldInput{{
			Type:        signsecure.FieldTypeSignature,
			FieldKey:    "sig_buyer",
			PageNumber:  1,
			X:           72,
			Y:           640,
			Width:       200,
			Height:      50,
			RecipientID: signerID,
		}},
	}); err != nil {
		log.Fatal(err)
	}

	// 4. Send the envelope to start the workflow.
	sent, err := client.Envelopes.Send(ctx, env.ID, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Sent; status=%s, %d recipient(s)\n", sent.Status, len(sent.Recipients))

	// 5. Poll signing progress until completion (bounded so the example exits).
	for i := 0; i < 3; i++ {
		progress, err := client.Envelopes.GetStatus(ctx, env.ID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Progress: %s (%.0f%%)\n", progress.Status, progress.Percentage)
		switch progress.Status {
		case signsecure.EnvelopeStatusCompleted:
			dl, err := client.Envelopes.GetDownloadURL(ctx, env.ID)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Signed PDF ready: %s\n", dl.FileName)
			return
		case signsecure.EnvelopeStatusRejected, signsecure.EnvelopeStatusExpired, signsecure.EnvelopeStatusFailed:
			return
		}
		time.Sleep(2 * time.Second)
	}
	fmt.Println("Check again later using the same envelope ID.")
}
