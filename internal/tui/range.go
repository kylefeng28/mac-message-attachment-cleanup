package tui

import (
	"fmt"
	"maps"
	"os"
)

func (m *Model) inRange(index, cursor int) bool {
	return m.anchor != nil && index >= min(*m.anchor, cursor) && index <= max(*m.anchor, cursor)
}

func (m *Model) rangeHint(cursor int) string {
	return fmt.Sprintf("Range %d–%d • v/Space select • Esc cancel", min(*m.anchor, cursor)+1, max(*m.anchor, cursor)+1)
}

// Space toggles one row. Completing a range only adds to the selection.
func (m *Model) markRows(row int, start bool) {
	if m.anchor == nil && start {
		m.anchor = &row
		return
	}
	lo, hi := row, row
	ranged := m.anchor != nil
	if ranged {
		lo, hi = min(row, *m.anchor), max(row, *m.anchor)
		m.anchor = nil
	}
	selected := m.selection()
	if d := m.duplicates; d != nil {
		copies := d.groups[d.group].copies
		if path := copies[row].Path; !ranged && selected[path] != nil {
			delete(selected, path)
			return
		}
		survivor := false
		for i, c := range copies {
			if (i < lo || i > hi) && selected[c.Path] == nil {
				survivor = true
				break
			}
		}
		if !survivor {
			m.notice = "Leave at least one copy"
			return
		}
		for _, a := range copies[lo : hi+1] {
			selected[a.Path] = a.info
		}
		return
	}
	if path := m.items[row].Path; !ranged && selected[path] != nil {
		delete(selected, path)
		return
	}
	// Check every new file before committing any of the marks.
	pending := make(map[string]os.FileInfo)
	for _, a := range m.items[lo : hi+1] {
		if selected[a.Path] != nil {
			continue
		}
		info, err := os.Lstat(a.Path)
		if err != nil || !info.Mode().IsRegular() || info.Size() != a.Size || !info.ModTime().Equal(a.ModTime) {
			m.notice = "Selection unchanged • file missing or changed. Restart to rescan."
			return
		}
		pending[a.Path] = info
	}
	maps.Copy(selected, pending)
}
