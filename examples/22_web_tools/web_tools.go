package deepseek_examples

import (
	"context"
	"log"
	"os"

	deepseek "github.com/cohesion-org/deepseek-go"
)

// WebTools demonstrates the web tools run by DeepSeek, a follow-up turn and the safety check.
func WebTools() {
	client := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
	ctx := context.Background()

	request := &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash,
		Tools: []deepseek.Tool{
			{Type: deepseek.ToolTypeWebSearch},
			{Type: deepseek.ToolTypeReadURL},
		},
		// Thinking is on by default, which turns web search into a longer deep thinking search.
		Thinking:    &deepseek.ThinkingConfig{Type: "disabled"},
		SafetyCheck: &deepseek.SafetyCheck{Level: deepseek.SafetyLevelHigh},
		Messages: []deepseek.ChatCompletionMessage{
			{Role: deepseek.ChatMessageRoleUser, Content: "Summarize https://example.com in one sentence."},
		},
	}
	response, err := client.CreateChatCompletion(ctx, request)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	printAnswer(response)

	// Pass the reply back with its ServerToolCalls, so the model still has the page.
	reply, err := deepseek.MapMessageToChatCompletionMessage(response.Choices[0].Message)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	request.Messages = append(request.Messages, reply, deepseek.ChatCompletionMessage{
		Role:    deepseek.ChatMessageRoleUser,
		Content: "Now search the web for who reserves that domain.",
	})
	response, err = client.CreateChatCompletion(ctx, request)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	printAnswer(response)
}

func printAnswer(response *deepseek.ChatCompletionResponse) {
	choice := response.Choices[0]
	if choice.FinishReason == "content_filter" {
		log.Println("Refused by the safety check", choice.Message.Refusal)
		return
	}
	for _, step := range choice.Message.ServerToolCalls {
		for _, call := range step.Calls {
			log.Println(call.Kind, call.Status, call.Action.Queries, call.Action.URL)
		}
	}
	log.Println(choice.Message.Content)
	for _, annotation := range choice.Message.Annotations {
		if annotation.URLCitation != nil {
			log.Println("Source:", annotation.URLCitation.URL)
		}
	}
}
