package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

func playlistURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return u.Query().Get("list") != "" || strings.Contains(u.Path, "/sets/") || strings.Contains(u.Path, "/playlist/") || strings.Contains(u.Path, "/album/")
}

type playlist struct {
	name   string
	tracks []string
}

// Flat extraction avoids resolving each track twice. Preview failure must not block a download.
func inspectPlaylist(parent context.Context, tool, raw string, o options) playlist {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	args := []string{"--ignore-config", "--encoding", "utf-8", "--flat-playlist", "--simulate", "--print", "%(.{title,playlist_title,playlist_index})j"}
	args = append(args, o.extractArgs(raw)...)
	cmd := exec.CommandContext(ctx, tool, append(args, "--", raw)...)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return playlist{}
	}
	stopRead := context.AfterFunc(ctx, func() { out.Close() })
	defer stopRead()
	var p playlist
	scan := bufio.NewScanner(out)
	for scan.Scan() {
		var m struct {
			Title string
			Name  string `json:"playlist_title"`
			Index int    `json:"playlist_index"`
		}
		if json.Unmarshal(scan.Bytes(), &m) != nil || m.Index != len(p.tracks)+1 {
			continue
		}
		if m.Title == "" {
			m.Title = fmt.Sprintf("Track %d", m.Index)
		}
		p.name = clean(m.Name)
		p.tracks = append(p.tracks, clean(m.Title))
	}
	out.Close()
	if cmd.Wait() != nil || scan.Err() != nil {
		return playlist{}
	}
	return p
}

func (d *display) startPlaylist(p playlist) {
	if len(p.tracks) == 0 {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.clear()
	d.list = p
	name, pad := clip(p.name, d.column()-4)
	fmt.Fprintf(d.out, "  %s%s%s\n", d.tint("1", name), strings.Repeat(" ", pad+2), d.tint(muted, fmt.Sprintf("%d tracks", len(p.tracks))))
	d.next(1)
}

func (d *display) next(index int) {
	if index < 1 || index > len(d.list.tracks) {
		return
	}
	d.index = index
	d.title = d.list.tracks[index-1]
	d.number = fmt.Sprintf("%02d/%02d  ", index, len(d.list.tracks))
	d.progress = ""
	d.draw()
}

// Upcoming tracks stay between the active title and the progress bar.
func (d *display) queue() {
	if d.index <= 0 || d.index >= len(d.list.tracks) {
		return
	}
	remaining := len(d.list.tracks) - d.index
	rows := min(remaining, max(1, d.height-5))
	var b strings.Builder
	newline := "\r\n"
	if d.static {
		newline = "\n"
	}
	for n := 1; n <= rows; n++ {
		i := d.index + n
		if n == rows && rows < remaining {
			fmt.Fprintf(&b, "%s    %s", newline, d.tint(muted, fmt.Sprintf("+ %d more", remaining-rows+1)))
			break
		}
		num := fmt.Sprintf("%02d/%02d  ", i, len(d.list.tracks))
		title, _ := clip(d.list.tracks[i-1], d.width-5-len(num))
		fmt.Fprintf(&b, "%s  %s", newline, d.tint(muted, "· "+num+title))
	}
	d.queued = rows
	fmt.Fprint(d.out, b.String())
}
