package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

func TestPrefetchViewport(t *testing.T) {
	c, calls := testFrames(t)
	m := NewModel()
	m.frames = c
	m.previewEnabled = true
	m.width, m.height = 100, 16
	dir := t.TempDir()
	for i := range 20 {
		path := filepath.Join(dir, fmt.Sprintf("%d.mp4", i))
		if i == 2 {
			path += ".jpg"
		}
		if err := os.WriteFile(path, []byte("video"), 0600); err != nil {
			t.Fatal(err)
		}
		m.items = append(m.items, scanner.Attachment{Path: path})
	}
	cmd := m.syncPrefetch(m.currentPane())
	if cmd == nil || len(m.prefetch.paths) != 14 || slices.Contains(m.prefetch.paths, m.items[2].Path) || slices.Contains(m.prefetch.paths, m.items[15].Path) {
		t.Fatal(m.prefetch.paths)
	}
	m.cursor++
	if m.syncPrefetch(m.currentPane()) != nil {
		t.Fatal("restarted unchanged window")
	}
	m.Update(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'f'})
	cmd()
	if calls.Load() != 0 {
		t.Fatal("ran an obsolete job")
	}
	paths := m.prefetch.paths
	if len(paths) != 15 || paths[0] != m.items[5].Path || paths[14] != m.items[19].Path {
		t.Fatal(paths)
	}
	m.prefetch.cancel()
	m.prefetch = prefetchState{}
	run := m.syncPrefetch(m.currentPane())
	run()
	if calls.Load() != 15 {
		t.Fatal("scheduled job missed videos", calls.Load())
	}
	c.warm(context.Background(), paths)
	if calls.Load() != 15 {
		t.Fatal(calls.Load())
	}
	if _, err := c.previewImage(context.Background(), paths[10], 40, 12); err != nil || calls.Load() != 15 {
		t.Fatal("foreground cache miss", err)
	}
	press(m, "?")
	if len(m.prefetch.paths) != 0 || m.prefetch.cancel != nil {
		t.Fatal("still prefetching with pane hidden")
	}
}
