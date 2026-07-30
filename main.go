package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/tui"
)

func main() {
	p := tea.NewProgram(tui.NewModel())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
