package main

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search/gemini"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/ui"
)

func main() {
	var provider search.Provider
	if apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); apiKey != "" {
		provider = gemini.New(apiKey, nil)
	}

	program := tea.NewProgram(ui.New(provider))
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "TGSearch:", err)
		os.Exit(1)
	}
}
