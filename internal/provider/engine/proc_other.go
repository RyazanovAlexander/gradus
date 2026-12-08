//go:build !unix

package engine

import "os/exec"

// OwnGroup leaves the command as it is: without process groups, its cancel kills the process
// alone.
func OwnGroup(*exec.Cmd) {}
