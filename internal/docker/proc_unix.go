//go:build unix

package docker

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// groupPoll is how often a group that was interrupted is looked at, to see whether it has ended.
const groupPoll = 50 * time.Millisecond

// interruptGroup starts the command in a group of processes of its own and makes its cancel
// interrupt the whole group, as Ctrl+C in a terminal does: docker runs a build by its plugin
// buildx, a process of its own, and each cancels the build on the daemon when interrupted. A group
// that has not ended stopDelay later is killed whole, the plugin with docker: exec's WaitDelay would
// kill docker alone.
func interruptGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		group := -cmd.Process.Pid
		err := syscall.Kill(group, syscall.SIGINT)
		go killLater(group, stopDelay)
		return err
	}
}

// killLater kills the group once delay has passed, unless it has ended before: while a process of
// it lives, no other group can take its number.
func killLater(group int, delay time.Duration) {
	for deadline := time.Now().Add(delay); time.Now().Before(deadline); time.Sleep(groupPoll) {
		if errors.Is(syscall.Kill(group, 0), syscall.ESRCH) {
			return
		}
	}
	_ = syscall.Kill(group, syscall.SIGKILL)
}
