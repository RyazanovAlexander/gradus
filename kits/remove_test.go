package kits_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// lies are the paths of what the folder of the kits holds, files and empty folders.
func (s shelf) lies() []string {
	s.t.Helper()
	var held []string
	var walk func(at string)
	walk = func(at string) {
		entries, err := os.ReadDir(filepath.Join(s.dir, at))
		if err != nil {
			s.t.Fatal(err)
		}
		if len(entries) == 0 && at != "" {
			held = append(held, at+"/")
		}
		for _, entry := range entries {
			if next := filepath.Join(at, entry.Name()); entry.IsDir() {
				walk(next)
			} else {
				held = append(held, next)
			}
		}
	}
	walk("")
	return held
}

// marked says whether the file of the marks holds the word.
func (s shelf) marked(word string) bool {
	s.t.Helper()
	content, err := os.ReadFile(s.marksOf())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.t.Fatal(err)
	}
	return strings.Contains(string(content), word)
}

// full puts into the desk a kit with a version replaced, files never confirmed that are kept, and a kit
// beside it, and gives the registry.
func (d desk) full() *kits.Registry {
	d.t.Helper()
	r := d.registry()
	d.draft(r, "1")
	d.draft(r, "2")
	version(d.shelf, "by hand")
	d.draft(r, "3")
	if held := fmt.Sprint(d.where()); !strings.Contains(held, "kept") || !strings.Contains(held, "previous") {
		d.t.Fatalf("the folder holds %s", held)
	}
	kittest.PutOwn(d.t, d.dir, "beside")
	confirmed(d.t, r, "own-beside")
	return r
}

// A kit deleted is taken out of use whole; then its mark goes and its files, the versions kept beside it
// among them; the sign of the deletion stays until Docker holds nothing of it; and nothing of another kit
// is touched.
func TestAKitIsDeletedWhole(t *testing.T) {
	d := newDesk(t)
	r := d.full()
	own, _ := r.Now().OwnKit(haskell)
	if !own.EverConfirmed() || !r.Kept(own) {
		t.Error("the kit was confirmed, and files of it are kept")
	}
	home := confirmed(t, r, "own-beside").Home
	beside := slices.DeleteFunc(d.lies(), func(at string) bool { return !strings.HasPrefix(at, "beside") })

	removal, err := r.Remove(haskell)
	if err != nil || !removal.InDocker || removal.Kit.ID != haskell || removal.Kit.Home != home || home == "" || removal.Kit.Usable() {
		t.Fatalf("the deletion is %+v, %v", removal, err)
	}
	if standing(r, haskell) != kits.Gone || !r.Removing(haskell) || len(r.Now().Own) != 1 {
		t.Errorf("taken out of use, the kit is %q", standing(r, haskell))
	}
	if held := d.lies(); !slices.Contains(held, ".removed/haskell/kit.yaml") || !d.marked(haskell) {
		t.Errorf("taken out of use, its files and its mark are there still: %q", held)
	}
	if err := r.Erase(haskell, false); err != nil {
		t.Fatal(err)
	}
	if held := d.lies(); !slices.Equal(held, append([]string{".removed/haskell/"}, beside...)) || d.marked(haskell) {
		t.Errorf("with something of it in Docker, there is left %q", held)
	}
	if deleted := r.Removals(); len(deleted) != 1 || deleted[0].ID != haskell || deleted[0].Home != home {
		t.Errorf("the deletions not over are %+v", deleted)
	}
	// Asked for again, it goes on.
	if removal, err := r.Remove(haskell); err != nil || !removal.InDocker {
		t.Errorf("asked for again, the deletion is %+v, %v", removal, err)
	}
	for range 2 {
		if err := r.Erase(haskell, true); err != nil {
			t.Fatal(err)
		}
	}
	if held := d.lies(); !slices.Equal(held, beside) || standing(r, "own-beside") != kits.Ready {
		t.Errorf("deleted, there is left %q", held)
	}
	if len(r.Removals()) != 0 || r.Removing(haskell) {
		t.Error("the deletion is not over")
	}
	if _, err := r.Remove(haskell); !errors.Is(err, kits.ErrNoOwn) {
		t.Errorf("a kit deleted is deleted again: %v", err)
	}
}

