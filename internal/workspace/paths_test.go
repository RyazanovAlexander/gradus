package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// tree makes a workspace: a lesson with its files and a subfolder, a link to a file outside and one
// to a folder outside, and gives its path.
func tree(t *testing.T) string {
	t.Helper()
	work := filepath.Join(t.TempDir(), "workspace")
	outside := t.TempDir()
	for _, dir := range []string{"01-pprof-cpu/sub", filepath.Join(outside, "dir")} {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(work, dir)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"01-pprof-cpu/NOTES.md", "01-pprof-cpu/sub/a.go", filepath.Join(outside, "secret"), filepath.Join(outside, "dir", "b")} {
		if !filepath.IsAbs(name) {
			name = filepath.Join(work, name)
		}
		if err := os.WriteFile(name, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{"01-pprof-cpu/secret": filepath.Join(outside, "secret"), "away": filepath.Join(outside, "dir")} {
		if err := os.Symlink(target, filepath.Join(work, link)); err != nil {
			t.Fatal(err)
		}
	}
	return work
}

// TestThePathsOfTheWorkspace: the files and folders of the workspace, with slashes, no link and
// nothing past one, at most the limit; a workspace that is not there holds none.
func TestThePathsOfTheWorkspace(t *testing.T) {
	work := tree(t)
	got, err := Paths(work, PathsLimit)
	if err != nil {
		t.Fatal(err)
	}
	want := []Path{{"01-pprof-cpu", true}, {"01-pprof-cpu/NOTES.md", false}, {"01-pprof-cpu/sub", true}, {"01-pprof-cpu/sub/a.go", false}}
	if !slices.Equal(got, want) {
		t.Errorf("Paths = %v, want %v", got, want)
	}
	if got, err := Paths(work, 2); err != nil || !slices.Equal(got, want[:2]) {
		t.Errorf("Paths of two = %v, %v", got, err)
	}
	if got, err := Paths(filepath.Join(t.TempDir(), "none"), PathsLimit); err != nil || got == nil || len(got) != 0 {
		t.Errorf("Paths of no workspace = %#v, %v", got, err)
	}
}

// TestAPathToShowIsChecked: a file or a folder inside is given cleaned, with whether it is a folder;
// a path outside, absolute, with a backslash, through a link or of a link, or the workspace itself is
// refused; one that is not there, or in a workspace that is not there, is fs.ErrNotExist.
func TestAPathToShowIsChecked(t *testing.T) {
	work := tree(t)
	for path, want := range map[string]Path{
		"01-pprof-cpu/./NOTES.md": {"01-pprof-cpu/NOTES.md", false},
		"01-pprof-cpu/sub/":       {"01-pprof-cpu/sub", true},
		"01-pprof-cpu":            {"01-pprof-cpu", true},
	} {
		got, dir, err := CheckShow(work, path)
		if err != nil || got != want.Path || dir != want.Dir {
			t.Errorf("%q: %q, %v, %v", path, got, dir, err)
		}
	}
	for _, path := range []string{"", ".", "../x", "/etc/passwd", `01-pprof-cpu\NOTES.md`, "01-pprof-cpu/secret", "away", "away/b"} {
		if _, _, err := CheckShow(work, path); err == nil || errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q: %v", path, err)
		}
	}
	for _, c := range []struct{ work, path string }{{work, "01-pprof-cpu/cpu.out"}, {filepath.Join(t.TempDir(), "none"), "a.go"}} {
		if _, _, err := CheckShow(c.work, c.path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q in %s: %v", c.path, c.work, err)
		}
	}
}
