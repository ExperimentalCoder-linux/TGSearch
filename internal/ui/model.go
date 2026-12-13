package ui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

var tabs = []string{"Search", "Sources", "History", "Settings"}

type Model struct {
	query     string
	activeTab int
	width     int
	height    int
	loading   bool
	status    string
	theme     theme
}

func New() Model {
	return Model{
		activeTab: 0,
		width:     90,
		height:    28,
		status:    "Ready · providers not configured",
		theme:     newTheme(),
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "tab", "right":
			m.activeTab = (m.activeTab + 1) % len(tabs)
		case "shift+tab", "left":
			m.activeTab = (m.activeTab - 1 + len(tabs)) % len(tabs)
		case "backspace":
			runes := []rune(m.query)
			if len(runes) > 0 {
				m.query = string(runes[:len(runes)-1])
			}
		case "enter":
			if strings.TrimSpace(m.query) == "" {
				m.status = "Enter a search query first"
			} else {
				m.status = "Search pipeline is not connected yet"
			}
		default:
			if text := msg.Key().Text; text != "" && utf8.ValidString(text) {
				m.query += text
			}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	var b strings.Builder
	t := m.theme

	logo := t.accent.Bold(true).Render("TG") + t.text.Bold(true).Render("SEARCH")
	tagline := t.muted.Render("TERMINAL SEARCH WORKSPACE")
	b.WriteString(logo + "  " + tagline + "\n\n")

	for i, tab := range tabs {
		if i == m.activeTab {
			b.WriteString(t.active.Render(tab))
		} else {
			b.WriteString(t.muted.Padding(0, 1).Render(tab))
		}
		b.WriteString(" ")
	}
	b.WriteString("\n")
	b.WriteString(t.border.Render(strings.Repeat("─", max(24, m.width-2))))
	b.WriteString("\n\n")

	switch m.activeTab {
	case 0:
		b.WriteString(t.text.Bold(true).Render("Search the web. Think with context.") + "\n")
		b.WriteString(t.muted.Render("One query. Multiple sources. A focused terminal workflow.") + "\n\n")
		prompt := t.accent.Bold(true).Render("› ")
		query := m.query
		if query == "" {
			query = t.muted.Render("Type your search query...")
		} else {
			query = t.text.Render(query)
		}
		b.WriteString(t.panel.Width(max(30, min(m.width-6, 100))).Render(prompt + query + "  " + t.accent.Render("▍")))
		b.WriteString("\n\n")
		b.WriteString(t.muted.Render("Results will appear here once a search provider is configured."))
	case 1:
		b.WriteString(t.text.Bold(true).Render("Connected sources") + "\n\n")
		b.WriteString(t.muted.Render("No providers configured. Provider setup will be added in a later stage."))
	case 2:
		b.WriteString(t.text.Bold(true).Render("Search history") + "\n\n")
		b.WriteString(t.muted.Render("No searches yet."))
	case 3:
		b.WriteString(t.text.Bold(true).Render("Settings") + "\n\n")
		b.WriteString(t.muted.Render("Configuration and credential management are not implemented yet."))
	}

	b.WriteString("\n\n")
	b.WriteString(t.border.Render(strings.Repeat("─", max(24, m.width-2))))
	b.WriteString("\n")
	b.WriteString(t.success.Render("● ") + t.muted.Render(m.status))
	b.WriteString("\n")
	b.WriteString(t.muted.Render("tab/←→ switch sections   enter submit   q quit"))
	return tea.NewView(b.String())
}
