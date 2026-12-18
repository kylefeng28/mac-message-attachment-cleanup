package tui

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestInclusiveRange(t *testing.T) {
	for _, keys := range []string{"vGv", "Gvgg ", " j vkvGvv"} {
		m := demoTrash(t)
		press(m, keys)
		if len(m.trash.selected) != 3 || m.anchor != nil {
			t.Fatal(keys, m.trash.selected)
		}
		review(m)
		if len(m.trash.review) != 3 {
			t.Fatal("review missing marks")
		}
	}
}

func TestRangeNavigationAndCancellation(t *testing.T) {
	m := demoTrash(t)
	m.height = 13
	press(m, " v")
	m.Update(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	if !strings.Contains(m.viewRow(1), "+") || !m.inRange(2, m.cursor) {
		t.Fatal("missing pending range")
	}
	review(m)
	if len(m.trash.review) != 0 {
		t.Fatal("reviewed unfinished range")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.anchor != nil || len(m.trash.selected) != 1 {
		t.Fatal("lost earlier marks")
	}
	press(m, "vggv")
	if len(m.trash.selected) != 3 {
		t.Fatal("overlapping selection toggled")
	}
	press(m, "vs")
	if m.anchor != nil {
		t.Fatal("range survived reordering")
	}
	press(m, "vf")
	if m.anchor != nil {
		t.Fatal("range survived filter")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	press(m, "v")
	if m.anchor != nil {
		t.Fatal("range in kept view")
	}
}

func TestRangeChangedFile(t *testing.T) {
	m := demoTrash(t)
	press(m, "vG")
	if err := os.WriteFile(m.items[1].Path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	press(m, " ")
	if len(m.trash.selected) != 0 || m.notice == "" {
		t.Fatal("partial selection")
	}
}

func TestDuplicateRange(t *testing.T) {
	m := duplicateFixture(t)
	openDuplicates(t, m)
	press(m, "vjv")
	if len(m.duplicates.selected) != 0 || !strings.Contains(m.notice, "one copy") {
		t.Fatal("last copy not protected")
	}
	press(m, "v ")
	if len(m.duplicates.selected) != 1 {
		t.Fatal("single row range")
	}
	press(m, "vl")
	if m.anchor != nil {
		t.Fatal("range crossed groups")
	}
}
