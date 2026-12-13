package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search/brave"
)

var tabs = []string{"Search", "Sources", "History", "Settings"}

type searchFinishedMsg struct {
	query   string
	results []search.Result
	err     error
}

type Model struct {
	provider      search.Provider
	query         string
	lastQuery     string
	results       []search.Result
	selected      int
	activeTab     int
	width         int
	height        int
	loading       bool
	status        string
	theme         theme
}

func New(provider search.Provider) Model {
	status := "Ready"
	if provider == nil {
		status = "Brave Search needs BRAVE_API_KEY"
	} else {
		status = provider.Name() + " ready"
	}

	return Model{
		provider:  provider,
		activeTab: 0,
		width:     90,
		height:    28,
		status:    status,
		theme:     newTheme(),
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case searchFinishedMsg:
		m.loading = false
		m.lastQuery = msg.query
		if msg.err != nil {
			m.status = friendlySearchError(msg.err)
			m.results = nil
			m.selected = 0
			return m, nil
		}
		m.results = msg.results
		m.selected = 0
		if len(m.results) == 0 {
			m.status = "No web results found"
		} else {
			m.status = fmt.Sprintf("%d results from Brave Search", len(m.results))
		}
	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "tab", "right":
			m.activeTab = (m.activeTab + 1) % len(tabs)
		case "shift+tab", "left":
			m.activeTab = (m.activeTab - 1 + len(tabs)) % len(tabs)
		case "up":
			if m.selected > 0 {
				m.selected--
			}
		case "down":
			if m.selected < len(m.results)-1 {
				m.selected++
			}
		case "ctrl+u":
			m.query = ""
		case "ctrl+l":
			m.results = nil
			m.lastQuery = ""
			m.selected = 0
			m.status = "Search results cleared"
		case "backspace":
			runes := []rune(m.query)
			if len(runes) > 0 {
				m.query = string(runes[:len(runes)-1])
			}
		case "enter":
			if m.loading {
				return m, nil
			}
			if strings.TrimSpace(m.query) == "" {
				m.status = "Enter a search query first"
				return m, nil
			}
			if m.provider == nil {
				m.status = "Set BRAVE_API_KEY before starting TGSearch"
				return m, nil
			}
			m.loading = true
			m.status = "Searching Brave Search..."
			return m, runSearch(m.provider, m.query)
		default:
			if text := msg.Key().Text; text != "" && utf8.ValidString(text) {
				m.query += text
			}
		}
	}
	return m, nil
}

func runSearch(provider search.Provider, query string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		results, err := provider.Search(ctx, query)
		return searchFinishedMsg{query: query, results: results, err: err}
	}
}

func friendlySearchError(err error) string {
	switch {
	case errors.Is(err, brave.ErrMissingAPIKey):
		return "Missing BRAVE_API_KEY. See README setup."
	case errors.Is(err, brave.ErrInvalidAPIKey):
		return "Brave rejected the API key. Check it and try again."
	case errors.Is(err, brave.ErrAccessDenied):
		return "Brave denied access. Check your API plan and key."
	case errors.Is(err, brave.ErrRateLimited):
		return "Brave rate limit or quota reached."
	case errors.Is(err, brave.ErrServiceFailure):
		return "Brave Search is temporarily unavailable."
	case errors.Is(err, brave.ErrInvalidQuery):
		return "The query is too long or contains invalid text."
	default:
		return "Search failed: " + err.Error()
	}
}

