package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
)

func (d *display) help() {
	heading := func(text string) { fmt.Fprintln(d.out, "\n  "+d.tint("1", text)) }
	entry := func(key, text string) {
		if d.width > 0 && d.width < 62 {
			fmt.Fprintf(d.out, "  %s\n    %s\n", d.tint(accent, key), text)
		} else {
			fmt.Fprintf(d.out, "  %s  %s\n", d.tint(accent, fmt.Sprintf("%-20s", key)), text)
		}
	}
	fmt.Fprintln(d.out, "  "+d.tint("1;"+accent, "ripmedia")+"  "+d.tint(muted, "v"+version))
	fmt.Fprintln(d.out, "  ripmedia "+d.tint(accent, "<url> ...")+" "+d.tint(muted, "[options]"))
	heading("Download")
	entry("--audio", "Keep audio only")
	entry("--no-playlist", "Save only the linked item")
	entry("-o <folder>", "Save here instead of Downloads")
	entry("--quality 1080", "Limit video height")
	entry("--chapters", "Embed available chapters")
	entry("--thumbnail", "Save artwork only")
	entry("--images", "Images from social posts")
	entry("--info / --formats", "Inspect without downloading")
	entry("--no-cookies", "Ignore the selected profile")
	heading("Format")
	fmt.Fprintln(d.out, "  "+d.tint(muted, "Keeps the source format by default."))
	entry("--format <name>", "Or use a shortcut below")
	fmt.Fprintln(d.out, "  "+d.tint(accent, "--mp3  --m4a  --aac  --flac  --ogg  --opus  --wav"))
	fmt.Fprintln(d.out, "  "+d.tint(accent, "--mp4  --mkv  --webm"))
	heading("Manage")
	entry("config", "Open config.json in your editor")
	entry("cookies", "Choose a browser profile")
	entry("cookies list|status|clear", "Manage consent")
	entry("doctor / version", "Check installed tools")
	entry("update", "Update managed tools and ripmedia")
	entry("uninstall", "Remove the installed CLI")
	heading("Preview")
	entry("ripmedia demo", "Preview downloads offline")
	entry("ripmedia demo cookies", "Try the picker with sample profiles")
}

var reported = fmt.Errorf("download error already displayed")

