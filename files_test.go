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

const fileBody = `{"id":"file-api-1","object":"file","bytes":5,"created_at":1700000000,"filename":"a.txt","purpose":"user_data"`

func newFilesTestClient(t *testing.T, handler http.HandlerFunc) *deepseek.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(server.URL+"/"))
	require.NoError(t, err)
	return client
}

// newFileRouteClient checks the method and URI of a request and replies with body.
func newFileRouteClient(t *testing.T, method, uri, body string) *deepseek.Client {
	t.Helper()
	return newFilesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, method, r.Method)
		assert.Equal(t, uri, r.URL.RequestURI())
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(body))
	})
}

func TestUploadFile(t *testing.T) {
	client := newFilesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/files", r.URL.Path)

		reader, err := r.MultipartReader()
		if !assert.NoError(t, err) {
			return
		}
		var parts []string
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if !assert.NoError(t, err) {
				return
			}
			value, err := io.ReadAll(part)
			assert.NoError(t, err)
			parts = append(parts, part.FormName()+"="+string(value))
		}
		assert.Equal(t, []string{
			"purpose=user_data", "expires_after[anchor]=created_at", "expires_after[seconds]=3600", "file=hello",
		}, parts)
		_, _ = w.Write([]byte(fileBody + `,"expires_at":1700003600}`))
	})

	file, err := client.UploadFile(context.Background(), &deepseek.FileUploadRequest{
		File:                strings.NewReader("hello"),
		FileName:            "a.txt",
		Purpose:             deepseek.FilePurposeUserData,
		ExpiresAfterSeconds: 3600,
	})
	require.NoError(t, err)
	expiresAt := int64(1700003600)
	assert.Equal(t, &deepseek.FileObject{
		ID: "file-api-1", Object: "file", Bytes: 5, CreatedAt: 1700000000,
		Filename: "a.txt", Purpose: "user_data", ExpiresAt: &expiresAt,
	}, file)
}

func TestListFiles(t *testing.T) {
	body := `{"object":"list","data":[` + fileBody + `}],"first_id":"file-api-1","last_id":"file-api-1","has_more":true}`

	client := newFileRouteClient(t, http.MethodGet,
		"/files?after=file-api-0&limit=2&order=desc&purpose=user_data", body)
	files, err := client.ListFiles(context.Background(), &deepseek.FileListRequest{
		After: "file-api-0", Limit: 2, Order: "desc", Purpose: deepseek.FilePurposeUserData,
	})
	require.NoError(t, err)
	assert.True(t, files.HasMore)
	require.Len(t, files.Data, 1)
	assert.Nil(t, files.Data[0].ExpiresAt)

	client = newFileRouteClient(t, http.MethodGet, "/files", body)
	_, err = client.ListFiles(context.Background(), &deepseek.FileListRequest{})
	require.NoError(t, err)
}

func TestGetAndDeleteFile(t *testing.T) {
	client := newFileRouteClient(t, http.MethodGet, "/files/file-api-1", fileBody+`}`)
	file, err := client.GetFile(context.Background(), "file-api-1")
	require.NoError(t, err)
	assert.Equal(t, "a.txt", file.Filename)

	client = newFileRouteClient(t, http.MethodDelete, "/files/file-api-1",
		`{"id":"file-api-1","object":"file","deleted":true}`)
	deleted, err := client.DeleteFile(context.Background(), "file-api-1")
	require.NoError(t, err)
	assert.Equal(t, &deepseek.FileDeleteResponse{ID: "file-api-1", Object: "file", Deleted: true}, deleted)
}

func TestFiles_APIError(t *testing.T) {
	client := newFilesTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	_, err := client.GetFile(context.Background(), "missing")
	var apiErr *deepseek.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
}

func TestFiles_Validation(t *testing.T) {
	client, err := deepseek.NewClientWithOptions("test-token")
	require.NoError(t, err)
	ctx := context.Background()
	file := strings.NewReader("x")

	for want, request := range map[string]*deepseek.FileUploadRequest{
		"request cannot be nil":     nil,
		"file cannot be nil":        {FileName: "a", Purpose: "p"},
		"file name cannot be empty": {File: file, Purpose: "p"},
		"purpose cannot be empty":   {File: file, FileName: "a"},
	} {
		_, err = client.UploadFile(ctx, request)
		assert.EqualError(t, err, want)
	}

	_, err = client.ListFiles(ctx, nil)
	assert.EqualError(t, err, "request cannot be nil")
	_, err = client.GetFile(ctx, "")
	assert.EqualError(t, err, "file ID cannot be empty")
	_, err = client.DeleteFile(ctx, "")
	assert.EqualError(t, err, "file ID cannot be empty")
}
