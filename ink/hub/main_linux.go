package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func mounted() bool {
	real, e := filepath.EvalSymlinks(sd)
	return e == nil && real != "/" && real != "/mnt/mmc" && strings.Contains(read("/proc/self/mountinfo"), " "+real+" ")
}
func room(p string, n int64) bool {
	var s syscall.Statfs_t
	return syscall.Statfs(p, &s) == nil && int64(s.Bavail)*s.Bsize > n+(64<<20)
}
func main() {
	f, e := os.OpenFile("/tmp/ink-hub.lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return
	}
	syscall.Setpriority(syscall.PRIO_PROCESS, 0, 12)
	run()
}
