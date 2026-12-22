package web

import (
	"bytes"
	"io/fs"
	"os"
	"regexp"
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

// The page names the icon of the browser's tab, and the build holds it: an SVG under assets/.
func TestThePageNamesTheIconOfItsTab(t *testing.T) {
	page, err := fs.ReadFile(Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`<link rel="icon" type="image/svg\+xml" href="/(assets/[^"/]+\.svg)">`).FindSubmatch(page)
	if match == nil {
		t.Fatalf("index.html names no SVG icon under /assets/:\n%s", page)
	}
	icon, err := fs.ReadFile(Dist(), string(match[1]))
	if err != nil {
		t.Fatalf("the icon %s is not in the build: %v", match[1], err)
	}
	if !bytes.HasPrefix(icon, []byte("<svg ")) {
		t.Errorf("the icon %s is not an SVG:\n%s", match[1], icon)
	}
	// The policy of gradus's answers allows no inline style, and a browser may hold the icon to it:
	// the steps keep their stroke in the path's own attributes, or they would be drawn as a black
	// wedge.
	if !bytes.Contains(icon, []byte(`fill="none" stroke="#a5620c"`)) {
		t.Errorf("the steps of the icon %s take their look from its style alone:\n%s", match[1], icon)
	}
}
