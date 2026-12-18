package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type pane struct {
	path                string
	column, width, rows int
}

type previewState struct {
	target pane
	ctx    context.Context
	cancel context.CancelFunc
	id     int
	status string
}

type previewDone struct {
	id    int
	image string
	err   error
}

func directITerm() bool {
	return os.Getenv("TERM_PROGRAM") == "iTerm.app" && os.Getenv("TMUX") == "" && os.Getenv("STY") == ""
}

func (m *Model) currentPane() pane {
	if m.duplicates != nil || m.trash.busy || len(m.trash.review) > 0 || !m.previewEnabled || m.showHelp || len(m.items) == 0 || m.width < 60 || m.height < 16 {
		return pane{}
	}
	left := min(80, max(32, m.width*55/100))
	return pane{m.items[m.cursor].Path, left + 3, m.width - left - 3, m.visibleRows()}
}

// The list header occupies row 5. Keep the image inside the blank cells to
// the right of the divider, preserving Bubble Tea's own cursor position.
const firstListRow = 6

func (p pane) draw(image string) string {
	var b strings.Builder
	b.WriteString("\x1b7")
	for i := 0; i < p.rows; i++ {
		fmt.Fprintf(&b, "\x1b[%d;%dH\x1b[K", firstListRow+i, p.column)
	}
	if image != "" {
		fmt.Fprintf(&b, "\x1b[%d;%dH%s", firstListRow, p.column, image)
	}
	b.WriteString("\x1b8")
	return b.String()
}

func (m *Model) syncPreview() tea.Cmd {
	target := m.currentPane()
	return tea.Batch(m.syncPrefetch(target), m.syncSelection(target))
}

func (m *Model) syncSelection(target pane) tea.Cmd {
	prev := m.preview.target
	if target == prev {
		return nil
	}
	if m.preview.cancel != nil {
		m.preview.cancel()
	}
	m.preview = previewState{target: target, id: m.preview.id + 1}
	if target.path == "" {
		return tea.ClearScreen
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.preview.ctx = ctx
	m.preview.cancel = cancel
	m.preview.status = "Loading…"
	id := m.preview.id
	load := func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(100 * time.Millisecond):
		}
		img, err := m.frames.previewImage(ctx, target.path, target.width, target.rows)
		return previewDone{id, img, err}
	}
	if prev.column != target.column || prev.rows != target.rows {
		return tea.Sequence(tea.ClearScreen, load)
	}
	return tea.Sequence(m.preview.paint(""), load)
}

// Bubble Tea stringifies RawMsg on delivery. A key can cancel the preview
// between the thumbnail finishing and the terminal receiving that message.
type paneOutput struct {
	ctx  context.Context
	data string
}

func (o paneOutput) String() string {
	if o.ctx.Err() != nil {
		return ""
	}
	return o.data
}
func (s previewState) paint(image string) tea.Cmd {
	return tea.Raw(paneOutput{s.ctx, s.target.draw(image)})
}
