package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	utils "github.com/cohesion-org/deepseek-go/utils"
)

// SearchRequest represents a request to the Search API.
type SearchRequest struct {
	Query        string `json:"query"`                  //The search query, 1 to 10000 characters. Supports operators such as site:, lang: and after:.
	Count        int    `json:"count,omitempty"`        //The number of results to return, 1 to 50. The API defaults to 10.
	OriQuestion  string `json:"ori_question,omitempty"` //The user's original question that triggered the search.
	Localization string `json:"localization,omitempty"` //An IP address used to localize search results.
	NeedContent  bool   `json:"need_content,omitempty"` //Whether to return page content. Defaults to false.
}

// SearchResult represents a single result returned by the Search API.
type SearchResult struct {
	RerankScore float64 `json:"rerank_score"` //The relevance score, 0 to 3.
	Title       string  `json:"title"`        //The title of the result.
	URL         string  `json:"url"`          //The URL of the result.
	Snippet     string  `json:"snippet"`      //A short summary related to the query.
	Summary     string  `json:"summary"`      //A long summary related to the query.
	Content     string  `json:"content"`      //The page content. Empty when NeedContent is false or the content is unavailable.
	SiteName    *string `json:"site_name"`    //The name of the site, or nil when unavailable.
	SiteIcon    *string `json:"site_icon"`    //The URL of the site icon, or nil when unavailable.
	Date        *string `json:"date"`         //The publication time in RFC 3339 format, or nil when unknown.
	Authority   int     `json:"authority"`    //The authority tier of the page, -1 (unknown) to 4.
}

// SearchResponse represents the response from the Search API.
type SearchResponse struct {
	Results []SearchResult `json:"results"` //List of search results. Empty when nothing matches.
}

// FetchRequest represents a request to the Fetch API.
type FetchRequest struct {
	URL string `json:"url"` //The HTTP or HTTPS URL of the page to fetch, at most 8192 characters.
}

// FetchResponse represents the response from the Fetch API.
type FetchResponse struct {
	Title   string `json:"title"`   //The title of the page, empty when unavailable.
	Content string `json:"content"` //The page content as Markdown.
}

// Search sends a query to the Search API and returns the matching web pages.
func (c *Client) Search(
	ctx context.Context,
	request *SearchRequest,
) (*SearchResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}

	var response SearchResponse
	if err := c.postTool(ctx, "v1/tools/search", request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// Fetch retrieves a single web page through the Fetch API and returns it as Markdown.
func (c *Client) Fetch(
	ctx context.Context,
	request *FetchRequest,
) (*FetchResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}

	var response FetchResponse
	if err := c.postTool(ctx, "v1/tools/fetch", request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// postTool sends a JSON request to a standalone tool endpoint and decodes the reply into response.
func (c *Client) postTool(ctx context.Context, path string, request, response interface{}) error {
	ctx, tcancel, err := getTimeoutContext(ctx, c.Timeout)
	if err != nil {
		return fmt.Errorf("error getting timeout context: %w", err)
	}
	defer tcancel()

	req, err := utils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(resolveBaseURL(c.BaseURL, "https://api.deepseek.com/")).
		SetPath(path).
		SetBodyFromStruct(request).
		Build(ctx)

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

	if err := json.Unmarshal(body, response); err != nil {
		return fmt.Errorf("failed to parse response JSON: %w", err)
	}
	return nil
}
