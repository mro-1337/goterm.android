//go:build !windows || engine

package main

import "errors"

func elevatedReplace(exe, tmp string) error {
	return errors.New("The program folder is write-protected. Move GoTerm to a folder you own, or update it with administrator rights.")
}

func applyUpdateMain(tmp, exe, want string) int { return 1 }
