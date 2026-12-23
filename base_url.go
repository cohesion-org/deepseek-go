package deepseek

import "strings"

func resolveBaseURL(customBaseURL, fallback string) string {
	if customBaseURL == "" {
		return fallback
	}

	return customBaseURL
}

func resolveBetaBaseURL(customBaseURL string) string {
	switch customBaseURL {
	case "", "https://api.deepseek.com/", "https://api.deepseek.com", BaseURL:
		return "https://api.deepseek.com/beta/"
	default:
		return customBaseURL
	}
}

// resolveToolBaseURL returns the API root for the /v1/tools endpoints.
// A trailing "/v1", as in the BaseURL constant, is dropped so the path is not doubled.
func resolveToolBaseURL(customBaseURL string) string {
	baseURL := strings.TrimSuffix(resolveBaseURL(customBaseURL, "https://api.deepseek.com/"), "/")
	return strings.TrimSuffix(baseURL, "/v1") + "/"
}
