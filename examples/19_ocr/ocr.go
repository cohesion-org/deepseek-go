package deepseek_examples

import (
	"context"
	"log"
	"os"

	deepseek "github.com/cohesion-org/deepseek-go"
)

// OCR demonstrates how to recognize the text in a document or image.
func OCR() {
	const path = "document.pdf"

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer func() { _ = file.Close() }()

	client := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
	ctx := context.Background()
	response, err := client.OCR(ctx, &deepseek.OCRRequest{
		File:     file,
		FileName: path,
		Purpose:  deepseek.OCRPurposeTextRecognition,
	})
	if err != nil {
		log.Fatalf("Error recognizing text: %v", err)
	}

	for _, page := range response.Pages {
		log.Printf("Page %d (%s):\n%s\n", page.Index, page.FinishReason, page.Text)
	}
}
