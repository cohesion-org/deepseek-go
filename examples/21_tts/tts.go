package deepseek_examples

import (
	"context"
	"io"
	"log"
	"os"

	deepseek "github.com/cohesion-org/deepseek-go"
)

// TextToSpeech demonstrates how to convert text to speech and save it as speech.wav.
func TextToSpeech() {
	client := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
	ctx := context.Background()
	audio, err := client.CreateSpeech(ctx, &deepseek.SpeechRequest{
		Text:    "Hello from DeepSeek.",
		VoiceID: deepseek.VoiceStella,
		Format:  deepseek.SpeechFormatWAV,
	})
	if err != nil {
		log.Fatalf("Error creating speech: %v", err)
	}
	defer func() { _ = audio.Close() }()

	file, err := os.Create("speech.wav")
	if err != nil {
		log.Fatalf("Error creating file: %v", err)
	}

	if _, err := io.Copy(file, audio); err != nil {
		log.Fatalf("Error saving speech: %v", err)
	}
	if err := file.Close(); err != nil {
		log.Fatalf("Error saving speech: %v", err)
	}
	log.Println("Saved speech.wav")
}
