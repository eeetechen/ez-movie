package tmdb

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestDetailLanguageFallback(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   string
		titles map[string]string
		want   string
		calls  []string
	}{
		{"zh-CN", "/movie/550", map[string]string{"zh-CN": "搏击俱乐部"}, "搏击俱乐部", []string{"zh-CN"}},
		{"zh", "/movie/550", map[string]string{"zh": "鬥陣俱樂部"}, "鬥陣俱樂部", []string{"zh-CN", "zh"}},
		{"en-US", "/tv/550", map[string]string{"en-US": "English title"}, "English title", []string{"zh-CN", "zh", "en-US"}},
		{"original", "/tv/550", nil, "Original title", []string{"zh-CN", "zh", "en-US"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := make(chan string, 3)
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				if r.Method != http.MethodGet || r.URL.Path != tc.path || query.Get("api_key") != "test-key" ||
					query.Get("append_to_response") != "external_ids" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				language := query.Get("language")
				calls <- language
				fields := map[string]any{
					"id": 550, "poster_path": "/poster.jpg",
					"external_ids": map[string]string{"imdb_id": "tt1234567"},
				}
				if tc.path == "/movie/550" {
					fields["title"], fields["original_title"] = tc.titles[language], "Original title"
				} else {
					fields["name"], fields["original_name"] = tc.titles[language], "Original title"
				}
				_ = json.NewEncoder(w).Encode(fields)
			}))
			defer upstream.Close()
			client := NewClient("test-key")
			client.base = upstream.URL
			detail := client.MovieDetail
			if tc.path == "/tv/550" {
				detail = client.TVDetail
			}
			result, err := detail(t.Context(), 550)
			if err != nil || result.Title != tc.want || result.PosterPath != "/poster.jpg" ||
				result.IMDb != "tt1234567" {
				t.Fatalf("got %+v, %v", result, err)
			}
			close(calls)
			var seen []string
			for language := range calls {
				seen = append(seen, language)
			}
			if !slices.Equal(seen, tc.calls) {
				t.Errorf("got languages %v, want %v", seen, tc.calls)
			}
		})
	}
}
