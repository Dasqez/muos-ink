package main

import "os"

// Single worker. Reserve an unused name before using plain rename on older SD drivers.
func reservedRename(src, dst string) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	closeErr := f.Close()
	if err != nil {
		return err
	}
	ours := func() bool {
		current, e := os.Lstat(dst)
		return e == nil && current.Size() == 0 && os.SameFile(info, current)
	}
	if !ours() {
		return os.ErrExist
	}
	if closeErr != nil {
		err = closeErr
	} else {
		err = os.Rename(src, dst)
	}
	if err != nil && ours() {
		os.Remove(dst)
	}
	return err
}
