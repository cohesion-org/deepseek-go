package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	utils "github.com/cohesion-org/deepseek-go/utils"
)

// Official DeepSeek Models
const (
	DeepSeekChat     = "deepseek-chat"     // Deprecated: Use DeepSeekFlash instead. The API routes it to deepseek-flash.
	DeepSeekCoder    = "deepseek-coder"    // Deprecated: Use DeepSeekFlash instead. The API routes it to deepseek-flash.
	DeepSeekReasoner = "deepseek-reasoner" // Deprecated: Use DeepSeekFlash instead. The API routes it to deepseek-flash.

	// Current models
	DeepSeekFlash = "deepseek-flash" // DeepSeek V4.1 Flash; always serves the latest Flash version.
	DeepSeekV4Pro = "deepseek-v4-pro"

	// DeepSeekV4Flash was retired on 2026-09-10; the API temporarily routes it to deepseek-flash.
	//
	// Deprecated: Use DeepSeekFlash instead.
	DeepSeekV4Flash = "deepseek-v4-flash"
)

// External Models that can be used with the API
const (
	AzureDeepSeekR1                     = "DeepSeek-R1"                            // Azure model for DeepSeek R1
	OpenRouterDeepSeekR1                = "deepseek/deepseek-r1"                   // OpenRouter model for DeepSeek R1
	OpenRouterDeepSeekR1DistillLlama70B = "deepseek/deepseek-r1-distill-llama-70b" // DeepSeek R1 Distill Llama 70B
	OpenRouterDeepSeekR1DistillLlama8B  = "deepseek/deepseek-r1-distill-llama-8b"  // DeepSeek R1 Distill Llama 8B
	OpenRouterDeepSeekR1DistillQwen14B  = "deepseek/deepseek-r1-distill-qwen-14b"  // DeepSeek R1 Distill Qwen 14B
	OpenRouterDeepSeekR1DistillQwen1_5B = "deepseek/deepseek-r1-distill-qwen-1.5b" // DeepSeek R1 Distill Qwen 1.5B
	OpenRouterDeepSeekR1DistillQwen32B  = "deepseek/deepseek-r1-distill-qwen-32b"  // DeepSeek R1 Distill Qwen 32B
	MiniMaxM4                           = "MiniMax-M4"
	MiniMaxM3_1Flash                    = "MiniMax-M3.1-Flash"
	MiniMaxM3                           = "MiniMax-M3"
	MiniMaxM2_7                         = "MiniMax-M2.7" // Deprecated: Use MiniMaxM3_1Flash or MiniMaxM3 for new requests.
	MiniMaxBaseURL                      = "https://api.minimax.io/v1/"
	MiniMaxCNBaseURL                    = "https://api.minimaxi.com/v1/"
	MiniMaxAnthropicAPIBaseURL          = "https://api.minimax.io/anthropic"
	MiniMaxCNAnthropicAPIBaseURL        = "https://api.minimaxi.com/anthropic"
)

// Model represents a model that can be used with the API
type Model struct {
	ID      string `json:"id"`       //The id of the model (string)
	Object  string `json:"object"`   //The object of the model (string)
	OwnedBy string `json:"owned_by"` //The owner of the model(usually deepseek)
}

// APIModels represents the response from the API endpoint.
type APIModels struct {
	Object string  `json:"object"` // Object (string)
	Data   []Model `json:"data"`   // List of Models
}

// ListAllModels sends a request to the API to get all available models.
func ListAllModels(c *Client, ctx context.Context) (*APIModels, error) {
	baseURL := resolveBaseURL(c.BaseURL, "https://api.deepseek.com/")

	req, err := utils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(baseURL).
		SetPath("models").
		BuildGet(ctx)

	if err != nil {
		return nil, fmt.Errorf("error building request: %w", err)
	}

	resp, err := HandleNormalRequest(*c, req)

	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 400 {
		return nil, HandleAPIError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var models APIModels
	if err := json.Unmarshal(body, &models); err != nil {
		return nil, fmt.Errorf("failed to parse response JSON: %w", err)
	}
	return &models, nil
}
