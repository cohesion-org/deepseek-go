package deepseek_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSpeechClient(t *testing.T, handler http.HandlerFunc) *deepseek.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(srv.URL+"/"))
	require.NoError(t, err)
	return client
}

func TestCreateSpeech_Request(t *testing.T) {
	filterOff := false
	audio := []byte{'R', 'I', 'F', 'F', 0x00, 0xff, '\n', 0x80}

	tests := []struct {
		name     string
		request  *deepseek.SpeechRequest
		wantBody string
	}{
		{
			name:     "text only",
			request:  &deepseek.SpeechRequest{Text: "hello"},
			wantBody: `{"text":"hello"}`,
		},
		{
			name: "all fields",
			request: &deepseek.SpeechRequest{
				Text:           "hello",
				VoiceID:        deepseek.VoiceTide,
				Format:         deepseek.SpeechFormatPCM,
				FilterMarkdown: &filterOff,
			},
			wantBody: `{"text":"hello","voice_id":"tide","format":"pcm","filter_markdown":false}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newSpeechClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/v1/tools/tts", r.URL.Path)
				assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				body, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				assert.JSONEq(t, tt.wantBody, string(body))
				_, err = w.Write(audio)
				assert.NoError(t, err)
			})

			stream, err := client.CreateSpeech(context.Background(), tt.request)
			require.NoError(t, err)
			got, err := io.ReadAll(stream)
			require.NoError(t, err)
			assert.Equal(t, audio, got)
			assert.NoError(t, stream.Close())
		})
	}
}

func TestCreateSpeech_StreamsAfterReturn(t *testing.T) {
	release := make(chan struct{})
	client := newSpeechClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte("first,"))
		assert.NoError(t, err)
		w.(http.Flusher).Flush()
		<-release
		_, err = w.Write([]byte("second"))
		assert.NoError(t, err)
	})

	stream, err := client.CreateSpeech(context.Background(), &deepseek.SpeechRequest{Text: "hello"})
	require.NoError(t, err)

	// The second chunk is only sent once CreateSpeech has returned.
	close(release)
	got, err := io.ReadAll(stream)
	require.NoError(t, err)
	assert.Equal(t, "first,second", string(got))
	assert.NoError(t, stream.Close())
}

func TestCreateSpeech_APIError(t *testing.T) {
	client := newSpeechClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})

	stream, err := client.CreateSpeech(context.Background(), &deepseek.SpeechRequest{Text: "hello"})
	assert.Nil(t, stream)
	var apiErr *deepseek.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
}

func TestCreateSpeech_InvalidRequest(t *testing.T) {
	client := newSpeechClient(t, func(http.ResponseWriter, *http.Request) {
		t.Error("no request should be sent")
	})

	_, err := client.CreateSpeech(context.Background(), nil)
	assert.EqualError(t, err, "request cannot be nil")

	_, err = client.CreateSpeech(context.Background(), &deepseek.SpeechRequest{})
	assert.EqualError(t, err, "text cannot be empty")
}
