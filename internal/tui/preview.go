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
func (c *frameCache) previewImage(ctx context.Context, path string, columns, rows int) (string, error) {
	if columns < 1 || rows < 1 {
		return "", errors.New("invalid preview size")
	}
	if isVideo(path) {
		data, err := c.frame(ctx, path)
		if err != nil {
			return "", err
		}
		return inlineImage(data, columns, rows), nil
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".heic", ".heif", ".webp":
		return renderPreview(path, columns, rows, func(src, dst string) error { return sipsThumbnail(ctx, src, dst) })
	default:
		return "", errors.ErrUnsupported
	}
}

func renderPreview(path string, columns, rows int, thumbnail func(string, string) error) (string, error) {
	data, err := makePNG(path, thumbnail)
	if err != nil {
		return "", err
	}
	return inlineImage(data, columns, rows), nil
}

func makePNG(path string, thumbnail func(string, string) error) ([]byte, error) {
	src, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(src)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.ErrUnsupported
	}

	dir, err := os.MkdirTemp("", "message-preview-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	dst := filepath.Join(dir, "thumbnail.png")
	if err := thumbnail(src, dst); err != nil {
		return nil, err
	}
	return readThumbnail(dst)
}
func readThumbnail(dst string) ([]byte, error) {
	f, err := os.Open(dst)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, previewBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > previewBytes {
		return nil, errors.New("thumbnail too large")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > previewPixels || cfg.Height > previewPixels {
		return nil, errors.New("invalid thumbnail")
	}
	return data, nil
}
func inlineImage(data []byte, columns, rows int) string {
	return fmt.Sprintf("\x1b]1337;File=inline=1;width=%d;height=%d;preserveAspectRatio=1:%s\x07", columns, rows, base64.StdEncoding.EncodeToString(data))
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

func videoThumbnail(parent context.Context, src, dst string) error {
	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	defer cancel()
	// Only read local QuickTime-family containers, never playlists or remote URLs.
	scale := fmt.Sprintf("scale=w=min(%d\\,iw):h=min(%d\\,ih):force_original_aspect_ratio=decrease", previewPixels, previewPixels)
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-i", src,
		"-map", "0:V:0", "-frames:v", "1", "-vf", scale, "-f", "image2", "-update", "1", dst)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("extract video frame: %w", err)
	}
	return nil
}
