package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func clientWithTransport(apiKey string, status int, body string, check func(*http.Request)) *Client {
	return New(apiKey, &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if check != nil {
				check(req)
			}
			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})
}

func TestSearchUsesGoogleSearchAndParsesCitations(t *testing.T) {
	fixture := `{
		"status": "completed",
		"steps": [
			{
				"type": "google_search_call",
				"arguments": {"queries": ["Go programming language"]}
			},
			{
				"type": "model_output",
				"content": [
					{
						"type": "text",
						"text": "Go is an open-source programming language.",
						"annotations": [
							{
								"type": "url_citation",
								"url": "https://go.dev/",
								"title": "The Go Programming Language"
							},
							{
								"type": "url_citation",
								"url": "javascript:alert(1)",
								"title": "Unsafe"
							},
							{
								"type": "url_citation",
								"url": "https://go.dev/",
								"title": "Duplicate"
							}
						]
					}
				]
			}
		]
	}`

	client := clientWithTransport("test-google-key", http.StatusOK, fixture, func(req *http.Request) {
		if req.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", req.Method)
		}
		if req.URL.String() != endpoint {
			t.Fatalf("unexpected endpoint: %s", req.URL)
		}
		if got := req.Header.Get("x-goog-api-key"); got != "test-google-key" {
			t.Fatalf("unexpected API key header: %q", got)
		}
		if req.Header.Get("X-Subscription-Token") != "" {
			t.Fatal("Brave authentication header must not be sent")
		}

		var body struct {
			Model string `json:"model"`
			Store bool `json:"store"`
			Tools []struct {
				Type string `json:"type"`
			} `json:"tools"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body.Model != defaultModel {
			t.Fatalf("expected model %s, got %s", defaultModel, body.Model)
		}
		if body.Store {
			t.Fatal("expected store=false")
		}
		if len(body.Tools) != 1 || body.Tools[0].Type != "google_search" {
			t.Fatalf("expected Google Search tool, got %#v", body.Tools)
		}
	})

	result, err := client.Search(context.Background(), "Go programming language")
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if !strings.Contains(result.Answer, "open-source") {
		t.Fatalf("unexpected answer: %q", result.Answer)
	}
	if len(result.Citations) != 1 {
		t.Fatalf("expected one safe unique citation, got %d", len(result.Citations))
	}
	if result.Citations[0].Title != "The Go Programming Language" {
		t.Fatalf("unexpected citation title: %q", result.Citations[0].Title)
	}
	if len(result.Queries) != 1 || result.Queries[0] != "Go programming language" {
		t.Fatalf("unexpected search queries: %#v", result.Queries)
	}
}

func TestSearchRejectsMissingAPIKeyBeforeNetwork(t *testing.T) {
	client := New("", &http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("network should not be called")
			return nil, nil
		}),
	})

	_, err := client.Search(context.Background(), "golang")
	if !errors.Is(err, search.ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
}

func TestSearchMapsAuthenticationAndRateLimitErrors(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{http.StatusUnauthorized, search.ErrInvalidAPIKey},
		{http.StatusForbidden, search.ErrAccessDenied},
		{http.StatusTooManyRequests, search.ErrRateLimited},
	}

	for _, tc := range cases {
		client := clientWithTransport("test-key", tc.status, "sensitive provider body", nil)
		_, err := client.Search(context.Background(), "golang")
		if !errors.Is(err, tc.want) {
			t.Errorf("status %d: expected %v, got %v", tc.status, tc.want, err)
		}
		if strings.Contains(err.Error(), "sensitive provider body") {
			t.Errorf("status %d: error leaked response body", tc.status)
		}
	}
}

func TestSearchRejectsInvalidQuery(t *testing.T) {
	client := New("test-key", nil)
	_, err := client.Search(context.Background(), strings.Repeat("x", maxQueryLength+1))
	if !errors.Is(err, search.ErrInvalidQuery) {
		t.Fatalf("expected ErrInvalidQuery, got %v", err)
	}
}

func TestSearchRejectsIncompleteResponse(t *testing.T) {
	client := clientWithTransport("test-key", http.StatusOK, `{"status":"completed","steps":[]}`, nil)
	_, err := client.Search(context.Background(), "golang")
	if err == nil {
		t.Fatal("expected an error for a response without model output")
	}
}
