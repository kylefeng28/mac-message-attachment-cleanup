package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
	"strings"
	"testing"
)

func TestPreviewPane(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "iTerm.app")
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	m := NewModel()
	m.scanning = false
	m.result = &scanner.ScanResult{}
	m.items = []scanner.Attachment{{Path: "one.jpg"}, {Path: "two.png"}}
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	if cmd == nil || !strings.Contains(m.View().Content, "Loading") {
		t.Fatal("preview not scheduled")
	}
	first := m.preview.id
	press(m, "j")
	if _, cmd := m.Update(previewDone{id: first, image: "old"}); cmd != nil {
		t.Fatal("stale preview")
	}
	_, cmd = m.Update(previewDone{id: m.preview.id, image: "new"})
	if cmd == nil || !strings.Contains(fmt.Sprint(cmd().(tea.RawMsg).Msg), "\x1b[6;58Hnew") {
		t.Fatal("image placement")
	}
	press(m, "p")
	if fmt.Sprint(cmd().(tea.RawMsg).Msg) != "" {
		t.Fatal("queued image survived cancellation")
	}
	if m.currentPane().path != "" {
		t.Fatal("toggle")
	}
	press(m, "p")
	m.Update(tea.WindowSizeMsg{Width: 45, Height: 25})
	if m.currentPane().path != "" {
		t.Fatal("narrow terminal")
	}
}
