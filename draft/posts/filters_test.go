package posts

import (
	"net/url"
	"testing"
)

func TestParseFilters(t *testing.T) {
	tests := []struct {
		name, query string
		want        Filters
	}{
		{"default", "", Filters{Column: "created_at", Descending: true}},
		{"combined", "search=Laravel&published=1&sortBy=title&direction=asc", Filters{Search: "Laravel", Published: true, Column: "title"}},
		{"unknown sort", "sortBy=unsafe&direction=asc", Filters{Column: "created_at", Descending: true}},
		{"featured descending", "sortBy=is_featured&direction=desc", Filters{Column: "is_featured", Descending: true}},
		{"false published", "published=0", Filters{Column: "created_at", Descending: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			if got := ParseFilters(values); got != tt.want {
				t.Errorf("got %+v; want %+v", got, tt.want)
			}
		})
	}
}