// What is no kit of the learner's folder is not deleted.
func TestWhatIsNoKitOfTheLearnersIsNotDeleted(t *testing.T) {
	s := newShelf(t)
	s.write("file", "x")
	s.write(".hidden/kit.yaml", "x")
	for name, r := range map[string]*kits.Registry{"a folder": kits.NewRegistry(kits.Builtin, s.dir), "none": kits.NewRegistry(kits.Builtin, ""),
		"not there": kits.NewRegistry(kits.Builtin, filepath.Join(s.dir, "no", "kits"))} {
		for _, id := range []string{"go", "own-go", "own-file", "own-.hidden", "own-", "", "own-../kits", "own-.removed"} {
			if _, err := r.Remove(id); !errors.Is(err, kits.ErrNoOwn) {
				t.Errorf("with %s, the deletion of %q gives %v", name, id, err)
			}
		}
		if r.Removing("own-go") || r.Removals() != nil || r.Erase("own-go", true) != nil || r.Kept(kits.Own{ID: "own-go"}) {
			t.Errorf("with %s, something is being deleted", name)
		}
	}
	if held := s.lies(); !slices.Equal(held, []string{".hidden/kit.yaml", "file"}) {
		t.Errorf("the folder holds %q", held)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "no"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := kits.NewRegistry(nil, filepath.Join(s.dir, "no")).Remove("own-go"); err == nil || errors.Is(err, kits.ErrNoOwn) {
		t.Errorf("of a folder that does not open, the deletion gives %v", err)
	}
}

// A kit that gradus cannot read is deleted as any: a link itself, never what it leads to, a folder nobody
// may write, and one whose name is no text. Docker holds nothing of one never confirmed.
func TestAKitThatCannotBeReadIsDeleted(t *testing.T) {
	s := newShelf(t)
	r := kits.NewRegistry(kits.Builtin, s.dir)
	outside := shelf{t, t.TempDir()}
	outside.write("mine", "x")
	s.link(outside.dir, "linked")
	s.link(filepath.Join(outside.dir, "nowhere"), "dangling")
	s.write("locked/image/deep/file", "x")
	want := []string{"own-dangling", "own-linked", "own-locked", `own-back\\slash`}
	s.write(`back\slash/file`, "x")
	for _, at := range []string{"locked/image/deep", "locked/image", "locked"} {
		if err := os.Chmod(filepath.Join(s.dir, at), 0o500); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(s.dir, "caf\xe9"), 0o755); err == nil {
		want = append(want, `own-caf\xe9`)
	}
	for _, id := range want {
		removal, err := r.Remove(id)
		if err != nil || removal.InDocker {
			t.Fatalf("the deletion of %s is %+v, %v", id, removal, err)
		}
		if err := r.Erase(id, true); err != nil {
			t.Errorf("%s is not erased: %v", id, err)
		}
	}
	if held := s.lies(); len(held) != 0 {
		t.Errorf("there is left %q", held)
	}
	if outside.read("mine") != "x" {
		t.Error("what the link leads to was erased")
	}
}

// Files put in the place of the kit while its deletion is not over are another kit's: the mark of the kit
// deleted does not confirm them, though they are the very same, nor is its earlier version put back in
// their place; the learner confirms them anew, by the page of the kit or by a draft, and then the deletion
// is over and touches nothing of them.
func TestTheOldMarkConfirmsNothingNew(t *testing.T) {
	for _, how := range []string{"by hand", "a draft"} {
		for _, erased := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, erased %v", how, erased), func(t *testing.T) {
				d := newDesk(t)
				r := d.registry()
				first := d.draft(r, "1")
				second := d.draft(r, "2")
				if _, err := r.Remove(haskell); err != nil {
					t.Fatal(err)
				}
				if erased {
					if err := r.Erase(haskell, false); err != nil {
						t.Fatal(err)
					}
				}
				if how == "by hand" {
					version(d.shelf, "2")
					own, found := r.Now().OwnKit(haskell)
					if !found || standing(r, haskell) != kits.Unconfirmed || own.EverConfirmed() {
						t.Errorf("the same files put there are %q", standing(r, haskell))
					}
					if _, found := r.Previous(own); found {
						t.Error("the earlier version of the kit deleted may be put back")
					}
					if _, err := r.PutBack(haskell, first, second); !errors.Is(err, kits.ErrNoPrevious) {
						t.Errorf("put back: %v", err)
					}
					if err := r.Checked(kits.Kit{ID: haskell, Confirmed: second}, kits.Checked{}); err == nil {
						t.Error("the example of the kit deleted is written")
					}
					if _, err := r.Confirm(haskell, second); err != nil {
						t.Fatal(err)
					}
				} else {
					version(d.drafts(), "2")
					if _, err := r.ConfirmDraft(d.course, haskell, second, ""); err != nil {
						t.Fatal(err)
					}
				}
				d.holds("confirmed anew", map[string]string{"place": second})
				if r.Removing(haskell) || standing(r, haskell) != kits.Ready {
					t.Errorf("confirmed anew, the kit is %q", standing(r, haskell))
				}
				if err := r.Erase(haskell, true); err != nil {
					t.Fatal(err)
				}
				d.registry().Recover()
				d.holds("the deletion over", map[string]string{"place": second})
				if standing(r, haskell) != kits.Ready {
					t.Errorf("the deletion over, the kit is %q", standing(r, haskell))
				}
			})
		}
	}
}

