package tui

import (
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
)

type previewDone struct{ err error }

func (m *Model) preview() tea.Cmd {
	if len(m.items) == 0 {
		return nil
	}
	if !m.items[m.cursor].ExistsOnDisk {
		m.notice = "Preview unavailable • file missing"
		return nil
	}
	if os.Getenv("TERM_PROGRAM") != "iTerm.app" || os.Getenv("TMUX") != "" || os.Getenv("STY") != "" {
		m.notice = "Preview requires a direct iTerm2 session"
		return nil
	}
	p := &imageDisplay{path: m.items[m.cursor].Path, columns: max(1, m.width-1), rows: max(1, m.height-3)}
	return tea.Exec(p, func(err error) tea.Msg { return previewDone{err} })
}

// Bubble Tea releases the terminal so its text renderer won't strip the OSC.
type imageDisplay struct {
	path          string
	columns, rows int
	in            io.Reader
	out           io.Writer
}

func (p *imageDisplay) SetStdin(r io.Reader)  { p.in = r }
func (p *imageDisplay) SetStdout(w io.Writer) { p.out = w }
func (p *imageDisplay) SetStderr(io.Writer)   {}
func (p *imageDisplay) Run() error {
	img, err := previewImage(p.path, p.columns, p.rows)
	if err != nil {
		return err
	}
	return p.show(img)
}
func (p *imageDisplay) show(img string) error {
	defer io.WriteString(p.out, "\x1b[?1049l")
	if _, err := io.WriteString(p.out, "\x1b[?1049h\x1b[2J\x1b[HPress Enter to return\r\n"+img); err != nil {
		return err
	}
	var b [1]byte
	for {
		if _, err := io.ReadFull(p.in, b[:]); err != nil {
			return err
		}
		if b[0] == '\n' || b[0] == '\r' {
			return nil
		}
	}
}
