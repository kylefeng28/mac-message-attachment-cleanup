package tui

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	previewPixels = 1024
	previewBytes  = 5 << 20
)

// previewImage returns one inline image without a trailing newline.
func previewImage(ctx context.Context, path string, columns, rows int) (string, error) {
	return renderPreview(path, columns, rows, func(src, dst string) error { return sipsThumbnail(ctx, src, dst) })
}

func renderPreview(path string, columns, rows int, thumbnail func(string, string) error) (string, error) {
	if columns < 1 || rows < 1 {
		return "", errors.New("invalid preview size")
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".heic", ".heif", ".webp":
	default:
		return "", fmt.Errorf("image preview: %w", errors.ErrUnsupported)
	}
	src, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(src)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.ErrUnsupported
	}

	dir, err := os.MkdirTemp("", "message-preview-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	dst := filepath.Join(dir, "thumbnail.png")
	if err := thumbnail(src, dst); err != nil {
		return "", err
	}
	f, err := os.Open(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, previewBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > previewBytes {
		return "", errors.New("thumbnail too large")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > previewPixels || cfg.Height > previewPixels {
		return "", errors.New("invalid thumbnail")
	}
	return fmt.Sprintf("\x1b]1337;File=inline=1;width=%d;height=%d;preserveAspectRatio=1:%s\x07", columns, rows, base64.StdEncoding.EncodeToString(data)), nil
}

func sipsThumbnail(parent context.Context, src, dst string) error {
	const sips = "/usr/bin/sips"
	if _, err := os.Stat(sips); err != nil {
		return errors.ErrUnsupported
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	err := exec.CommandContext(ctx, sips, "-Z", fmt.Sprint(previewPixels), "-s", "format", "png", src, "--out", dst).Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("sips thumbnail: %w", err)
	}
	return nil
}
