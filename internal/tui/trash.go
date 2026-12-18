package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

type trashState struct {
	selected map[string]os.FileInfo
	review   []scanner.Attachment
	offset   int
	busy     bool
	move     func(string) error
}

func moveToTrash(path string) error {
	if err := exec.Command("/usr/bin/trash", path).Run(); err != nil {
		return err
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return errors.New("file still present")
	}
	return nil
}

func (m *Model) toggleSelection() {
	if len(m.items) == 0 {
		return
	}
	a := m.items[m.cursor]
	if _, ok := m.trash.selected[a.Path]; ok {
		delete(m.trash.selected, a.Path)
		return
	}
	info, err := os.Lstat(a.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != a.Size || !info.ModTime().Equal(a.ModTime) {
		m.notice = "File missing or changed. Restart to rescan."
		return
	}
	m.trash.selected[a.Path] = info
}

func (m *Model) selection() map[string]os.FileInfo {
	if m.duplicates != nil {
		return m.duplicates.selected
	}
	return m.trash.selected
}
func (m *Model) reviewTrash() {
	selected := m.selection()
	for _, a := range m.items {
		if selected[a.Path] != nil {
			m.trash.review = append(m.trash.review, a)
		}
	}
	m.trash.offset = 0
	if len(m.trash.review) == 0 {
		m.notice = "Press Space to select files first"
	}
}

func (m *Model) trashView() string {
	if m.trash.busy {
		return "Moving files to Trash and rescanning…"
	}
	var total int64
	for _, a := range m.trash.review {
		total += a.Size
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Move %d files (%s) to Trash?\n", len(m.trash.review), formatBytes(total))
	b.WriteString("Y confirm • Esc cancel • j/k review\nMessages may lose access to these files.\n\n")
	start := m.trash.offset
	end := min(len(m.trash.review), start+max(1, m.height-5))
	for _, a := range m.trash.review[start:end] {
		rel, _ := filepath.Rel(scanner.DefaultAttachmentsDir(), a.Path)
		fmt.Fprintf(&b, "%s  %q\n", formatBytes(a.Size), rel)
	}
	return b.String()
}

func (m *Model) handleReview(key string) tea.Cmd {
	t := &m.trash
	switch key {
	case "down", "j":
		t.offset = min(t.offset+1, max(0, len(t.review)-max(1, m.height-5)))
	case "up", "k":
		t.offset = max(0, t.offset-1)
	case "Y", "shift+y":
		t.busy = true
		return m.trashCommand()
	case "esc", "n", "N", "q", "ctrl+c", "enter":
		t.review = nil
		m.notice = "Cancelled • selection retained"
	}
	return nil
}

type trashDone struct {
	scan   scanDoneMsg
	notice string
}

func (m *Model) trashCommand() tea.Cmd {
	batch, selected, move := m.trash.review, m.selection(), m.trash.move
	duplicates := m.duplicates
	store, scan := m.kept, m.startScan()
	root := scanner.DefaultAttachmentsDir()
	return func() tea.Msg {
		var survivors map[string]duplicateCopy
		if duplicates != nil {
			survivors = duplicates.survivors()
		}
		moved := 0
		var first error
		err := store.WithLockedPaths(func(kept func(string) bool) error {
			for _, a := range batch {
				err := validateTarget(root, a.Path, selected[a.Path], kept)
				if err == nil && duplicates != nil {
					survivor, ok := survivors[a.Path]
					if !ok || validateFile(root, survivor.Path, survivor.info) != nil {
						err = errors.New("duplicate changed or missing")
					}
				}
				if err == nil {
					err = move(a.Path)
				}
				if err == nil {
					moved++
				} else if first == nil {
					first = err
				}
			}
			return nil
		})
		if err != nil {
			first = fmt.Errorf("keep list unavailable: %w", err)
		}
		notice := fmt.Sprintf("Moved %d/%d to Trash", moved, len(batch))
		if first != nil {
			notice += " • " + first.Error()
		}
		return trashDone{scan().(scanDoneMsg), notice}
	}
}

func validateTarget(root, path string, selected os.FileInfo, kept func(string) bool) error {
	if selected == nil || kept(path) {
		return errors.New("unselected or kept file skipped")
	}
	return validateFile(root, path, selected)
}

func validateFile(root, path string, selected os.FileInfo) error {
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(path) {
		return errors.New("outside Attachments")
	}
	resolved, err := filepath.EvalSymlinks(path)
	base, baseErr := filepath.EvalSymlinks(root)
	if err != nil || baseErr != nil || resolved != filepath.Join(base, rel) {
		return errors.New("missing or redirected file skipped")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, selected) || info.Size() != selected.Size() || !info.ModTime().Equal(selected.ModTime()) {
		return errors.New("changed file skipped")
	}
	return nil
}
