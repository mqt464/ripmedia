package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var version = "2.0.0"

//go:embed manage.ps1
var management string

func manage(action string, background bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", management)
	cmd.Env = append(os.Environ(), "RM_PARENT="+strconv.Itoa(os.Getpid()), "RM_ACTION="+action, "RM_BIN="+filepath.Dir(exe), "RM_VERSION="+version, "RM_STATE="+configDir())
	if background {
		if err = cmd.Start(); err != nil {
			return err
		}
		return cmd.Process.Release()
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
func checkUpdates(c settings) {
	if !c.CheckUpdates {
		return
	}
	cache := filepath.Join(configDir(), "updates.txt")
	if c.Notify {
		if b, err := os.ReadFile(cache); err == nil && strings.TrimSpace(string(b)) != "" {
			d := display{out: os.Stderr, width: terminalWidth(os.Stderr)}
			d.message(warning, "! Update available", string(b)+"  Run ripmedia update or silence in ripmedia config")
		}
	}
	if fi, err := os.Stat(cache); err != nil || time.Since(fi.ModTime()) > 24*time.Hour {
		_ = manage("check", true)
	}
}
func doctor() error {
	fmt.Println("  ripmedia", version)
	missing := false
	for _, name := range []string{"yt-dlp", "ffmpeg", "ffprobe", "gallery-dl"} {
		flag := "--version"
		if strings.HasPrefix(name, "ff") {
			flag = "-version"
		}
		tool := localTool(name)
		data, err := exec.Command(tool, flag).Output()
		if err != nil {
			missing = true
			fmt.Println(" ", name, "missing or broken")
			continue
		}
		line, _, _ := strings.Cut(string(data), "\n")
		fmt.Printf("  %-12s %s\n", name, strings.TrimSpace(line))
	}
	if missing {
		return fmt.Errorf("run ripmedia update to install missing tools")
	}
	return nil
}
