package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/ExperimentalCoder-linux/TGSearch/internal/ui"
)

func main() {
	program := tea.NewProgram(ui.New())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "TGSearch:", err)
		os.Exit(1)
	}
}
