package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
)

func (m *Model) View() tea.View {
	var content string

	if m.showHelp {
		content = m.viewHelp()
	} else {
		switch m.view {
		case ViewMain:
			content = m.viewMain()
		default:
			content = m.viewMain()
		}
	}

	return tea.View{Content: content}
}

// Primary screen: shows scan status and attachment list
func (m *Model) viewMain() string {
	var s string

	// Title
	s += titleStyle.Render("macOS Messages Attachments Cleanup")
	s += "\n\n"

	if m.scanning {
		// Show scanning placeholder with spinner
		s += fmt.Sprintf("%s Scanning for attachments...", m.spinner.View())
		s += "\n\n"
		s += statusStyle.Render("This will scan ~/Library/Messages/Attachments")
	} else {
		// Placeholder for when scanning is complete
		s += statusStyle.Render("No attachments found.")
	}

	// Footer with help keybindings
	s += "\n\n"
	s += helpStyle.Render(m.help.View(DefaultKeyMap))

	return s
}

// Help screen
func (m *Model) viewHelp() string {
	s := titleStyle.Render("Help")
	s += "\n\n"

	s += "Key Bindings:\n\n"
	s += "  ↑/k      Move up\n"
	s += "  ↓/j      Move down\n"
	s += "  ?        Toggle help\n"
	s += "  q        Quit\n"
	s += "\n"
	s += statusStyle.Render("Press any key to dismiss")

	return s
}

// Ensure Model satisfies tea.Model interface at compile time
var _ tea.Model = (*Model)(nil)
