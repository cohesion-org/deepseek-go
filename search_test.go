package deepseek_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newToolClient returns a client pointed at a server that checks the request and replies with status and body.
func newToolClient(t *testing.T, path, wantBody string, status int, body string) *deepseek.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, path, r.URL.Path)
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		got, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.JSONEq(t, wantBody, string(got))

		w.WriteHeader(status)
		_, err = w.Write([]byte(body))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client, err := deepseek.NewClientWithOptions("test-token", deepseek.WithBaseURL(server.URL+"/"))
	require.NoError(t, err)
	return client
}

func TestSearch(t *testing.T) {
	client := newToolClient(t, "/v1/tools/search",
		`{"query":"deepseek","count":2,"ori_question":"what is deepseek?","localization":"203.0.113.1","need_content":true}`,
		http.StatusOK,
		`{"results":[
			{"rerank_score":2.4,"title":"t1","url":"https://example.com/1","snippet":"sn","summary":"su","content":"co",
			 "site_name":"Example","site_icon":"https://example.com/favicon.ico","date":"2026-06-01T00:00:00+00:00","authority":3},
			{"rerank_score":0,"title":"t2","url":"https://example.com/2","snippet":"","summary":"","content":"",
			 "site_name":null,"site_icon":null,"date":null,"authority":-1}
		]}`)

	resp, err := client.Search(context.Background(), &deepseek.SearchRequest{
		Query:        "deepseek",
		Count:        2,
		OriQuestion:  "what is deepseek?",
		Localization: "203.0.113.1",
		NeedContent:  true,
	})
	require.NoError(t, err)

	siteName := "Example"
	siteIcon := "https://example.com/favicon.ico"
	date := "2026-06-01T00:00:00+00:00"
	assert.Equal(t, []deepseek.SearchResult{
		{
			RerankScore: 2.4, Title: "t1", URL: "https://example.com/1", Snippet: "sn", Summary: "su", Content: "co",
			SiteName: &siteName, SiteIcon: &siteIcon, Date: &date, Authority: 3,
		},
		{Title: "t2", URL: "https://example.com/2", Authority: -1},
	}, resp.Results)
}

func TestSearch_EmptyResults(t *testing.T) {
	client := newToolClient(t, "/v1/tools/search", `{"query":"nothing"}`, http.StatusOK, `{"results":[]}`)

	resp, err := client.Search(context.Background(), &deepseek.SearchRequest{Query: "nothing"})
	require.NoError(t, err)
	assert.Empty(t, resp.Results)
}

func TestFetch(t *testing.T) {
	client := newToolClient(t, "/v1/tools/fetch", `{"url":"https://example.com"}`,
		http.StatusOK, `{"title":"Example","content":"# Example"}`)

	resp, err := client.Fetch(context.Background(), &deepseek.FetchRequest{URL: "https://example.com"})
	require.NoError(t, err)
	assert.Equal(t, &deepseek.FetchResponse{Title: "Example", Content: "# Example"}, resp)
}

func TestSearchAndFetch_APIError(t *testing.T) {
	const body = `{"error":{"message":"rejected","type":"invalid_request_error","param":null,"code":"invalid_request_error"}}`

	assertAPIError := func(t *testing.T, err error, status int) {
		t.Helper()
		var apiErr *deepseek.APIError
		require.ErrorAs(t, err, &apiErr)
		assert.Equal(t, status, apiErr.StatusCode)
		assert.Equal(t, body, apiErr.ResponseBody)
	}

	t.Run("search", func(t *testing.T) {
		client := newToolClient(t, "/v1/tools/search", `{"query":"q"}`, http.StatusTooManyRequests, body)
		resp, err := client.Search(context.Background(), &deepseek.SearchRequest{Query: "q"})
		assert.Nil(t, resp)
		assertAPIError(t, err, http.StatusTooManyRequests)
	})

	t.Run("fetch", func(t *testing.T) {
		client := newToolClient(t, "/v1/tools/fetch", `{"url":"u"}`, http.StatusForbidden, body)
		resp, err := client.Fetch(context.Background(), &deepseek.FetchRequest{URL: "u"})
		assert.Nil(t, resp)
		assertAPIError(t, err, http.StatusForbidden)
	})
}

func TestSearchAndFetch_NilRequest(t *testing.T) {
	client, err := deepseek.NewClientWithOptions("test-token")
	require.NoError(t, err)

	_, err = client.Search(context.Background(), nil)
	assert.EqualError(t, err, "request cannot be nil")

	_, err = client.Fetch(context.Background(), nil)
	assert.EqualError(t, err, "request cannot be nil")
}

type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestSearchAndFetch_DefaultURL(t *testing.T) {
	var got []string
	doer := doerFunc(func(req *http.Request) (*http.Response, error) {
		got = append(got, req.URL.String())
		return nil, errors.New("offline")
	})

	client := deepseek.NewClient("test-token")
	client.HTTPClient = doer
	_, err := client.Search(context.Background(), &deepseek.SearchRequest{Query: "q"})
	require.Error(t, err)

	client = &deepseek.Client{AuthToken: "test-token", HTTPClient: doer}
	_, err = client.Fetch(context.Background(), &deepseek.FetchRequest{URL: "u"})
	require.Error(t, err)

	client = deepseek.NewClient("test-token", deepseek.BaseURL)
	client.HTTPClient = doer
	_, err = client.Search(context.Background(), &deepseek.SearchRequest{Query: "q"})
	require.Error(t, err)

	assert.Equal(t, []string{
		"https://api.deepseek.com/v1/tools/search",
		"https://api.deepseek.com/v1/tools/fetch",
		"https://api.deepseek.com/v1/tools/search",
	}, got)
}
