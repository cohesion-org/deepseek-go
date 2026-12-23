package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	utils "github.com/cohesion-org/deepseek-go/utils"
)

// TranscriptionRequest is a request to transcribe speech to text.
type TranscriptionRequest struct {
	File     io.Reader //16-bit PCM WAV or Ogg Opus audio, up to 8 MiB and 120 seconds.
	FileName string    //The name of the file.
}

// TranscriptionResponse represents the response from the Speech to Text endpoint.
type TranscriptionResponse struct {
	RequestID  string `json:"request_id"`  //The ID of the request.
	Text       string `json:"text"`        //The transcript.
	DurationMs int    `json:"duration_ms"` //The duration of the audio in milliseconds.
}

// Transcribe uploads an audio file and returns its transcript.
// The language is detected automatically.
func (c *Client) Transcribe(ctx context.Context, request *TranscriptionRequest) (*TranscriptionResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}
	if request.File == nil {
		return nil, fmt.Errorf("file cannot be nil")
	}
	if request.FileName == "" {
		return nil, fmt.Errorf("file name cannot be empty")
	}

	ctx, tcancel, err := getTimeoutContext(ctx, c.Timeout)
	if err != nil {
		return nil, fmt.Errorf("error getting timeout context: %w", err)
	}
	defer tcancel()

	baseURL := resolveBaseURL(c.BaseURL, "https://api.deepseek.com/")

	req, err := utils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(baseURL).
		SetPath("v1/tools/asr").
		BuildMultipart(ctx, nil,
			utils.FormFile{FieldName: "file", FileName: request.FileName, Reader: request.File})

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

	var transcription TranscriptionResponse
	if err := json.Unmarshal(body, &transcription); err != nil {
		return nil, fmt.Errorf("failed to parse response JSON: %w", err)
	}
	return &transcription, nil
}
