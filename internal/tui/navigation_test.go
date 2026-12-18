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

func TestPageNavigation(t *testing.T) {
	m := NewModel()
	m.height = 15
	page := func(code rune, cursor, offset int) {
		t.Helper()
		m.Update(tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl})
		if m.cursor != cursor || m.scrollOff != offset || m.ageFilterIdx != 0 {
			t.Fatalf("Ctrl-%c: cursor %d offset %d filter %d, want %d %d 0", code, m.cursor, m.scrollOff, m.ageFilterIdx, cursor, offset)
		}
	}
	page('f', 0, 0)
	page('b', 0, 0)
	m.items = make([]scanner.Attachment, 10)
	press(m, "j")
	page('f', 5, 4)
	page('b', 1, 0)
	page('b', 0, 0)
	page('f', 4, 4)
	page('f', 8, 6)
	page('f', 9, 6)
	page('f', 9, 6)
}
