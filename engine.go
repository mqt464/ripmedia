package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func localTool(name string) string {
	exe, _ := os.Executable()
	path := filepath.Join(filepath.Dir(exe), name+".exe")
	if exists(path) {
		return path
	}
	return name
}

func runTool(ctx context.Context, tool string, args []string) error {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func (o options) special(ctx context.Context, raw string) (bool, error) {
	site := route(raw).name
	if o.mode == "--info" || o.mode == "--formats" {
		args := []string{"--ignore-config", "--simulate"}
		if o.mode == "--formats" {
			args = append(args, "--list-formats")
		} else {
			args = append(args, "--print", "%(title)s | %(uploader|unknown)s | %(duration_string|unknown)s | %(resolution|unknown)s")
		}
		if o.single {
			args = append(args, "--no-playlist")
		}
		args = append(args, o.extractArgs(raw)...)
		return true, runTool(ctx, localTool("yt-dlp"), append(args, "--", raw))
	}
	if o.mode == "--thumbnail" {
		return true, runTool(ctx, localTool("yt-dlp"), o.arguments(raw))
	}
	gallery := site == "Instagram" || site == "X" || site == "TikTok"
	if o.images && !gallery {
		return true, fmt.Errorf("--images supports Instagram, X and TikTok posts")
	}
	if gallery && o.format == "" && !o.audioOnly && o.quality == 0 && (o.images || site == "Instagram" || site == "X" || strings.Contains(raw, "/photo/")) {
		tool := localTool("gallery-dl")
		if _, err := exec.LookPath(tool); err != nil {
			return true, fmt.Errorf("install gallery-dl with ripmedia update")
		}
		args := []string{"--config-ignore", "--windows-filenames", "--retries", "3", "-D", filepath.Join(o.dir, site), "-o", "extractor.twitter.videos=true", "-o", "extractor.instagram.videos=true"}
		if o.images {
			args = append(args, "--filter", "extension.lower() in ('jpg','png','jpeg','webp','avif','gif')")
		}
		if o.single {
			args = append(args, "--range", "1")
		}
		args = append(args, o.cookieArgs()...)
		return true, runGallery(ctx, tool, args, raw)
	}
	return false, nil
}

func verify(ctx context.Context, path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("expected an absolute media path")
	}
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() || fi.Size() == 0 {
		return fmt.Errorf("empty or invalid media file: %s", path)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, localTool("ffprobe"), "-v", "error", "-show_entries", "stream=codec_type", "-of", "csv=p=0", "-i", path).Output()
	if err != nil || (!strings.Contains(string(out), "audio") && !strings.Contains(string(out), "video")) {
		return fmt.Errorf("ffprobe could not verify %s", path)
	}
	return nil
}

type receipt struct {
	Path           string
	Size, Modified int64
}

func record(path string) (receipt, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return receipt{}, err
	}
	return receipt{path, fi.Size(), fi.ModTime().UnixNano()}, nil
}
func duplicate(file string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	var old receipt
	if json.Unmarshal(b, &old) != nil {
		return ""
	}
	now, err := record(old.Path)
	if err == nil && now == old && old.Size > 0 {
		return old.Path
	}
	return ""
}
func (o options) key(raw string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s/%t/%t/%d/%t", raw, o.dir, o.format, o.audioOnly, o.single, o.quality, o.chapters))))
}

func runGallery(ctx context.Context, tool string, args []string, raw string) error {
	args = append(args, "-w", "--Print", "after:FILE {_path}", "--Print", "skip:FILE {_path}", "--", raw)
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err = cmd.Start(); err != nil {
		return err
	}
	d := display{out: os.Stderr, width: terminalWidth(os.Stderr), title: route(raw).name}
	d.draw()
	defer d.clear()
	stop := d.animate()
	defer stop()
	stopRead := context.AfterFunc(ctx, func() { pipe.Close() })
	defer stopRead()
	scanner := bufio.NewScanner(pipe)
	files := 0
	for scanner.Scan() {
		path, ok := strings.CutPrefix(scanner.Text(), "FILE ")
		if !ok {
			d.event("WARNING: " + scanner.Text())
			continue
		}
		if err = verify(ctx, path); err != nil {
			pipe.Close()
			cmd.Process.Kill()
			cmd.Wait()
			return err
		}
		info, _ := json.Marshal(map[string]string{"title": filepath.Base(path)})
		d.event("ITEM " + string(info))
		data, _ := json.Marshal(path)
		d.event("FILE " + string(data))
		if fi, err := os.Stdout.Stat(); d.width < 32 || err != nil || fi.Mode()&os.ModeCharDevice == 0 {
			fmt.Println(path)
		}
		files++
	}
	if scanner.Err() != nil {
		pipe.Close()
	}
	if err = cmd.Wait(); err != nil {
		return err
	}
	if scanner.Err() != nil {
		return scanner.Err()
	}
	if files == 0 {
		return fmt.Errorf("no matching attachments found")
	}
	return nil
}
