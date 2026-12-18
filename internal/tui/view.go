package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)

	// Style for the currently selected item
	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true)

	// Style for the column header
	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("63")).
			Bold(true)

	// Error style
	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))
)

func (m *Model) View() tea.View {
	var content string

	if m.trash.busy || len(m.trash.review) > 0 {
		content = m.trashView()
	} else if m.duplicates != nil {
		content = m.duplicateView()
	} else if m.showHelp {
		content = m.viewHelp()
	} else {
		switch m.view {
		case ViewMain:
			content = m.viewMain()
		default:
			content = m.viewMain()
		}
	}

	return tea.View{Content: lipgloss.NewStyle().MaxWidth(m.width).Render(content), AltScreen: true}
}

// viewMain renders the primary screen
func (m *Model) viewMain() string {
	var s strings.Builder

	// Title
	title := "macOS Messages Attachments Cleanup"
	if m.showKept {
		title = "Kept attachments • K unkeep • Tab back"
	}
	if n := len(m.trash.selected); n > 0 {
		title = fmt.Sprintf("%d selected • Ctrl-d review • Esc clear", n)
	}
	if m.anchor != nil {
		title = m.rangeHint(m.cursor)
	}
	labels := []string{"[z] size", "[s] sender", "[t] date"}
	arrow := "↓"
	if (m.order == bySender) != m.reverse {
		arrow = "↑"
	}
	labels[m.order] += arrow
	s.WriteString(titleStyle.Render(title) + "  " + headerStyle.Render(strings.Join(labels, "  ")))
	s.WriteString("\n\n")

	if m.scanning {
		// Show scanning state with spinner
		s.WriteString(fmt.Sprintf("%s Scanning for attachments...", m.spinner.View()))
		s.WriteString("\n\n")
		s.WriteString(statusStyle.Render("Reading ~/Library/Messages/Attachments and chat.db"))
	} else if m.scanErr != nil {
		// Show fatal scan error
		s.WriteString(errorStyle.Render("Error: " + m.scanErr.Error()))
		s.WriteString("\n\n")
		s.WriteString(statusStyle.Render("Scan stopped. Check the file or permissions shown above."))
	} else if m.result != nil {
		// Show scan summary stats
		s.WriteString(m.viewStats())
		s.WriteString("\n\n")

		if len(m.items) == 0 {
			s.WriteString(statusStyle.Render("No matching attachments."))
		} else {
			// Column header
			panel := m.currentPane()
			line := func(text string) string {
				if panel.path == "" {
					return text
				}
				left := panel.column - 3
				return lipgloss.NewStyle().MaxWidth(left).Render(text) + strings.Repeat(" ", max(0, left-lipgloss.Width(text))) + "│ "
			}
			s.WriteString(line(m.viewListHeader()) + m.preview.status)
			s.WriteString("\n")

			// Render visible rows
			visibleRows := m.visibleRows()
			end := m.scrollOff + visibleRows
			if end > len(m.items) {
				end = len(m.items)
			}

			limit := end
			if panel.path != "" {
				limit = m.scrollOff + visibleRows
			}
			for i := m.scrollOff; i < limit; i++ {
				row := ""
				if i < end {
					row = m.viewRow(i)
				}
				s.WriteString(line(row))
				s.WriteString("\n")
			}

			// Show scroll indicator if there are more items
			if len(m.items) > visibleRows {
				s.WriteString(statusStyle.Render(
					fmt.Sprintf("  showing %d–%d of %d", m.scrollOff+1, end, len(m.items)),
				))
				s.WriteString("\n")
			}
		}

		// Show non-fatal DB error if present
		if m.result.Error != nil {
			s.WriteString("\n")
			s.WriteString(statusStyle.Render("⚠ " + m.result.Error.Error()))
		}

		// Show the relative path of the selected attachment at the bottom
		if m.notice != "" {
			s.WriteString("\n" + statusStyle.Render(m.notice))
		} else if len(m.items) > 0 && m.cursor < len(m.items) {
			s.WriteString("\n")
			s.WriteString(statusStyle.Render(m.selectedSuffixPath()))
		}
	} else {
		s.WriteString(statusStyle.Render("No attachments found."))
	}

	// Footer with help keybindings
	s.WriteString("\n\n")
	if m.showKept {
		s.WriteString(helpStyle.Render("Tab back • K unkeep • p preview • ? help • q quit"))
	} else {
		s.WriteString(helpStyle.Render(m.help.View(DefaultKeyMap)))
	}

	return s.String()
}

