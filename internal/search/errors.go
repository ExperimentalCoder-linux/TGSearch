package search

import "errors"

var (
	ErrMissingAPIKey   = errors.New("search provider API key is missing")
	ErrInvalidQuery    = errors.New("search query is invalid")
	ErrInvalidAPIKey   = errors.New("search provider rejected the API key")
	ErrAccessDenied    = errors.New("search provider access is forbidden")
	ErrRateLimited     = errors.New("search provider rate limit or quota reached")
	ErrServiceFailure  = errors.New("search provider service error")
	ErrUnexpectedReply = errors.New("search provider returned an unexpected response")
)
