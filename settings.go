package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type profile struct{ Browser, Name, Engine, Path string }

func (p profile) String() string {
	return clean(p.Browser + " / " + p.Name)
}

type settings struct {
	Directory    string
	CheckUpdates bool
	Notify       bool
	NoColor      bool
	Profile      *profile
}

func configDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		fail(err)
	}
	return filepath.Join(base, "ripmedia-v2")
}
func configPath() string { return filepath.Join(configDir(), "config.json") }

func ensureConfig() error {
	path := configPath()
	if exists(path) {
		return nil
	}
	old := filepath.Join(configDir(), "settings.json")
	if exists(old) {
		return os.Rename(old, path)
	}
	c, err := readSettings()
	if err != nil {
		return err
	}
	return saveJSON(path, c)
}

func readSettings() (settings, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return settings{}, err
	}
	c := settings{Directory: filepath.Join(home, "Downloads"), CheckUpdates: true, Notify: true}
	data, err := os.ReadFile(configPath())
	if os.IsNotExist(err) {
		data, err = os.ReadFile(filepath.Join(configDir(), "settings.json"))
	}
	if os.IsNotExist(err) {
		// Import only compatible preferences. Cookie access requires fresh consent.
		old := filepath.Join(filepath.Dir(configDir()), "ripmedia", "settings.json")
		if legacy, e := os.ReadFile(old); e == nil {
			var prefs struct {
				OutputDirectory string
				NoColor         bool
			}
			if json.Unmarshal(legacy, &prefs) == nil {
				if filepath.IsAbs(prefs.OutputDirectory) {
					c.Directory = prefs.OutputDirectory
				}
				c.NoColor = prefs.NoColor
			}
		}
		return c, nil
	}
	if err == nil {
		if err = json.Unmarshal(data, &c); err != nil {
			return c, fmt.Errorf("invalid configuration (%w). Run ripmedia config to edit it", err)
		}
	}
	return c, err
}
func saveJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func profiles() []profile {
	var result []profile
	local := os.Getenv("LOCALAPPDATA")
	for _, browser := range []struct{ name, engine, folder string }{
		{"Helium", "chromium", "imput/Helium"}, {"Thorium", "chromium", "Thorium"}, {"Chrome", "chrome", "Google/Chrome"}, {"Edge", "edge", "Microsoft/Edge"}, {"Brave", "brave", "BraveSoftware/Brave-Browser"}, {"Vivaldi", "vivaldi", "Vivaldi"}, {"Chromium", "chromium", "Chromium"}, {"Arc", "chromium", "Packages/TheBrowserCompany.Arc_ttt1ap7aakyb4/LocalCache/Local/Arc"},
	} {
		base := filepath.Join(local, browser.folder, "User Data")
		state, err := os.ReadFile(filepath.Join(base, "Local State"))
		if err != nil {
			continue
		}
		var meta struct {
			Profile struct {
				Cache map[string]struct{ Name string } `json:"info_cache"`
			}
		}
		if json.Unmarshal(state, &meta) != nil {
			continue
		}
		folders, _ := os.ReadDir(base)
		for _, folder := range folders {
			id := folder.Name()
			if id != "Default" && !strings.HasPrefix(id, "Profile ") {
				continue
			}
			name := meta.Profile.Cache[id].Name
			if name == "" {
				name = id
			}
			path := filepath.Join(base, id)
			if folder.IsDir() {
				result = append(result, profile{browser.name, name, browser.engine, path})
			}
		}
	}
	for _, browser := range []struct{ name, path string }{{"Firefox", "Mozilla/Firefox"}, {"Zen", "zen"}} {
		root := filepath.Join(os.Getenv("APPDATA"), browser.path, "Profiles")
		dirs, _ := os.ReadDir(root)
		for _, dir := range dirs {
			if dir.IsDir() {
				result = append(result, profile{browser.name, dir.Name(), "firefox", filepath.Join(root, dir.Name())})
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].String() < result[j].String() })
	return result
}

func configure(c settings, args []string) error {
	input := bufio.NewScanner(os.Stdin)
	ask := func(s string) string {
		fmt.Print("  " + s + "  ")
		if !input.Scan() {
			return ""
		}
		return strings.TrimSpace(input.Text())
	}
	d := display{out: os.Stdout, width: terminalWidth(os.Stdout)}
	action := ""
	if len(args) > 1 {
		action = args[1]
	}
	switch action {
	case "clear":
		c.Profile = nil
	case "status":
		if c.Profile == nil {
			d.message(muted, "·", "No profile connected")
		} else {
			d.message(success, "✓", c.Profile.String())
		}
		return nil
	case "", "list":
		available := profiles()
		if c.Profile != nil {
			found := false
			for _, p := range available {
				if p.Path == c.Profile.Path {
					found = true
					break
				}
			}
			if !found {
				available = append(available, *c.Profile)
			}
		}
		choice := "c"
		actionMode := "fallback"
		var selected *profile
		if action == "" {
			actionMode, selected = chooseProfile(&d, available, c.Profile)
		}
		switch actionMode {
		case "cancel":
			return nil
		case "select", "clear":
			return saveProfile(&d, c, selected)
		case "fallback":
			fmt.Println("  " + d.tint("1;"+accent, "ripmedia") + "  " + d.tint(muted, "browser profiles"))
			for i, p := range available {
				mark := ""
				if c.Profile != nil && p.Path == c.Profile.Path {
					mark = d.tint(success, "  ✓")
				}
				fmt.Printf("  %s  %s%s\n", d.tint(accent, fmt.Sprintf("%2d", i+1)), p, mark)
			}
			if action == "list" {
				return nil
			}
			choice = ask("Profile number, C for custom, Enter to cancel")
		}
		if choice == "" {
			return nil
		}
		var p profile
		if strings.EqualFold(choice, "c") {
			p.Browser = ask("Browser name")
			p.Engine = strings.ToLower(ask("Engine (chromium or firefox)"))
			p.Path = strings.Trim(ask("Absolute profile directory"), "\"")
			p.Name = filepath.Base(p.Path)
			fi, err := os.Stat(p.Path)
			if err != nil || !fi.IsDir() || !filepath.IsAbs(p.Path) || !contains("chromium firefox", p.Engine) || p.Browser == "" {
				return fmt.Errorf("invalid browser or profile")
			}
		} else {
			i, err := strconv.Atoi(choice)
			if err != nil || i < 1 || i > len(available) {
				return fmt.Errorf("invalid profile")
			}
			p = available[i-1]
		}
		fmt.Printf("  %s\n  %s\n", p, clean(p.Path))
		if !strings.EqualFold(ask("Allow ripmedia to use this profile's cookies for all requested sites until cleared? Type yes"), "yes") {
			return nil
		}
		c.Profile = &p
	default:
		return fmt.Errorf("usage: ripmedia cookies [list|status|clear]")
	}
	return saveProfile(&d, c, c.Profile)
}

func saveProfile(d *display, c settings, p *profile) error {
	c.Profile = p
	if err := saveJSON(configPath(), c); err != nil {
		return err
	}
	if p == nil {
		d.message(success, "✓", "Profile disconnected")
	} else {
		d.message(success, "✓", "Connected  "+p.Browser+" / "+p.Name)
	}
	return nil
}
