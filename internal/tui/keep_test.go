package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

func TestKeepAcrossScans(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "sample.jpg")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	scan := func() *Model {
		m := NewModel()
		m.scanner = scanner.New(dir, filepath.Join(dir, "missing.db"))
		m.Update(m.startScan()())
		if m.scanErr != nil {
			t.Fatal(m.scanErr)
		}
		return m
	}
	m := scan()
	if len(m.items) != 1 {
		t.Fatal(m.items)
	}
	press(m, "Kfffffff")
	if len(m.items) != 0 || m.hidden != 1 || m.cursor != 0 {
		t.Fatal("kept item returned")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "sample" {
		t.Fatal("source changed")
	}
	if len(scan().items) != 0 {
		t.Fatal("kept item reappeared after restart")
	}
}

func TestKeptView(t *testing.T) {
	m := demoTrash(t)
	path := m.items[0].Path
	tab := func() { m.Update(tea.KeyPressMsg{Code: tea.KeyTab}) }
	press(m, "K f")
	tab()
	if !m.showKept || len(m.items) != 1 || m.items[0].Path != path || len(m.trash.selected) != 0 {
		t.Fatal("expected unfiltered kept view")
	}
	press(m, " ")
	review(m)
	if len(m.trash.selected) != 0 || len(m.trash.review) != 0 {
		t.Fatal("protected file selectable")
	}
	press(m, "K")
	if len(m.items) != 0 || m.hidden != 0 {
		t.Fatal("failed to unkeep")
	}
	tab()
	if m.showKept || m.ageFilterIdx != 1 || len(m.items) != 0 {
		t.Fatal("age filter lost")
	}
	press(m, "ffffff")
	if len(m.items) != 3 || m.items[0].Path != path {
		t.Fatal("missing unkept file")
	}
	fresh := NewModel()
	fresh.Update(fresh.startScan()())
	if len(fresh.items) != 3 || fresh.hidden != 0 {
		t.Fatal("unkeep did not persist")
	}
}
