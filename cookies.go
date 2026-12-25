package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type cookieMenu struct {
	profiles       []profile
	active         *profile
	cursor, limit  int
	confirm, allow bool
}

func (m *cookieMenu) count() int {
	n := len(m.profiles) + 1
	if m.active != nil {
		n++
	}
	return n
}

func (m *cookieMenu) press(key string) string {
	if key == "quit" {
		return "cancel"
	}
	if m.confirm {
		switch key {
		case "back":
			m.confirm = false
		case "left", "up":
			m.allow = false
		case "right", "down":
			m.allow = true
		case "enter":
			if m.allow {
				if m.cursor == len(m.profiles)+1 {
					return "clear"
				}
				return "select"
			}
			m.confirm = false
		}
		return ""
	}
	switch key {
	case "back":
		return "cancel"
	case "down":
		m.cursor = (m.cursor + 1) % m.count()
	case "up":
		m.cursor = (m.cursor + m.count() - 1) % m.count()
	case "enter":
		if m.cursor == len(m.profiles) {
			return "custom"
		}
		m.confirm, m.allow = true, false
	}
	return ""
}

func (m *cookieMenu) label(p profile) string {
	for _, other := range m.profiles {
		if other.Browser == p.Browser && other.Name == p.Name && other.Path != p.Path {
			return p.String() + " (" + clean(filepath.Base(p.Path)) + ")"
		}
	}
	return p.String()
}

func (m *cookieMenu) render(d *display) string {
	var rows []string
	add := func(s string) { rows = append(rows, "  "+s) }
	key := func(s string) string { return d.tint(accent, s) }
	dim := func(s string) string { return d.tint(muted, s) }
	add(d.tint("1;"+accent, "Browser cookies"))
	add("")
	if m.confirm {
		clearing := m.cursor >= len(m.profiles)
		p := m.active
		action := "Disconnect"
		if !clearing {
			p = &m.profiles[m.cursor]
			action = "Allow"
		}
		name, _ := clip(m.label(*p), d.width-2)
		add(d.tint("1", name))
		add("")
		if clearing {
			add(d.tint(warning, "Stop using this profile?"))
			add(dim("Browser cookies will stay intact."))
		} else {
			add("Use this profile’s cookies on every")
			add("site you request until you disconnect?")
			add(dim("Only your profile choice is saved."))
		}
		add("")
		left, right := "  Back", "  "+action
		if m.allow {
			right = key("› " + action)
		} else {
			left = key("› Back")
		}
		add(left + "    " + right)
		add("")
		add(key("← →") + dim(" Choose   ") + key("Enter") + dim(" Confirm   ") + key("Esc") + dim(" Back"))
	} else {
		if len(m.profiles) == 0 {
			add(dim("No browser profiles found."))
		}
		start := max(0, m.cursor-m.limit+1)
		end := min(start+m.limit, m.count())
		for i := start; i < end; i++ {
			if i == len(m.profiles) && i > start {
				add("")
			}
			label := "Choose a profile folder…"
			suffix := ""
			width := d.width - 4
			if i < len(m.profiles) {
				p := m.profiles[i]
				label = m.label(p)
				if m.active != nil && p.Path == m.active.Path {
					suffix = d.tint(success, "  ✓ Connected")
					width -= 13
				}
			} else if i > len(m.profiles) {
				label = "Disconnect"
			}
			label, _ = clip(label, width)
			if m.cursor == i {
				add(key("› ") + d.tint("1;"+accent, label) + suffix)
			} else {
				add("  " + label + suffix)
			}
		}
		add("")
		add(key("↑ ↓") + dim(" Move   ") + key("Enter") + dim(" Select   ") + key("Esc") + dim(" Cancel"))
	}
	return strings.Join(rows, "\r\n")
}
func (m *cookieMenu) run(d *display, next func() string) string {
	erase := "\x1b[?25l"
	defer fmt.Fprint(d.out, "\x1b[?25h")
	for {
		screen := m.render(d)
		fmt.Fprint(d.out, erase+screen)
		action := m.press(next())
		erase = strings.Repeat("\r\x1b[2K\x1b[1A", strings.Count(screen, "\n")) + "\r\x1b[2K"
		if action != "" {
			fmt.Fprint(d.out, erase)
			return action
		}
	}
}

func chooseProfile(d *display, available []profile, active *profile) (string, *profile) {
	height := terminalHeight(os.Stdout)
	if d.width < 42 || height < 13 {
		return "fallback", nil
	}
	next, restore := navigation()
	if next == nil {
		return "fallback", nil
	}
	defer restore()
	m := cookieMenu{profiles: available, active: active, limit: min(9, height-7)}
	for i, p := range available {
		if active != nil && p.Path == active.Path {
			m.cursor = i
			break
		}
	}
	action := m.run(d, next)
	if action == "select" {
		return action, &available[m.cursor]
	}
	return action, nil
}

func previewCookies(d *display) {
	ps := []profile{
		{"Helium", "Personal", "chromium", "C:/Demo/Helium/User Data/Default"},
		{"Helium", "Work", "chromium", "C:/Demo/Helium/User Data/Profile 1"},
		{"Thorium", "Default", "chromium", "C:/Demo/Thorium/User Data/Default"},
		{"Firefox", "Research", "firefox", "C:/Demo/Firefox/Profiles/research"},
	}
	fmt.Fprintln(d.out, "  Preview only. No changes will be saved.")
	action, _ := chooseProfile(d, ps, &ps[0])
	if action == "fallback" {
		d.static = true
		d.width = 72
		m := cookieMenu{profiles: ps, active: &ps[0], limit: 8, cursor: 1}
		fmt.Fprintln(d.out, m.render(d))
		m.confirm = true
		fmt.Fprintln(d.out, m.render(d))
	} else {
		fmt.Fprintln(d.out, "  Preview closed")
	}
}
