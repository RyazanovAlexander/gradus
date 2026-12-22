//go:build unix

package kits_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/RyazanovAlexander/gradus/kits"
)

// A pipe in place of a file is refused, not waited on; and a file or a folder gradus may not read
// fails its kit alone.
func TestAKitWithAFileThatCannotBeReadFails(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	for name, test := range map[string]struct {
		change func(s shelf)
		why    string
	}{
		"a pipe": {func(s shelf) {
			s.remove("haskell/prompt.md")
			if err := syscall.Mkfifo(filepath.Join(s.dir, "haskell", "prompt.md"), 0o600); err != nil {
				s.t.Fatal(err)
			}
		}, "prompt.md is not a file"},
		"a file of no permission": {func(s shelf) {
			if err := os.Chmod(filepath.Join(s.dir, "haskell", "image", "Dockerfile"), 0); err != nil {
				s.t.Fatal(err)
			}
		}, "image/Dockerfile cannot be read: permission denied"},
		"a folder of no permission": {func(s shelf) {
			at := filepath.Join(s.dir, "haskell")
			if err := os.Chmod(at, 0); err != nil {
				s.t.Fatal(err)
			}
			s.t.Cleanup(func() { _ = os.Chmod(at, 0o700) })
		}, "the folder cannot be read: permission denied"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newShelf(t)
			s.put("haskell")
			s.put("other")
			test.change(s)
			own := kits.NewRegistry(kits.Builtin, s.dir).Now().Own
			if ids(own) != "own-haskell! own-other" || own[0].Err.Error() != test.why {
				t.Errorf("the kits are %q, %v; want %q", ids(own), own[0].Err, test.why)
			}
		})
	}
}
