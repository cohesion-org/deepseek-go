//go:build integration

package deepseek_test

import (
	"context"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationSearch(t *testing.T) {
	testutil.SkipUnlessLiveAPI(t)
	config := testutil.LoadTestConfig(t)
	client := deepseek.NewClient(config.APIKey)

	ctx, cancel := context.WithTimeout(context.Background(), config.TestTimeout)
	defer cancel()

	resp, err := client.Search(ctx, &deepseek.SearchRequest{Query: "Go programming language", Count: 2})
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotEmpty(t, resp.Results)
	assert.LessOrEqual(t, len(resp.Results), 2)
	assert.NotEmpty(t, resp.Results[0].Title)
	assert.NotEmpty(t, resp.Results[0].URL)

	for _, r := range resp.Results {
		t.Logf("score=%v authority=%d url=%s title=%q snippet=%d summary=%d content=%d site_name=%v site_icon=%v date=%v",
			r.RerankScore, r.Authority, r.URL, r.Title, len(r.Snippet), len(r.Summary), len(r.Content),
			r.SiteName != nil, r.SiteIcon != nil, r.Date != nil)
	}
}

func TestIntegrationFetch(t *testing.T) {
	testutil.SkipUnlessLiveAPI(t)
	config := testutil.LoadTestConfig(t)
	client := deepseek.NewClient(config.APIKey)

	ctx, cancel := context.WithTimeout(context.Background(), config.TestTimeout)
	defer cancel()

	resp, err := client.Fetch(ctx, &deepseek.FetchRequest{URL: "https://example.com"})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.NotEmpty(t, resp.Content)
	t.Logf("title=%q content=%q", resp.Title, resp.Content)
}
