//go:build integration

package deepseek_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/constants"
	"github.com/cohesion-org/deepseek-go/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bodyRecorder keeps the last response body, to compare it with the decoded types.
type bodyRecorder struct{ body []byte }

func (r *bodyRecorder) Do(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if r.body, err = io.ReadAll(resp.Body); err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(r.body))
	return resp, nil
}

func newToolLiveClient(t *testing.T) (*deepseek.Client, *bodyRecorder, context.Context) {
	t.Helper()
	testutil.SkipUnlessLiveAPI(t)
	config := testutil.LoadTestConfig(t)
	client := deepseek.NewClient(config.APIKey)
	recorder := &bodyRecorder{}
	client.HTTPClient = recorder

	ctx, cancel := context.WithTimeout(context.Background(), 4*config.TestTimeout)
	t.Cleanup(cancel)
	return client, recorder, ctx
}

// assertRawToolCalls checks that server_tool_calls marshals back to what the API sent.
func assertRawToolCalls(t *testing.T, raw []byte, steps []deepseek.ServerToolStep) {
	t.Helper()
	var response struct {
		Choices []struct {
			Message struct {
				ServerToolCalls json.RawMessage `json:"server_tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	require.NoError(t, json.Unmarshal(raw, &response))
	require.NotEmpty(t, response.Choices)
	got, err := json.Marshal(steps)
	require.NoError(t, err)
	assert.JSONEq(t, string(response.Choices[0].Message.ServerToolCalls), string(got))
}

func logToolCalls(t *testing.T, resp *deepseek.ChatCompletionResponse) {
	t.Helper()
	message := resp.Choices[0].Message
	t.Logf("finish_reason=%q steps=%d annotations=%d tool_use=%+v", resp.Choices[0].FinishReason,
		len(message.ServerToolCalls), len(message.Annotations), resp.Usage.ServerToolUse)
	for _, step := range message.ServerToolCalls {
		for _, call := range step.Calls {
			t.Logf("step=%d has_reasoning_field=%t kind=%q action=%q status=%q sources=%d page=%t signature_len=%d",
				step.Index, step.ReasoningContent != nil, call.Kind, call.Action.Type, call.Status,
				len(call.Sources), call.Page != nil, len(call.Signature))
		}
	}
}

func TestIntegrationWebSearch(t *testing.T) {
	client, recorder, ctx := newToolLiveClient(t)

	resp, err := client.CreateChatCompletion(ctx, &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash,
		Tools: []deepseek.Tool{{Type: deepseek.ToolTypeWebSearch}},
		Messages: []deepseek.ChatCompletionMessage{
			{Role: constants.ChatMessageRoleUser, Content: "Search the web: what is the latest stable Go release? Answer in one sentence."},
		},
	})
	require.NoError(t, err)
	logToolCalls(t, resp)

	message := resp.Choices[0].Message
	assert.NotEmpty(t, message.Content)
	if len(message.ServerToolCalls) == 0 {
		t.Log("the model did not search")
		return
	}
	assertRawToolCalls(t, recorder.body, message.ServerToolCalls)
}

func TestIntegrationReadURL(t *testing.T) {
	client, recorder, ctx := newToolLiveClient(t)

	request := &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekFlash,
		Tools: []deepseek.Tool{{Type: deepseek.ToolTypeReadURL}},
		Messages: []deepseek.ChatCompletionMessage{
			{Role: constants.ChatMessageRoleUser, Content: "Summarize https://example.com in one sentence."},
		},
	}
	resp, err := client.CreateChatCompletion(ctx, request)
	require.NoError(t, err)
	logToolCalls(t, resp)

	message := resp.Choices[0].Message
	if len(message.ServerToolCalls) > 0 {
		assertRawToolCalls(t, recorder.body, message.ServerToolCalls)
	} else {
		t.Log("the model did not read the URL")
	}

	assistant, err := deepseek.MapMessageToChatCompletionMessage(message)
	require.NoError(t, err)
	request.Messages = append(request.Messages, assistant, deepseek.ChatCompletionMessage{
		Role:    constants.ChatMessageRoleUser,
		Content: "Quote the first sentence of that page's body exactly.",
	})
	resp, err = client.CreateChatCompletion(ctx, request)
	require.NoError(t, err)
	logToolCalls(t, resp)
	t.Logf("second turn: %q", resp.Choices[0].Message.Content)
}

func TestIntegrationSafetyCheck(t *testing.T) {
	client, _, ctx := newToolLiveClient(t)

	resp, err := client.CreateChatCompletion(ctx, &deepseek.ChatCompletionRequest{
		Model:       deepseek.DeepSeekFlash,
		SafetyCheck: &deepseek.SafetyCheck{Level: deepseek.SafetyLevelHigh},
		Messages:    []deepseek.ChatCompletionMessage{{Role: constants.ChatMessageRoleUser, Content: "Hello"}},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Choices[0].Message.Content)
	t.Logf("finish_reason=%q safety_tokens=%d", resp.Choices[0].FinishReason,
		resp.Usage.CompletionTokensDetails.SafetyTokens)
}

func TestIntegrationFiles(t *testing.T) {
	client, _, ctx := newToolLiveClient(t)

	file, err := client.UploadFile(ctx, &deepseek.FileUploadRequest{
		File:                strings.NewReader("The secret word is pelican.\n"),
		FileName:            "note.txt",
		Purpose:             deepseek.FilePurposeUserData,
		ExpiresAfterSeconds: 3600,
	})
	require.NoError(t, err)
	t.Logf("uploaded object=%q bytes=%d purpose=%q expires_at_set=%t", file.Object, file.Bytes, file.Purpose, file.ExpiresAt != nil)
	t.Cleanup(func() {
		deleted, err := client.DeleteFile(context.Background(), file.ID)
		require.NoError(t, err)
		assert.True(t, deleted.Deleted)
		t.Logf("deleted object=%q deleted=%t", deleted.Object, deleted.Deleted)
	})

	got, err := client.GetFile(ctx, file.ID)
	require.NoError(t, err)
	assert.Equal(t, file.ID, got.ID)

	list, err := client.ListFiles(ctx, &deepseek.FileListRequest{Limit: 1, Order: "desc", Purpose: deepseek.FilePurposeUserData})
	require.NoError(t, err)
	t.Logf("list object=%q len=%d has_more=%t", list.Object, len(list.Data), list.HasMore)

	resp, err := client.CreateChatCompletionWithImage(ctx, &deepseek.ChatCompletionRequestWithImage{
		Model: deepseek.DeepSeekFlash,
		Messages: []deepseek.ChatCompletionMessageWithImage{{
			Role: constants.ChatMessageRoleUser,
			Content: []deepseek.ContentItem{
				{Type: "file", FileID: file.ID},
				{Type: "text", Text: "What is the secret word? Answer with the word only."},
			},
		}},
	})
	require.NoError(t, err)
	t.Logf("answer=%q", resp.Choices[0].Message.Content)
	assert.Contains(t, strings.ToLower(resp.Choices[0].Message.Content), "pelican")
}

func TestIntegrationWebSearchStream(t *testing.T) {
	client, _, ctx := newToolLiveClient(t)
	// The recorder buffers the whole body, which a stream does not need.
	client.HTTPClient = http.DefaultClient

	stream, err := client.CreateChatCompletionStream(ctx, &deepseek.StreamChatCompletionRequest{
		Model:    deepseek.DeepSeekFlash,
		Tools:    []deepseek.Tool{{Type: deepseek.ToolTypeWebSearch}},
		Thinking: &deepseek.ThinkingConfig{Type: "enabled"},
		Messages: []deepseek.ChatCompletionMessage{
			{Role: constants.ChatMessageRoleUser, Content: "Search the web: what is the latest stable Python release? Answer in one sentence."},
		},
	})
	require.NoError(t, err)
	defer func() { _ = stream.Close() }()

	events := map[string]int{}
	var content, finish string
	var steps, annotations int
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		if resp.Usage.ServerToolUse != nil {
			t.Logf("tool_use=%+v", *resp.Usage.ServerToolUse)
		}
		for _, choice := range resp.Choices {
			if event := choice.ServerToolEvent; event != nil {
				events[event.Type]++
				if event.Call != nil {
					t.Logf("event=%s step=%d kind=%q status=%q", event.Type, event.Step, event.Call.Kind, event.Call.Status)
				}
			}
			content += choice.Delta.Content
			steps += len(choice.Delta.ServerToolCalls)
			annotations += len(choice.Delta.Annotations)
			finish += choice.FinishReason
		}
	}
	t.Logf("finish_reason=%q events=%v steps=%d annotations=%d", finish, events, steps, annotations)
	assert.NotEmpty(t, content)
}
