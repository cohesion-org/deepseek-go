package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	utils "github.com/cohesion-org/deepseek-go/utils"
)

const (
	// FilePurposeUserData is for images, plain text, spreadsheets and ebooks.
	FilePurposeUserData = "user_data"
	// FilePurposeTextRecognition parses a document and keeps only its text.
	FilePurposeTextRecognition = OCRPurposeTextRecognition
	// FilePurposeRichLayoutRecognition parses a document and keeps its text and figures.
	FilePurposeRichLayoutRecognition = OCRPurposeRichLayoutRecognition
)

// FileUploadRequest is a request to upload a file.
type FileUploadRequest struct {
	File                io.Reader //The content of the file.
	FileName            string    //The name of the file.
	Purpose             string    //One of the FilePurpose constants.
	ExpiresAfterSeconds int       //Optional: lifetime of the file, 3600 to 2592000. Zero keeps it permanently.
}

// FileObject describes an uploaded file.
type FileObject struct {
	ID        string `json:"id"`                   //The ID to reference in a chat request.
	Object    string `json:"object"`               //The object type, "file".
	Bytes     int64  `json:"bytes"`                //The size of the file.
	CreatedAt int64  `json:"created_at"`           //The Unix timestamp of the upload.
	Filename  string `json:"filename"`             //The name of the file.
	Purpose   string `json:"purpose"`              //The purpose of the file.
	ExpiresAt *int64 `json:"expires_at,omitempty"` //The Unix timestamp of expiry, nil for a permanent file.
}

// FileListRequest filters and paginates the list of files. All fields are optional.
type FileListRequest struct {
	After   string //A file ID; the list starts after it.
	Limit   int    //1 to 1000, defaults to 1000.
	Order   string //Order by creation time: "asc" (default) or "desc".
	Purpose string //One of the FilePurpose constants.
}

// FileList is a page of files.
type FileList struct {
	Object  string       `json:"object"`   //The object type, "list".
	Data    []FileObject `json:"data"`     //The files.
	FirstID string       `json:"first_id"` //The ID of the first file.
	LastID  string       `json:"last_id"`  //The ID of the last file, to pass as After.
	HasMore bool         `json:"has_more"` //Whether there are more files.
}

// FileDeleteResponse represents the result of deleting a file.
type FileDeleteResponse struct {
	ID      string `json:"id"`      //The ID of the file.
	Object  string `json:"object"`  //The object type, "file".
	Deleted bool   `json:"deleted"` //Whether the file was deleted.
}

// UploadFile uploads a file to reference in chat requests.
// A document is parsed before the call returns, so a short client timeout can cut off the call.
func (c *Client) UploadFile(ctx context.Context, request *FileUploadRequest) (*FileObject, error) {
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}
	if request.File == nil {
		return nil, fmt.Errorf("file cannot be nil")
	}
	if request.FileName == "" {
		return nil, fmt.Errorf("file name cannot be empty")
	}
	if request.Purpose == "" {
		return nil, fmt.Errorf("purpose cannot be empty")
	}

	// The API requires the purpose before the file.
	fields := []utils.FormField{{Name: "purpose", Value: request.Purpose}}
	if request.ExpiresAfterSeconds > 0 {
		fields = append(fields,
			utils.FormField{Name: "expires_after[anchor]", Value: "created_at"},
			utils.FormField{Name: "expires_after[seconds]", Value: strconv.Itoa(request.ExpiresAfterSeconds)})
	}

	var file FileObject
	err := c.doFileRequest(ctx, "files", func(ctx context.Context, rb *utils.AuthedRequest) (*http.Request, error) {
		return rb.BuildMultipart(ctx, fields,
			utils.FormFile{FieldName: "file", FileName: request.FileName, Reader: request.File})
	}, &file)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// ListFiles returns the files of the account.
func (c *Client) ListFiles(ctx context.Context, request *FileListRequest) (*FileList, error) {
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}

	query := url.Values{}
	if request.After != "" {
		query.Set("after", request.After)
	}
	if request.Limit > 0 {
		query.Set("limit", strconv.Itoa(request.Limit))
	}
	if request.Order != "" {
		query.Set("order", request.Order)
	}
	if request.Purpose != "" {
		query.Set("purpose", request.Purpose)
	}
	path := "files"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var files FileList
	if err := c.doFileRequest(ctx, path, buildFileGet, &files); err != nil {
		return nil, err
	}
	return &files, nil
}

// GetFile returns the description of a file. The content cannot be downloaded.
func (c *Client) GetFile(ctx context.Context, id string) (*FileObject, error) {
	if id == "" {
		return nil, fmt.Errorf("file ID cannot be empty")
	}

	var file FileObject
	if err := c.doFileRequest(ctx, "files/"+url.PathEscape(id), buildFileGet, &file); err != nil {
		return nil, err
	}
	return &file, nil
}

// DeleteFile deletes a file.
func (c *Client) DeleteFile(ctx context.Context, id string) (*FileDeleteResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("file ID cannot be empty")
	}

	var result FileDeleteResponse
	err := c.doFileRequest(ctx, "files/"+url.PathEscape(id), func(ctx context.Context, rb *utils.AuthedRequest) (*http.Request, error) {
		return rb.BuildDelete(ctx)
	}, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func buildFileGet(ctx context.Context, rb *utils.AuthedRequest) (*http.Request, error) {
	return rb.BuildGet(ctx)
}

// doFileRequest sends a Files API request and decodes the response into out.
func (c *Client) doFileRequest(
	ctx context.Context,
	path string,
	build func(context.Context, *utils.AuthedRequest) (*http.Request, error),
	out any,
) error {
	ctx, tcancel, err := getTimeoutContext(ctx, c.Timeout)
	if err != nil {
		return fmt.Errorf("error getting timeout context: %w", err)
	}
	defer tcancel()

	req, err := build(ctx, utils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(resolveBaseURL(c.BaseURL, "https://api.deepseek.com/")).
		SetPath(path))

	if err != nil {
		return fmt.Errorf("error building request: %w", err)
	}

	resp, err := HandleNormalRequest(*c, req)

	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 400 {
		return HandleAPIError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %w", err)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("failed to parse response JSON: %w", err)
	}
	return nil
}
