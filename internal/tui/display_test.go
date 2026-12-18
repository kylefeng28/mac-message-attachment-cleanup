package tui

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestPreviewRestoresScreen(t *testing.T) {
	for _, input := range []string{"\n", ""} {
		var out strings.Builder
		p := imageDisplay{in: strings.NewReader(input), out: &out}
		err := p.show("image")
		if (input == "" && !errors.Is(err, io.EOF)) || (input != "" && err != nil) || !strings.HasSuffix(out.String(), "image\x1b[?1049l") {
			t.Fatal(err, out.String())
		}
	}
}
