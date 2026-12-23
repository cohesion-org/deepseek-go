package utils_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	utils "github.com/cohesion-org/deepseek-go/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Define a custom type for context keys
type contextKey string

// Create a specific key for testing
const testContextKey contextKey = "test"

func TestAuthedRequestBuilder(t *testing.T) {
	const (
		testToken   = "test-token-123"
		testBaseURL = "https://api.example.com"
		testPath    = "/v1/chat"
	)

	t.Run("NewRequestBuilder", func(t *testing.T) {
		builder := utils.NewRequestBuilder(testToken)
		assert.Equal(t, testToken, builder.AuthToken)
	})

	t.Run("SetBaseURL", func(t *testing.T) {
		builder := utils.NewRequestBuilder(testToken).SetBaseURL(testBaseURL)
		assert.Equal(t, testBaseURL, builder.BaseURL)
	})

	t.Run("SetPath", func(t *testing.T) {
		builder := utils.NewRequestBuilder(testToken).SetPath(testPath)
		assert.Equal(t, testPath, builder.Path)
	})

	t.Run("SetBodyFromStruct", func(t *testing.T) {
		testBody := struct {
			Message string `json:"message"`
		}{Message: "test"}

		t.Run("valid struct", func(t *testing.T) {
			builder := utils.NewRequestBuilder(testToken).SetBodyFromStruct(testBody)
			expected, _ := json.Marshal(testBody)
			assert.Equal(t, expected, builder.Body)
		})

		t.Run("invalid struct", func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Error("Expected panic for invalid struct")
				}
			}()
			utils.NewRequestBuilder(testToken).SetBodyFromStruct(make(chan int))
		})
	})

	testRequestConstruction := func(method string, buildMethod func(*utils.AuthedRequest, context.Context) (*http.Request, error)) {
		t.Run(fmt.Sprintf("Build%s", method), func(t *testing.T) {
			testBody := struct{ Message string }{Message: "test"}
			expectedBody, _ := json.Marshal(testBody)

			builder := utils.NewRequestBuilder(testToken).
				SetBaseURL(testBaseURL).
				SetPath(testPath).
				SetBodyFromStruct(testBody)

			ctx := context.WithValue(context.Background(), testContextKey, "value")
			req, err := buildMethod(builder, ctx)

			require.NoError(t, err)
			assert.Equal(t, method, req.Method)
			assert.Equal(t, testBaseURL+testPath, req.URL.String())
			assert.Equal(t, "Bearer "+testToken, req.Header.Get("Authorization"))
			assert.Equal(t, "application/json", req.Header.Get("Content-Type"))

			// Verify body
			buf := new(bytes.Buffer)
			_, err = buf.ReadFrom(req.Body)
			require.NoError(t, err)
			assert.JSONEq(t, string(expectedBody), buf.String())

			// Verify context
			assert.Equal(t, "value", req.Context().Value(testContextKey))
		})
	}

	// Test different build methods
	testRequestConstruction(http.MethodPost, func(b *utils.AuthedRequest, ctx context.Context) (*http.Request, error) {
		return b.Build(ctx)
	})

	testRequestConstruction(http.MethodGet, func(b *utils.AuthedRequest, ctx context.Context) (*http.Request, error) {
		return b.BuildGet(ctx)
	})

	testRequestConstruction(http.MethodPost, func(b *utils.AuthedRequest, ctx context.Context) (*http.Request, error) {
		return b.BuildStream(ctx)
	})

	t.Run("BuildStream", func(t *testing.T) {
		req, err := utils.NewRequestBuilder(testToken).
			SetBaseURL(testBaseURL).
			SetPath(testPath).
			BuildStream(context.Background())

		require.NoError(t, err)
		assert.Equal(t, "no-cache", req.Header.Get("cache-control"))
	})

	t.Run("ErrorConditions", func(t *testing.T) {
		tests := []struct {
			name        string
			baseURL     string
			path        string
			expectedErr string
		}{
			{"MissingBaseURL", "", "/path", "BaseURL or path not set"},
			{"MissingPath", "http://example.com", "", "BaseURL or path not set"},
			{"BothMissing", "", "", "BaseURL or path not set"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				builder := utils.NewRequestBuilder(testToken).
					SetBaseURL(tt.baseURL).
					SetPath(tt.path)

				_, err := builder.Build(context.Background())
				assert.ErrorContains(t, err, tt.expectedErr)

				_, err = builder.BuildGet(context.Background())
				assert.ErrorContains(t, err, tt.expectedErr)

				_, err = builder.BuildStream(context.Background())
				assert.ErrorContains(t, err, tt.expectedErr)
			})
		}
	})

	t.Run("EdgeCases", func(t *testing.T) {
		t.Run("EmptyBody", func(t *testing.T) {
			req, err := utils.NewRequestBuilder(testToken).
				SetBaseURL(testBaseURL).
				SetPath(testPath).
				Build(context.Background())

			require.NoError(t, err)
			assert.IsType(t, http.NoBody, req.Body)
		})

		t.Run("URLConstruction", func(t *testing.T) {
			testCases := []struct {
				baseURL  string
				path     string
				expected string
			}{
				{"http://host", "/path", "http://host/path"},
				{"http://host/", "/path", "http://host/path"},
				{"http://host", "path", "http://host/path"},
				{"https://api.deepseek.com/v1", "chat/completions", "https://api.deepseek.com/v1/chat/completions"},
			}

			for _, tc := range testCases {
				t.Run(tc.expected, func(t *testing.T) {
					req, err := utils.NewRequestBuilder(testToken).
						SetBaseURL(tc.baseURL).
						SetPath(tc.path).
						Build(context.Background())

					require.NoError(t, err)
					assert.Equal(t, tc.expected, req.URL.String())
				})
			}
		})
	})
}

