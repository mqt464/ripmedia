package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRoute(t *testing.T) {
	for host, want := range map[string]string{"m.youtube.com": "YouTube", "youtu.be": "YouTube", "on.soundcloud.com": "SoundCloud", "www.tiktok.com": "TikTok", "instagram.com": "Instagram", "twitter.com": "X", "x.com": "X", "fakex.com": "fakex.com", "youtube.com.example.org": "youtube.com.example.org"} {
		if got := route("https://" + host).name; got != want {
			t.Errorf("%s: got %s", host, got)
		}
	}
}

func TestDisplay(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var buf bytes.Buffer
	d := display{out: &buf, width: 60}
	for _, line := range []string{`ITEM {"title":"A\nB\u001b","playlist_index":2,"playlist_count":8}`, "GET 52% 1MiB/s", "STEP ExtractAudio", `FILE "song.mp3"`} {
		if _, err := d.event(line); err != nil {
			t.Fatal(err)
		}
	}
	s := buf.String()
	if d.visible || !strings.Contains(s, "✓ 02/08  A B") || !strings.HasSuffix(s, "mp3\n") || !strings.Contains(s, "52%") || strings.Contains(s, "Convert") || strings.Contains(s, "A\nB") {
		t.Fatal(s)
	}
	if got, _ := clip(strings.Repeat("界", 50), 10); got != "界界界界…" {
		t.Fatal(got)
	}
}

func TestLocalDownload(t *testing.T) {
	tool := "artifacts/yt-dlp.exe"
	if _, err := os.Stat(tool); err != nil {
		t.Skip("restore yt-dlp to run integration test")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "tone.wav")
	if err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "anullsrc=d=1", src).Run(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer srv.Close()
	raw := srv.URL + "/tone.wav"
	o := options{dir: t.TempDir(), format: "mp3"}
	out, err := exec.Command(tool, o.arguments(raw)...).CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	t.Log(string(out))
	var buf bytes.Buffer
	d := display{out: &buf, width: 80}
	var saved string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		path, err := d.event(strings.TrimSuffix(line, "\r"))
		if err != nil {
			t.Fatal(err)
		}
		if path != "" {
			saved = path
		}
	}
	if _, err := os.Stat(saved); err != nil || filepath.Ext(saved) != ".mp3" || strings.Contains(buf.String(), "Convert") || d.visible {
		t.Fatal(buf.String())
	}
}

func TestDemo(t *testing.T) {
	var b bytes.Buffer
	if err := demo(nil, &b, 0); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	for _, want := range []string{"Coastal radio", "64%", "✓ 03/03", "403", "--format"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(s, "\x1b") {
		t.Error("escape sequence in plain preview")
	}
	b.Reset()
	if err := demo([]string{"steps"}, &b, 0); err != nil || b.String() != s {
		t.Fatal(err, b.String())
	}
	if demo([]string{"unknown"}, &b, 0) == nil {
		t.Error("accepted unknown style")
	}
}

func TestLoader(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var b bytes.Buffer
	d := display{width: 80, out: &b}
	d.event("GET 50% 2MiB/s")
	stop := d.animate()
	time.Sleep(350 * time.Millisecond)
	stop()
	if d.frame == 0 || !strings.Contains(b.String(), string(frames[1])) || !strings.Contains(b.String(), strings.Repeat("─", 54)) {
		t.Fatal(b.String())
	}
	d.event(`FILE "done.mp3"`)
	if d.visible {
		t.Error("marker still active after completion")
	}
}

func TestPaletteAndWidth(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	var b bytes.Buffer
	d := display{width: 80, out: &b}
	for i, want := range []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏") {
		d.frame = i
		if d.marker() != "\x1b[38;2;221;163;180m"+string(want)+"\x1b[0m" {
			t.Fatal(d.marker())
		}
	}
	d.event("WARNING: check")
	d.event("ERROR: failed")
	if !strings.Contains(b.String(), warning) || !strings.Contains(b.String(), failure) || !d.reported {
		t.Fatal(b.String())
	}
	for _, width := range []int{32, 52, 55, 74, 100} {
		b.Reset()
		d.static = true
		d.width = width

		d.title = strings.Repeat("界", 30)
		d.number = "01/04  "
		d.event("GET 80.2% 15.52MiB/s")
		for _, line := range strings.Split(b.String(), "\n") {
			if len([]rune(line))+strings.Count(line, "界") > width {
				t.Errorf("%d: %s", width, line)
			}
		}
	}
}

