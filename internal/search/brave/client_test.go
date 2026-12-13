package brave

import (
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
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

func TestSearchSendsAuthenticatedRequestAndNormalizesResults(t *testing.T) {
	client := clientWithTransport("test-secret", http.StatusOK, `{
		"web": {
			"results": [
				{
					"title": "Go documentation",
					"url": "https://go.dev/doc/",
					"description": "Official Go documentation."
				},
				{
					"title": "Unsafe URL",
					"url": "javascript:alert(1)",
					"description": "Must be filtered."
				}
			]
		}
	}`, func(req *http.Request) {
		if got := req.Header.Get("X-Subscription-Token"); got != "test-secret" {
			t.Fatalf("unexpected auth header: %q", got)
		}
		if got := req.URL.Query().Get("q"); got != "golang" {
			t.Fatalf("unexpected query: %q", got)
		}
		if got := req.URL.Query().Get("country"); got != "ZA" {
			t.Fatalf("expected country ZA, got %q", got)
		}
		if req.URL.Query().Get("count") != "10" {
			t.Fatal("expected count=10")
		}
	})

	results, err := client.Search(context.Background(), " golang ")
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected one valid result, got %d", len(results))
	}
	if results[0].Domain != "go.dev" {
		t.Fatalf("expected domain go.dev, got %q", results[0].Domain)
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
		t.Fatalf("expected search.ErrMissingAPIKey, got %v", err)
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
		client := clientWithTransport("test-secret", tc.status, "sensitive provider body", nil)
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
	client := New("test-secret", nil)
	_, err := client.Search(context.Background(), strings.Repeat("x", maxQueryLength+1))
	if !errors.Is(err, search.ErrInvalidQuery) {
		t.Fatalf("expected search.ErrInvalidQuery, got %v", err)
	}
}