func TestBuildMultipart(t *testing.T) {
	const (
		testToken   = "test-token-123"
		testBaseURL = "https://api.example.com"
		testPath    = "/v1/upload"
	)

	newBuilder := func() *utils.AuthedRequest {
		return utils.NewRequestBuilder(testToken).SetBaseURL(testBaseURL).SetPath(testPath)
	}

	t.Run("fields in order then file", func(t *testing.T) {
		req, err := newBuilder().BuildMultipart(context.Background(),
			[]utils.FormField{{Name: "b", Value: "2"}, {Name: "a", Value: "1"}},
			utils.FormFile{FieldName: "file", FileName: "doc.pdf", Reader: strings.NewReader("content")})
		require.NoError(t, err)
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, testBaseURL+testPath, req.URL.String())
		assert.Equal(t, "Bearer "+testToken, req.Header.Get("Authorization"))

		mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
		require.NoError(t, err)
		assert.Equal(t, "multipart/form-data", mediaType)

		reader := multipart.NewReader(req.Body, params["boundary"])
		var parts []string
		for {
			part, err := reader.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			require.NoError(t, err)
			value, err := io.ReadAll(part)
			require.NoError(t, err)
			parts = append(parts, part.FormName()+"|"+part.FileName()+"|"+string(value))
		}
		assert.Equal(t, []string{"b||2", "a||1", "file|doc.pdf|content"}, parts)
	})

	t.Run("file read error reaches the body reader", func(t *testing.T) {
		readErr := errors.New("disk gone")
		req, err := newBuilder().BuildMultipart(context.Background(), nil,
			utils.FormFile{FieldName: "file", FileName: "doc.pdf", Reader: iotest.ErrReader(readErr)})
		require.NoError(t, err)

		_, err = io.ReadAll(req.Body)
		assert.ErrorIs(t, err, readErr)
	})

	t.Run("missing reader", func(t *testing.T) {
		_, err := newBuilder().BuildMultipart(context.Background(), nil, utils.FormFile{FieldName: "file"})
		assert.ErrorContains(t, err, "file reader not set")
	})

	t.Run("missing path", func(t *testing.T) {
		_, err := utils.NewRequestBuilder(testToken).SetBaseURL(testBaseURL).
			BuildMultipart(context.Background(), nil, utils.FormFile{Reader: strings.NewReader("")})
		assert.ErrorContains(t, err, "BaseURL or path not set")
	})
}
