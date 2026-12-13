//go:build !unix

package docker

import "os/exec"

// interruptGroup leaves the command as it is: a system with no groups of processes kills docker
// alone when it is cancelled.
func interruptGroup(*exec.Cmd) {}
