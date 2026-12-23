package deepseek

import (
	"context"
	"fmt"
	"io"

	utils "github.com/cohesion-org/deepseek-go/utils"
)

// Voices supported by the Text to Speech API.
const (
	VoiceStella = "stella" // Female voice (default)
	VoiceTide   = "tide"   // Male voice
)

// Audio formats supported by the Text to Speech API.
const (
	SpeechFormatWAV = "wav" // WAV audio (default)
	SpeechFormatPCM = "pcm" // Raw 16-bit mono PCM at 24 kHz
)

// SpeechRequest represents the request body for a Text to Speech API call.
type SpeechRequest struct {
	Text           string `json:"text"`                      //The text to read, at most 10,000 billed characters.
	VoiceID        string `json:"voice_id,omitempty"`        //The voice to use. Defaults to VoiceStella.
	Format         string `json:"format,omitempty"`          //The audio format. Defaults to SpeechFormatWAV.
	FilterMarkdown *bool  `json:"filter_markdown,omitempty"` //Whether to remove Markdown formatting before reading. Defaults to true.
}

// speechStream is the audio response body. It keeps the request context alive until Close.
type speechStream struct {
	io.ReadCloser
	cancel context.CancelFunc // Cancel function for the context.
}

// Close terminates the stream.
func (s *speechStream) Close() error {
	defer s.cancel()
	if err := s.ReadCloser.Close(); err != nil {
		return fmt.Errorf("failed to close response body: %w", err)
	}
	return nil
}

// CreateSpeech converts text to speech and returns the audio as it is synthesized. The caller must Close it.
//
// The client timeout covers reading the audio too, so raise it for long texts.
// If synthesis fails after the audio has started, the API cuts the response off,
// so treat a read error or an unexpectedly short body as a failure.
// WAV output is streamed, so the size fields in its header are placeholders.
func (c *Client) CreateSpeech(
	ctx context.Context,
	request *SpeechRequest,
) (io.ReadCloser, error) {
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}
	if request.Text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	ctx, cancel, err := getTimeoutContext(ctx, c.Timeout)
	if err != nil {
		return nil, fmt.Errorf("error getting timeout context: %w", err)
	}

	req, err := utils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(resolveBaseURL(c.BaseURL, "https://api.deepseek.com/")).
		SetPath("v1/tools/tts").
		SetBodyFromStruct(request).
		BuildStream(ctx)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("error building request: %w", err)
	}

	resp, err := HandleNormalRequest(*c, req)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("error sending request: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer cancel()
		return nil, HandleAPIError(resp)
	}

	return &speechStream{ReadCloser: resp.Body, cancel: cancel}, nil
}
