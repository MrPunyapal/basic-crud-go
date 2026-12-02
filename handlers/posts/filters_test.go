package posts

import (
	"net/url"
	"testing"
)

func TestParseFilters(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  Filters
	}{
		{"default", "", Filters{SortBy: "created_at", Direction: "desc"}},
		{"combined", "search=Laravel&published=1&sortBy=title&direction=asc", Filters{Search: "Laravel", Published: true, SortBy: "title", Direction: "asc"}},
		{"explicit sort defaults ascending", "sortBy=title", Filters{SortBy: "title", Direction: "asc"}},
		{"unknown sort ignores direction", "sortBy=unsafe&direction=asc", Filters{SortBy: "created_at", Direction: "desc"}},
		{"featured descending", "sortBy=is_featured&direction=desc", Filters{SortBy: "is_featured", Direction: "desc"}},
		{"published false", "published=0", Filters{SortBy: "created_at", Direction: "desc"}},
		{"published html checkbox", "published=on", Filters{Published: true, SortBy: "created_at", Direction: "desc"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values, err := url.ParseQuery(test.query)
			if err != nil {
				t.Fatal(err)
			}
			if got := parseFilters(values); got != test.want {
				t.Errorf("got %+v; want %+v", got, test.want)
			}
		})
	}
}
