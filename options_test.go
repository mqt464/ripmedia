package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPlans(t *testing.T) {
	for _, tc := range []struct{ host, flag, want string }{
		{"example.org", "", "bv*+ba/b/ba"},
		{"www.tiktok.com", "", "watermark"},
		{"on.soundcloud.com", "", "--embed-metadata"},
		{"example.org", "--mp3", "--audio-format mp3"},
		{"example.org", "--mp4", "--recode-video mp4"},
	} {
		args := []string{"https://" + tc.host + "/item"}
		if tc.flag != "" {
			args = append(args, tc.flag)
		}
		o, err := parse(args, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		plan := o.arguments(args[0])
		if !strings.Contains(strings.Join(plan, " "), tc.want) {
			t.Error(plan)
		}
		if tc.flag == "" && (slices.Contains(plan, "-x") || slices.Contains(plan, "--recode-video")) {
			t.Error(plan)
		}
	}
}
func TestConflicts(t *testing.T) {
	for _, flags := range [][]string{{"--mp3", "--mp4"}, {"--audio", "--mp4"}, {"--format", "invalid"}} {
		if _, err := parse(append(flags, "https://example.org"), "."); err == nil {
			t.Error(flags)
		}
	}
}
