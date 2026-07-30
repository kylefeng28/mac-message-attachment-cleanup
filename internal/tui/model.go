package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type View int

const (
	ViewMain View = iota
	ViewHelp
)

type Model struct {
	view View
	width  int
	height int

	// Scanning state
	scanning bool
	spinner  spinner.Model

	// Help model for keybinding display
	help     help.Model
	showHelp bool

	// Placeholder for future attachment data
	// items []Attachment
	cursor int
}

func NewModel() *Model {
	// Initialize spinner for scanning state
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return &Model{
		view:     ViewMain,
		scanning: true,
		spinner:  s,
		help:     help.New(),
		cursor:   0,
	}
}

// Init initializes the model; starts the spinner tick
func (m *Model) Init() tea.Cmd {
	return m.spinner.Tick
}
