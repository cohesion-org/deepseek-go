package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	utils "github.com/cohesion-org/deepseek-go/utils"
)

const (
	// OCRPurposeTextRecognition recognizes the text of a document.
	OCRPurposeTextRecognition = "text_recognition"
	// OCRPurposeRichLayoutRecognition recognizes the text of a document along with its layout.
	OCRPurposeRichLayoutRecognition = "rich_layout_recognition"
)

// OCRRequest is a request to recognize the text in a document or image.
type OCRRequest struct {
	File     io.Reader //The PDF, DOC/DOCX, PPT/PPTX or image to recognize, up to 100 MiB. The format is detected from the content.
	FileName string    //The name of the file.
	Purpose  string    //One of the OCRPurpose constants.
}

// OCRPage represents the recognized text of a single page.
type OCRPage struct {
	Index        int    `json:"index"`         //The zero-based index of the page.
	Text         string `json:"text"`          //The recognized text, including any special layout tokens.
	FinishReason string `json:"finish_reason"` //"stop", or "length" if the text of the page is truncated.
}

// OCRUsage represents the tokens used by an OCR request.
type OCRUsage struct {
	InputTokens  int `json:"input_tokens"`  //The number of input tokens.
	OutputTokens int `json:"output_tokens"` //The number of output tokens.
	TotalTokens  int `json:"total_tokens"`  //The total number of tokens.
}

// OCRResponse represents the response from the OCR endpoint.
type OCRResponse struct {
	ID        string    `json:"id"`         //The ID of the result.
	Object    string    `json:"object"`     //The object type, "ocr.result".
	Created   int64     `json:"created"`    //The Unix timestamp of when the result was created.
	Purpose   string    `json:"purpose"`    //The purpose of the request.
	PageCount int       `json:"page_count"` //The number of pages.
	Pages     []OCRPage `json:"pages"`      //The recognized pages.
	Usage     OCRUsage  `json:"usage"`      //The token usage.
}

// OCR uploads a document or image and returns the recognized text.
// The server may take up to 180 seconds, so a shorter client timeout can cut off the call.
// A page with no text can come back as one character repeated until the output limit, with FinishReason "length".
func (c *Client) OCR(ctx context.Context, request *OCRRequest) (*OCRResponse, error) {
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

	ctx, tcancel, err := getTimeoutContext(ctx, c.Timeout)
	if err != nil {
		return nil, fmt.Errorf("error getting timeout context: %w", err)
	}
	defer tcancel()

	baseURL := resolveToolBaseURL(c.BaseURL)

	req, err := utils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(baseURL).
		SetPath("v1/tools/ocr").
		BuildMultipart(ctx,
			[]utils.FormField{{Name: "purpose", Value: request.Purpose}},
			utils.FormFile{FieldName: "file", FileName: request.FileName, Reader: request.File})

	if err != nil {
		return nil, fmt.Errorf("error building request: %w", err)
	}

	resp, err := HandleNormalRequest(*c, req)

	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 400 {
		return nil, HandleAPIError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	// Once recognition starts the status is already 200, so later failures are reported in the body.
	var result struct {
		OCRResponse
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response JSON: %w", err)
	}
	if result.Error != nil {
		return nil, &APIError{
			StatusCode:   resp.StatusCode,
			Message:      result.Error.Message,
			ResponseBody: string(body),
		}
	}
	return &result.OCRResponse, nil
}
