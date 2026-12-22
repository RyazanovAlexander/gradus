//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package disk

// LockFolder locks nothing: this system has no lock of a folder. The actions of one gradus go one after
// another all the same.
func LockFolder(string, bool) (unlock func(), held bool) { return func() {}, true }
