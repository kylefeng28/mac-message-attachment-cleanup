package tui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sakuya/mac-message-attachments-cleanup/internal/scanner"
)

type frameCache struct {
	dir     string
	slot    chan struct{}
	extract func(context.Context, string, string) error
}

func newFrameCache() *frameCache {
	c := &frameCache{slot: make(chan struct{}, 1), extract: videoThumbnail}
	if root, err := os.UserCacheDir(); err == nil {
		c.dir = filepath.Join(root, "mac-message-attachments-cleanup", "frames-v1")
	}
	return c
}

func isVideo(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mov", ".mp4", ".m4v", ".3gp":
		return true
	}
	return false
}

func frameName(path string, size int64, modified time.Time) string {
	key := fmt.Sprintf("%s\x00%d:%d", path, size, modified.UnixNano())
	return fmt.Sprintf("%x.png", sha256.Sum256([]byte(key)))
}

// Only prune our own hashed filenames after a successful, unfiltered scan.
func (c *frameCache) prune(items []scanner.Attachment) {
	if c.dir == "" {
		return
	}
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	live := make(map[string]bool)
	for _, a := range items {
		if isVideo(a.Path) {
			live[frameName(a.Path, a.Size, a.ModTime)] = true
		}
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type().IsRegular() && !live[name] && len(name) == 68 && strings.HasSuffix(name, ".png") {
			if _, err := hex.DecodeString(name[:64]); err == nil {
				_ = os.Remove(filepath.Join(c.dir, name))
			}
		}
	}
}

// Cache hits bypass the encoder. Recheck after acquiring the slot because
// the foreground and prefetcher may have requested the same video.
func (c *frameCache) frame(ctx context.Context, path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, os.ErrInvalid
	}
	name := frameName(path, info.Size(), info.ModTime())
	dst := filepath.Join(c.dir, name)
	if c.dir != "" {
		if data, err := readThumbnail(dst); err == nil {
			return data, nil
		}
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case c.slot <- struct{}{}:
	}
	defer func() { <-c.slot }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.dir != "" {
		if data, err := readThumbnail(dst); err == nil {
			return data, nil
		}
	}
	data, err := makePNG(path, func(src, out string) error { return c.extract(ctx, src, out) })
	if err != nil {
		return nil, err
	}
	if c.dir != "" && ctx.Err() == nil {
		c.save(dst, data)
	}
	return data, nil
}

// A full or read-only cache must not prevent an interactive preview.
func (c *frameCache) save(dst string, data []byte) {
	if os.MkdirAll(c.dir, 0700) != nil {
		return
	}
	f, err := os.CreateTemp(c.dir, ".frame-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil && closeErr == nil {
		_ = os.Rename(f.Name(), dst)
	}
}
