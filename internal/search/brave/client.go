package brave

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
)

const (
	endpoint       = "https://api.search.brave.com/res/v1/web/search"
	maxQueryLength = 600
	maxQueryWords  = 75
	resultCount    = 10
	maxResponse    = 4 << 20
)

// Sentinel errors let callers distinguish common setup and API failures.
var (
	ErrMissingAPIKey   = errors.New("Brave Search API key is missing")
	ErrInvalidQuery    = errors.New("search query is invalid")
	ErrInvalidAPIKey   = errors.New("Brave Search rejected the API key")
	ErrAccessDenied    = errors.New("Brave Search access is forbidden")
	ErrRateLimited     = errors.New("Brave Search rate limit or quota reached")
	ErrServiceFailure  = errors.New("Brave Search service error")
	ErrUnexpectedReply = errors.New("Brave Search returned an unexpected response")
)

// Client searches the Brave web index.
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// New creates a Brave client. A nil HTTP client gets a 15-second timeout.
func New(apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	return &Client{
		apiKey:     strings.TrimSpace(apiKey),
		httpClient: httpClient,
	}
}

func (c *Client) Name() string { return "Brave Search" }

// Search performs one web search and returns normalized results.
func (c *Client) Search(ctx context.Context, query string) ([]search.Result, error) {
	query = strings.TrimSpace(query)
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	if query == "" || !utf8.ValidString(query) || utf8.RuneCountInString(query) > maxQueryLength || len(strings.Fields(query)) > maxQueryWords {
		return nil, ErrInvalidQuery
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("build Brave Search URL: %w", err)
	}

	params := u.Query()
	params.Set("q", query)
	params.Set("count", fmt.Sprint(resultCount))
	params.Set("country", "ZA")
	params.Set("search_lang", "en")
	params.Set("safesearch", "moderate")
	params.Set("text_decorations", "false")
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create Brave Search request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Subscription-Token", c.apiKey)
	req.Header.Set("User-Agent", "TGSearch/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request Brave Search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusUnprocessableEntity:
			return nil, ErrInvalidAPIKey
		case http.StatusForbidden:
			return nil, ErrAccessDenied
		case http.StatusTooManyRequests:
			return nil, ErrRateLimited
		default:
			if resp.StatusCode >= http.StatusInternalServerError {
				return nil, ErrServiceFailure
			}
			return nil, fmt.Errorf("%w (HTTP %d)", ErrUnexpectedReply, resp.StatusCode)
		}
	}

	var payload struct {
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}

	decoder := json.NewDecoder(io.LimitReader(resp.Body, maxResponse))
	if err := decoder.Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode Brave Search response: %w", ErrUnexpectedReply)
	}

	results := make([]search.Result, 0, len(payload.Web.Results))
	for _, item := range payload.Web.Results {
		if strings.TrimSpace(item.Title) == "" || !validHTTPURL(item.URL) {
			continue
		}

		parsedURL, _ := url.Parse(item.URL)
		results = append(results, search.Result{
			Title:       strings.TrimSpace(item.Title),
			URL:         item.URL,
			Description: strings.TrimSpace(item.Description),
			Domain:      parsedURL.Hostname(),
		})
		if len(results) == resultCount {
			break
		}
	}

	return results, nil
}

func validHTTPURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}
