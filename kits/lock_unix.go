//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package kits

import (
	"errors"
	"os"
	"syscall"
)

// lockFolder waits until no other gradus writes into the folder of courses at dir, and gives what lets
// it go: the system's lock of the folder itself, which ends with the process that holds it. A folder
// whose file system has no such lock is not locked.
func lockFolder(dir string) (unlock func()) {
	f, err := os.Open(dir)
	if err != nil {
		return func() {}
	}
	for {
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); !errors.Is(err, syscall.EINTR) {
			// The lock goes with the file that took it.
			return func() { _ = f.Close() }
		}
	}
}
