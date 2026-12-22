//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package kits

// lockFolder locks nothing: this system has no lock of a folder. The confirmations of one gradus are
// written one after another all the same.
func lockFolder(string) (unlock func()) { return func() {} }
