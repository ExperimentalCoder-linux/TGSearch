package search

import "context"

// Citation is a source returned by Google's grounded response.
type Citation struct {
	Title string
	URL   string
}

// Response contains Gemini's answer and the web sources used to ground it.
type Response struct {
	Answer     string
	Citations []Citation
	Queries    []string
}

// Provider is implemented by each search-capable AI provider.
type Provider interface {
	Name() string
	Search(ctx context.Context, query string) (Response, error)
}
