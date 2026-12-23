package deepseek_examples

import (
	"context"
	"log"
	"os"
	"strings"

	deepseek "github.com/cohesion-org/deepseek-go"
)

// Files demonstrates how to upload a file, ask about it and delete it.
func Files() {
	client := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
	ctx := context.Background()

	// Use FilePurposeTextRecognition or FilePurposeRichLayoutRecognition for PDF, Word and PowerPoint files.
	file, err := client.UploadFile(ctx, &deepseek.FileUploadRequest{
		File:                strings.NewReader("The secret word is pelican."),
		FileName:            "note.txt",
		Purpose:             deepseek.FilePurposeUserData,
		ExpiresAfterSeconds: 3600,
	})
	if err != nil {
		log.Fatalf("Error uploading file: %v", err)
	}
	defer func() {
		if _, err := client.DeleteFile(ctx, file.ID); err != nil {
			log.Printf("Error deleting file: %v", err)
		}
	}()

	response, err := client.CreateChatCompletionWithImage(ctx, &deepseek.ChatCompletionRequestWithImage{
		Model: deepseek.DeepSeekFlash,
		Messages: []deepseek.ChatCompletionMessageWithImage{{
			Role: deepseek.ChatMessageRoleUser,
			Content: []deepseek.ContentItem{
				{Type: "file", FileID: file.ID},
				{Type: "text", Text: "What is the secret word?"},
			},
		}},
	})
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	log.Println(response.Choices[0].Message.Content)
}
