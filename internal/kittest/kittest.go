// Package kittest gives the tests a kit of their own (DECISIONS.md, entry 41): a folder of a kit
// of no subject gradus ships, read by the same registry as the kits of the binary, so that a test
// proves gradus knows a kit only by the contract of its folder.
package kittest

import (
	"embed"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/kits"
)

// ID is the id of the kit of the tests.
const ID = "abacus"

//go:embed testdata
var files embed.FS

// Folder is the folder of the kits of the tests, as kits/ is the folder of the binary's.
func Folder() fs.FS {
	folder, err := fs.Sub(files, "testdata")
	if err != nil {
		panic(err)
	}
	return folder
}

// Kits are the kits of the binary and the kit of the tests, in the order of their ids, as the
// registry gives them.
func Kits(t testing.TB) []kits.Kit {
	t.Helper()
	own, err := kits.Read(Folder())
	if err != nil {
		t.Fatal(err)
	}
	all := append(slices.Clone(kits.Builtin), own...)
	slices.SortFunc(all, func(a, b kits.Kit) int { return strings.Compare(a.ID, b.ID) })
	return all
}
