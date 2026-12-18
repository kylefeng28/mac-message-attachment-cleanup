package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

func duplicateFixture(t *testing.T) *Model {
	t.Helper()
	m := demoTrash(t)
	m.width, m.height = 110, 26
	for name, data := range map[string]string{"copy1.jpg": "abcde", "copy2.mov": "abcde", "other.png": "edcba", "small.jpg": "same", "small2.jpg": "same"} {
		if err := os.WriteFile(filepath.Join(scanner.DefaultAttachmentsDir(), name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m.Update(m.startScan()())
	return m
}

func openDuplicates(t *testing.T, m *Model) {
	t.Helper()
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if cmd == nil {
		t.Fatal("no duplicate scan")
	}
	m.Update(cmd())
}

func TestDuplicateReview(t *testing.T) {
	m := duplicateFixture(t)
	press(m, "G ")
	openDuplicates(t, m)
	d := m.duplicates
	if len(d.groups) != 2 || len(d.groups[0].copies) != 2 || !strings.Contains(m.View().Content, "copy1.jpg") {
		t.Fatal(d.groups, m.View().Content)
	}
	press(m, " j ")
	if len(d.selected) != 1 || !strings.Contains(m.notice, "one copy") {
		t.Fatal("last copy not protected")
	}
	press(m, "l ")
	review(m)
	if len(m.trash.review) != 2 {
		t.Fatal("included main list marks", m.trash.review)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if len(d.selected) != 2 || len(m.trash.review) != 0 {
		t.Fatal("review cancellation")
	}
	review(m)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'Y', Text: "Y"})
	m.Update(cmd())
	if m.duplicates != nil || len(m.items) != 6 || !strings.Contains(m.notice, "2/2") {
		t.Fatal(m.notice, m.items)
	}
	openDuplicates(t, m)
	if len(m.duplicates.groups) != 0 {
		t.Fatal("duplicates remain")
	}
}

func TestDuplicateMissingSurvivor(t *testing.T) {
	m := duplicateFixture(t)
	openDuplicates(t, m)
	press(m, " ")
	review(m)
	copies := m.duplicates.groups[0].copies
	if err := os.Rename(copies[1].Path, copies[1].Path+".gone"); err != nil {
		t.Fatal(err)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'Y', Text: "Y"})
	m.Update(cmd())
	if _, err := os.Stat(copies[0].Path); err != nil || !strings.Contains(m.notice, "0/1") {
		t.Fatal(m.notice, err)
	}
}

func TestDuplicateCancelAndKeep(t *testing.T) {
	m := duplicateFixture(t)
	press(m, "K")
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(cmd())
	if m.duplicates != nil {
		t.Fatal("cancelled scan reopened")
	}
	openDuplicates(t, m)
	if len(m.duplicates.groups) != 1 {
		t.Fatal("kept file included")
	}
	press(m, " ")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if len(m.trash.selected) != 0 {
		t.Fatal("discarded marks leaked")
	}
	if err := os.Rename(m.items[2].Path, m.items[2].Path+".missing"); err != nil {
		t.Fatal(err)
	}
	_, skipped := findDuplicates(context.Background(), m.items)
	if skipped != 1 {
		t.Fatal(skipped)
	}
}

func TestDuplicateContentChanged(t *testing.T) {
	m := duplicateFixture(t)
	openDuplicates(t, m)
	press(m, " ")
	a := m.duplicates.groups[0].copies[0]
	if err := os.WriteFile(a.Path, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(a.Path, a.ModTime, a.ModTime); err != nil {
		t.Fatal(err)
	}
	if len(m.duplicates.survivors()) != 0 {
		t.Fatal("approved modified file with matching size and timestamp")
	}
}
