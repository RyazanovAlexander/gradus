//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package kits

import (
	"errors"
	"os"
	"syscall"
)

// lockFolder takes the folder at dir for this gradus, and gives what lets it go: the system's lock of
// the folder itself, which ends with the process that holds it. It waits until no other gradus holds
// it, or, with no wait, says that it is not held. A folder that is not there, or whose file system has
// no such lock, is not locked, and counts as held.
func lockFolder(dir string, wait bool) (unlock func(), held bool) {
	f, err := os.Open(dir)
	if err != nil {
		return func() {}, true
	}
	// The lock goes with the file that took it.
	unlock = func() { _ = f.Close() }
	how := syscall.LOCK_EX
	if !wait {
		how |= syscall.LOCK_NB
	}
	for {
		switch err := syscall.Flock(int(f.Fd()), how); {
		case errors.Is(err, syscall.EINTR):
		case errors.Is(err, syscall.EWOULDBLOCK):
			unlock()
			return nil, false
		default:
			return unlock, true
		}
	}
}
