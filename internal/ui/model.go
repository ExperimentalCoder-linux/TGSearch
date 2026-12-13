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
)

var tabs = []string{"Search", "Sources", "History", "Settings"}

type searchFinishedMsg struct {
	query    string
	response search.Response
	err      error
}

type Model struct {
	provider  search.Provider
	query     string
	lastQuery string
	response  search.Response
	selected  int
	activeTab int
	width     int
	height    int
	loading   bool
	status    string
	theme     theme
}

func New(provider search.Provider) Model {
	status := "Ready"
	if provider == nil {
		status = "No Gemini key saved. Run: tgsearch auth set"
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

func NewWithStatus(provider search.Provider, startupStatus string) Model {
	m := New(provider)
	if startupStatus != "" {
		m.status = startupStatus
	}
	return m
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
			m.response = search.Response{}
			m.selected = 0
			return m, nil
		}
		m.response = msg.response
		m.selected = 0
		if len(m.response.Citations) == 0 {
			m.status = "Gemini answered · no web citations returned"
		} else {
			m.status = fmt.Sprintf("Gemini answered · %d Google sources", len(m.response.Citations))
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
			if m.selected < len(m.response.Citations)-1 {
				m.selected++
			}
		case "ctrl+u":
			m.query = ""
		case "ctrl+l":
			m.response = search.Response{}
			m.lastQuery = ""
			m.selected = 0
			m.status = "Search response cleared"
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
				m.status = "Run: tgsearch auth set"
				return m, nil
			}
			m.loading = true
			m.status = "Searching Google · asking Gemini..."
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
		ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
		defer cancel()

		response, err := provider.Search(ctx, query)
		return searchFinishedMsg{query: query, response: response, err: err}
	}
}

func friendlySearchError(err error) string {
	switch {
	case errors.Is(err, search.ErrMissingAPIKey):
		return "Missing GEMINI_API_KEY. See README setup."
	case errors.Is(err, search.ErrInvalidAPIKey):
		return "Google rejected the API key. Check AI Studio."
	case errors.Is(err, search.ErrAccessDenied):
		return "Google denied access. Check project and API access."
	case errors.Is(err, search.ErrRateLimited):
		return "Gemini quota or rate limit reached."
	case errors.Is(err, search.ErrServiceFailure):
		return "Gemini is temporarily unavailable."
	case errors.Is(err, search.ErrInvalidQuery):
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
	tagline := t.muted.Render("GOOGLE SEARCH · GEMINI")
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
		b.WriteString(t.text.Bold(true).Render("Search the web. Get an AI-grounded answer.") + "\n")
		b.WriteString(t.muted.Render("Gemini 3.8 Flash · Google Search grounding") + "\n\n")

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

		switch {
		case m.loading:
			b.WriteString(t.accent.Render("◌ Searching Google and generating an answer...") + "\n")
		case m.lastQuery != "":
			b.WriteString(t.muted.Render("Results for: ") + t.text.Render(m.lastQuery) + "\n\n")
			if m.response.Answer == "" {
				b.WriteString(t.muted.Render("No answer to display."))
				break
			}

			b.WriteString(t.text.Render(lipgloss.NewStyle().Width(contentWidth).Render(m.response.Answer)))
			b.WriteString("\n\n")
			if len(m.response.Citations) > 0 {
				b.WriteString(t.accent.Bold(true).Render("SOURCES") + "\n")
				maxVisible := max(1, min(len(m.response.Citations), (height-18)/2))
				for i, citation := range m.response.Citations {
					if i >= maxVisible {
						b.WriteString(t.muted.Render(fmt.Sprintf("... %d more sources", len(m.response.Citations)-i)) + "\n")
						break
					}
					marker := t.muted.Render("  ")
					titleStyle := t.text
					if i == m.selected {
						marker = t.accent.Bold(true).Render("› ")
						titleStyle = t.accent.Bold(true)
					}
					b.WriteString(marker + titleStyle.Render(fmt.Sprintf("%d. %s", i+1, citation.Title)) + "\n")
					b.WriteString("   " + t.muted.Render(citation.URL) + "\n")
				}
			} else {
				b.WriteString(t.muted.Render("Gemini did not return source citations for this answer."))
			}
		default:
			b.WriteString(t.muted.Render("Enter a query to search Google and get a cited Gemini response."))
		}
	case 1:
		b.WriteString(t.text.Bold(true).Render("Google Search sources") + "\n\n")
		if m.provider == nil {
			b.WriteString(t.muted.Render("Gemini · Not configured") + "\n")
			b.WriteString(t.muted.Render("Run: tgsearch auth set."))
		} else {
			b.WriteString(t.success.Render("● ") + t.text.Render(m.provider.Name()+" · Ready"))
			b.WriteString("\n" + t.muted.Render("Google Search runs as a built-in Gemini tool."))
			b.WriteString("\n" + t.muted.Render("Source links are extracted from Gemini's citation annotations."))
		}
		if len(m.response.Citations) > 0 {
			b.WriteString("\n\n" + t.accent.Bold(true).Render("CURRENT RESPONSE SOURCES") + "\n")
			for i, citation := range m.response.Citations {
				b.WriteString(fmt.Sprintf("%d. %s\n", i+1, t.text.Render(citation.Title)))
				b.WriteString("   " + t.muted.Render(citation.URL) + "\n")
			}
		}
	case 2:
		b.WriteString(t.text.Bold(true).Render("Search history") + "\n\n")
		b.WriteString(t.muted.Render("History storage is planned for a later stage."))
	case 3:
		b.WriteString(t.text.Bold(true).Render("Settings") + "\n\n")
		b.WriteString(t.muted.Render("AI provider: Google Gemini"))
		b.WriteString("\n" + t.muted.Render("Search provider: Google Search grounding"))
		b.WriteString("\n" + t.muted.Render("Credential source: Linux Secret Service"))
		b.WriteString("\n" + t.muted.Render("Model: gemini-3.8-flash"))
		b.WriteString("\n" + t.muted.Render("Manage credentials with: tgsearch auth set / status / remove"))
	}

	b.WriteString("\n\n")
	b.WriteString(t.border.Render(strings.Repeat("─", max(24, width-4))))
	b.WriteString("\n")
	status := m.status
	if m.loading {
		status = "Searching Google · asking Gemini..."
	}
	b.WriteString(t.success.Render("● ") + t.muted.Render(status))
	b.WriteString("\n")
	b.WriteString(t.muted.Render("tab/←→ sections   enter search   ↑/↓ sources   ctrl+u clear query   ctrl+l clear response   esc quit"))

	frame := lipgloss.NewStyle().
		Width(width).
		Height(height).
		Background(lipgloss.Color("#07151D"))
	view := tea.NewView(frame.Render(b.String()))
	view.AltScreen = true
	view.WindowTitle = "TGSearch · Google Search with Gemini"
	return view
}
