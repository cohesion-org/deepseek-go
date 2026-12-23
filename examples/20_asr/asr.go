package deepseek_examples

import (
	"context"
	"log"
	"os"

	deepseek "github.com/cohesion-org/deepseek-go"
)

// Transcribe demonstrates how to convert speech to text.
func Transcribe() {
	const path = "speech.wav"

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer func() { _ = file.Close() }()

	client := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
	ctx := context.Background()
	response, err := client.Transcribe(ctx, &deepseek.TranscriptionRequest{
		File:     file,
		FileName: path,
	})
	if err != nil {
		log.Fatalf("Error transcribing audio: %v", err)
	}

	log.Printf("%s (%d ms)\n", response.Text, response.DurationMs)
}
