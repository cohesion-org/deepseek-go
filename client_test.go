package deepseek_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/stretchr/testify/require"
)

func TestCreateChatCompletion_NilRequest(t *testing.T) {
	client, err := deepseek.NewClientWithOptions("token")
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.CreateChatCompletion(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for nil request")
	}
	if err.Error() != "request cannot be nil" {
		t.Errorf("expected error 'request cannot be nil', got %q", err.Error())
	}
}

func TestCreateChatCompletion_ErrorHandling(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte(`{"error": {"message": "invalid request"}}`))
		require.NoError(t, err)
	}))
	defer testServer.Close()

	client, err := deepseek.NewClientWithOptions("token", deepseek.WithBaseURL(testServer.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.CreateChatCompletion(context.Background(), &deepseek.ChatCompletionRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*deepseek.APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.Message != "Bad request" {
		t.Errorf("expected error message 'Bad request', got %s", apiErr.Message)
	}
}

func TestCreateChatCompletionStream_ErrorHandling(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte(`{"error": {"message": "stream error"}}`))
		require.NoError(t, err)
	}))
	defer testServer.Close()

	client, err := deepseek.NewClientWithOptions("token", deepseek.WithBaseURL(testServer.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.CreateChatCompletionStream(context.Background(), &deepseek.StreamChatCompletionRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*deepseek.APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.Message != "Bad request" {
		t.Errorf("expected error message 'Bad request', got %s", apiErr.Message)
	}
}

func TestChatStreamRequestContext(test *testing.T) {
	for _, tc := range []struct {
		name      string
		withImage bool
		timeout   string
		status    int
		sendErr   error
	}{
		{name: "chat", status: http.StatusOK},
		{name: "image", withImage: true, status: http.StatusOK},
		{name: "no timeout", timeout: "0s", status: http.StatusOK},
		{name: "chat API error", status: http.StatusBadRequest},
		{name: "image API error", withImage: true, status: http.StatusBadRequest},
		{name: "chat send error", sendErr: errors.New("offline")},
		{name: "image send error", withImage: true, sendErr: errors.New("offline")},
	} {
		test.Run(tc.name, func(test *testing.T) {
			test.Setenv("DEEPSEEK_TIMEOUT", tc.timeout)
			var requestCtx context.Context
			client := deepseek.NewClient("test-token")
			client.HTTPClient = doerFunc(func(req *http.Request) (*http.Response, error) {
				requestCtx = req.Context()
				if tc.sendErr != nil {
					return nil, tc.sendErr
				}
				return &http.Response{StatusCode: tc.status, Body: http.NoBody}, nil
			})

			var stream deepseek.ChatCompletionStream
			var err error
			if tc.withImage {
				stream, err = client.CreateChatCompletionStreamWithImage(test.Context(), &deepseek.StreamChatCompletionRequestWithImage{})
			} else {
				stream, err = client.CreateChatCompletionStream(test.Context(), &deepseek.StreamChatCompletionRequest{})
			}
			require.NotNil(test, requestCtx)
			if tc.status == http.StatusOK {
				require.NoError(test, err)
				require.NoError(test, requestCtx.Err())
				require.NoError(test, stream.Close())
			} else if tc.sendErr != nil {
				require.ErrorIs(test, err, tc.sendErr)
			} else {
				var apiErr *deepseek.APIError
				require.ErrorAs(test, err, &apiErr)
				require.Equal(test, tc.status, apiErr.StatusCode)
			}
			require.ErrorIs(test, requestCtx.Err(), context.Canceled)
			require.NoError(test, test.Context().Err())
		})
	}
}
