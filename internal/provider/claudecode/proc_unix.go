//go:build unix

package claudecode

import (
	"os/exec"
	"syscall"
)

// ownGroup starts the command in a process group of its own, and makes its cancel kill the whole
// group: Claude Code is a Node program that may start processes of its own, and none of them
// outlives the call.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
