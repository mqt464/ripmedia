package main

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"unsafe"
)

func terminalWidth(file *os.File) int {
	h := windows.Handle(file.Fd())
	var mode uint32
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleMode(h, &mode) != nil || windows.GetConsoleScreenBufferInfo(h, &info) != nil {
		return 0
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 && windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
		return 0
	}
	return int(info.Window.Right - info.Window.Left)
}

func terminalHeight(file *os.File) int {
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(windows.Handle(file.Fd()), &info) != nil {
		return 24
	}
	return int(info.Window.Bottom-info.Window.Top) + 1
}

func lockDownload(path string) (func(), error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		return nil, err
	}
	return func() { windows.CloseHandle(h) }, nil
}

// Keep FFmpeg and unpacked helper processes tied to the download process.
func bindChildren() error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
	}
	if err != nil {
		windows.CloseHandle(job)
		return err
	}
	// The OS closes this non-inheritable handle when ripmedia exits.
	return nil
}

// Read virtual keys directly so Escape and arrow keys never share a prefix.
func navigation() (func() string, func()) {
	h := windows.Handle(os.Stdin.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil || windows.SetConsoleMode(h, mode&^windows.ENABLE_PROCESSED_INPUT) != nil {
		return nil, nil
	}
	read := windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")
	next := func() string {
		for {
			// INPUT_RECORD containing a KEY_EVENT_RECORD.
			var e struct {
				Kind, Padding           uint16
				Down                    int32
				Repeat, Key, Scan, Char uint16
				Control                 uint32
			}
			var n uint32
			ok, _, _ := read.Call(uintptr(h), uintptr(unsafe.Pointer(&e)), 1, uintptr(unsafe.Pointer(&n)))
			if ok == 0 || n == 0 {
				return "quit"
			}
			if e.Kind != 1 || e.Down == 0 {
				continue
			}
			if e.Char == 3 || e.Key == 0x43 && e.Control&12 != 0 {
				return "quit"
			}
			switch e.Key {
			case 0x26:
				return "up"
			case 0x28:
				return "down"
			case 0x25:
				return "left"
			case 0x27:
				return "right"
			case 0x0d:
				if e.Repeat == 1 {
					return "enter"
				}
			case 0x1b:
				return "back"

			}
		}
	}
	return next, func() { windows.SetConsoleMode(h, mode) }
}

func openEditor(path string) error {
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if err = windows.ShellExecute(0, nil, file, nil, nil, windows.SW_SHOWNORMAL); err == nil {
		return nil
	}
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "notepad.exe"), path).Start()
}
