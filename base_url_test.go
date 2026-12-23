package deepseek

import "testing"

func TestResolveToolBaseURL(t *testing.T) {
	tests := []struct {
		baseURL string
		want    string
	}{
		{"", "https://api.deepseek.com/"},
		{"https://api.deepseek.com/", "https://api.deepseek.com/"},
		{"https://api.deepseek.com", "https://api.deepseek.com/"},
		{BaseURL, "https://api.deepseek.com/"},
		{"https://api.deepseek.com/v1/", "https://api.deepseek.com/"},
		{"http://localhost:8080/proxy", "http://localhost:8080/proxy/"},
	}
	for _, tt := range tests {
		if got := resolveToolBaseURL(tt.baseURL); got != tt.want {
			t.Errorf("resolveToolBaseURL(%q) = %q, want %q", tt.baseURL, got, tt.want)
		}
	}
}
