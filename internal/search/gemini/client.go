package gemini

import (
	"bytes"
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
	endpoint       = "https://generativelanguage.googleapis.com/v1beta/interactions"
	defaultModel   = "gemini-3.8-flash"
	maxQueryLength = 4000
	maxResponse    = 6 << 20
)

// Client searches the web through Gemini's built-in Google Search grounding.
type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// New creates a Gemini client. A nil HTTP client gets a 60-second timeout.
func New(apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}

	return &Client{
		apiKey:     strings.TrimSpace(apiKey),
		model:      defaultModel,
		httpClient: httpClient,
	}
}

func (c *Client) Name() string { return "Google Search · Gemini" }

type interactionRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
	Store bool   `json:"store"`
	Tools []struct {
		Type string `json:"type"`
	} `json:"tools"`
}

type interactionResponse struct {
	Status string `json:"status"`
	Steps  []struct {
		Type      string `json:"type"`
		Arguments struct {
			Queries []string `json:"queries"`
		} `json:"arguments"`
		Content []struct {
			Type        string `json:"type"`
			Text        string `json:"text"`
			Annotations []struct {
				Type  string `json:"type"`
				URL   string `json:"url"`
				Title string `json:"title"`
			} `json:"annotations"`
		} `json:"content"`
	} `json:"steps"`
}

// Search asks Gemini to research the query using Google Search and return a
// grounded answer with URL citations.
func (c *Client) Search(ctx context.Context, query string) (search.Response, error) {
	query = strings.TrimSpace(query)
	if c.apiKey == "" {
		return search.Response{}, search.ErrMissingAPIKey
	}
	if query == "" || !utf8.ValidString(query) || utf8.RuneCountInString(query) > maxQueryLength {
		return search.Response{}, search.ErrInvalidQuery
	}

	body := interactionRequest{
		Model: c.model,
		Input: "Research this query using Google Search. Give a clear, useful answer based on current sources. Cite factual claims using the available source citations. Do not invent sources. Query: " + query,
		Store: false,
		Tools: []struct {
			Type string `json:"type"`
		}{{Type: "google_search"}},
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		return search.Response{}, fmt.Errorf("encode Gemini request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return search.Response{}, fmt.Errorf("create Gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)
	req.Header.Set("User-Agent", "TGSearch/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return search.Response{}, fmt.Errorf("request Gemini: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			return search.Response{}, search.ErrInvalidAPIKey
		case http.StatusForbidden:
			return search.Response{}, search.ErrAccessDenied
		case http.StatusTooManyRequests:
			return search.Response{}, search.ErrRateLimited
		default:
			if resp.StatusCode >= http.StatusInternalServerError {
				return search.Response{}, search.ErrServiceFailure
			}
			return search.Response{}, fmt.Errorf("%w (HTTP %d)", search.ErrUnexpectedReply, resp.StatusCode)
		}
	}

	var payload interactionResponse
	decoder := json.NewDecoder(io.LimitReader(resp.Body, maxResponse))
	if err := decoder.Decode(&payload); err != nil {
		return search.Response{}, fmt.Errorf("decode Gemini response: %w", search.ErrUnexpectedReply)
	}
	if payload.Status != "" && payload.Status != "completed" {
		return search.Response{}, fmt.Errorf("%w (interaction status: %s)", search.ErrUnexpectedReply, payload.Status)
	}

	result := search.Response{}
	seen := make(map[string]struct{})

	for _, step := range payload.Steps {
		if step.Type == "google_search_call" {
			for _, query := range step.Arguments.Queries {
				query = strings.TrimSpace(query)
				if query != "" {
					result.Queries = appendUnique(result.Queries, query)
				}
			}
		}

		if step.Type != "model_output" {
			continue
		}

		for _, block := range step.Content {
			if block.Type != "text" {
				continue
			}
			if strings.TrimSpace(block.Text) != "" {
				if result.Answer != "" {
					result.Answer += "\n"
				}
				result.Answer += strings.TrimSpace(block.Text)
			}

			for _, annotation := range block.Annotations {
				if annotation.Type != "url_citation" || !validHTTPURL(annotation.URL) {
					continue
				}
				if _, exists := seen[annotation.URL]; exists {
					continue
				}
				seen[annotation.URL] = struct{}{}

				title := strings.TrimSpace(annotation.Title)
				if title == "" {
					parsedURL, _ := url.Parse(annotation.URL)
					title = parsedURL.Hostname()
				}
				result.Citations = append(result.Citations, search.Citation{
					Title: title,
					URL:   annotation.URL,
				})
			}
		}
	}

	if result.Answer == "" {
		return search.Response{}, errors.New("Gemini completed without returning an answer")
	}
	return result, nil
}

func appendUnique(items []string, value string) []string {
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}

func validHTTPURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != "" && parsed.User == nil
}
