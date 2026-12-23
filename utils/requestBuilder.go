// Package utils contains internal HTTP request helpers used by the DeepSeek client.
package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

// AuthedRequest represents an authenticated HTTP request.
type AuthedRequest struct {
	AuthToken string
	BaseURL   string
	Path      string
	Body      []byte
}

// AuthedRequestBuilder is an interface for building authenticated requests.
type AuthedRequestBuilder interface {
	SetBaseURL(string) *AuthedRequest
	SetPath(string) *AuthedRequest
	SetBodyFromStruct(interface{}) *AuthedRequest
	Build(context.Context) (*http.Request, error)
}

// NewRequestBuilder initializes a new RequestBuilder.
func NewRequestBuilder(authToken string) *AuthedRequest {
	return &AuthedRequest{
		AuthToken: authToken,
	}
}

// SetBaseURL sets the base URL for the request.
func (rb *AuthedRequest) SetBaseURL(BaseURL string) *AuthedRequest {
	rb.BaseURL = BaseURL
	return rb
}

// SetPath sets the path for the request.
// If the path is empty, it defaults to "chat/completions".
func (rb *AuthedRequest) SetPath(path string) *AuthedRequest {
	rb.Path = path
	return rb
}

// SetBodyFromStruct sets the request body from a struct, marshaling it to JSON.
// transform interface to ChatCompletionRequest
func (rb *AuthedRequest) SetBodyFromStruct(data interface{}) *AuthedRequest {
	body, err := json.Marshal(data)
	if err != nil {
		panic(fmt.Sprintf("failed to marshal body: %v", err)) // Using panic for debugging; replace in future with proper error handling.
	}
	rb.Body = body
	return rb
}

// joinURL joins a base URL and a path with exactly one slash, so a base URL works with or without a trailing slash.
func joinURL(baseURL, path string) string {
	return strings.TrimSuffix(baseURL, "/") + "/" + strings.TrimPrefix(path, "/")
}

// Build constructs the HTTP request [Method:Post].
func (rb *AuthedRequest) Build(ctx context.Context) (*http.Request, error) {
	if rb.BaseURL == "" || rb.Path == "" {
		return nil, fmt.Errorf("BaseURL or path not set")
	}

	url := joinURL(rb.BaseURL, rb.Path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(rb.Body))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+rb.AuthToken)
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// BuildStream constructs the HTTP request for a streaming response [Method:Post].
func (rb *AuthedRequest) BuildStream(ctx context.Context) (*http.Request, error) {
	if rb.BaseURL == "" || rb.Path == "" {
		return nil, fmt.Errorf("BaseURL or path not set")
	}

	url := joinURL(rb.BaseURL, rb.Path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(rb.Body))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+rb.AuthToken)
	req.Header.Set("cache-control", "no-cache")
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// BuildGet constructs the HTTP request [Method:Get].
func (rb *AuthedRequest) BuildGet(ctx context.Context) (*http.Request, error) {
	if rb.BaseURL == "" || rb.Path == "" {
		return nil, fmt.Errorf("BaseURL or path not set")
	}

	url := joinURL(rb.BaseURL, rb.Path)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, bytes.NewReader(rb.Body))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+rb.AuthToken)
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// BuildDelete constructs the HTTP request [Method:Delete].
func (rb *AuthedRequest) BuildDelete(ctx context.Context) (*http.Request, error) {
	if rb.BaseURL == "" || rb.Path == "" {
		return nil, fmt.Errorf("BaseURL or path not set")
	}

	url := joinURL(rb.BaseURL, rb.Path)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+rb.AuthToken)
	return req, nil
}

// FormField is a name/value pair of a multipart/form-data request.
type FormField struct {
	Name  string
	Value string
}

// FormFile is the file part of a multipart/form-data request.
type FormFile struct {
	FieldName string
	FileName  string
	Reader    io.Reader
}

// BuildMultipart constructs a multipart/form-data HTTP request [Method:Post].
// The fields are written in order, followed by the file.
// The file is streamed while the request is sent, so it is never held in memory as a whole.
func (rb *AuthedRequest) BuildMultipart(ctx context.Context, fields []FormField, file FormFile) (*http.Request, error) {
	if rb.BaseURL == "" || rb.Path == "" {
		return nil, fmt.Errorf("BaseURL or path not set")
	}
	if file.Reader == nil {
		return nil, fmt.Errorf("file reader not set")
	}

	body, pipe := io.Pipe()
	writer := multipart.NewWriter(pipe)

	url := joinURL(rb.BaseURL, rb.Path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+rb.AuthToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// The HTTP client closes the body even on failure, which unblocks this goroutine.
	go func() {
		// A nil error closes the pipe with io.EOF.
		_ = pipe.CloseWithError(writeMultipart(writer, fields, file))
	}()

	return req, nil
}

func writeMultipart(writer *multipart.Writer, fields []FormField, file FormFile) error {
	for _, field := range fields {
		if err := writer.WriteField(field.Name, field.Value); err != nil {
			return fmt.Errorf("error writing field %q: %w", field.Name, err)
		}
	}

	part, err := writer.CreateFormFile(file.FieldName, file.FileName)
	if err != nil {
		return fmt.Errorf("error creating file part: %w", err)
	}
	if _, err := io.Copy(part, file.Reader); err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}

	return writer.Close()
}
