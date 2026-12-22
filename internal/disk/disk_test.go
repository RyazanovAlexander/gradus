package disk

import (
	"os"
	"path/filepath"
	"testing"
)

// A file is replaced whole, readable by its owner alone; where it cannot be, what was there stays,
// and nothing is left beside it.
func TestReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "kept.json")
	for _, content := range []string{"first, the longer", "second"} {
		if err := Replace(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != content {
			t.Errorf("the file holds %q, %v; want %q", got, err, content)
		}
	}
	folder := filepath.Join(dir, "folder")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Replace(folder, []byte("x")); err == nil {
		t.Error("a folder was replaced by a file")
	}
	if err := Replace(filepath.Join(dir, "none", "kept.json"), nil); err == nil {
		t.Error("a file was written into no folder")
	}
	left, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 2 {
		t.Errorf("the folder holds %v", left)
	}
}

// A file is made new, readable by its owner alone, and never in the place of another.
func TestCreate(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if err := Create(root, "file", []byte("first")); err != nil {
		t.Fatal(err)
	}
	SyncFolder(root, ".")
	SyncFolder(root, "none")
	if err := Create(root, "file", []byte("second")); err == nil {
		t.Error("a file was made in the place of another")
	}
	if got, err := os.ReadFile(filepath.Join(dir, "file")); err != nil || string(got) != "first" {
		t.Errorf("the file holds %q, %v", got, err)
	}
	if err := Create(root, "none/file", nil); err == nil {
		t.Error("a file was made in no folder")
	}
}

// A folder is removed with what is in it, though its owner may write neither it nor a folder inside; a link
// is removed itself.
func TestRemoveAll(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	kept := filepath.Join(outside, "kept")
	if err := os.WriteFile(kept, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(dir, "folder", "locked", "deep")
	if err := os.MkdirAll(deep, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "folder", "link")); err != nil {
		t.Fatal(err)
	}
	for _, at := range []string{deep, filepath.Dir(deep), filepath.Join(dir, "folder")} {
		if err := os.Chmod(at, 0o500); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	for range 2 {
		if err := RemoveAll(root, "folder"); err != nil {
			t.Fatal(err)
		}
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("there is left %v, %v", left, err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Error("what the link leads to was removed")
	}
	if err := RemoveAll(root, "../x"); err == nil {
		t.Error("a path outside the folder is removed")
	}
}
