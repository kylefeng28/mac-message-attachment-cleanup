package tui

import (
	"os/exec"
	"path/filepath"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// Update handles incoming messages and updates the model accordingly
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.SetWidth(msg.Width)
		return m, nil
	case spinner.TickMsg:
		if m.scanning {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil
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

	m.result = msg.result
	if m.result != nil {
		m.allItems = m.result.Attachments
		m.sortItems()
		m.applyFilter()
	}

	return m, nil
}

// handleKey processes key press events
func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// If help is shown, any key dismisses it
	if m.showHelp {
		m.showHelp = false
		return m, nil
	}

	switch {
	case key.Matches(msg, DefaultKeyMap.Quit):
		return m, tea.Quit
	case key.Matches(msg, DefaultKeyMap.Help):
		m.showHelp = !m.showHelp
		return m, nil
	case key.Matches(msg, DefaultKeyMap.Up):
		if m.cursor > 0 {
			m.cursor--
			// Scroll up if cursor moves above visible area
			if m.cursor < m.scrollOff {
				m.scrollOff = m.cursor
			}
		}
		return m, nil
	case key.Matches(msg, DefaultKeyMap.Down):
		if len(m.items) > 0 && m.cursor < len(m.items)-1 {
			m.cursor++
			// Scroll down if cursor moves below visible area
			visibleRows := m.visibleRows()
			if m.cursor >= m.scrollOff+visibleRows {
				m.scrollOff = m.cursor - visibleRows + 1
			}
		}
		return m, nil
	case key.Matches(msg, DefaultKeyMap.Open):
		return m, m.openInFinder()
	case key.Matches(msg, DefaultKeyMap.Filter):
		// Cycle to next age filter
		m.ageFilterIdx = (m.ageFilterIdx + 1) % len(ageFilters)
		m.applyFilter()
		return m, nil
	}

	return m, nil
}

// openInFinder reveals the currently selected attachment's containing folder in Finder
func (m *Model) openInFinder() tea.Cmd {
	if len(m.items) == 0 || m.cursor >= len(m.items) {
		return nil
	}
	att := m.items[m.cursor]
	if !att.ExistsOnDisk {
		return nil
	}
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
	const chrome = 10
	rows := m.height - chrome
	if rows < 1 {
		rows = 1
	}
	return rows
}
