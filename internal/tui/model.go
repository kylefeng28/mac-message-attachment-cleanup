package tui

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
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
	anchor         *int
	duplicates     *duplicateDialog
	order          sortOrder
	reverse        bool
	trash          trashState
	prefetch       prefetchState
	frames         *frameCache
	previewEnabled bool
	preview        previewState
	kept           *keep.Store
	hidden         int
	showKept       bool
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
	allItems  []scanner.Attachment // All attachments (unfiltered, current sort order)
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
	m.anchor = nil
	f := ageFilters[m.ageFilterIdx]

	m.hidden = 0
	m.items = make([]scanner.Attachment, 0, len(m.allItems))
	cutoff := time.Now().Add(-f.Duration)
	for _, a := range m.allItems {
		kept := m.kept.Contains(a.Path)
		if kept {
			m.hidden++
		}
		if kept != m.showKept {
			continue
		}
		if !m.showKept && f.Duration != 0 {
			date := attachmentDate(a)
			if date.IsZero() || !date.Before(cutoff) {
				continue
			}
		}
		m.items = append(m.items, a)
	}

	// Reset cursor/scroll to stay in bounds
	if m.cursor >= len(m.items) {
		m.cursor = max(0, len(m.items)-1)
	}
	m.ensureVisible()
}

type sortOrder int

const (
	bySize sortOrder = iota
	bySender
	byDate
)

func attachmentDate(a scanner.Attachment) time.Time {
	if a.MessageDate.IsZero() {
		return a.ModTime
	}
	return a.MessageDate
}

func (m *Model) changeSort(order sortOrder) {
	m.reverse = m.order == order && !m.reverse
	m.order = order
	m.cursor, m.scrollOff = 0, 0
	m.sortItems()
	m.applyFilter()
}

func (m *Model) sortItems() {
	slices.SortFunc(m.allItems, func(a, b scanner.Attachment) int {
		var n int
		switch m.order {
		case bySize:
			n = cmp.Compare(b.Size, a.Size)
		case bySender:
			if (a.Sender == "") != (b.Sender == "") {
				if a.Sender == "" {
					return 1
				}
				return -1
			}
			n = strings.Compare(strings.ToLower(a.Sender), strings.ToLower(b.Sender))
		case byDate:
			n = attachmentDate(b).Compare(attachmentDate(a))
		}
		if m.reverse {
			n = -n
		}
		return cmp.Or(n, cmp.Compare(b.Size, a.Size), strings.Compare(a.Path, b.Path))
	})
}
