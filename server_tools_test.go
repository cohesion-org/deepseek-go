package deepseek_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serverToolMessage is the assistant message of the web tools documentation, with citations.
const serverToolMessage = `{"role":"assistant","reasoning_content":"I have enough to answer","content":"The post is about Go.",
"server_tool_calls":[
 {"index":0,"reasoning_content":"","calls":[{"index":0,"id":"srvtoolu_rl_00_3f2a","type":"deepseek_read_url","kind":"read_link",
  "action":{"type":"read_link","url":"https://example.com/post"},"status":"completed",
  "page":{"url":"https://example.com/post","title":"Post","published_at":null},"signature":"q3J0b1RmZ1c4cE1x+/="}]},
 {"index":1,"reasoning_content":"Next, the author","calls":[
  {"index":0,"id":"srvtoolu_s_01_9c41","type":"deepseek_web_search","kind":"search",
   "action":{"type":"search","queries":["author"]},"status":"completed",
   "sources":[{"type":"url","url":"https://example.com/news","title":"News","snippet":"s","site_name":null,"site_icon":null,
    "published_at":"2026-01-02T03:04:05+00:00"}]},
  {"index":1,"id":"srvtoolu_s_01_img","type":"deepseek_web_search","kind":"image_search",
   "action":{"type":"search","queries":[]},"status":"completed","sources":[]},
  {"index":2,"id":"srvtoolu_ds_01_x","type":"deepseek_web_search","kind":"deep_search",
   "action":{"type":"find_in_page","url":"https://example.com/news","pattern":"333"},"status":"failed",
   "error":{"code":"unavailable"}}]}
]}`

func newBodyServer(t *testing.T, wantBody *map[string]any, body string) *deepseek.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		if wantBody != nil {
			assert.NoError(t, json.Unmarshal(got, wantBody))
		}
		_, err = w.Write([]byte(body))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(server.URL+"/"))
	require.NoError(t, err)
	return client
}

func userMessages() []deepseek.ChatCompletionMessage {
	return []deepseek.ChatCompletionMessage{{Role: constants.ChatMessageRoleUser, Content: "Hi"}}
}

const okChatBody = `{"id":"1","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`

func TestToolMarshalJSON(t *testing.T) {
	got, err := json.Marshal([]deepseek.Tool{{Type: deepseek.ToolTypeWebSearch}, {Type: deepseek.ToolTypeReadURL}})
	require.NoError(t, err)
	assert.JSONEq(t, `[{"type":"deepseek_web_search"},{"type":"deepseek_read_url"}]`, string(got))

	got, err = json.Marshal(deepseek.Tool{Type: "function", Function: deepseek.Function{Name: "f", Description: "d"}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"function","function":{"name":"f","description":"d"}}`, string(got))

	got, err = json.Marshal(&deepseek.Tool{Type: "function"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"function","function":{"name":"","description":""}}`, string(got))
}

func TestSafetyCheckInRequests(t *testing.T) {
	safety := &deepseek.SafetyCheck{Level: deepseek.SafetyLevelHigh}
	tools := []deepseek.Tool{{Type: deepseek.ToolTypeWebSearch}}
	want := map[string]any{"level": "high"}
	ctx := context.Background()

	var got map[string]any
	client := newBodyServer(t, &got, okChatBody)

	_, err := client.CreateChatCompletion(ctx, &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(), Tools: tools, SafetyCheck: safety,
	})
	require.NoError(t, err)
	assert.Equal(t, want, got["safety_check"])
	assert.Equal(t, []any{map[string]any{"type": "deepseek_web_search"}}, got["tools"])

	got = nil
	_, err = client.CreateChatCompletionWithImage(ctx, &deepseek.ChatCompletionRequestWithImage{
		Model: deepseek.DeepSeekFlash, SafetyCheck: safety,
	})
	require.NoError(t, err)
	assert.Equal(t, want, got["safety_check"])

	got = nil
	stream, err := client.CreateChatCompletionStream(ctx, &deepseek.StreamChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(), SafetyCheck: safety,
	})
	require.NoError(t, err)
	require.NoError(t, stream.Close())
	assert.Equal(t, want, got["safety_check"])

	got = nil
	stream, err = client.CreateChatCompletionStreamWithImage(ctx, &deepseek.StreamChatCompletionRequestWithImage{
		Model: deepseek.DeepSeekFlash, SafetyCheck: safety,
	})
	require.NoError(t, err)
	require.NoError(t, stream.Close())
	assert.Equal(t, want, got["safety_check"])
}

