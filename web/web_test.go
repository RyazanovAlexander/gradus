package web

import (
	"bytes"
	"io/fs"
	"os"
	"slices"
	"testing"
)

// files lists the files of a tree, by their paths.
func files(t *testing.T, tree fs.FS) []string {
	t.Helper()
	var names []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			names = append(names, name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// The binary carries the whole build, as Vite wrote it: a file whose name begins with _ or . is
// left out by a plain go:embed, and a page that imports such a chunk would find nothing.
func TestTheBinaryEmbedsTheWholeBuild(t *testing.T) {
	built := os.DirFS("dist")
	want, got := files(t, built), files(t, Dist())
	if !slices.Equal(got, want) {
		t.Fatalf("the binary embeds %q, the build in web/dist/ is %q", got, want)
	}
	for _, name := range want {
		onDisk, err := fs.ReadFile(built, name)
		if err != nil {
			t.Fatal(err)
		}
		embedded, err := fs.ReadFile(Dist(), name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(embedded, onDisk) {
			t.Errorf("%s in the binary is not the file of the build", name)
		}
	}
}
