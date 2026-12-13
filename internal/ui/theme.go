package ui

import "charm.land/lipgloss/v2"

type theme struct {
	muted   lipgloss.Style
	text    lipgloss.Style
	accent  lipgloss.Style
	active  lipgloss.Style
	panel   lipgloss.Style
	border  lipgloss.Style
	success lipgloss.Style
}

func newTheme() theme {
	return theme{
		muted:   lipgloss.NewStyle().Foreground(lipgloss.Color("#718096")),
		text:    lipgloss.NewStyle().Foreground(lipgloss.Color("#DCEAF2")),
		accent:  lipgloss.NewStyle().Foreground(lipgloss.Color("#42E8D5")),
		active:  lipgloss.NewStyle().Foreground(lipgloss.Color("#071B25")).Background(lipgloss.Color("#42E8D5")).Bold(true).Padding(0, 1),
		panel:   lipgloss.NewStyle().Background(lipgloss.Color("#102632")).Padding(1, 2),
		border:  lipgloss.NewStyle().Foreground(lipgloss.Color("#236477")),
		success: lipgloss.NewStyle().Foreground(lipgloss.Color("#79E6B3")),
	}
}
