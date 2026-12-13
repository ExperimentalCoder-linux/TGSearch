package ui

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
)

type fakeProvider struct {
	response search.Response
	err      error
	query    string
}

func (f *fakeProvider) Name() string { return "Test Gemini" }

func (f *fakeProvider) Search(_ context.Context, query string) (search.Response, error) {
	f.query = query
	return f.response, f.err
}

func press(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code, Text: text})
}

func TestNewModelDefaults(t *testing.T) {
	m := New(nil)
	if m.activeTab != 0 {
		t.Fatalf("expected Search tab (0), got %d", m.activeTab)
	}
	if m.status == "" {
		t.Fatal("expected initial status")
	}
	if !m.View().AltScreen {
		t.Fatal("expected full-screen alternate terminal buffer")
	}
}

func TestTabNavigationWraps(t *testing.T) {
	m := New(nil)
	updated, _ := m.Update(press(tea.KeyTab, ""))
	m = updated.(Model)
	if m.activeTab != 1 {
		t.Fatalf("expected tab 1 after Tab, got %d", m.activeTab)
	}

	updated, _ = m.Update(press(tea.KeyLeft, ""))
	m = updated.(Model)
	if m.activeTab != 0 {
		t.Fatalf("expected tab 0 after Left, got %d", m.activeTab)
	}

	updated, _ = m.Update(press(tea.KeyLeft, ""))
	m = updated.(Model)
	if m.activeTab != len(tabs)-1 {
		t.Fatalf("expected wrap to last tab, got %d", m.activeTab)
	}
}

func TestSearchInputAndUnicodeBackspace(t *testing.T) {
	m := New(nil)
	updated, _ := m.Update(press('h', "h"))
	m = updated.(Model)
	updated, _ = m.Update(press('i', "i"))
	m = updated.(Model)
	updated, _ = m.Update(press('界', "界"))
	m = updated.(Model)
	if m.query != "hi界" {
		t.Fatalf("expected query hi界, got %q", m.query)
	}

	updated, _ = m.Update(press(tea.KeyBackspace, ""))
	m = updated.(Model)
	if m.query != "hi" {
		t.Fatalf("expected query hi after backspace, got %q", m.query)
	}
}

func TestEnterRunsGroundedSearch(t *testing.T) {
	provider := &fakeProvider{
		response: search.Response{
			Answer: "Go is an open-source programming language.",
			Citations: []search.Citation{
				{Title: "The Go Programming Language", URL: "https://go.dev/"},
			},
			Queries: []string{"Go programming language"},
		},
	}
	m := New(provider)
	m.query = "golang"

	updated, cmd := m.Update(press(tea.KeyEnter, ""))
	m = updated.(Model)
	if !m.loading {
		t.Fatal("expected loading state while request runs")
	}
	if cmd == nil {
		t.Fatal("expected search command")
	}

	msg := cmd()
	result, ok := msg.(searchFinishedMsg)
	if !ok {
		t.Fatalf("expected searchFinishedMsg, got %T", msg)
	}
	updated, _ = m.Update(result)
	m = updated.(Model)
	if m.loading {
		t.Fatal("expected loading state to clear")
	}
	if m.response.Answer == "" || len(m.response.Citations) != 1 {
		t.Fatalf("unexpected Gemini response: %#v", m.response)
	}
	if provider.query != "golang" {
		t.Fatalf("provider received query %q", provider.query)
	}
}

func TestSearchFailureUpdatesStatus(t *testing.T) {
	provider := &fakeProvider{err: errors.New("test failure")}
	m := New(provider)
	m.query = "golang"

	updated, cmd := m.Update(press(tea.KeyEnter, ""))
	m = updated.(Model)
	updated, _ = m.Update(cmd().(searchFinishedMsg))
	m = updated.(Model)

	if m.loading {
		t.Fatal("expected loading state to clear after failure")
	}
	if m.status == "" || m.status == "Searching Google · asking Gemini..." {
		t.Fatalf("expected failure status, got %q", m.status)
	}
}
