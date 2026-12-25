package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCookieKeys(t *testing.T) {
	ps := []profile{{"Helium", "Personal", "chromium", "Default"}, {"Helium", "Work", "chromium", "Profile 1"}}
	for _, tc := range []struct {
		keys, action string
		index        int
	}{
		{"down enter right enter", "select", 1},
		{"enter enter back", "cancel", 0},
		{"enter right back enter enter back", "cancel", 0},
		{"up enter right enter", "clear", 3},
		{"up up enter", "custom", 2},
		{"down up back", "cancel", 0},
		{"down enter right back back", "cancel", 1},
	} {
		m := cookieMenu{profiles: ps, active: &ps[0], limit: 2}
		var b bytes.Buffer
		d := display{out: &b, width: 60}
		keys := strings.Fields(tc.keys)
		action := m.run(&d, func() string {
			if len(keys) == 0 {
				t.Fatal(tc.keys)
			}
			key := keys[0]
			keys = keys[1:]
			return key
		})
		if action != tc.action || m.cursor != tc.index || len(keys) != 0 || !strings.HasSuffix(b.String(), "\x1b[?25h") {
			t.Fatalf("%s: got %q at %d", tc.keys, action, m.cursor)
		}
	}
}
func TestCookiePalette(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	p := profile{"Helium", "Name\x1b[2J", "chromium", "Profile 1"}
	m := cookieMenu{profiles: []profile{p}, active: &p, limit: 8}
	d := display{width: 42}
	s := m.render(&d)
	if !strings.Contains(s, accent) || !strings.Contains(s, success) || !strings.Contains(s, muted) || strings.Contains(s, "\x1b[2J") {
		t.Fatal(s)
	}
	t.Setenv("NO_COLOR", "1")
	m.press("enter")
	if s = m.render(&d); strings.Contains(s, "\x1b") || !strings.Contains(s, "› Back") || strings.Contains(s, "Profile 1") {
		t.Fatal(s)
	}
	m = cookieMenu{limit: 1}
	if m.press("enter") != "custom" {
		t.Fatal("missing manual option")
	}
}

func TestProfileLabels(t *testing.T) {
	ps := []profile{{"Helium", "Personal", "chromium", "Default"}, {"Helium", "Work", "chromium", "Profile 1"}}
	m := cookieMenu{profiles: ps, active: &ps[0], limit: 9, cursor: 1}
	d := display{width: 60, static: true}
	s := m.render(&d)
	if strings.Count(s, "Personal") != 1 || strings.Contains(s, "Default") || strings.Contains(s, "Profile 1") || !strings.Contains(s, "Personal  ✓ Connected") || !strings.Contains(s, "› Helium / Work") {
		t.Fatal(s)
	}
	ps[1].Name = "Personal"
	if s = m.render(&d); !strings.Contains(s, "(Default)") || !strings.Contains(s, "(Profile 1)") {
		t.Fatal(s)
	}
}
