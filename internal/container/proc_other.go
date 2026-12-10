//go:build !unix

package container

// alive says no process is there: a system with no signal 0 cannot tell, and a gradus that starts
// removes the containers of its uid as if each gradus before it had ended.
func alive(int) bool { return false }
