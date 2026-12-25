package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPreferences(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("LOCALAPPDATA", root)
	base := filepath.Join(root, "imput", "Helium", "User Data")
	if err := os.MkdirAll(filepath.Join(base, "Profile 1"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "Local State"), []byte(`{"profile":{"info_cache":{"Profile 1":{"name":"Work"}}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	ps := profiles()
	if len(ps) != 1 || ps[0].Browser != "Helium" || ps[0].Name != "Work" {
		t.Fatal(ps)
	}
	c, err := readSettings()
	if err != nil || c.Profile != nil || !c.CheckUpdates || !c.Notify {
		t.Fatal(c, err)
	}
	c.Profile = &ps[0]
	c.Notify = false
	if err = saveJSON(filepath.Join(configDir(), "settings.json"), c); err != nil {
		t.Fatal(err)
	}
	c, err = readSettings()
	if err != nil || c.Profile == nil || c.Notify {
		t.Fatal(c, err)
	}
	o := options{profile: c.Profile}
	if !slices.Contains(o.arguments("https://x.com/a/status/123"), "chromium:"+ps[0].Path) {
		t.Fatal("profile not passed")
	}
	o.noCookies = true
	if len(o.cookieArgs()) != 0 {
		t.Fatal("cookie override ignored")
	}
	if err = configure(c, []string{"cookies", "clear"}); err != nil {
		t.Fatal(err)
	}
	c, err = readSettings()
	if err != nil || c.Profile != nil {
		t.Fatal(c, err)
	}
}
func TestProviderFlags(t *testing.T) {
	raw := "https://youtu.be/abc"
	o, err := parse([]string{raw, "--quality", "720p", "--chapters"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := strings.Join(o.arguments(raw), " ")
	for _, flag := range []string{"height<=720", "--embed-chapters", "--continue", "--retries 3", "--no-overwrites"} {
		if !strings.Contains(a, flag) {
			t.Fatal(a)
		}
	}
	if o.key(raw) == (options{dir: o.dir}).key(raw) {
		t.Fatal("cache collision")
	}
}
func TestVerifiedDownloads(t *testing.T) {
	if !exists("artifacts/yt-dlp.exe") {
		t.Skip("restore tools")
	}
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	dir, err := filepath.Abs("artifacts")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx := context.Background()
	src := filepath.Join(root, "test.wav")
	if err = exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "anullsrc=d=1", src).Run(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(root)))
	raw := server.URL + "/test.wav"
	o := options{dir: t.TempDir()}
	tool := filepath.Join(dir, "yt-dlp.exe")
	err = download(ctx, tool, o, raw)
	server.Close()
	if err != nil {
		t.Fatal(err)
	}
	if err = download(ctx, tool, o, raw); err != nil {
		t.Fatal("offline duplicate", err)
	}
	cache := filepath.Join(configDir(), "downloads", o.key(raw)+".json")
	path := duplicate(cache)
	if path == "" {
		t.Fatal("missing receipt")
	}
	if err = os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if duplicate(cache) != "" || verify(ctx, path) == nil {
		t.Fatal("invalid media accepted")
	}
	if !exists(filepath.Join(dir, "gallery-dl.exe")) {
		return
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(root)))
	defer srv.Close()
	if err = runGallery(ctx, filepath.Join(dir, "gallery-dl.exe"), []string{"--config-ignore", "-D", t.TempDir()}, srv.URL+"/test.wav"); err != nil {
		t.Fatal(err)
	}
}

func TestSoundCloudTags(t *testing.T) {
	tool := "artifacts/yt-dlp.exe"
	if !exists(tool) {
		t.Skip("restore yt-dlp")
	}
	source := filepath.Join(t.TempDir(), "track.json")
	err := saveJSON(source, map[string]any{
		"id": "1", "title": "Track", "url": "http://127.0.0.1/track.mp3", "ext": "mp3",
		"extractor": "generic", "extractor_key": "Generic", "webpage_url": "http://127.0.0.1/track.mp3",
		"uploader": "Test Artist", "playlist_title": "Test Album", "track_number": 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	p := plan{}
	soundcloud(options{}, &p)
	args := []string{"--ignore-config", "--load-info-json", source, "--simulate", "--print", "%(meta_artist)s|%(meta_album)s|%(meta_track)s"}
	out, err := exec.Command(tool, append(args, p.extra...)...).Output()
	if err != nil || strings.TrimSpace(string(out)) != "Test Artist|Test Album|3" {
		t.Fatalf("tags %s %v", out, err)
	}
}

func TestConfigFile(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	if err := ensureConfig(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(configPath()); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(configDir(), "settings.json")
	if err := os.Rename(configPath(), legacy); err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"Notify":false,"Directory":"D:\\Music"}`)
	if err := os.WriteFile(legacy, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ensureConfig(); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(configPath()); err != nil || string(b) != string(original) {
		t.Fatal(string(b), err)
	}
	if err := os.WriteFile(configPath(), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ensureConfig(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(configPath()); string(b) != "{" {
		t.Fatal("invalid config overwritten")
	}
}

func TestLegacySettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	dest := filepath.Join(root, "Music")
	path := filepath.Join(root, "ripmedia", "settings.json")
	if err := saveJSON(path, map[string]any{"OutputDirectory": dest, "NoColor": true, "BrowserCookieProfile": profile{Browser: "Helium"}}); err != nil {
		t.Fatal(err)
	}
	c, err := readSettings()
	if err != nil || c.Directory != dest || !c.NoColor || c.Profile != nil {
		t.Fatal(c, err)
	}
}
