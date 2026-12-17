// Package kittest gives the tests a kit of their own (DECISIONS.md, entry 41): a folder of a kit
// of no subject gradus ships, read by the same registry as the kits of the binary, so that a test
// proves gradus knows a kit only by the contract of its folder. Its image holds one program of its
// own, abacus, and no shell, no timeout and no web interface.
package kittest

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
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
// registry gives them, a category they share named alike.
func Kits(t testing.TB) []kits.Kit {
	t.Helper()
	return sorted(t, kits.Builtin, own(t))
}

// Examples are the kits of the repository, read from its folder kits/ each with its example, which
// the binary does not embed, and the kit of the tests with its own, in the order of their ids.
func Examples(t testing.TB) []kits.Kit {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	repository, err := kits.ReadRepository(filepath.Join(root, "kits"))
	if err != nil {
		t.Fatal(err)
	}
	return sorted(t, repository, own(t))
}

// own is the kit of the tests, read from its folder.
func own(t testing.TB) []kits.Kit {
	t.Helper()
	read, err := kits.Read(Folder())
	if err != nil {
		t.Fatal(err)
	}
	return read
}

// sorted are the kits of both lists in the order of their ids; a category both name differently
// fails the test, as it fails the registry.
func sorted(t testing.TB, a, b []kits.Kit) []kits.Kit {
	t.Helper()
	all := append(slices.Clone(a), b...)
	slices.SortFunc(all, func(a, b kits.Kit) int { return strings.Compare(a.ID, b.ID) })
	if err := kits.CheckCategories(all); err != nil {
		t.Fatal(err)
	}
	return all
}

// moduleRoot is the folder of gradus's module, the nearest above the folder a test runs in that
// holds a go.mod of gradus: a test runs in the folder of its package.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(string(mod), "module github.com/RyazanovAlexander/gradus\n") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no folder above the test's holds gradus's go.mod")
		}
		dir = parent
	}
}
