package deepseek_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTranscribe_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/tools/asr", r.URL.Path)
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}
		assert.Empty(t, r.MultipartForm.Value)
		assert.Len(t, r.MultipartForm.File, 1)

		file, header, err := r.FormFile("file")
		if !assert.NoError(t, err) {
			return
		}
		content, err := io.ReadAll(file)
		assert.NoError(t, err)
		assert.Equal(t, "speech.wav", header.Filename)
		assert.Equal(t, "RIFF test", string(content))

		_, _ = w.Write([]byte(`{"request_id":"req-1","text":"hello","duration_ms":3200}`))
	}))
	defer srv.Close()

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(srv.URL+"/"))
	require.NoError(t, err)

	resp, err := client.Transcribe(context.Background(), &deepseek.TranscriptionRequest{
		File:     strings.NewReader("RIFF test"),
		FileName: "speech.wav",
	})
	require.NoError(t, err)
	assert.Equal(t, &deepseek.TranscriptionResponse{RequestID: "req-1", Text: "hello", DurationMs: 3200}, resp)
}

func TestTranscribe_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"too many requests"}}`))
	}))
	defer srv.Close()

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(srv.URL+"/"))
	require.NoError(t, err)

	resp, err := client.Transcribe(context.Background(), &deepseek.TranscriptionRequest{
		File:     strings.NewReader("RIFF test"),
		FileName: "speech.wav",
	})
	assert.Nil(t, resp)

	var apiErr *deepseek.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
	assert.Equal(t, "Rate limit exceeded", apiErr.Message)
}

func TestTranscribe_Validation(t *testing.T) {
	client := deepseek.NewClient("test-token")

	tests := []struct {
		name    string
		request *deepseek.TranscriptionRequest
		err     string
	}{
		{"nil request", nil, "request cannot be nil"},
		{"nil file", &deepseek.TranscriptionRequest{FileName: "a.wav"}, "file cannot be nil"},
		{"empty file name", &deepseek.TranscriptionRequest{File: strings.NewReader("x")}, "file name cannot be empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.Transcribe(context.Background(), tt.request)
			assert.EqualError(t, err, tt.err)
		})
	}
}
