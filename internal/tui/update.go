package tui

import (
	"errors"
	"os/exec"
	"path/filepath"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// Update handles incoming messages and updates the model accordingly
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case duplicatesDone:
		if m.duplicates == msg.dialog {
			msg.dialog.cancel()
			msg.dialog.cancel = nil
			msg.dialog.groups, msg.dialog.skipped = msg.groups, msg.skipped
		}
		return m, nil
	case trashDone:
		m.duplicates = nil
		m.trash.busy = false
		m.trash.review = nil
		clear(m.trash.selected)
		m.notice = msg.notice
		m.result, m.items, m.allItems = nil, nil, nil
		m.hidden = 0
		return m.handleScanDone(msg.scan)
	case tea.KeyPressMsg:
		if m.trash.busy {
			return m, nil
		}
		if len(m.trash.review) > 0 {
			cmd := m.handleReview(msg.String())
			return m, tea.Batch(cmd, m.syncPreview())
		}
		if m.duplicates != nil {
			cmd := m.duplicateKey(msg)
			return m, tea.Batch(cmd, m.syncPreview())
		}
		_, cmd := m.handleKey(msg)
		return m, tea.Batch(cmd, m.syncPreview())
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.SetWidth(msg.Width)
		m.ensureVisible()
		return m, m.syncPreview()
	case spinner.TickMsg:
		if m.scanning {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil
	case previewDone:
		if msg.id != m.preview.id || m.preview.target.path == "" {
			return m, nil
		}
		if msg.err != nil {
			m.preview.status = "Preview unavailable"
			if errors.Is(msg.err, exec.ErrNotFound) {
				m.preview.status = "Install FFmpeg for video"
			}
			return m, nil
		}
		m.preview.status = "Preview"
		return m, m.preview.paint(msg.image)
	case scanDoneMsg:
		return m.handleScanDone(msg)
	}
	return m, nil
}

// handleScanDone processes the result of the background scan
func (m *Model) handleScanDone(msg scanDoneMsg) (tea.Model, tea.Cmd) {
	m.scanning = false

	if msg.err != nil {
		m.scanErr = msg.err
		return m, nil
	}

	m.kept = msg.kept
	m.result = msg.result
	if m.result != nil {
		m.allItems = m.result.Attachments
		m.sortItems()
		m.applyFilter()
	}
	return m, m.syncPreview()
}

// handleKey processes key press events
func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.notice = ""
	pending := m.pendingG
	m.pendingG = false
	// If help is shown, any key dismisses it
	if m.showHelp {
		m.showHelp = false
		return m, nil
	}

	switch {
	case key.Matches(msg, DefaultKeyMap.Quit):
		if m.prefetch.cancel != nil {
			m.prefetch.cancel()
		}
		if m.preview.cancel != nil {
			m.preview.cancel()
		}
		return m, tea.Quit
	case key.Matches(msg, DefaultKeyMap.Help):
		m.showHelp = !m.showHelp
		return m, nil
	case msg.String() == "g":
		if pending {
			m.cursor = 0
		} else {
			m.pendingG = true
		}
	case msg.String() == "G" || msg.String() == "shift+g":
		m.cursor = max(0, len(m.items)-1)
	case msg.String() == "s":
		m.changeSort(bySender)
	case msg.String() == "t":
		m.changeSort(byDate)
	case msg.String() == "z":
		m.changeSort(bySize)
	case key.Matches(msg, DefaultKeyMap.PageForward):
		m.movePage(1)
	case key.Matches(msg, DefaultKeyMap.PageBack):
		m.movePage(-1)
	case key.Matches(msg, DefaultKeyMap.Up):
		m.cursor = max(0, m.cursor-1)
	case key.Matches(msg, DefaultKeyMap.Down):
		if m.cursor+1 < len(m.items) {
			m.cursor++
		}
	case key.Matches(msg, DefaultKeyMap.KeptView):
		if m.result != nil {
			clear(m.trash.selected)
			m.showKept = !m.showKept
			m.cursor, m.scrollOff = 0, 0
			m.applyFilter()
		}
	case m.showKept && key.Matches(msg, DefaultKeyMap.Range, DefaultKeyMap.Select, DefaultKeyMap.Trash, DefaultKeyMap.Filter):
		m.notice = "Kept files are protected • K to unkeep"
	case key.Matches(msg, DefaultKeyMap.Duplicates):
		return m, m.startDuplicates()
	case key.Matches(msg, DefaultKeyMap.Range, DefaultKeyMap.Select):
		if len(m.items) > 0 {
			m.markRows(m.cursor, key.Matches(msg, DefaultKeyMap.Range))
		}
	case msg.String() == "esc":
		if m.anchor != nil {
			m.anchor = nil
		} else {
			clear(m.trash.selected)
		}
	case key.Matches(msg, DefaultKeyMap.Trash):
		m.reviewTrash()
	case key.Matches(msg, DefaultKeyMap.Keep):
		if len(m.items) > 0 {
			path := m.items[m.cursor].Path
			set, notice := m.kept.Add, "Kept • Tab to review"
			if m.showKept {
				set, notice = m.kept.Remove, "Unkept • Tab to return"
			}
			if err := set(path); err != nil {
				m.notice = "Keep update failed: " + err.Error()
				return m, nil
			}
			delete(m.trash.selected, path)
			m.applyFilter()
			m.notice = notice
		}
		return m, nil
	case key.Matches(msg, DefaultKeyMap.Preview):
		if !directITerm() {
			m.notice = "Preview requires a direct iTerm2 session"
		} else {
			m.previewEnabled = !m.previewEnabled
			if m.previewEnabled && m.currentPane().path == "" {
				m.notice = "Preview needs a selection and at least 60 × 16 cells"
			}
		}
		return m, nil
	case key.Matches(msg, DefaultKeyMap.Open):
		return m, m.openInFinder()
	case key.Matches(msg, DefaultKeyMap.Filter):
		clear(m.trash.selected)
		// Cycle to next age filter
		m.ageFilterIdx = (m.ageFilterIdx + 1) % len(ageFilters)
		m.applyFilter()
		return m, nil
	}

	m.ensureVisible()
	return m, nil
}

func (m *Model) movePage(direction int) {
	rows := m.visibleRows()
	delta := direction * rows
	m.cursor = max(0, min(m.cursor+delta, len(m.items)-1))
	m.scrollOff = max(0, min(m.scrollOff+delta, len(m.items)-rows))
}

func (m *Model) ensureVisible() {
	rows := m.visibleRows()
	m.scrollOff = max(m.cursor-rows+1, min(m.scrollOff, m.cursor, max(0, len(m.items)-rows)))
}

// openInFinder reveals the currently selected attachment's containing folder in Finder
func (m *Model) openInFinder() tea.Cmd {
	if len(m.items) == 0 || m.cursor >= len(m.items) {
		return nil
	}
	att := m.items[m.cursor]
	dir := filepath.Dir(att.Path)
	return func() tea.Msg {
		// "open" on macOS opens the folder in Finder
		_ = exec.Command("open", dir).Run()
		return nil
	}
}

// visibleRows returns how many list rows fit in the terminal,
// accounting for header/footer chrome.
func (m *Model) visibleRows() int {
	// Reserve: title(1) + blank(1) + stats(1) + blank(1) + header(1) + list... + scroll(1) + blank(1) + path(1) + blank(1) + footer(1)
	const chrome = 11
	rows := m.height - chrome
	if rows < 1 {
		rows = 1
	}
	return rows
}
