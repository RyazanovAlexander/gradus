//go:build unix

package container

import (
	"errors"
	"syscall"
)

// alive says whether a process of the pid is there: a signal 0 to it finds it, or finds it is
// another user's, which is there too.
func alive(pid int) bool {
	return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
