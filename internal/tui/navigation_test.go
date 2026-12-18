package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
	"testing"
)

func press(m *Model, keys string) {
	for _, r := range keys {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}
func TestJumps(t *testing.T) {
	m := NewModel()
	press(m, "Ggg")
	if m.cursor != 0 || m.scrollOff != 0 {
		t.Fatal("empty jump")
	}
	m.height = 15
	m.items = make([]scanner.Attachment, 20)
	press(m, "G")
	if m.cursor != 19 || m.scrollOff != 16 {
		t.Fatal(m.cursor, m.scrollOff)
	}
	press(m, "gkg")
	if m.cursor != 18 {
		t.Fatal("interrupted gg")
	}
	press(m, "g")
	if m.cursor != 0 || m.scrollOff != 0 {
		t.Fatal("gg")
	}
}
