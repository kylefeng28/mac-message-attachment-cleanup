package tui

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPreviewImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unsafe\x07.JPG")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 1))); err != nil {
		t.Fatal(err)
	}
	var output string
	got, err := renderPreview(path, 40, 12, func(src, dst string) error {
		if src != path {
			t.Fatal("wrong source")
		}
		output = dst
		return os.WriteFile(dst, buf.Bytes(), 0600)
	})
	want := "\x1b]1337;File=inline=1;width=40;height=12;preserveAspectRatio=1:" + base64.StdEncoding.EncodeToString(buf.Bytes()) + "\x07"
	if err != nil || got != want {
		t.Fatalf("%q, %v", got, err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("thumbnail left behind")
	}
	for _, data := range [][]byte{[]byte("bad"), make([]byte, previewBytes+1)} {
		got, err := renderPreview(path, 40, 12, func(_, dst string) error { return os.WriteFile(dst, data, 0600) })
		if err == nil || got != "" {
			t.Fatal("accepted invalid thumbnail")
		}
	}
}

func TestPreviewImageUnsupported(t *testing.T) {
	if got, err := previewImage(context.Background(), "movie.mov", 10, 10); got != "" || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("%q, %v", got, err)
	}
	if got, err := previewImage(context.Background(), "image.png", 0, 10); got != "" || err == nil {
		t.Fatal("accepted zero width")
	}
}

func TestMacThumbnail(t *testing.T) {
	if _, err := os.Stat("/usr/bin/sips"); err != nil {
		t.Skip("requires macOS sips")
	}
	path := filepath.Join(t.TempDir(), "sample.png")
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1500, 750))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := previewImage(context.Background(), path, 40, 12); err != nil {
		t.Fatal(err)
	}
}