func (m Model) View() tea.View {
	var b strings.Builder
	t := m.theme
	width := max(40, m.width)
	height := max(14, m.height)
	contentWidth := max(28, width-8)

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
	b.WriteString(t.border.Render(strings.Repeat("─", max(24, width-4))))
	b.WriteString("\n\n")

	switch m.activeTab {
	case 0:
		b.WriteString(t.text.Bold(true).Render("Search the web. Think with context.") + "\n")
		b.WriteString(t.muted.Render("Brave Search · web index · South Africa region") + "\n\n")

		prompt := t.accent.Bold(true).Render("› ")
		query := m.query
		if query == "" {
			query = t.muted.Render("Type your search query...")
		} else {
			query = t.text.Render(query)
		}
		input := lipgloss.NewStyle().
			Width(contentWidth).
			Background(lipgloss.Color("#102632")).
			Padding(1, 2)
		b.WriteString(input.Render(prompt + query + "  " + t.accent.Render("▍")))
		b.WriteString("\n\n")

		if m.loading {
			b.WriteString(t.accent.Render("◌ Searching Brave Search...") + "\n")
		} else if m.lastQuery != "" {
			b.WriteString(t.muted.Render("Results for: ") + t.text.Render(m.lastQuery) + "\n\n")
			if len(m.results) == 0 {
				b.WriteString(t.muted.Render("No results to display."))
			} else {
				maxVisible := max(1, (height-15)/4)
				for i, result := range m.results {
					if i >= maxVisible {
						b.WriteString(t.muted.Render(fmt.Sprintf("\n... %d more results. Increase terminal height to see more.", len(m.results)-i)))
						break
					}
					marker := t.muted.Render("  ")
					titleStyle := t.text.Bold(true)
					if i == m.selected {
						marker = t.accent.Bold(true).Render("› ")
						titleStyle = t.accent.Bold(true)
					}
					b.WriteString(marker + titleStyle.Render(fmt.Sprintf("%d. %s", i+1, result.Title)) + "\n")
					b.WriteString("   " + t.muted.Render(result.Domain+"  "+result.URL) + "\n")
					description := strings.TrimSpace(result.Description)
					if description != "" {
						b.WriteString("   " + lipgloss.NewStyle().Width(contentWidth-3).Render(t.text.Render(description)) + "\n")
					}
					b.WriteString("\n")
				}
			}
		} else {
			b.WriteString(t.muted.Render("Enter a query to search the web. Results will appear here."))
		}
	case 1:
		b.WriteString(t.text.Bold(true).Render("Connected sources") + "\n\n")
		if m.provider == nil {
			b.WriteString(t.muted.Render("Brave Search  ·  Not configured") + "\n")
			b.WriteString(t.muted.Render("Set BRAVE_API_KEY in your shell before starting TGSearch."))
		} else {
			b.WriteString(t.success.Render("● ") + t.text.Render(m.provider.Name()+"  ·  Ready"))
			b.WriteString("\n" + t.muted.Render("Uses the key supplied through BRAVE_API_KEY. It is not saved by TGSearch."))
		}
	case 2:
		b.WriteString(t.text.Bold(true).Render("Search history") + "\n\n")
		b.WriteString(t.muted.Render("History storage is planned for a later stage."))
	case 3:
		b.WriteString(t.text.Bold(true).Render("Settings") + "\n\n")
		b.WriteString(t.muted.Render("Current provider: Brave Search"))
		b.WriteString("\n" + t.muted.Render("Credential source: BRAVE_API_KEY environment variable"))
		b.WriteString("\n" + t.muted.Render("Persistent Secret Service integration is planned for Stage 3."))
	}

	b.WriteString("\n\n")
	b.WriteString(t.border.Render(strings.Repeat("─", max(24, width-4))))
	b.WriteString("\n")
	status := m.status
	if m.loading {
		status = "Searching Brave Search..."
	}
	b.WriteString(t.success.Render("● ") + t.muted.Render(status))
	b.WriteString("\n")
	b.WriteString(t.muted.Render("tab/←→ sections   enter search   ↑/↓ select   ctrl+u clear query   ctrl+l clear results   esc quit"))

	frame := lipgloss.NewStyle().
		Width(width).
		Height(height).
		Background(lipgloss.Color("#07151D"))
	view := tea.NewView(frame.Render(b.String()))
	view.AltScreen = true
	view.WindowTitle = "TGSearch · Terminal Search Workspace"
	return view
}