func TestServerToolCallsRoundTrip(t *testing.T) {
	client := newBodyServer(t, nil,
		`{"id":"1","choices":[{"index":0,"message":`+serverToolMessage+`,"finish_reason":"stop"}]}`)

	resp, err := client.CreateChatCompletion(context.Background(), &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(),
	})
	require.NoError(t, err)

	message, err := deepseek.MapMessageToChatCompletionMessage(resp.Choices[0].Message)
	require.NoError(t, err)
	got, err := json.Marshal(message)
	require.NoError(t, err)
	assert.JSONEq(t, serverToolMessage, string(got))

	got, err = json.Marshal(deepseek.ChatCompletionMessageWithImage{
		Role: message.Role, Content: message.Content, ReasoningContent: message.ReasoningContent,
		ServerToolCalls: message.ServerToolCalls,
	})
	require.NoError(t, err)
	assert.JSONEq(t, serverToolMessage, string(got))
}

func TestServerToolResponseFields(t *testing.T) {
	client := newBodyServer(t, nil, `{"id":"1","choices":[{"index":0,"message":{"role":"assistant","content":"abc",
		"refusal":"blocked",
		"annotations":[{"type":"url_citation","url_citation":{"url":"u","title":"t","start_index":0,"end_index":3}}]},
		"finish_reason":"content_filter"}],
		"usage":{"completion_tokens_details":{"reasoning_tokens":2,"safety_tokens":5},
		"server_tool_use":{"tool_search":1,"tool_fetch":2,"tool_image_search":3}}}`)

	resp, err := client.CreateChatCompletion(context.Background(), &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(),
	})
	require.NoError(t, err)
	assert.Equal(t, "content_filter", resp.Choices[0].FinishReason)
	assert.Equal(t, "blocked", resp.Choices[0].Message.Refusal)
	assert.Equal(t, []deepseek.Annotation{{
		Type:        "url_citation",
		URLCitation: &deepseek.URLCitation{URL: "u", Title: "t", EndIndex: 3},
	}}, resp.Choices[0].Message.Annotations)
	assert.Equal(t, 5, resp.Usage.CompletionTokensDetails.SafetyTokens)
	assert.Equal(t, &deepseek.ServerToolUse{ToolSearch: 1, ToolFetch: 2, ToolImageSearch: 3}, resp.Usage.ServerToolUse)
}

func TestChatCompletionGenerationFailure(t *testing.T) {
	const body = `{"error":{"message":"The model failed to generate a complete response. Please retry."},"usage":{"prompt_tokens":1}}`
	client := newBodyServer(t, nil, body)

	resp, err := client.CreateChatCompletion(context.Background(), &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(),
	})
	assert.Nil(t, resp)
	var apiErr *deepseek.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusOK, apiErr.StatusCode)
	assert.Equal(t, "The model failed to generate a complete response. Please retry.", apiErr.Message)
	assert.Equal(t, body, apiErr.ResponseBody)
}

