package main

import (
	"fmt"
	"net/url"
	"strings"
)

type provider struct {
	name    string
	domains []string
	apply   func(options, *plan)
}

type plan struct {
	selector, name string
	extra          []string
}

var providers = []provider{
	{"YouTube", []string{"youtube.com", "youtu.be", "youtube-nocookie.com"}, youtube},
	{"SoundCloud", []string{"soundcloud.com", "snd.sc"}, soundcloud},
	{"TikTok", []string{"tiktok.com"}, tiktok},
	{"Instagram", []string{"instagram.com", "instagr.am"}, nil},
	{"X", []string{"twitter.com", "x.com", "t.co"}, nil},
}

func route(raw string) provider {
	u, _ := url.Parse(raw)
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	for _, p := range providers {
		for _, d := range p.domains {
			if host == d || strings.HasSuffix(host, "."+d) {
				return p
			}
		}
	}
	return provider{name: host}
}

func youtube(o options, p *plan) {
	if !o.single {
		p.name = "./%(playlist_title|)s/%(playlist_index&{} - |)s" + p.name
	}
}

func tiktok(o options, p *plan) {
	if !o.audioOnly && !contains(audio, o.format) {
		limit := ""
		if o.quality > 0 {
			limit = fmt.Sprintf("[height<=%d]", o.quality)
		}
		p.selector = "b" + limit + "[format_note!*=?watermark][format_id!^=download]/b" + limit
	}
}

func soundcloud(o options, p *plan) {
	if !contains(video, o.format) {
		p.selector = "ba/b"
	}
	p.name = "./%(playlist_title|)s/%(playlist_index&{} - |)s" + p.name
	p.extra = append(p.extra, "--embed-metadata", "--parse-metadata", "%(track_number,playlist_index|)s:%(meta_track)s", "--parse-metadata", "%(album,playlist_title|)s:%(meta_album)s", "--parse-metadata", "%(artist,uploader|)s:%(meta_artist)s")
	if !contains("wav aac", o.format) {
		p.extra = append(p.extra, "--embed-thumbnail")
	}
}
