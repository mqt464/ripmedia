package main

import (
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const audio = "mp3 m4a aac flac opus vorbis wav"
const video = "mp4 mkv webm"

type options struct {
	profile                     *profile
	mode                        string
	quality                     int
	noCookies, images, chapters bool
	urls                        []string
	format, dir                 string
	audioOnly, single           bool
}

func contains(list, s string) bool {
	for _, v := range strings.Fields(list) {
		if v == s {
			return true
		}
	}
	return false
}

func parse(args []string, dir string) (options, error) {
	o := options{dir: dir}
	for len(args) > 0 {
		a := args[0]
		args = args[1:]
		switch a {
		case "--no-cookies":
			o.noCookies = true
		case "--images":
			o.images = true
		case "--chapters":
			o.chapters = true
		case "--info", "--formats", "--thumbnail":
			if o.mode != "" {
				return o, fmt.Errorf("choose one inspection or thumbnail option")
			}
			o.mode = a
		case "--quality":
			if len(args) == 0 {
				return o, fmt.Errorf("supply maximum height, e.g. 1080")
			}
			n, err := strconv.Atoi(strings.TrimSuffix(args[0], "p"))
			if err != nil || n < 1 || n > 16384 {
				return o, fmt.Errorf("invalid height")
			}
			o.quality = n
			args = args[1:]
		case "--no-playlist":
			o.single = true
		case "--audio":
			o.audioOnly = true
		case "--output-dir", "-o":
			if len(args) == 0 || args[0] == "" || strings.HasPrefix(args[0], "-") {
				return o, fmt.Errorf("%s needs a directory", a)
			}
			o.dir = args[0]
			args = args[1:]
		default:
			if strings.HasPrefix(a, "--") {
				f := strings.TrimPrefix(a, "--")
				if a == "--format" && len(args) > 0 {
					f = args[0]
					args = args[1:]
				}
				if f == "ogg" {
					f = "vorbis"
				}
				if !contains(audio+" "+video, f) {
					return o, fmt.Errorf("unknown option or format %q", f)
				}
				if o.format != "" && o.format != f {
					return o, fmt.Errorf("choose one output format")
				}
				o.format = f
			} else {
				u, err := url.Parse(a)
				if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
					return o, fmt.Errorf("expected an HTTP or HTTPS URL")
				}
				o.urls = append(o.urls, a)
			}
		}
	}
	if len(o.urls) == 0 {
		return o, fmt.Errorf("supply a URL")
	}
	if o.audioOnly && contains(video, o.format) {
		return o, fmt.Errorf("--audio conflicts with --%s", o.format)
	}
	if o.mode != "" && (o.format != "" || o.audioOnly || o.chapters || o.quality > 0) {
		return o, fmt.Errorf("use inspection and thumbnail flags without conversion options")
	}
	if o.images && (o.mode != "" || o.audioOnly || o.format != "" || o.quality > 0 || o.chapters) {
		return o, fmt.Errorf("use --images alone")
	}
	if o.quality > 0 && (o.audioOnly || contains(audio, o.format)) {
		return o, fmt.Errorf("quality height requires video")
	}
	abs, err := filepath.Abs(o.dir)
	o.dir = abs
	return o, err
}

func (o options) arguments(raw string) []string {
	p := plan{selector: "bv*+ba/b/ba", name: "%(title).160B [%(id)s].%(ext)s"}
	if o.format != "" {
		p.name = strings.TrimSuffix(p.name, ".%(ext)s") + " [" + o.format + "].%(ext)s"
	}
	if o.audioOnly || contains(audio, o.format) {
		p.selector = "ba/b"
	} else if contains(video, o.format) {
		p.selector = "bv*+ba/b"
	}

	if o.quality > 0 {
		limit := fmt.Sprintf("[height<=%d]", o.quality)
		p.selector = "bv*" + limit + "+ba/b" + limit
		p.name = fmt.Sprintf("[%dp] ", o.quality) + p.name
	}
	if site := route(raw); site.apply != nil {
		site.apply(o, &p)
	}
	if o.chapters {
		p.extra = append(p.extra, "--embed-chapters")
		p.name = "[chapters] " + p.name
	}
	if o.audioOnly && o.format == "" {
		p.name = "[audio] " + p.name
	}
	args := []string{"--ignore-config", "--continue", "--retries", "3", "--fragment-retries", "3", "--extractor-retries", "2", "--retry-sleep", "http:exp=1:4", "--abort-on-unavailable-fragments", "--encoding", "utf-8", "--no-simulate", "--no-overwrites", "--windows-filenames", "-P", o.dir,
		"--print", "before_dl:ITEM %(.{title,extractor_key,format_id,format_note,playlist_index,playlist_count})j",
		"--print", "after_move:FILE %(filepath)j",
		"--newline", "--color", "never", "--progress-delta", "0.25", "--progress",
		"--progress-template", "download:GET %(progress._percent_str)s %(progress._speed_str)s",
		"--progress-template", "postprocess:STEP %(progress.postprocessor)s"}
	args = append(args, p.extra...)
	args = append(args, o.extractArgs(raw)...)
	if o.single {
		args = append(args, "--no-playlist")
	}
	if contains(audio, o.format) {
		args = append(args, "-x", "--audio-format", o.format, "--audio-quality", "0")
	} else if contains(video, o.format) {
		args = append(args, "--recode-video", o.format)
	} else if o.audioOnly {
		args = append(args, "-x", "--audio-format", "best")
	}
	if o.mode == "--thumbnail" {
		args = []string{"--ignore-config", "--skip-download", "--write-thumbnail", "--no-overwrites", "--windows-filenames", "-P", o.dir}
		args = append(args, o.extractArgs(raw)...)
		if o.single {
			args = append(args, "--no-playlist")
		}
		return append(args, "-o", p.name, "--", raw)
	}
	return append(args, "-o", p.name, "-f", p.selector, "--", raw)
}

func (o options) cookieArgs() []string {
	if o.profile == nil || o.noCookies {
		return nil
	}
	return []string{"--cookies-from-browser", o.profile.Engine + ":" + o.profile.Path}
}

func (o options) extractArgs(raw string) []string {
	args := o.cookieArgs()
	if route(raw).name == "YouTube" {
		if _, err := exec.LookPath("node"); err == nil {
			args = append(args, "--js-runtimes", "node")
		}
	}
	return args
}
