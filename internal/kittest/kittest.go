// Package kittest gives the tests a kit of their own (DECISIONS.md, entry 41): a folder of a kit
// of no subject gradus ships, read by the same registry as the kits of the binary, so that a test
// proves gradus knows a kit only by the contract of its folder. Its image holds one program of its
// own, abacus, and no shell, no timeout and no web interface.
package kittest

import (
	"embed"
	"errors"
	"fmt"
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

// Registry is the registry of Kits, as gradus's of the kits of the binary, with none of the learner's
// own.
func Registry(t testing.TB) *kits.Registry {
	t.Helper()
	return kits.NewRegistry(Kits(t), "")
}

// PutOwn puts the kit of the tests into dir, a folder of the learner's own kits, which is made, as the
// kit of the id: its folder named so, and its kit.yaml.
func PutOwn(t testing.TB, dir, id string) {
	t.Helper()
	kit, err := fs.Sub(Folder(), ID)
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, id)
	if err := os.CopyFS(folder, kit); err != nil {
		t.Fatal(err)
	}
	description := filepath.Join(folder, "kit.yaml")
	raw, err := os.ReadFile(description)
	if err != nil {
		t.Fatal(err)
	}
	said := strings.Replace(string(raw), "id: "+ID+"\n", "id: "+id+"\n", 1)
	if err := os.WriteFile(description, []byte(said), 0o600); err != nil {
		t.Fatal(err)
	}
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

// Variable is the variable of the environment that names the kits the tests with Docker check
// (DECISIONS.md, entry 41): their ids, separated by spaces. Unset, they check the code of gradus:
// the kit of the tests and the kit the tests of gradus's code run in (Reference). Set, the kit of
// the tests and those it names, the reference among them only if it is named: CI sets it to the one
// kit whose folder a change touched, and `just check` to each whose folder differs from main's.
const Variable = "GRADUS_KITS"

// Reference is the kit of the binary the tests of gradus's code run in: the first whose commands
// run go test, which those tests run, and whose image runs code-server, which the bridge and the
// show of a file reach. It is chosen by what it runs, not by its name, which nothing of gradus
// names (DECISIONS.md, entry 41).
func Reference(t testing.TB) kits.Kit {
	t.Helper()
	at := slices.IndexFunc(kits.Builtin, func(kit kits.Kit) bool {
		return kit.Commands.Allow([]string{"go", "test", "-race", "."}) == nil
	})
	if at < 0 {
		t.Fatal("no kit of the binary runs go test")
	}
	return kits.Builtin[at]
}

// Chosen reports whether the tests with Docker check the kit: the kit of the tests always; with
// Variable unset, the reference; set, each kit it names. A name in it of no kit fails the test, so
// that a kit misspelt is not passed unchecked.
func Chosen(t testing.TB, kit kits.Kit) bool {
	t.Helper()
	named, set := os.LookupEnv(Variable)
	chosen, err := choose(kit.ID, named, set, Reference(t).ID, kits.IDs(Kits(t)))
	if err != nil {
		t.Fatal(err)
	}
	return chosen
}

// choose is Chosen of the kit of the id, by the value of Variable, named, if it is set, the id of the
// reference and the ids of every kit.
func choose(id, named string, set bool, reference string, ids []string) (bool, error) {
	if id == ID {
		return true, nil
	}
	if !set {
		return id == reference, nil
	}
	for _, name := range strings.Fields(named) {
		if !slices.Contains(ids, name) {
			return false, fmt.Errorf("%s names %q, which is no kit: the kits are %v", Variable, name, ids)
		}
	}
	return slices.Contains(strings.Fields(named), id), nil
}

// SkipOffCI skips the test of a kit whose image CI's stock runner does not build, `ci: false` of
// its kit.yaml, when it runs on CI, whose runner sets CI to true: its author checks it by `just
// check`, on a machine of the time and the memory its build takes.
func SkipOffCI(t *testing.T, kit kits.Kit) {
	t.Helper()
	if os.Getenv("CI") == "true" && !kit.OnCI() {
		t.Skipf("the image of %s is not built on CI's runner (ci: false of its kit.yaml): its author checks it by just check", kit.ID)
	}
}

// SkipUnlessChosen skips the test of a kit the tests with Docker do not check here: one not Chosen,
// or one SkipOffCI skips.
func SkipUnlessChosen(t *testing.T, kit kits.Kit) {
	t.Helper()
	if !Chosen(t, kit) {
		t.Skipf("%s does not choose %s here: its image is not checked", Variable, kit.ID)
	}
	SkipOffCI(t, kit)
}