// Another kit that fails to take the id of one deleted leaves the deletion where it was: its sign stays, by
// which Docker is cleaned, and whoever asks meanwhile whether the kit is still the one deleted waits for
// the end of the attempt.
func TestAKitNotMadeInThePlaceOfOneDeleted(t *testing.T) {
	for _, how := range []string{"by hand", "by a draft"} {
		t.Run(how, func(t *testing.T) {
			quiet(t)
			d := newDesk(t)
			r := d.registry()
			d.draft(r, "1")
			if _, err := r.Remove(haskell); err != nil {
				t.Fatal(err)
			}
			if err := r.Erase(haskell, false); err != nil {
				t.Fatal(err)
			}
			asked, armed := make(chan bool, 1), true
			r.OnStep(func(what string) error {
				if what != "mark" {
					return nil
				}
				if armed {
					armed = false
					go func() { asked <- r.Removing(haskell) }()
				}
				return errors.New("no space left on device")
			})
			var err error
			if how == "by hand" {
				_, err = r.Confirm(haskell, version(d.shelf, "2"))
			} else {
				_, err = r.ConfirmDraft(d.course, haskell, version(d.drafts(), "2"), "")
			}
			if err == nil {
				t.Fatal("a kit whose mark is not written is confirmed")
			}
			if !<-asked || !r.Removing(haskell) || len(r.Removals()) != 1 {
				t.Errorf("the deletion is forgotten: %+v", r.Removals())
			}
		})
	}
}

// A folder put in the place of a kit deleted, whose deletion is not over, is deleted as the kit was, and
// Docker may hold something under its id.
func TestWhatIsPutInThePlaceIsDeletedToo(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	d.draft(r, "1")
	for _, erased := range []bool{true, false} {
		if _, err := r.Remove(haskell); err != nil {
			t.Fatal(err)
		}
		if erased {
			if err := r.Erase(haskell, false); err != nil {
				t.Fatal(err)
			}
		}
		version(d.shelf, "2")
		if removal, err := r.Remove(haskell); err != nil || !removal.InDocker || standing(r, haskell) != kits.Gone {
			t.Errorf("deleted, the kit is %q, %+v, %v", standing(r, haskell), removal, err)
		}
	}
	if err := r.Erase(haskell, true); err != nil {
		t.Fatal(err)
	}
	if held := d.lies(); len(held) != 0 || d.marked(haskell) {
		t.Errorf("there is left %q", held)
	}
}

