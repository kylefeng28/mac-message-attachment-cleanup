package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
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

	// Scanner instance
	scanner *scanner.Scanner

	// Scan results
	result    *scanner.ScanResult  // The full scan result
	items     []scanner.Attachment // Attachments to display (convenience reference)
	cursor    int                  // Currently highlighted item in the list
	scrollOff int                  // Scroll offset for the list viewport
	scanErr   error                // Fatal scan error (e.g. directory missing)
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
		scanner:  scanner.New("", ""), // Use default macOS paths
		cursor:   0,
	}
}

// Init initializes the model; starts the spinner and kicks off the scan
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.startScan())
}

// scanDoneMsg is sent when the background scan completes
type scanDoneMsg struct {
	result *scanner.ScanResult
	err    error
}

// startScan returns a Cmd that runs the scanner in the background
func (m *Model) startScan() tea.Cmd {
	sc := m.scanner
	return func() tea.Msg {
		result, err := sc.Scan()
		return scanDoneMsg{result: result, err: err}
	}
}
