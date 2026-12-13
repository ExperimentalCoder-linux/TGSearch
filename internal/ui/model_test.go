package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code, Text: text})
}

func TestNewModelDefaults(t *testing.T) {
	m := New()
	if m.activeTab != 0 {
		t.Fatalf("expected Search tab (0), got %d", m.activeTab)
	}
	if m.status == "" {
		t.Fatal("expected initial status")
	}
}

func TestTabNavigationWraps(t *testing.T) {
	m := New()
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

func TestSearchInputAndBackspace(t *testing.T) {
	m := New()
	updated, _ := m.Update(press('h', "h"))
	m = updated.(Model)
	updated, _ = m.Update(press('i', "i"))
	m = updated.(Model)
	if m.query != "hi" {
		t.Fatalf("expected query hi, got %q", m.query)
	}

	updated, _ = m.Update(press(tea.KeyBackspace, ""))
	m = updated.(Model)
	if m.query != "h" {
		t.Fatalf("expected query h after backspace, got %q", m.query)
	}
}
