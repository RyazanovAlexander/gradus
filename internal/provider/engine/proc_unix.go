//go:build unix

package engine

import (
	"os/exec"
	"syscall"
)

// OwnGroup starts the command in a process group of its own, and makes its cancel kill the whole
// group: an engine is a program that may start processes of its own, and none of them
// outlives the call.
func OwnGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
