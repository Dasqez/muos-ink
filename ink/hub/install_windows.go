package main

import (
	"os"
	"syscall"
)

func installNew(src, dst string) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dst)
	if e != nil {
		return e
	}
	if exists(dst) {
		return os.ErrExist
	}
	return syscall.MoveFile(a, b)
}
