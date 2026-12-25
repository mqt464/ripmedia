package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionPointer(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	old := filepath.Join(root, "versions", "v1.0.4", "ripmedia.exe")
	write("current.txt", "\ufeff"+old+"\r\n")
	write("pending.txt", filepath.Join(root, "versions", "v2.0.0", "ripmedia.exe"))
	if err := launch(bin, []string{"update"}); err == nil {
		t.Fatal("accepted missing bundle")
	}
	if path, err := target(bin, "current.txt"); err != nil || path != old {
		t.Fatal(path, err)
	}
	write("pending.txt", filepath.Join(root, "outside", "v2", "ripmedia.exe"))
	if _, err := target(bin, "pending.txt"); err == nil {
		t.Fatal("accepted target outside versions")
	}
}
