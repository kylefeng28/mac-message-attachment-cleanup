package tui

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

type duplicateCopy struct {
	scanner.Attachment
	info os.FileInfo
}
type duplicateGroup struct {
	digest [32]byte
	copies []duplicateCopy
}
type duplicateDialog struct {
	cancel              context.CancelFunc
	groups              []duplicateGroup
	selected            map[string]os.FileInfo
	group, row, skipped int
}
type duplicatesDone struct {
	dialog  *duplicateDialog
	groups  []duplicateGroup
	skipped int
}

func (m *Model) startDuplicates() tea.Cmd {
	if m.showKept || len(m.items) < 2 {
		m.notice = "Need at least two unprotected files in this list"
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &duplicateDialog{cancel: cancel, selected: make(map[string]os.FileInfo)}
	m.anchor = nil
	m.duplicates = d
	items := m.items
	return func() tea.Msg {
		groups, skipped := findDuplicates(ctx, items)
		return duplicatesDone{d, groups, skipped}
	}
}

// Read only files with a size collision. Preserve the current sort order.
func findDuplicates(ctx context.Context, items []scanner.Attachment) ([]duplicateGroup, int) {
	sizes := make(map[int64]int)
	for _, a := range items {
		sizes[a.Size]++
	}
	var groups []duplicateGroup
	indexes := make(map[[32]byte]int)
	buf := make([]byte, 256<<10)
	skipped := 0
	for _, a := range items {
		if ctx.Err() != nil {
			return nil, skipped
		}
		if sizes[a.Size] < 2 {
			continue
		}
		sum, info, err := hashCopy(ctx, a, buf)
		if err != nil {
			skipped++
			continue
		}
		i, ok := indexes[sum]
		if !ok {
			i = len(groups)
			indexes[sum] = i
			groups = append(groups, duplicateGroup{digest: sum})
		}
		groups[i].copies = append(groups[i].copies, duplicateCopy{a, info})
	}
	var matches []duplicateGroup
	for _, g := range groups {
		if len(g.copies) > 1 {
			matches = append(matches, g)
		}
	}
	return matches, skipped
}

func hashCopy(ctx context.Context, a scanner.Attachment, buf []byte) ([32]byte, os.FileInfo, error) {
	var digest [32]byte
	before, err := os.Lstat(a.Path)
	if err != nil || !before.Mode().IsRegular() || before.Size() != a.Size || !before.ModTime().Equal(a.ModTime) {
		return digest, nil, errors.New("file changed")
	}
	f, err := os.Open(a.Path)
	if err != nil {
		return digest, nil, err
	}
	defer f.Close()
	h := sha256.New()
	for {
		if err := ctx.Err(); err != nil {
			return digest, nil, err
		}
		n, err := f.Read(buf)
		h.Write(buf[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			return digest, nil, err
		}
	}
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) || after.Size() != a.Size || !after.ModTime().Equal(a.ModTime) {
		return digest, nil, errors.New("file changed")
	}
	h.Sum(digest[:0])
	return digest, after, nil
}

func (m *Model) duplicateKey(msg tea.KeyPressMsg) tea.Cmd {
	d := m.duplicates
	m.notice = ""
	switch msg.String() {
	case "esc", "q", "ctrl+c":
		if m.anchor != nil {
			m.anchor = nil
			if msg.String() == "esc" {
				return nil
			}
		}
		if d.cancel != nil {
			d.cancel()
		}
		m.duplicates = nil
		return nil
	}
	if len(d.groups) == 0 {
		return nil
	}
	copies := d.groups[d.group].copies
	switch {
	case key.Matches(msg, DefaultKeyMap.Down):
		d.row = min(len(copies)-1, d.row+1)
	case key.Matches(msg, DefaultKeyMap.Up):
		d.row = max(0, d.row-1)
	case msg.String() == "right" || msg.String() == "l":
		d.group = min(len(d.groups)-1, d.group+1)
		d.row = 0
		m.anchor = nil
	case msg.String() == "left" || msg.String() == "h":
		d.group = max(0, d.group-1)
		d.row = 0
		m.anchor = nil
	case key.Matches(msg, DefaultKeyMap.Range, DefaultKeyMap.Select):
		m.markRows(d.row, key.Matches(msg, DefaultKeyMap.Range))
	case key.Matches(msg, DefaultKeyMap.Trash):
		m.reviewTrash()
	}
	return nil
}

func (m *Model) duplicateView() string {
	d := m.duplicates
	var b strings.Builder
	if d.cancel != nil {
		return "Scanning for exact duplicates…  Esc cancel"
	}
	fmt.Fprintf(&b, "Exact duplicates • %d groups • %d selected • %d skipped\n", len(d.groups), len(d.selected), d.skipped)
	if len(d.groups) == 0 {
		return b.String() + "No matches in this list. Esc back"
	}
	copies := d.groups[d.group].copies
	fmt.Fprintf(&b, "Group %d/%d • %s each • copy %d/%d\n", d.group+1, len(d.groups), formatBytes(copies[0].Size), d.row+1, len(copies))
	b.WriteString("←/→ group • ↑/↓ copy • Space mark • v range\nCtrl-d review • Esc discard\n")
	if m.anchor != nil {
		b.WriteString(m.rangeHint(d.row) + "\n")
	} else {
		b.WriteString(errorStyle.Render(m.notice) + "\n")
	}
	rows := max(1, (m.height-9)/2)
	start := max(0, d.row-rows+1)
	for i := start; i < min(len(copies), start+rows); i++ {
		a := copies[i]
		mark := "[ ]"
		if m.inRange(i, d.row) {
			mark = "[+]"
		} else if d.selected[a.Path] != nil {
			mark = "[x]"
		}
		sender := a.Sender
		if sender == "" {
			sender = "unknown"
		}
		rel, _ := filepath.Rel(scanner.DefaultAttachmentsDir(), a.Path)
		line := fmt.Sprintf("%s %s  %q  %q\n    %q", mark, attachmentDate(a.Attachment).Format("2006-01-02"), sender, a.Filename, rel)
		if i == d.row {
			line = selectedStyle.Render("> " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	w := max(1, min(110, m.width-6))
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).Render(lipgloss.NewStyle().MaxWidth(w).Render(b.String()))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Recheck both sides of each match before obtaining the keep-list lock.
func (d *duplicateDialog) survivors() map[string]duplicateCopy {
	result := make(map[string]duplicateCopy)
	buf := make([]byte, 256<<10)
	for _, g := range d.groups {
		var marked []duplicateCopy
		for _, a := range g.copies {
			if d.selected[a.Path] != nil {
				marked = append(marked, a)
			}
		}
		if len(marked) == 0 {
			continue
		}
		for _, a := range g.copies {
			if d.selected[a.Path] != nil {
				continue
			}
			sum, info, err := hashCopy(context.Background(), a.Attachment, buf)
			if err == nil && sum == g.digest && os.SameFile(info, a.info) {
				for _, target := range marked {
					targetSum, targetInfo, err := hashCopy(context.Background(), target.Attachment, buf)
					if err == nil && targetSum == sum && os.SameFile(targetInfo, target.info) {
						result[target.Path] = a
					}
				}
				break
			}
		}
	}
	return result
}
