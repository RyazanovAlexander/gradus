package kits_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A kit is confirmed by the registry alone (DECISIONS.md, entry 45): no other code of gradus sets
// Kit.Confirmed, by which everything that builds or runs a kit knows that it may.
func TestTheRegistryAloneConfirmsAKit(t *testing.T) {
	sets := regexp.MustCompile(`\bConfirmed\s*(=[^=]|:[^=])`)
	var found []string
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name := entry.Name(); entry.IsDir() && (name == "node_modules" || path != ".." && strings.HasPrefix(name, ".")) {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for range sets.FindAllIndex(content, -1) {
			found = append(found, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"../kits/marks.go", "../kits/registry.go"}; !slices.Equal(found, want) {
		t.Errorf("a kit is confirmed in %v, want %v", found, want)
	}
}
