package main

import (
	"fmt"
	"io"

	"time"
)

func demo(args []string, out io.Writer, width int) error {

	if len(args) == 1 && args[0] == "cookies" {
		previewCookies(&display{out: out, width: width})
		return nil
	}
	if len(args) > 1 || len(args) == 1 && args[0] != "steps" {
		return fmt.Errorf("usage: ripmedia demo [cookies]")
	}
	static := width < 32
	if static {
		width = 80
	}
	base := display{out: out, width: width, static: static}
	fmt.Fprintln(out, "  "+base.tint("1;"+accent, "ripmedia")+"  "+base.tint(muted, "offline preview"))

	d := display{out: out, width: width, title: "YouTube", height: 24, static: static}
	if err := preview(&d); err != nil {
		return err
	}
	fmt.Fprintln(out, "\n  "+base.tint("1", "Example messages"))
	base.event("WARNING: This TikTok stream may contain a watermark.")
	base.event("ERROR: Download unavailable (403)")
	fmt.Fprintln(out)
	base.help()
	return nil
}
func preview(d *display) error {
	pause := func(ms int) {
		if !d.static {
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
	}
	d.draw()
	stop := d.animate()
	defer stop()
	pause(600)
	for i, title := range []string{"Night train to Kyoto", "First light", "Low tide (Live at the North Shore Sessions)", "Slow motion"} {
		item := fmt.Sprintf(`ITEM {"title":%q}`, title)
		ext := "webm"
		if i > 0 {
			ext = "mp3"
			if i == 1 {
				d.startPlaylist(playlist{"Coastal radio", []string{"First light", "Low tide (Live at the North Shore Sessions)", "Slow motion"}})
				pause(500)
			}
			item = fmt.Sprintf(`ITEM {"title":%q,"playlist_index":%d,"playlist_count":3}`, title, i)
		}
		if _, err := d.event(item); err != nil {
			return err
		}
		if !d.static || i == 0 || i == 3 {
			for pct := 0; pct <= 100; pct += 4 {
				if d.static && pct != 64 {
					continue
				}
				d.event(fmt.Sprintf("GET %d%% 8.4MiB/s", pct))
				if i == 0 {
					pause(90)
				} else {
					pause(45)
				}
			}
			pause(250)
		}
		if _, err := d.event(fmt.Sprintf(`FILE "track.%s"`, ext)); err != nil {
			return err
		}
		pause(140)
	}
	return nil
}
