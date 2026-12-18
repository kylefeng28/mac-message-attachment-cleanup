package tui

import (
	"os"
	"path/filepath"
	"testing"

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
