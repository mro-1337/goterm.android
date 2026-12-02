//go:build windows && !engine

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// elevatedReplace is used when the program folder (C:\ for example) is not
// writable by the current user: it starts this same program as administrator
// (Windows shows its permission prompt) to swap the file, then waits for it.
func elevatedReplace(exe, tmp string) error {
	data, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	args := fmt.Sprintf(`--apply-update "%s" "%s" %s`, tmp, exe, hex.EncodeToString(sum[:]))
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	par, _ := windows.UTF16PtrFromString(args)
	if err := windows.ShellExecute(0, verb, file, par, nil, windows.SW_HIDE); err != nil {
		os.Remove(tmp)
		if err == windows.ERROR_CANCELLED {
			return fmt.Errorf("Administrator permission was declined, so the update was not installed. Move goterm.exe out of %s to a normal folder to update without it.", updDir(exe))
		}
		return err
	}
	for i := 0; i < 240; i++ { // the helper deletes tmp when it is done
		time.Sleep(500 * time.Millisecond)
		if _, err := os.Stat(tmp); os.IsNotExist(err) {
			return nil
		}
	}
	os.Remove(tmp)
	return fmt.Errorf("The administrator step did not finish.")
}

func updDir(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '\\' || p[i] == '/' {
			if i == 0 || p[i-1] == ':' {
				return p[:i+1]
			}
			return p[:i]
		}
	}
	return p
}

// applyUpdateMain is the elevated helper: copy tmp over exe (the running
// program is renamed aside first, which Windows allows).
func applyUpdateMain(tmp, exe, want string) int {
	defer os.Remove(tmp)
	data, err := os.ReadFile(tmp)
	sum := sha256.Sum256(data)
	if err != nil || len(data) < 1<<20 || data[0] != 'M' || data[1] != 'Z' || hex.EncodeToString(sum[:]) != want {
		return 1
	}
	nw := exe + ".new"
	if os.WriteFile(nw, data, 0o755) != nil {
		return 1
	}
	old := exe + ".old"
	os.Remove(old)
	if os.Rename(exe, old) != nil {
		os.Remove(nw)
		return 1
	}
	if os.Rename(nw, exe) != nil {
		os.Rename(old, exe)
		return 1
	}
	return 0
}