func showError(err error) {
	d := display{out: os.Stderr, width: terminalWidth(os.Stderr)}
	d.message(failure, "× Error", err.Error())
}
func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "config" {
		if err := ensureConfig(); err != nil {
			fail(err)
		}
		if err := openEditor(configPath()); err != nil {
			fail(err)
		}
		return
	}
	c, err := readSettings()
	if err != nil {
		fail(err)
	}
	if c.NoColor {
		os.Setenv("NO_COLOR", "1")
	}
	if len(args) == 0 || !contains("update uninstall demo --version", args[0]) {
		checkUpdates(c)
	}
	if len(args) > 0 {
		switch args[0] {
		case "version", "--version":
			fmt.Println(version)
			return
		case "update", "uninstall":
			if err := manage(args[0], false); err != nil {
				fail(err)
			}
			return
		case "cookies":
			if err := configure(c, args); err != nil {
				fail(err)
			}
			return
		case "doctor":
			if err := doctor(); err != nil {
				fail(err)
			}
			return
		}
	}

	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		d := display{out: os.Stdout, width: terminalWidth(os.Stdout)}
		d.help()
		return
	}
	if args[0] == "demo" {
		if err := demo(args[1:], os.Stdout, terminalWidth(os.Stdout)); err != nil {
			fail(err)
		}
		return
	}

	// Accept the original explicit v1 download and info commands.
	if args[0] == "download" {
		args = args[1:]
	} else if args[0] == "info" {
		args = args[1:]
		if !slices.Contains(args, "--formats") {
			args = append(args, "--info")
		}
	}
	o, err := parse(args, c.Directory)
	if err != nil {
		fail(err)
	}
	o.profile = c.Profile
	if o.profile != nil && !o.noCookies && !exists(o.profile.Path) {
		fail(fmt.Errorf("selected browser profile is unavailable. Run ripmedia cookies or use --no-cookies"))
	}
	if err := bindChildren(); err != nil {
		fmt.Fprintln(os.Stderr, "  Cannot attach child process cleanup:", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	tool := localTool("yt-dlp")
	failed := 0
	for _, raw := range o.urls {
		handled, err := o.special(ctx, raw)
		if !handled {
			err = download(ctx, tool, o, raw)
		}
		if ctx.Err() != nil {
			fmt.Fprintln(os.Stderr, "  Cancelled. Run the same command to resume available parts.")
			os.Exit(130)
		}
		if err != nil {
			failed++
			if err != reported {
				showError(err)
			}
		}
	}
	if failed > 0 {
		if o.profile != nil && !o.noCookies {
			fmt.Fprintln(os.Stderr, "  If profile access failed, close the browser or retry with --no-cookies.")
		}
		os.Exit(1)
	}
}

func fail(err error) { showError(err); os.Exit(2) }

func download(ctx context.Context, tool string, o options, raw string) error {
	args := o.arguments(raw)
	site := route(raw).name
	for _, dep := range []string{tool, localTool("ffprobe"), localTool("ffmpeg")} {
		if _, err := exec.LookPath(dep); err != nil {
			return fmt.Errorf("missing %s, run ripmedia update", filepath.Base(dep))
		}
	}
	key := o.key(raw)
	cache := filepath.Join(configDir(), "downloads")
	if err := os.MkdirAll(cache, 0700); err != nil {
		return err
	}
	unlock, err := lockDownload(filepath.Join(cache, key+".lock"))
	if err != nil {
		return fmt.Errorf("cannot lock this download (already running?): %w", err)
	}
	defer unlock()
	receiptPath := filepath.Join(cache, key+".json")
	if path := duplicate(receiptPath); path != "" {
		fmt.Fprintln(os.Stderr, "  Already saved")
		fmt.Println(path)
		return nil
	}
	temp := filepath.Join(cache, key)
	if err := os.MkdirAll(temp, 0700); err != nil {
		return err
	}
	prefix := []string{"-P", "temp:" + temp}
	if ff := localTool("ffmpeg"); filepath.IsAbs(ff) {
		prefix = append(prefix, "--ffmpeg-location", filepath.Dir(ff))
	}
	cmd := exec.CommandContext(ctx, tool, append(prefix, args...)...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	d := display{out: os.Stderr, width: terminalWidth(os.Stderr), height: terminalHeight(os.Stderr), title: site}
	d.draw()
	defer d.clear()
	stop := d.animate()
	defer stop()
	if d.width >= 32 && !o.single && playlistURL(raw) {
		d.startPlaylist(inspectPlaylist(ctx, tool, raw, o))
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	stopRead := context.AfterFunc(ctx, func() { out.Close() })
	defer stopRead()
	scan := bufio.NewScanner(out)
	scan.Buffer(nil, 1024*1024)
	saved := 0
	var last string
	multi := playlistURL(raw) && !o.single
	for scan.Scan() {

		line := scan.Text()
		if strings.HasPrefix(line, "ITEM ") {
			var m map[string]any
			json.Unmarshal([]byte(line[5:]), &m)
			multi = multi || m["playlist_index"] != nil
		}
		if data, ok := strings.CutPrefix(line, "FILE "); ok {
			if err = json.Unmarshal([]byte(data), &last); err == nil {
				err = verify(ctx, last)
			}
			if err != nil {
				out.Close()
				cmd.Process.Kill()
				cmd.Wait()
				return err
			}
		}
		path, parseErr := d.event(line)
		if parseErr != nil {
			out.Close()
			cmd.Process.Kill()
			cmd.Wait()
			return parseErr
		}
		if path != "" {
			saved++
			if info, err := os.Stdout.Stat(); d.width < 32 || err != nil || info.Mode()&os.ModeCharDevice == 0 {
				fmt.Println(path)
			}
		}
	}
	if scan.Err() != nil {
		out.Close()
	}
	waitErr := cmd.Wait()
	if err := scan.Err(); err != nil {
		return err
	}
	if waitErr != nil {
		if d.reported {
			return reported
		}
		return waitErr
	}
	if saved == 0 {
		return fmt.Errorf("no output file reported")
	}
	if saved == 1 && !multi {
		if r, err := record(last); err == nil {
			if err = saveJSON(receiptPath, r); err != nil {
				fmt.Fprintln(os.Stderr, "  Could not cache download", err)
			}
		}
	}
	os.RemoveAll(temp)
	return nil
}
