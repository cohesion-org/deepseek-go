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

const ocrResponseBody = `{"id":"ocr-1","object":"ocr.result","created":1762790000,"purpose":"text_recognition","page_count":2,
"pages":[{"index":0,"text":"<｜ref｜>title<｜/ref｜><｜box｜>[[1,2,3,4]]<｜/box｜>","finish_reason":"stop"},{"index":1,"text":"cut","finish_reason":"length"}],
"usage":{"input_tokens":1536,"output_tokens":412,"total_tokens":1948}}`

func newOCRTestClient(t *testing.T, status int, body string) *deepseek.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(srv.URL+"/"))
	require.NoError(t, err)
	return client
}

func newOCRRequest() *deepseek.OCRRequest {
	return &deepseek.OCRRequest{
		File:     strings.NewReader("%PDF-1.7 test"),
		FileName: "doc.pdf",
		Purpose:  deepseek.OCRPurposeTextRecognition,
	}
}

func TestOCR_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/tools/ocr", r.URL.Path)
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}
		assert.Equal(t, map[string][]string{"purpose": {"text_recognition"}}, r.MultipartForm.Value)
		assert.Len(t, r.MultipartForm.File, 1)

		file, header, err := r.FormFile("file")
		if !assert.NoError(t, err) {
			return
		}
		content, err := io.ReadAll(file)
		assert.NoError(t, err)
		assert.Equal(t, "doc.pdf", header.Filename)
		assert.Equal(t, "%PDF-1.7 test", string(content))

		_, _ = w.Write([]byte(ocrResponseBody))
	}))
	defer srv.Close()

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(srv.URL+"/"))
	require.NoError(t, err)

	resp, err := client.OCR(context.Background(), newOCRRequest())
	require.NoError(t, err)
	assert.Equal(t, &deepseek.OCRResponse{
		ID:        "ocr-1",
		Object:    "ocr.result",
		Created:   1762790000,
		Purpose:   deepseek.OCRPurposeTextRecognition,
		PageCount: 2,
		Pages: []deepseek.OCRPage{
			{Index: 0, Text: "<｜ref｜>title<｜/ref｜><｜box｜>[[1,2,3,4]]<｜/box｜>", FinishReason: "stop"},
			{Index: 1, Text: "cut", FinishReason: "length"},
		},
		Usage: deepseek.OCRUsage{InputTokens: 1536, OutputTokens: 412, TotalTokens: 1948},
	}, resp)
}

type urlRecorder struct{ url string }

func (d *urlRecorder) Do(req *http.Request) (*http.Response, error) {
	d.url = req.URL.String()
	_, _ = io.Copy(io.Discard, req.Body)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(ocrResponseBody))}, nil
}

func TestOCR_DefaultURL(t *testing.T) {
	doer := &urlRecorder{}
	client := deepseek.NewClient("test-token")
	client.HTTPClient = doer

	_, err := client.OCR(context.Background(), newOCRRequest())
	require.NoError(t, err)
	assert.Equal(t, "https://api.deepseek.com/v1/tools/ocr", doer.url)
}

func TestOCR_KeepAliveNewlines(t *testing.T) {
	client := newOCRTestClient(t, http.StatusOK, "\n\n\n"+ocrResponseBody)

	resp, err := client.OCR(context.Background(), newOCRRequest())
	require.NoError(t, err)
	assert.Equal(t, "ocr-1", resp.ID)
}

func TestOCR_APIErrors(t *testing.T) {
	const timeoutBody = "\n\n" + `{"error":{"message":"OCR did not finish in time","type":"gateway_timeout_error","param":null,"code":"gateway_timeout_error"}}`

	tests := []struct {
		name    string
		status  int
		body    string
		message string
	}{
		{"error in 200 body", http.StatusOK, timeoutBody, "OCR did not finish in time"},
		{"4xx", http.StatusBadRequest, `{"error":{"message":"unknown field"}}`, "Bad request"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newOCRTestClient(t, tt.status, tt.body)

			resp, err := client.OCR(context.Background(), newOCRRequest())
			assert.Nil(t, resp)

			var apiErr *deepseek.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.status, apiErr.StatusCode)
			assert.Equal(t, tt.message, apiErr.Message)
			assert.Equal(t, tt.body, apiErr.ResponseBody)
		})
	}
}

func TestOCR_Validation(t *testing.T) {
	client := deepseek.NewClient("test-token")

	tests := []struct {
		name    string
		request *deepseek.OCRRequest
		err     string
	}{
		{"nil request", nil, "request cannot be nil"},
		{"nil file", &deepseek.OCRRequest{FileName: "a.pdf", Purpose: "p"}, "file cannot be nil"},
		{"empty file name", &deepseek.OCRRequest{File: strings.NewReader("x"), Purpose: "p"}, "file name cannot be empty"},
		{"empty purpose", &deepseek.OCRRequest{File: strings.NewReader("x"), FileName: "a.pdf"}, "purpose cannot be empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.OCR(context.Background(), tt.request)
			assert.EqualError(t, err, tt.err)
		})
	}
}
