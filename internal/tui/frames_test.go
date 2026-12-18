package tui

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

func testFrames(t *testing.T) (*frameCache, *atomic.Int32) {
	t.Helper()
	c := newFrameCache()
	c.dir = filepath.Join(t.TempDir(), "frames")
	calls := new(atomic.Int32)
	c.extract = func(ctx context.Context, src, dst string) error {
		calls.Add(1)
		f, err := os.Create(dst)
		if err != nil {
			return err
		}
		defer f.Close()
		return png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	}
	return c, calls
}

func TestFrameReuseAndPrune(t *testing.T) {
	c, calls := testFrames(t)
	path := filepath.Join(t.TempDir(), "movie.MOV")
	write := func(content string) scanner.Attachment {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return scanner.Attachment{Path: path, Size: info.Size(), ModTime: info.ModTime()}
	}
	a := write("first")
	ctx := context.Background()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := c.frame(ctx, path); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	restart := newFrameCache()
	restart.dir, restart.extract = c.dir, c.extract
	img, err := restart.previewImage(ctx, path, 22, 11)
	if err != nil || !strings.Contains(img, "width=22;height=11") || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
	old := filepath.Join(c.dir, frameName(path, a.Size, a.ModTime))
	info, err := os.Stat(old)
	if err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatal("cache permissions", err)
	}
	if err := os.WriteFile(old, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.frame(ctx, path); err != nil || calls.Load() != 2 {
		t.Fatal("repair", err)
	}
	b := write("different")
	if _, err := c.frame(ctx, path); err != nil || calls.Load() != 3 {
		t.Fatal("invalidation", err)
	}
	other := filepath.Join(c.dir, "other.png")
	if err := os.WriteFile(other, nil, 0600); err != nil {
		t.Fatal(err)
	}
	c.prune([]scanner.Attachment{b})
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("obsolete frame retained")
	}
	if _, err := c.frame(ctx, path); err != nil || calls.Load() != 3 {
		t.Fatal("valid frame lost", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := c.frame(ctx, path); !os.IsNotExist(err) {
		t.Fatal("served missing video")
	}
	c.prune(nil)
	if entries, err := os.ReadDir(c.dir); err != nil || len(entries) != 1 || entries[0].Name() != "other.png" {
		t.Fatal(entries, err)
	}
}
