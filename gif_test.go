package main

import (
	"context"
	"fmt"
	"image/gif"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func gifTools(t *testing.T) {
	t.Helper()
	dir, err := filepath.Abs("artifacts")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(localTool(name)); err != nil {
			t.Skip("restore FFmpeg tools")
		}
	}
}

func TestGalleryAnimationHelper(t *testing.T) {
	if os.Getenv("RIPMEDIA_GIF_HELPER") != "1" {
		return
	}
	if !slices.Contains(os.Args, "after:FILE {type|_lit[unknown]} {_path}") ||
		!slices.Contains(os.Args, "skip:FILE {type|_lit[unknown]} {_path}") {
		os.Exit(2)
	}
	for _, kind := range []string{"animated_gif", "video"} {
		fmt.Printf("FILE %s %s\n", kind, filepath.Join(os.Getenv("RIPMEDIA_GIF_DIR"), kind+".mp4"))
	}
	os.Exit(0)
}

func TestGalleryAnimation(t *testing.T) {
	gifTools(t)
	dir := filepath.Join(t.TempDir(), "media with spaces")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"animated_gif", "video"} {
		out, err := exec.Command(localTool("ffmpeg"), "-v", "error", "-f", "lavfi", "-i", "testsrc=size=48x32:rate=10:duration=0.5", "-pix_fmt", "yuv420p", filepath.Join(dir, kind+".mp4")).CombinedOutput()
		if err != nil {
			t.Fatalf("fixture: %v: %s", err, out)
		}
	}
	t.Setenv("RIPMEDIA_GIF_HELPER", "1")
	t.Setenv("RIPMEDIA_GIF_DIR", dir)
	if err := runGallery(context.Background(), os.Args[0], []string{"-test.run=^TestGalleryAnimationHelper$", "--"}, "https://x.com/test/status/123"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "animated_gif.gif")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	animation, err := gif.DecodeAll(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(animation.Image) != 5 || animation.LoopCount != 0 || animation.Config.Width != 48 || animation.Config.Height != 32 {
		t.Fatalf("unexpected animation: frames=%d loop=%d size=%dx%d", len(animation.Image), animation.LoopCount, animation.Config.Width, animation.Config.Height)
	}
	if exists(filepath.Join(dir, "animated_gif.mp4")) || !exists(filepath.Join(dir, "video.mp4")) || exists(filepath.Join(dir, "video.gif")) {
		t.Fatal("incorrect source handling")
	}
	before, _ := os.ReadFile(path)
	// gallery-dl may download the MP4 again because the conversion removed it.
	source := filepath.Join(dir, "animated_gif.mp4")
	if err := os.WriteFile(source, []byte("downloaded again"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := animationGIF(context.Background(), filepath.Join(dir, "animated_gif.mp4")); err != nil || got != path {
		t.Fatalf("repeat: %q %v", got, err)
	}
	after, _ := os.ReadFile(path)
	if !slices.Equal(before, after) || exists(source) {
		t.Fatal("existing GIF changed or duplicate MP4 left behind")
	}
}

func TestAnimationFailureKeepsSource(t *testing.T) {
	gifTools(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "broken.mp4")
	if err := os.WriteFile(source, []byte("invalid media"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := animationGIF(context.Background(), source); err == nil {
		t.Fatal("invalid video accepted")
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "broken.mp4" {
		t.Fatalf("source lost or partial GIF left behind: %v %v", files, err)
	}
	dest := filepath.Join(dir, "broken.gif")
	if err := os.WriteFile(dest, []byte("existing file"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := animationGIF(context.Background(), source); err == nil {
		t.Fatal("invalid existing GIF accepted")
	}
	data, _ := os.ReadFile(dest)
	if string(data) != "existing file" || !exists(source) {
		t.Fatal("existing files changed")
	}
}
