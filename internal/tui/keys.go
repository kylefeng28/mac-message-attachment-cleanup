package tui

import "charm.land/bubbles/v2/key"

// KeyMap defines the key bindings for the main view
type KeyMap struct {
	Select, Range, Trash, Duplicates key.Binding
	Up                               key.Binding
	Down                             key.Binding
	PageForward, PageBack            key.Binding
	Keep, KeptView                   key.Binding
	Preview                          key.Binding
	Open                             key.Binding
	Filter                           key.Binding
	Quit                             key.Binding
	Help                             key.Binding
}

// ShortHelp returns the short help keybindings (shown in footer)
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Select, k.Range, k.Trash, k.Duplicates, k.KeptView, k.Keep, k.Help, k.Up, k.Down, k.Preview, k.Filter, k.Open, k.Quit}
}

// FullHelp returns the full set of keybindings for the help overlay
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Select, k.Range, k.Trash, k.Duplicates, k.KeptView, k.Keep, k.Help, k.Up, k.Down, k.Preview, k.Open},
		{k.PageForward, k.PageBack},
		{k.Filter, k.Quit},
	}
}

var DefaultKeyMap = KeyMap{
	Range:      key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "range")),
	Duplicates: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "duplicates")),
	KeptView:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "kept")),
	Select:     key.NewBinding(key.WithKeys("space", " "), key.WithHelp("space", "select")),
	Trash:      key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "Trash")),
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	PageForward: key.NewBinding(key.WithKeys("ctrl+f"), key.WithHelp("ctrl+f", "page forward")),
	PageBack:    key.NewBinding(key.WithKeys("ctrl+b"), key.WithHelp("ctrl+b", "page back")),
	Keep:        key.NewBinding(key.WithKeys("K", "shift+k"), key.WithHelp("K", "keep")),
	Preview:     key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "preview")),
	Open: key.NewBinding(
		key.WithKeys("o"),
		key.WithHelp("o", "Finder"),
	),
	Filter: key.NewBinding(
		key.WithKeys("f"),
		key.WithHelp("f", "age"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}
