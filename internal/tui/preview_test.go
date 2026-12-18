package tui

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	if got, err := newFrameCache().previewImage(context.Background(), "sound.mp3", 10, 10); got != "" || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("%q, %v", got, err)
	}
	if got, err := newFrameCache().previewImage(context.Background(), "image.png", 0, 10); got != "" || err == nil {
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
	if _, err := newFrameCache().previewImage(context.Background(), path, 40, 12); err != nil {
		t.Fatal(err)
	}
}

func TestFirstVideoFrame(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("requires ffmpeg")
	}
	path := filepath.Join(t.TempDir(), "two frames.MOV")
	cmd := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=red:s=1280x720:r=1:d=1", "-f", "lavfi", "-i", "color=blue:s=1280x720:r=1:d=1", "-filter_complex", "concat=n=2:v=1:a=0", "-c:v", "mpeg4", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cache := newFrameCache()
	cache.dir = t.TempDir()
	got, err := cache.previewImage(context.Background(), path, 40, 12)
	if err != nil {
		t.Fatal(err)
	}
	_, payload, _ := strings.Cut(got, ":")
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(strings.TrimSuffix(payload, "\x07"))))
	if err != nil {
		t.Fatal(err)
	}
	r, _, b, _ := img.At(0, 0).RGBA()
	if r <= b || img.Bounds().Dx() != 1024 || img.Bounds().Dy() != 576 {
		t.Fatal("expected scaled red first frame", img.Bounds(), r, b)
	}
}