// viewStats renders the scan summary line
func (m *Model) viewStats() string {
	r := m.result
	filterLabel := ageFilters[m.ageFilterIdx].Label

	stats := fmt.Sprintf(
		"Found %d files on disk (%s) • %d referenced in chat.db",
		r.TotalCount,
		formatBytes(r.TotalSize),
		r.DBCount,
	)

	if m.hidden > 0 {
		stats += fmt.Sprintf(" • %d kept", m.hidden)
	}
	if !m.showKept && filterLabel != "none" {
		stats += fmt.Sprintf(" • filter: older than %s (%d shown)", filterLabel, len(m.items))
	}

	return statusStyle.Render(stats)
}

// viewListHeader renders the column header for the attachment list
func (m *Model) viewListHeader() string {
	if p := m.currentPane(); p.path != "" && p.column < 45 {
		return headerStyle.Render(fmt.Sprintf("  %-*s %8s", p.column-15, "Filename", "Size"))
	}
	return headerStyle.Render(
		fmt.Sprintf("  %-30s %8s  %-20s  %s", "Filename", "Size", "Sender", "Date"),
	)
}

// viewRow renders a single attachment row
func (m *Model) viewRow(index int) string {
	att := m.items[index]

	// Cursor indicator
	cursor := "  "
	if index == m.cursor {
		cursor = "> "
	}

	if m.inRange(index, m.cursor) {
		cursor = cursor[:1] + "+"
	} else if m.trash.selected[att.Path] != nil {
		cursor = cursor[:1] + "*"
	}
	// Truncate filename to 28 chars for display
	name := att.Filename
	if len(name) > 28 {
		name = name[:25] + "..."
	}

	// Format size
	sizeStr := formatBytes(att.Size)

	// Format contact (truncate to 18 chars)
	contact := att.Sender
	if contact == "" {
		contact = "unknown"
	}
	if len(contact) > 18 {
		contact = contact[:15] + "..."
	}

	// Format date
	dateStr := ""
	if date := attachmentDate(att); !date.IsZero() {
		dateStr = date.Format("2006-01-02")
	}

	line := fmt.Sprintf("%s%-30s %8s  %-20s  %s", cursor, name, sizeStr, contact, dateStr)

	if p := m.currentPane(); p.path != "" && p.column < 45 {
		w := p.column - 15
		name := lipgloss.NewStyle().MaxWidth(w).Render(att.Filename)
		line = fmt.Sprintf("%s%s%s %8s", cursor, name, strings.Repeat(" ", max(0, w-lipgloss.Width(name))), sizeStr)
	}
	if index == m.cursor {
		return selectedStyle.Render(line)
	}
	return line

}

// viewHelp renders the full help screen
func (m *Model) viewHelp() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("Help"))
	s.WriteString("\n\n")

	s.WriteString("Key Bindings:\n\n")
	s.WriteString("  ↑/k      Move up\n")
	s.WriteString("  ↓/j      Move down\n")
	s.WriteString("  Ctrl-f / Ctrl-b   Page forward / backward\n")
	s.WriteString("  gg / G   Jump to first / last attachment\n")
	s.WriteString("  s/t/z    Sort by sender / date / size • repeat to reverse\n")
	s.WriteString("  f        Cycle age filter (none → 30d → 90d → 6mo → 1y → 2y → 3y)\n")
	s.WriteString("  d        Scan current list for exact duplicates\n")
	s.WriteString("  v        Start range (+) • v/Space select • Esc cancel\n")
	s.WriteString("  Space    Select / deselect (*) • Esc clears all\n  Ctrl-d   Review selection before moving to Trash\n")
	s.WriteString("  Tab      Switch between main and kept lists\n  K        Keep in main list / unkeep in Kept\n")
	s.WriteString("  p        Toggle automatic iTerm2 preview pane\n")
	s.WriteString("  o        Open containing folder in Finder\n")
	s.WriteString("  ?        Toggle help\n")
	s.WriteString("  q        Quit\n")
	s.WriteString("\n")
	s.WriteString(statusStyle.Render("Press any key to dismiss"))

	return s.String()
}

// selectedSuffixPath returns the path suffix relative to ~/Library/Messages/Attachments/
// e.g. "32/02/0B5807A1-4A98-4054-B488-E9B54C9FBF3C/something.png"
func (m *Model) selectedSuffixPath() string {
	att := m.items[m.cursor]
	base := scanner.DefaultAttachmentsDir()
	rel, err := filepath.Rel(base, att.Path)
	if err != nil {
		return att.Path
	}
	return "~/Library/Messages/Attachments/" + rel
}

// formatBytes converts bytes to a human-readable string (e.g. "12.3 MB")
func formatBytes(b int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)

	switch {
	case b >= gb:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// Ensure Model satisfies tea.Model interface at compile time
var _ tea.Model = (*Model)(nil)
