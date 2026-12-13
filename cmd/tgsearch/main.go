package main

import (
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/auth"
	authcommand "github.com/ExperimentalCoder-linux/TGSearch/internal/auth/command"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/auth/secretservice"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/search/gemini"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/ui"
)

func main() {
	credentials := secretservice.New()

	if len(os.Args) > 1 && os.Args[1] == "auth" {
		if err := authcommand.Run(os.Args[2:], credentials, os.Stdout, authcommand.ReadHiddenSecret); err != nil {
			fmt.Fprintln(os.Stderr, "TGSearch:", err)
			os.Exit(1)
		}
		return
	}

	var provider search.Provider
	startupStatus := ""
	apiKey, err := credentials.GetGeminiKey()
	switch {
	case err == nil:
		provider = gemini.New(apiKey, nil)
	case errors.Is(err, auth.ErrCredentialNotFound):
		startupStatus = "No Gemini key saved. Run: tgsearch auth set"
	default:
		startupStatus = "Secret Service unavailable. Check gnome-keyring."
	}

	program := tea.NewProgram(ui.NewWithStatus(provider, startupStatus))
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "TGSearch:", err)
		os.Exit(1)
	}
}
