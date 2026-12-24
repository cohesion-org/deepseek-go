package deepseek

import (
	"bufio"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const anthropicMessageStart = `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","content":[],"model":"deepseek-flash","usage":{"input_tokens":10,"output_tokens":1}}}`

// newAnthropicTestStream returns a stream of the given events, after a message_start event.
func newAnthropicTestStream(events ...string) *anthropicStream {
	events = append([]string{anthropicMessageStart}, events...)
	body := "data: " + strings.Join(events, "\n\ndata: ") + "\n\n"
	return &anthropicStream{reader: bufio.NewReader(strings.NewReader(body))}
}

func TestAnthropicStreamAccumulatesBlocks(t *testing.T) {
	stream := newAnthropicTestStream(
		`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"I need "}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"the weather."}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"sig-1"}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"Let me "}}`,
		`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"check."}}`,
		`{"type":"content_block_stop","index":1}`,
		`{"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{}}}`,
		`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":""}}`,
		`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"{\"location\": \"San"}}`,
		`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":" Francisco\", \"days\": 3}"}}`,
		`{"type":"content_block_stop","index":2}`,
		`{"type":"content_block_start","index":3,"content_block":{"type":"tool_use","id":"toolu_2","name":"get_time","input":{}}}`,
		`{"type":"content_block_stop","index":3}`,
		`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"input_tokens":10,"output_tokens":42}}`,
		`{"type":"message_stop"}`,
	)

	var last *AnthropicResponse
	for {
		response, err := stream.Recv()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		last = response
	}

	require.NotNil(t, last)
	assert.Equal(t, "tool_use", last.StopReason)
	assert.Equal(t, []interface{}{
		map[string]interface{}{"type": "thinking", "thinking": "I need the weather.", "signature": "sig-1"},
		map[string]interface{}{"type": "text", "text": "Let me check."},
		map[string]interface{}{"type": "tool_use", "id": "toolu_1", "name": "get_weather",
			"input": map[string]interface{}{"location": "San Francisco", "days": float64(3)}},
		map[string]interface{}{"type": "tool_use", "id": "toolu_2", "name": "get_time",
			"input": map[string]interface{}{}},
	}, last.Content)
}

func TestAnthropicStreamCutOffToolInput(t *testing.T) {
	stream := newAnthropicTestStream(
		`{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{}}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"location\": \"San"}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"max_tokens"},"usage":{"input_tokens":10,"output_tokens":42}}`,
		`{"type":"message_stop"}`,
	)
	for i := 0; i < 3; i++ {
		_, err := stream.Recv()
		require.NoError(t, err)
	}

	_, err := stream.Recv()
	require.ErrorContains(t, err, "error parsing tool input")

	// The rest of the stream can still be read.
	response, err := stream.Recv()
	require.NoError(t, err)
	assert.Equal(t, "max_tokens", response.StopReason)
}
