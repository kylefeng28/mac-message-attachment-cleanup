package tui

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/keep"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

type View int

const (
	ViewMain View = iota
	ViewHelp
)

// AgeFilter represents a minimum-age threshold for filtering attachments
type AgeFilter struct {
	Label    string        // Display label (e.g. "1 year")
	Duration time.Duration // Attachments older than this are shown
}

// Available age filters, cycled with 'f'
var ageFilters = []AgeFilter{
	{Label: "none", Duration: 0},
	{Label: "30 days", Duration: 30 * 24 * time.Hour},
	{Label: "90 days", Duration: 90 * 24 * time.Hour},
	{Label: "6 months", Duration: 182 * 24 * time.Hour},
	{Label: "1 year", Duration: 365 * 24 * time.Hour},
	{Label: "2 years", Duration: 2 * 365 * 24 * time.Hour},
	{Label: "3 years", Duration: 3 * 365 * 24 * time.Hour},
}

type Model struct {
	trash          trashState
	prefetch       prefetchState
	frames         *frameCache
	previewEnabled bool
	preview        previewState
	kept           *keep.Store
	hidden         int
	notice         string
	pendingG       bool
	view           View
	width          int
	height         int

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
	allItems  []scanner.Attachment // All attachments (unfiltered, sorted by size)
	items     []scanner.Attachment // Currently displayed (filtered) attachments
	cursor    int                  // Currently highlighted item in the list
	scrollOff int                  // Scroll offset for the list viewport
	scanErr   error                // Fatal scan error (e.g. directory missing)

	// Age filter
	ageFilterIdx int // Index into ageFilters slice (0 = no filter)
}

func NewModel() *Model {
	// Initialize spinner for scanning state
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return &Model{
		trash:          trashState{selected: make(map[string]os.FileInfo), move: moveToTrash},
		frames:         newFrameCache(),
		previewEnabled: directITerm(),
		view:           ViewMain,
		scanning:       true,
		spinner:        s,
		help:           help.New(),
		scanner:        scanner.New("", ""), // Use default macOS paths
		cursor:         0,
	}
}

// Init initializes the model; starts the spinner and kicks off the scan
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.startScan())
}

// scanDoneMsg is sent when the background scan completes
type scanDoneMsg struct {
	kept   *keep.Store
	result *scanner.ScanResult
	err    error
}

// startScan returns a Cmd that runs the scanner in the background
func (m *Model) startScan() tea.Cmd {
	sc, frames := m.scanner, m.frames
	return func() tea.Msg {
		store, err := keep.Open()
		if err != nil {
			return scanDoneMsg{err: fmt.Errorf("loading keep list: %w", err)}
		}
		result, err := sc.Scan()
		if err == nil {
			frames.prune(result.Attachments)
		}
		return scanDoneMsg{kept: store, result: result, err: err}
	}
}

// applyFilter rebuilds m.items from m.allItems using the current age filter
func (m *Model) applyFilter() {
	f := ageFilters[m.ageFilterIdx]

	if f.Duration == 0 {
		// No filter — show everything
		m.items = m.allItems
	} else {
		cutoff := time.Now().Add(-f.Duration)
		filtered := make([]scanner.Attachment, 0, len(m.allItems))
		for _, att := range m.allItems {
			// Use message date if available, otherwise use file mod time
			t := att.MessageDate
			if t.IsZero() {
				t = att.ModTime
			}
			// Include if the attachment is older than the cutoff
			if !t.IsZero() && t.Before(cutoff) {
				filtered = append(filtered, att)
			}
		}
		m.items = filtered
	}

	// Reset cursor/scroll to stay in bounds
	if m.cursor >= len(m.items) {
		m.cursor = max(0, len(m.items)-1)
	}
	m.ensureVisible()
}

// sortItems sorts allItems by size descending
func (m *Model) sortItems() {
	sort.Slice(m.allItems, func(i, j int) bool {
		return m.allItems[i].Size > m.allItems[j].Size
	})
}

// Filter after merging disk and database records, before applying age filters.
// Summary totals still describe the full scan.
func (m *Model) hideKept() {
	before := len(m.result.Attachments)
	m.result.Attachments = slices.DeleteFunc(m.result.Attachments, func(a scanner.Attachment) bool { return m.kept.Contains(a.Path) })
	m.allItems = m.result.Attachments
	m.hidden += before - len(m.allItems)
}
