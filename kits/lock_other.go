//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package kits

// lockFolder locks nothing: this system has no lock of a folder. The actions of one gradus go one after
// another all the same.
func lockFolder(string, bool) (unlock func(), held bool) { return func() {}, true }
