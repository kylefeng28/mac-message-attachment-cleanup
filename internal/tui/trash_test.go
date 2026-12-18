package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/keep"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

func demoTrash(t *testing.T) *Model {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	root := scanner.DefaultAttachmentsDir()
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"a.jpg", "b.mov", "c.png"} {
		if err := os.WriteFile(filepath.Join(root, name), make([]byte, 3-i), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := NewModel()
	m.previewEnabled = false
	m.trash.move = func(path string) error { return os.Rename(path, filepath.Join(dir, filepath.Base(path))) }
	m.Update(m.startScan()())
	if len(m.items) != 3 {
		t.Fatal(m.scanErr, m.items)
	}
	return m
}

func review(m *Model) { m.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}) }

func TestReviewAndTrash(t *testing.T) {
	m := demoTrash(t)
	review(m)
	if len(m.trash.review) != 0 {
		t.Fatal("empty review")
	}
	press(m, "  ")
	if len(m.trash.selected) != 0 {
		t.Fatal("deselect")
	}
	press(m, " j j ")
	review(m)
	if len(m.trash.review) != 3 || !strings.Contains(m.trashView(), "6 B") {
		t.Fatal(m.trashView())
	}
	press(m, "y")
	if m.trash.busy {
		t.Fatal("lowercase confirmation")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if len(m.trash.review) != 0 || len(m.trash.selected) != 3 {
		t.Fatal("cancel")
	}
	review(m)
	other, err := keep.Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Add(m.items[1].Path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.items[2].Path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'Y', Text: "Y"})
	if !m.trash.busy || cmd == nil {
		t.Fatal("no confirmation")
	}
	m.Update(cmd())
	if m.trash.busy || len(m.items) != 1 || m.hidden != 1 || m.result.TotalCount != 2 || !strings.Contains(m.notice, "1/3") {
		t.Fatal(m.notice, m.items)
	}
	if m.items[0].Filename != "c.png" {
		t.Fatal(m.items)
	}
}

func TestClearSelection(t *testing.T) {
	m := demoTrash(t)
	press(m, " f")
	if len(m.trash.selected) != 0 {
		t.Fatal("hidden selection")
	}
	press(m, "ffffff K")
	if len(m.trash.selected) != 0 || m.hidden != 1 {
		t.Fatal("kept selection")
	}
}