// Marks that cannot be read are not written over: the kit is deleted, and the sign of its deletion stays,
// since its mark may be among them.
func TestAKitIsDeletedWithMarksThatCannotBeRead(t *testing.T) {
	quiet(t)
	d := newDesk(t)
	r := d.registry()
	hash := d.draft(r, "1")
	content, err := os.ReadFile(d.marksOf())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.marksOf(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	removal, err := r.Remove(haskell)
	if err != nil || !removal.InDocker {
		t.Fatalf("the deletion is %+v, %v", removal, err)
	}
	if err := r.Erase(haskell, true); err != nil {
		t.Fatal(err)
	}
	if held := d.lies(); !slices.Equal(held, []string{".removed/haskell/"}) {
		t.Errorf("there is left %q", held)
	}
	if err := os.WriteFile(d.marksOf(), content, 0o600); err != nil {
		t.Fatal(err)
	}
	if version(d.shelf, "1"); standing(r, haskell) != kits.Unconfirmed {
		t.Errorf("the files %s put there are %q", hash, standing(r, haskell))
	}
	d.registry().Recover()
	if d.marked(haskell) || standing(r, haskell) != kits.Unconfirmed {
		t.Errorf("recovered, they are %q", standing(r, haskell))
	}
}

// Gradus stopped before any step of a deletion, and started again: the kit is as it was, or it is out of
// use and is not brought back, its mark and its files gone at once, and the deletion goes on to its end. A
// step the disk refuses says so, and the deletion asked for again ends.
func TestADeletionCutShortAnywhere(t *testing.T) {
	quiet(t)
	type stopped struct{}
	deletes := func(r *kits.Registry) error {
		if _, err := r.Remove(haskell); err != nil && !errors.Is(err, kits.ErrNoOwn) {
			return err
		}
		return r.Erase(haskell, true)
	}
	for _, how := range []string{"stopped", "refused"} {
		t.Run(how, func(t *testing.T) {
			steps := 0
			for at := 0; ; at++ {
				d := newDesk(t)
				r := d.full()
				before := d.where()
				n, step := 0, ""
				r.OnStep(func(what string) error {
					if n++; n != at+1 {
						return nil
					}
					step = what
					if how == "stopped" {
						panic(stopped{})
					}
					return errors.New("no space left on device")
				})
				err := func() (err error) {
					defer func() {
						if why := recover(); why != nil && why != (stopped{}) {
							panic(why)
						}
					}()
					return deletes(r)
				}()
				if step == "" {
					if err != nil {
						t.Fatal(err)
					}
					break
				}
				steps++
				if how == "refused" {
					r.OnStep(nil)
					if err == nil {
						t.Errorf("at %q: the deletion says it is over", step)
					}
				} else {
					r = d.registry()
					r.Recover()
				}
				if strings.HasPrefix(step, "move") {
					if d.holds("at "+step, before); standing(r, haskell) != kits.Ready {
						t.Errorf("at %q: the kit is %q", step, standing(r, haskell))
					}
				} else if standing(r, haskell) != kits.Gone || !r.Removing(haskell) && step != "erase .removed/haskell" {
					t.Errorf("at %q: the kit is %q", step, standing(r, haskell))
				}
				if how == "stopped" && !strings.HasPrefix(step, "move") {
					if left := d.where(); len(left) != 0 || d.marked(haskell) {
						t.Errorf("at %q: started again, there is left %v", step, left)
					}
				}
				if err := deletes(r); err != nil {
					t.Errorf("at %q: done again: %v", step, err)
				}
				if held := d.lies(); slices.ContainsFunc(held, func(at string) bool { return !strings.HasPrefix(at, "beside") }) || d.marked(haskell) {
					t.Errorf("at %q: done again, there is left %q", step, held)
				}
				if standing(r, "own-beside") != kits.Ready {
					t.Errorf("at %q: the kit beside is %q", step, standing(r, "own-beside"))
				}
			}
			if steps < 5 {
				t.Errorf("the deletion was cut short at %d steps", steps)
			}
		})
	}
}

// The home of the kits is one for two ways to write their folder, and another for another folder.
func TestTheHomeOfTheKits(t *testing.T) {
	d := newDesk(t)
	d.draft(d.registry(), "1")
	home := confirmed(t, d.registry(), haskell).Home
	linked := filepath.Join(t.TempDir(), "linked")
	if err := os.Symlink(filepath.Dir(d.dir), linked); err != nil {
		t.Fatal(err)
	}
	if same := confirmed(t, kits.NewRegistry(nil, kits.OwnFolder(linked)), haskell).Home; same != home || len(home) != 8 {
		t.Errorf("the home is %q, and by a link %q", home, same)
	}
	other := newDesk(t)
	other.draft(other.registry(), "1")
	if another := confirmed(t, other.registry(), haskell).Home; another == home {
		t.Errorf("two folders have the home %q", home)
	}
	// One made before its folder is there has the home of the folder.
	early := kits.NewRegistry(nil, filepath.Join(linked, "later", "kits"))
	kittest.PutOwn(t, filepath.Join(filepath.Dir(d.dir), "later", "kits"), "haskell")
	late := kits.NewRegistry(nil, filepath.Join(filepath.Dir(d.dir), "later", "kits"))
	if a, b := confirmed(t, early, haskell).Home, confirmed(t, late, haskell).Home; a != b {
		t.Errorf("the homes are %q and %q", a, b)
	}
	for _, kit := range kits.Builtin {
		if kit.Home != "" {
			t.Errorf("the kit %s of the binary has the home %q", kit.ID, kit.Home)
		}
	}
}

// A kit of the learner's own Docker holds something of is lost if its folder is not in the folder of the
// kits, or it is of another; not one that is there, whatever its state, nor one being deleted.
func TestAKitWithNoFolderIsLost(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	kittest.PutOwn(t, d.dir, "ready")
	home := confirmed(t, r, "own-ready").Home
	kittest.PutOwn(t, d.dir, "waits")
	d.write("broken/kit.yaml", "id: broken\n")
	lost := func(id, home string) string { return r.Lost(kits.Kit{ID: id, Home: home}) }
	for _, id := range []string{"own-ready", "own-waits", "own-broken", "go", "gone"} {
		if why := lost(id, home); why != "" {
			t.Errorf("the kit %s is lost: %s", id, why)
		}
	}
	if why := lost("own-gone", home); why != "its folder is no longer in "+d.dir {
		t.Errorf("of a kit with no folder it is said %q", why)
	}
	if why := lost("own-ready", "ffffffff"); !strings.Contains(why, "of another folder of kits than "+d.dir) {
		t.Errorf("of a kit of another home it is said %q", why)
	}
	if _, err := r.Remove("own-ready"); err != nil {
		t.Fatal(err)
	}
	if why := lost("own-ready", home); why != "" {
		t.Errorf("a kit being deleted is lost: %s", why)
	}
	if err := r.Erase("own-ready", true); err != nil {
		t.Fatal(err)
	}
	if lost("own-ready", home) == "" {
		t.Error("a kit deleted has a folder")
	}
	d.remove("")
	if err := os.WriteFile(d.dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if why := lost("own-gone", home); why != "" {
		t.Errorf("with a folder of kits that cannot be read, a kit is lost: %s", why)
	}
	if why := kits.NewRegistry(kits.Builtin, "").Lost(kits.Kit{ID: "own-gone", Home: home}); why != "" {
		t.Errorf("with no folder of kits, a kit is lost: %s", why)
	}
}
