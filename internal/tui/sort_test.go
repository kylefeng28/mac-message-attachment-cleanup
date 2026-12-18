package tui

import (
	"testing"
	"time"
)

func TestSorting(t *testing.T) {
	m := demoTrash(t)
	m.allItems[0].Sender = "z"
	m.allItems[1].Sender = "A"
	m.allItems[0].MessageDate = time.Unix(1, 0)
	m.allItems[1].MessageDate = time.Unix(2, 0)
	press(m, " ")
	for _, tt := range []struct{ key, name string }{{"s", "b.mov"}, {"s", "a.jpg"}, {"t", "c.png"}, {"t", "a.jpg"}, {"z", "a.jpg"}, {"z", "c.png"}} {
		press(m, tt.key)
		if m.items[0].Filename != tt.name || len(m.trash.selected) != 1 {
			t.Fatal(tt, m.items)
		}
	}
}
