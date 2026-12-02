package posts

import "net/url"

// Filters is independent of the HTTP and database frameworks.
type Filters struct {
	Search     string
	Published  bool
	Column     string
	Descending bool
}

// ParseFilters restricts sort identifiers to known database columns.
func ParseFilters(values url.Values) Filters {
	f := Filters{Search: values.Get("search"), Column: "created_at", Descending: true}
	switch values.Get("published") {
	case "1", "true", "on":
		f.Published = true
	}
	switch column := values.Get("sortBy"); column {
	case "title", "is_featured", "created_at":
		f.Column = column
		f.Descending = values.Get("direction") == "desc"
	}
	return f
}
