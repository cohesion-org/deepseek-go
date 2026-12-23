package deepseek_examples

import (
	"context"
	"log"
	"os"

	deepseek "github.com/cohesion-org/deepseek-go"
)

// Search demonstrates how to search the web and fetch a page as Markdown.
func Search() {
	client := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
	ctx := context.Background()

	search, err := client.Search(ctx, &deepseek.SearchRequest{
		Query: "DeepSeek V4 release",
		Count: 5,
	})
	if err != nil {
		log.Fatalf("Error searching: %v", err)
	}
	if len(search.Results) == 0 {
		log.Println("No results")
		return
	}
	for _, result := range search.Results {
		log.Printf("%s\n%s\n%s\n", result.Title, result.URL, result.Snippet)
	}

	page, err := client.Fetch(ctx, &deepseek.FetchRequest{URL: search.Results[0].URL})
	if err != nil {
		log.Fatalf("Error fetching page: %v", err)
	}
	log.Printf("%s\n%s\n", page.Title, page.Content)
}