func TestQueueAdvance(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var b bytes.Buffer
	d := display{width: 80, height: 24, out: &b}
	d.startPlaylist(playlist{"Coastal radio", []string{"First light", "Low tide", "Slow motion"}})
	before := b.String()
	for _, s := range []string{"01/03  First light", "02/03  Low tide", "03/03  Slow motion"} {
		if !strings.Contains(before, s) {
			t.Fatal(before)
		}
	}
	if d.queued != 2 {
		t.Fatal(d.queued)
	}
	b.Reset()
	d.event(`ITEM {"title":"First light","playlist_index":1,"playlist_count":3}`)
	d.event("GET 32% 2MiB/s")
	if d.depth != 3 {
		t.Fatalf("download footer depth %d", d.depth)
	}
	d.event("STEP Metadata")
	if d.depth != 3 {
		t.Fatalf("tagging footer depth %d", d.depth)
	}
	if strings.Contains(b.String(), "Low tide") {
		t.Fatal("repainted queue during progress")
	}
	d.event(`FILE "first.mp3"`)
	if d.queued != 1 || d.index != 2 || !strings.Contains(b.String(), "✓ 01/03") || d.title != "Low tide" {
		t.Fatal(b.String())
	}
	d.event(`FILE "second.mp3"`)
	d.event(`FILE "third.mp3"`)
	if d.visible || d.queued != 0 || strings.Count(b.String(), "mp3") != 3 {
		t.Fatal(b.String())
	}
}

func TestBarStaysAlignedDuringSpinnerMotion(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	d := display{width: 80, progress: "50%"}
	a := d.meter()
	d.frame++
	b := d.meter()
	half := strings.Repeat("─", 27)
	if a != b || !strings.HasPrefix(a, d.tint(accent, half)+d.tint(track, half)) {
		t.Fatal(a, b)
	}
}
func TestPlaylistLinks(t *testing.T) {
	for raw, want := range map[string]bool{"https://soundcloud.com/artist/sets/album": true, "https://youtu.be/a?list=abc": true, "https://soundcloud.com/artist/song": false} {
		if playlistURL(raw) != want {
			t.Fatal(raw)
		}
	}
}

func TestPlaylistFooter(t *testing.T) {
	var b bytes.Buffer
	d := display{width: 60, height: 24, out: &b, static: true}
	title := "Low tide (Live at the North Shore Sessions)"
	d.startPlaylist(playlist{"Radio", []string{title, "Next song"}})
	b.Reset()
	d.event("GET 63% 8.4MiB/s")
	lines := strings.Split(strings.ReplaceAll(b.String(), "\r", ""), "\n")
	if len(lines) != 4 || !strings.Contains(lines[0], title) || !strings.Contains(lines[1], "Next song") || !strings.Contains(lines[2], "63%") || strings.Contains(b.String(), "Inspect") {
		t.Fatal(b.String())
	}
}

func TestAlignedDetails(t *testing.T) {
	var b bytes.Buffer
	if err := demo(nil, &b, 0); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, line := range strings.Split(b.String(), "\n") {
		for _, value := range []string{"webm", "mp3", "3 tracks", "64%"} {
			if strings.HasSuffix(line, "  "+value) || value == "64%" && strings.Contains(line, "64%") {
				prefix, _, _ := strings.Cut(line, value)
				if len([]rune(prefix)) != 58 {
					t.Errorf("bad column %q", line)
				}
				seen++
			}
		}
	}
	if seen < 7 {
		t.Fatal(seen)
	}
}
