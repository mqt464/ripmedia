// Command launcher implements the current.txt contract used by ripmedia v1.0.4.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
)

func main() {
	exe, err := os.Executable()
	if err == nil {
		err = launch(filepath.Dir(exe), os.Args[1:])
	}
	if err == nil {
		return
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		os.Exit(exit.ExitCode())
	}
	fmt.Fprintln(os.Stderr, "ripmedia:", err)
	os.Exit(1)
}

func target(bin, manifest string) (string, error) {
	data, err := os.ReadFile(filepath.Join(bin, manifest))
	if err != nil {
		return "", err
	}
	path := filepath.Clean(strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff")))
	root := filepath.Join(filepath.Dir(bin), "versions")
	if !strings.EqualFold(filepath.Dir(filepath.Dir(path)), root) || !strings.EqualFold(filepath.Base(path), "ripmedia.exe") {
		return "", fmt.Errorf("unexpected installation path in %s", manifest)
	}
	return path, nil
}

func launch(bin string, args []string) error {
	// A private installation can stage a verified release before the user requests it.
	if len(args) == 1 && strings.EqualFold(args[0], "update") {
		next, err := target(bin, "pending.txt")
		if err == nil {
			for _, tool := range []string{"ripmedia", "yt-dlp", "ffmpeg", "ffprobe", "gallery-dl"} {
				info, e := os.Stat(filepath.Join(filepath.Dir(next), tool+".exe"))
				if e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
					return fmt.Errorf("incomplete update: %s. Current version unchanged", tool)
				}
			}
			check := exec.Command(next, "doctor")
			check.Stderr = os.Stderr
			if err = check.Run(); err != nil {
				return fmt.Errorf("v2 health check failed, current version unchanged: %w", err)
			}
			if err = os.Rename(filepath.Join(bin, "pending.txt"), filepath.Join(bin, "current.txt")); err != nil {
				return err
			}
			fmt.Println("  Updated to ripmedia v2")
			return nil
		}
		if !os.IsNotExist(err) {
			return err
		}
	}
	path, err := target(bin, "current.txt")
	if err != nil {
		return err
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Console events also reach the child. Let it finish its cleanup.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	return cmd.Run()
}
