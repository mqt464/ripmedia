//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
)

func terminalWidth(file *os.File) int {
	if fi, err := file.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb" {
		return 79
	}
	return 0
}
func terminalHeight(file *os.File) int { return 24 }

func lockDownload(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	return func() { f.Close(); os.Remove(path) }, nil
}
func bindChildren() error                 { return nil }
func navigation() (func() string, func()) { return nil, nil }

func openEditor(path string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	return exec.Command(opener, path).Start()
}
