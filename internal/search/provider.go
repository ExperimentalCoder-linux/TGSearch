package search

import "context"

// Result is a normalized web result independent of the search provider.
type Result struct {
	Title       string
	URL         string
	Description string
	Domain      string
}

// Provider is implemented by each external search service.
type Provider interface {
	Name() string
	Search(ctx context.Context, query string) ([]Result, error)
}
