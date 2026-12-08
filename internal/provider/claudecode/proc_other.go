//go:build !unix

package claudecode

import "os/exec"

// ownGroup leaves the command as it is: without process groups, its cancel kills the process
// alone.
func ownGroup(*exec.Cmd) {}
