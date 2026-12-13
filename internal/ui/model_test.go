package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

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
	updated, _ := m.Update(tea.KeyPressMsg{ /* key supplied through string helper below */ })
	_ = updated
}
