package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

type display struct {
	list                    playlist
	height, index, queued   int
	out                     io.Writer
	width                   int
	title, number, progress string
	visible, reported       bool
	depth, frame            int
	mu                      sync.Mutex
	static                  bool
}

const (
	accent  = "38;2;221;163;180"
	muted   = "38;2;149;148;162"
	track   = "38;2;86;83;99"
	success = "38;2;139;201;168"
	warning = "38;2;238;194;124"
	failure = "38;2;245;135;139"
)

var frames = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

func (d *display) marker() string {
	return d.tint(accent, string(frames[d.frame%len(frames)]))
}

// Animate the active row without repainting queued titles.
func (d *display) animate() func() {
	if d.width < 32 || d.static {
		return func() {}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(90 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				d.mu.Lock()
				if d.visible {
					d.frame++
					fmt.Fprintf(d.out, "\r\x1b[%dA  %s\x1b[%dB\r", d.depth, d.marker(), d.depth)
				}
				d.mu.Unlock()
			}
		}
	}()
	return func() { close(stop); <-done }
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// Measure terminal cells rather than UTF-8 bytes.
func clip(s string, n int) (string, int) {
	for i, r := range s {
		if unicode.Is(unicode.Mn, r) || r == 0x200d {
			continue
		}
		w := 1
		if unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana) || r >= 0xff01 && r <= 0xff60 || r >= 0x1f300 && r <= 0x1faff {
			w = 2
		}
		if w > n || w == n && i+len(string(r)) < len(s) {
			return s[:i] + "…", max(0, n-1)
		}
		n -= w
	}
	return s, n
}
func (d *display) tint(code, s string) string {
	if d.static || d.width == 0 || os.Getenv("NO_COLOR") != "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (d *display) clear() {
	if d.visible {

		fmt.Fprint(d.out, strings.Repeat("\r\x1b[2K\x1b[1A", d.depth), "\r\x1b[2K")
		d.queued, d.depth = 0, 0
		d.visible = false
	}
}

// Reserve a common column for the format, playlist count and download stats.
func (d *display) column() int {
	if d.width < 52 {
		return d.width - 10
	}
	return min(58, d.width-18)
}

func (d *display) row(mark, format string) string {
	prefix := "  " + mark + " " + d.tint(muted, d.number)
	if format == "" {
		title, _ := clip(d.title, d.width-4-len(d.number))
		return prefix + title
	}
	title, pad := clip(d.title, d.column()-6-len(d.number))
	return prefix + title + strings.Repeat(" ", pad+2) + d.tint(muted, format)
}

func (d *display) meter() string {
	size := d.column() - 4
	percent, speed, _ := strings.Cut(d.progress, "  ")
	pct, err := strconv.ParseFloat(strings.TrimSuffix(percent, "%"), 64)
	if err != nil || !(pct >= 0 && pct <= 100) {
		return d.tint(track, strings.Repeat("─", size))
	}
	suffix := d.tint("1", percent)
	if speed != "" && len(speed) <= 10 && d.width >= 52 {
		suffix += strings.Repeat(" ", max(1, 8-len(percent))) + d.tint(muted, speed)
	}
	count := int(pct * float64(size) / 100)
	full := d.tint(accent, strings.Repeat("─", count))
	return full + d.tint(track, strings.Repeat("─", size-count)) + "  " + suffix
}

func (d *display) draw() {
	if d.width < 32 {
		return
	}
	line := d.row(d.marker(), "")
	footer := "  " + d.meter()
	if !d.visible {
		fmt.Fprint(d.out, line)
		d.queue()
		if d.static {
			fmt.Fprintln(d.out)
			if d.progress != "" {
				fmt.Fprintln(d.out, footer)
			}
			return
		}
		fmt.Fprint(d.out, "\r\n", footer)
		d.depth = d.queued + 1
		d.visible = true
		return
	}
	fmt.Fprintf(d.out, "\r\x1b[%dA%s\x1b[K\r\x1b[%dB%s\x1b[K", d.depth, line, d.depth, footer)
}
func (d *display) message(code, tag, text string) {
	d.clear()
	fmt.Fprintf(d.out, "  %s  %s\n", d.tint(code, tag), clean(strings.TrimSpace(text)))
}
func (d *display) event(line string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	kind, data, _ := strings.Cut(line, " ")
	switch kind {
	case "ITEM":
		var m struct {
			Title     string
			Extractor string `json:"extractor_key"`
			ID        string `json:"format_id"`
			Note      string `json:"format_note"`
			Index     int    `json:"playlist_index"`
			Count     int    `json:"playlist_count"`
		}
		if err := json.Unmarshal([]byte(data), &m); err != nil {
			return "", err
		}
		if d.index != m.Index {
			d.clear()
		}
		d.index = m.Index
		if m.Index > 0 && m.Count == 0 {
			m.Count = len(d.list.tracks)
		}
		if m.Count > 0 && m.Count != len(d.list.tracks) {
			d.list = playlist{}
		}
		d.title, d.number, d.progress = clean(m.Title), "", ""
		if m.Index > 0 {
			d.number = fmt.Sprintf("%02d  ", m.Index)
			if m.Count > 0 {
				d.number = fmt.Sprintf("%02d/%02d  ", m.Index, m.Count)
			}
		}
		if strings.HasPrefix(strings.ToLower(m.Extractor), "tiktok") && (strings.HasPrefix(m.ID, "download") || strings.Contains(strings.ToLower(m.Note), "watermark")) {
			d.clear()
			d.message(warning, "! Warning", "This TikTok stream may contain a watermark.")
		}
		d.draw()
	case "GET":
		fields := strings.Fields(clean(data))
		if len(fields) > 0 {
			d.progress = fields[0]
			if len(fields) > 1 && strings.HasSuffix(fields[1], "/s") && fields[0] != "100.0%" {
				d.progress += "  " + fields[1]
			}
			d.draw()
		}
	case "STEP":
	// Ignore postprocessing output from yt-dlp.
	case "FILE":
		var path string
		if err := json.Unmarshal([]byte(data), &path); err != nil {
			return "", err
		}
		d.clear()
		if d.width >= 32 {
			ext := strings.TrimPrefix(filepath.Ext(path), ".")
			fmt.Fprintln(d.out, d.row(d.tint(success, "✓"), ext))
		}
		if d.index > 0 {
			d.next(d.index + 1)
		}
		return path, nil
	case "WARNING:":
		d.message(warning, "! Warning", data)
	case "ERROR:":
		d.message(failure, "× Error", data)
		d.reported = true
	default:
		d.clear()
		fmt.Fprintln(d.out, d.tint(muted, clean(line)))
	}
	return "", nil
}