func TestServerToolStream(t *testing.T) {
	const body = `data: {"id":"1","choices":[{"index":0,"delta":{},"server_tool_event":{"type":"step_reasoning_done","step":0}}]}

: keep-alive

data: {"id":"1","choices":[{"index":0,"delta":{},"server_tool_event":{"type":"call_started","step":0,"call":{"index":0,"id":"a","type":"deepseek_web_search","kind":"search","action":{"type":"search","queries":["q"]}}}}]}

data: {"id":"1","choices":[{"index":0,"delta":{"content":"","refusal":"blocked","server_tool_calls":[{"index":0,"calls":[{"index":0,"id":"a","type":"deepseek_web_search","kind":"search","action":{"type":"search","queries":["q"]},"status":"completed"}]}],"annotations":[{"type":"url_citation","url_citation":{"url":"u","title":"u","start_index":0,"end_index":1}}]},"finish_reason":"stop"}],"usage":{"server_tool_use":{"tool_search":1},"completion_tokens_details":{"safety_tokens":4}}}

data: [DONE]

`
	client := newBodyServer(t, nil, body)
	stream, err := client.CreateChatCompletionStream(context.Background(), &deepseek.StreamChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(),
	})
	require.NoError(t, err)
	defer func() { _ = stream.Close() }()

	chunk, err := stream.Recv()
	require.NoError(t, err)
	assert.Equal(t, &deepseek.ServerToolEvent{Type: "step_reasoning_done"}, chunk.Choices[0].ServerToolEvent)

	chunk, err = stream.Recv()
	require.NoError(t, err)
	event := chunk.Choices[0].ServerToolEvent
	require.NotNil(t, event)
	require.NotNil(t, event.Call)
	assert.Equal(t, "call_started", event.Type)
	assert.Equal(t, []string{"q"}, event.Call.Action.Queries)

	chunk, err = stream.Recv()
	require.NoError(t, err)
	delta := chunk.Choices[0].Delta
	require.Len(t, delta.ServerToolCalls, 1)
	assert.Nil(t, delta.ServerToolCalls[0].ReasoningContent)
	assert.Equal(t, "completed", delta.ServerToolCalls[0].Calls[0].Status)
	assert.Len(t, delta.Annotations, 1)
	assert.Equal(t, "blocked", delta.Refusal)
	assert.Equal(t, 1, chunk.Usage.ServerToolUse.ToolSearch)
	assert.Equal(t, 4, chunk.Usage.CompletionTokensDetails.SafetyTokens)

	_, err = stream.Recv()
	assert.ErrorIs(t, err, io.EOF)
}

func TestStreamGenerationFailure(t *testing.T) {
	const body = `data: {"id":"1","choices":[],"error":{"message":"failed"}}

`
	client := newBodyServer(t, nil, body)
	ctx := context.Background()

	chat, err := client.CreateChatCompletionStream(ctx, &deepseek.StreamChatCompletionRequest{
		Model: deepseek.DeepSeekFlash, Messages: userMessages(),
	})
	require.NoError(t, err)
	image, err := client.CreateChatCompletionStreamWithImage(ctx, &deepseek.StreamChatCompletionRequestWithImage{
		Model: deepseek.DeepSeekFlash,
	})
	require.NoError(t, err)

	for _, stream := range []deepseek.ChatCompletionStream{chat, image} {
		resp, err := stream.Recv()
		assert.Nil(t, resp)
		var apiErr *deepseek.APIError
		require.ErrorAs(t, err, &apiErr)
		assert.Equal(t, "failed", apiErr.Message)
		require.NoError(t, stream.Close())
	}
}

func TestFileContentItem(t *testing.T) {
	got, err := json.Marshal([]deepseek.ContentItem{
		{Type: "file", FileID: "file-api-1"},
		{Type: "file", FileData: "aGk=", FileName: "a.png"},
		{Type: "text", Text: "t"},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `[{"type":"file","file_id":"file-api-1"},
		{"type":"file","file_data":"aGk=","filename":"a.png"},{"type":"text","text":"t"}]`, string(got))
}

// A refused reply has empty content but keeps its server tool calls, which must still be passed back.
func TestMapMessageToChatCompletionMessage_ServerToolCallsOnly(t *testing.T) {
	steps := []deepseek.ServerToolStep{{Calls: []deepseek.ServerToolCall{{ID: "srvtoolu_1", Type: deepseek.ToolTypeWebSearch}}}}
	mapped, err := deepseek.MapMessageToChatCompletionMessage(deepseek.Message{
		Role:            deepseek.ChatMessageRoleAssistant,
		ServerToolCalls: steps,
	})
	require.NoError(t, err)
	assert.Equal(t, steps, mapped.ServerToolCalls)
}
