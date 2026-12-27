package deepseek_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/stretchr/testify/require"
)

func TestAnthropicStreamGenerationError(t *testing.T) {
	const failure = `{"type":"error","error":{"type":"api_error","message":"generation interrupted"},"usage":{"output_tokens":1}}`
	const start = "event: message_start\ndata: " + `{"type":"message_start","message":{"id":"msg_1"}}` + "\n\n"
	for _, tt := range []struct {
		name, prefix, data string
	}{
		{"after message start", start, "data: "},
		{"first event without space", "", "data:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := tt.prefix + "event: error\n" + tt.data + failure + "\n\n"
			client := deepseek.NewAnthropicClient("test-token")
			client.BaseURL = newBodyServer(t, nil, body).BaseURL
			stream, err := client.CreateAnthropicMessageStream(context.Background(), &deepseek.AnthropicRequest{
				Model: deepseek.DeepSeekFlash, MaxTokens: 10,
			})
			require.NoError(t, err)
			defer func() { _ = stream.Close() }()

			if tt.prefix != "" {
				first, err := stream.Recv()
				require.NoError(t, err)
				require.Equal(t, "msg_1", first.ID)
			}

			resp, err := stream.Recv()
			var apiErr *deepseek.APIError
			require.ErrorAs(t, err, &apiErr)
			require.Nil(t, resp)
			require.Equal(t, http.StatusOK, apiErr.StatusCode)
			require.Equal(t, "generation interrupted", apiErr.Message)
			require.Equal(t, failure, apiErr.ResponseBody)
		})
	}
}
