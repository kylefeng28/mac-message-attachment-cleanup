package tui

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
)

const prefetchPages = 3 // Visible page plus two ahead.

type prefetchState struct {
	paths  []string
	cancel context.CancelFunc
}

func (m *Model) syncPrefetch(target pane) tea.Cmd {
	var paths []string
	if target.path != "" && m.frames.dir != "" {
		end := min(len(m.items), m.scrollOff+prefetchPages*target.rows)
		for _, a := range m.items[m.scrollOff:end] {
			if isVideo(a.Path) {
				paths = append(paths, a.Path)
			}
		}
	}
	if slices.Equal(paths, m.prefetch.paths) {
		return nil
	}
	if m.prefetch.cancel != nil {
		m.prefetch.cancel()
	}
	m.prefetch = prefetchState{paths: paths}
	if len(paths) == 0 {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.prefetch.cancel = cancel
	cache := m.frames
	return func() tea.Msg {
		// Let navigation settle and the selected preview start first.
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(250 * time.Millisecond):
		}
		cache.warm(ctx, paths)
		return nil
	}
}

func (c *frameCache) warm(ctx context.Context, paths []string) {
	if ctx.Err() != nil || c.dir == "" || os.MkdirAll(c.dir, 0700) != nil {
		return
	}
	for _, path := range paths {
		if ctx.Err() != nil {
			return
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		dst := filepath.Join(c.dir, frameName(path, info.Size(), info.ModTime()))
		// Avoid reading cached PNGs into memory on every scroll.
		if fi, err := os.Lstat(dst); err == nil && fi.Mode().IsRegular() {
			continue
		}
		_, err = c.frame(ctx, path)
		if errors.Is(err, exec.ErrNotFound) {
			return
		}
		// Don't keep encoding speculative frames if persistence is unavailable.
		if err == nil {
			if _, err := os.Stat(dst); err != nil {
				return
			}
		}
	}
}
