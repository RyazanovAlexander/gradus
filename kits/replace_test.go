package kits_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

const haskell = "own-haskell"

// desk is a folder of courses with the learner's own kits and one course that writes drafts.
type desk struct {
	shelf
	course string
}

func newDesk(t *testing.T) desk {
	t.Helper()
	s := newShelf(t)
	course := filepath.Join(filepath.Dir(s.dir), "2026-12-22-100000-abcd")
	if err := os.Mkdir(course, 0o700); err != nil {
		t.Fatal(err)
	}
	return desk{s, course}
}

// drafts is the folder of the drafts of the course.
func (d desk) drafts() shelf { return shelf{d.t, filepath.Join(d.course, "kits")} }

// version puts the kit haskell into s, whose list of commands ends with the comment, and gives its hash.
func version(s shelf, comment string) string {
	s.t.Helper()
	s.remove("haskell")
	kittest.PutOwn(s.t, s.dir, "haskell")
	s.write("haskell/teacher.yaml", s.read("haskell/teacher.yaml")+"# "+comment+"\n")
	own, found := kits.NewRegistry(nil, s.dir).Now().OwnKit(haskell)
	if !found || own.Err != nil {
		s.t.Fatalf("the version %s: %v", comment, own.Err)
	}
	return own.Hash
}

// where says what the folder of the kits holds of the kit haskell, each version by its hash, and what
// gradus uses while it replaces one, if any is left.
func (d desk) where() map[string]string {
	d.t.Helper()
	held := map[string]string{}
	hashIn := func(dir, name string) string {
		// The registry reads a folder by the name of a kit.
		into := kits.OwnFolder(d.t.TempDir())
		if err := os.CopyFS(filepath.Join(into, "haskell"), os.DirFS(filepath.Join(dir, name))); err != nil {
			d.t.Fatal(err)
		}
		own, _ := kits.NewRegistry(nil, into).Now().OwnKit(haskell)
		return own.Hash
	}
	for at, dir := range map[string]string{"place": d.dir, "previous": filepath.Join(d.dir, ".previous"), "replaced": filepath.Join(d.dir, ".replaced"), "draft": d.drafts().dir} {
		if _, err := os.Lstat(filepath.Join(dir, "haskell")); err == nil {
			held[at] = hashIn(dir, "haskell")
		}
	}
	kept, _ := os.ReadDir(filepath.Join(d.dir, ".kept", "haskell"))
	for _, each := range kept {
		held["kept "+each.Name()] = hashIn(filepath.Join(d.dir, ".kept", "haskell"), each.Name())
	}
	if _, err := os.Lstat(filepath.Join(d.dir, ".scrap")); !errors.Is(err, fs.ErrNotExist) {
		held["scrap"] = "left"
	}
	return held
}

func kept(hash string) string { return "kept " + hash[:12] }

func (d desk) holds(what string, want map[string]string) {
	d.t.Helper()
	if got := d.where(); fmt.Sprint(got) != fmt.Sprint(want) {
		d.t.Errorf("%s, the folder holds\n%v, want\n%v", what, got, want)
	}
}

func (d desk) registry() *kits.Registry { return kits.NewRegistry(kits.Builtin, d.dir) }

// draft writes a draft of the version and confirms it over what is there, as shown.
func (d desk) draft(r *kits.Registry, comment string) string {
	d.t.Helper()
	hash := version(d.drafts(), comment)
	own, _ := r.Now().OwnKit(haskell)
	kit, err := r.ConfirmDraft(d.course, haskell, hash, own.Hash)
	if err != nil || kit.Confirmed != hash || standing(r, haskell) != kits.Ready {
		d.t.Fatalf("the draft %s confirmed gives %q, %v; the kit is %q", comment, kit.Confirmed, err, standing(r, haskell))
	}
	return hash
}

func quiet(t *testing.T) *bytes.Buffer {
	t.Helper()
	var said bytes.Buffer
	log.SetOutput(&said)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &said
}

// A draft confirmed is the kit, with no folder of kits before it too; the version it replaces is kept
// until the new one is built, of two replaced the first, and is put back with its confirmation.
func TestADraftTakesThePlaceOfTheKit(t *testing.T) {
	d := newDesk(t)
	d.remove("")
	r := d.registry()
	first := d.draft(r, "1")
	d.holds("confirmed", map[string]string{"place": first})
	second := d.draft(r, "2")
	d.holds("replaced", map[string]string{"place": second, "previous": first})
	third := d.draft(r, "3")
	d.holds("replaced twice", map[string]string{"place": third, "previous": first})

	own := only(t, r)
	previous, found := r.Previous(own)
	if !found || previous != (kits.Previous{Hash: first, Standing: kits.Ready}) {
		t.Fatalf("the earlier version is %+v, %v", previous, found)
	}
	if kit, found := r.PreviousKit(own); !found || kit.ID != haskell || kit.Confirmed != first || !kit.Usable() {
		t.Errorf("the earlier version is the kit %s of %q, %v", kit.ID, kit.Confirmed, found)
	}
	named, err := r.PutBack(haskell, first, third)
	if err != nil || named.Standing != kits.Ready || named.Kit.Confirmed != first {
		t.Fatalf("put back, the kit is %s of %q, %v", named.Standing, named.Kit.Confirmed, err)
	}
	d.holds("put back", map[string]string{"place": first})
	if _, found := r.Previous(only(t, r)); found {
		t.Error("put back, there is an earlier version still")
	}
	if _, found := r.PreviousKit(only(t, r)); found {
		t.Error("put back, there is an earlier kit still")
	}
	if _, err := r.PutBack(haskell, first, first); !errors.Is(err, kits.ErrNoPrevious) {
		t.Errorf("put back again: %v", err)
	}

	// A draft that is the earlier version again leaves none.
	d.draft(r, "2")
	if again := d.draft(r, "1"); again != first {
		t.Fatal("the same files have another hash")
	}
	d.holds("the earlier version confirmed again", map[string]string{"place": first})
	// Built, the version replaced goes; the image of one that is not the kit now lets nothing go.
	stale := r.Now().Named(haskell).Kit
	stale.Image.Files = nil
	second = d.draft(r, "2")
	if r.Built(stale) {
		t.Error("the image of another version lets the others go")
	}
	d.holds("another version built", map[string]string{"place": second, "previous": first})
	// Nor does it while the earlier version is there to be put back.
	quiet(t)
	r.OnStep(func(string) error { return errors.New("refused") })
	if r.Built(r.Now().Named(haskell).Kit) {
		t.Error("the earlier version stays, and its image may go")
	}
	r.OnStep(nil)
	if !r.Built(r.Now().Named(haskell).Kit) || !r.Built(kits.Builtin[0]) {
		t.Error("the kit built, the images of its earlier versions stay")
	}
	d.holds("built", map[string]string{"place": second})
	if !r.Built(r.Now().Named(haskell).Kit) {
		t.Error("built again, the images of its earlier versions stay")
	}
}

// Files the learner never confirmed are never erased: a folder put there by hand is kept when what
// replaced it is built or put away, and the log says where; put back, it waits to be confirmed.
func TestFilesNeverConfirmedAreKept(t *testing.T) {
	said := quiet(t)
	d := newDesk(t)
	r := d.registry()
	byHand := version(d.shelf, "by hand")
	first := d.draft(r, "1")
	d.holds("over a folder never confirmed", map[string]string{"place": first, "previous": byHand})
	if previous, found := r.Previous(only(t, r)); !found || previous != (kits.Previous{Hash: byHand, Standing: kits.Unconfirmed}) {
		t.Errorf("the earlier version is %+v, %v", previous, found)
	}
	if named, err := r.PutBack(haskell, byHand, first); err != nil || named.Standing != kits.Unconfirmed || named.Kit.ID != "" {
		t.Errorf("put back, it is %s, %v", named.Standing, err)
	}
	d.holds("put back", map[string]string{"place": byHand})

	first = d.draft(r, "1")
	if !r.Built(r.Now().Named(haskell).Kit) {
		t.Error("built, the images of its earlier versions stay")
	}
	d.holds("built", map[string]string{"place": first, kept(byHand): byHand})
	if at := filepath.Join(d.dir, ".kept", "haskell", byHand[:12]); !strings.Contains(said.String(), at) {
		t.Errorf("the log does not say %s:\n%s", at, said)
	}

	// Edited by hand while an earlier version is kept: the edit is kept, by a draft and by a return alike.
	second := d.draft(r, "2")
	edited := version(d.shelf, "2, edited")
	third := d.draft(r, "3")
	d.holds("the edit replaced", map[string]string{"place": third, "previous": first, kept(byHand): byHand, kept(edited): edited})
	again := version(d.shelf, "2, edited")
	if named, err := r.PutBack(haskell, first, again); err != nil || named.Standing != kits.Ready {
		t.Errorf("put back over an edit, it is %s, %v", named.Standing, err)
	}
	// The same files are kept once.
	d.holds("put back over the edit", map[string]string{"place": first, kept(byHand): byHand, kept(edited): edited})
	if second == third {
		t.Fatal("the versions are one")
	}
}

// What changed since the learner was shown it, of the draft, of the kit it replaces or of the version
// to be put back, is refused, and so is what cannot be read; everything stays as it was.
func TestAReplacementRefused(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	first := d.draft(r, "1")
	draft := version(d.drafts(), "2")
	before := map[string]string{"place": first, "draft": draft}
	confirm := func(id, hash, replaces string, want error) {
		t.Helper()
		if _, err := r.ConfirmDraft(d.course, id, hash, replaces); !errors.Is(err, want) {
			t.Errorf("confirming %s, %.6s over %.6s: %v, want %v", id, hash, replaces, err, want)
		}
	}
	confirm(haskell, first[:12], first, kits.ErrAnotherHash)
	confirm(haskell, draft, "", kits.ErrAnotherHash)
	confirm(haskell, draft, draft, kits.ErrAnotherHash)
	for _, id := range []string{"own-none", "haskell", "own-", "own-../haskell", ""} {
		confirm(id, draft, "", kits.ErrNoDraft)
	}
	if _, err := kits.NewRegistry(nil, "").ConfirmDraft(d.course, haskell, draft, ""); !errors.Is(err, kits.ErrNoDraft) {
		t.Errorf("with no folder of kits: %v", err)
	}
	d.holds("refused", before)

	d.drafts().write("haskell/notes.md", "")
	broken, err := r.ReadDraft(d.course, haskell)
	if err != nil || broken.Err == nil {
		t.Fatalf("a draft no kit holds the files of reads: %v, %v", broken.Err, err)
	}
	confirm(haskell, broken.Hash, first, kits.ErrUnreadable)
	d.drafts().remove("haskell/notes.md")

	// Changed between the reading of the folder and its move.
	const edit = "# saved meanwhile\n"
	r.OnStep(func(what string) error {
		if strings.HasPrefix(what, "move haskell ") {
			d.write("haskell/teacher.yaml", d.read("haskell/teacher.yaml")+edit)
		}
		return nil
	})
	confirm(haskell, draft, first, kits.ErrAnotherHash)
	r.OnStep(nil)
	if !strings.HasSuffix(d.read("haskell/teacher.yaml"), edit) || standing(r, haskell) != kits.Unconfirmed {
		t.Error("the file saved meanwhile is lost")
	}
	version(d.shelf, "1")
	d.holds("the edit undone", before)

	// A folder whose files cannot be read is not replaced unseen.
	d.link("nowhere", "haskell/image/link")
	confirm(haskell, draft, "", kits.ErrUnreadable)
	d.remove("haskell/image/link")

	second := d.draft(r, "2")
	putBack := func(id, hash, replaces string, want error) {
		t.Helper()
		if _, err := r.PutBack(id, hash, replaces); !errors.Is(err, want) {
			t.Errorf("putting back %s, %.6s over %.6s: %v, want %v", id, hash, replaces, err, want)
		}
	}
	putBack(haskell, second, second, kits.ErrAnotherHash)
	putBack(haskell, first, first, kits.ErrAnotherHash)
	putBack(haskell, first, "", kits.ErrAnotherHash)
	putBack("own-none", first, "", kits.ErrNoPrevious)
	putBack("haskell", first, second, kits.ErrNoOwn)
	d.holds("refused to be put back", map[string]string{"place": second, "previous": first})
	// The earlier version changed by hand is another, which waits to be confirmed; removed, it is none.
	d.write(".previous/haskell/prompt.md", "Another.\n")
	putBack(haskell, first, second, kits.ErrAnotherHash)
	changed, _ := r.Previous(only(t, r))
	if kit, found := r.PreviousKit(only(t, r)); found || kit.ID != "" {
		t.Errorf("an earlier version never confirmed is to be used at once: %s", kit.ID)
	}
	if named, err := r.PutBack(haskell, changed.Hash, second); err != nil || named.Standing != kits.Unconfirmed {
		t.Errorf("changed by hand and put back, it is %s, %v", named.Standing, err)
	}
	third := d.draft(r, "3")
	d.remove(".previous")
	putBack(haskell, changed.Hash, third, kits.ErrNoPrevious)
	// A kit that is there and cannot be read as one gives way, by the hash of its files.
	fourth := d.draft(r, "4")
	d.write("haskell/kit.yaml", "id: [\n")
	broken = only(t, r)
	if broken.Err == nil || broken.Hash == "" {
		t.Fatalf("the kit broken by hand is %q, %v", broken.Hash, broken.Err)
	}
	if named, err := r.PutBack(haskell, third, broken.Hash); err != nil || named.Standing != kits.Ready {
		t.Errorf("put back over a kit that cannot be read, it is %s, %v", named.Standing, err)
	}
	if again := d.draft(r, "4"); again != fourth {
		t.Fatal("the same files have another hash")
	}
	// Marks that cannot be read refuse it, and stay as they are.
	quiet(t)
	marks, err := os.ReadFile(d.marksOf())
	if err != nil {
		t.Fatal(err)
	}
	unread := append(bytes.Clone(marks), '}')
	if err := os.WriteFile(d.marksOf(), unread, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.PutBack(haskell, third, fourth); err == nil {
		t.Error("put back with marks that cannot be read")
	}
	if now, err := os.ReadFile(d.marksOf()); err != nil || !bytes.Equal(now, unread) {
		t.Errorf("the marks that could not be read are now %s, %v", now, err)
	}
	if err := os.WriteFile(d.marksOf(), marks, 0o600); err != nil {
		t.Fatal(err)
	}
	// With the kit's folder gone the earlier version is still to be had.
	d.remove("haskell")
	if named, err := r.PutBack(haskell, third, ""); err != nil || named.Standing != kits.Ready {
		t.Errorf("put back into an empty place, it is %s, %v", named.Standing, err)
	}
}

// The files the learner was shown are given while the draft may be confirmed, and once it is, from the kit
// in its place; else the refusal is the confirmation's own, and nothing is changed by asking.
func TestTheFilesShown(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	first := d.draft(r, "1")
	second := version(d.drafts(), "2")
	before := map[string]string{"place": first, "draft": second}
	shown := func(id, hash, replaces string, want error) {
		t.Helper()
		own, err := r.Shown(d.course, id, hash, replaces)
		if !errors.Is(err, want) || (want == nil) != (own.Hash == hash && len(own.Files) > 0) {
			t.Errorf("of %s, %.6s over %.6s it gives %.6s with %d files, %v, want %v", id, hash, replaces, own.Hash, len(own.Files), err, want)
		}
		d.holds("asked", before)
	}
	shown(haskell, second, first, nil)
	shown(haskell, second, "", kits.ErrAnotherHash)
	shown(haskell, strings.Repeat("a", 64), first, kits.ErrAnotherHash)
	shown("own-none", second, "", kits.ErrNoDraft)
	shown("haskell", second, "", kits.ErrNoDraft)
	if _, err := kits.NewRegistry(nil, "").Shown(d.course, haskell, second, ""); !errors.Is(err, kits.ErrNoDraft) {
		t.Errorf("with no folder of kits: %v", err)
	}

	// The kit confirmed, whatever it replaced, and then changed by hand.
	d.draft(r, "2")
	before = map[string]string{"place": second, "previous": first}
	shown(haskell, second, first, nil)
	edited := version(d.shelf, "2, edited")
	before["place"] = edited
	shown(haskell, second, first, kits.ErrNoDraft)

	// A file in the place of the kit, and of the folder of the kits.
	version(d.drafts(), "3")
	third, err := r.ReadDraft(d.course, haskell)
	if err != nil {
		t.Fatal(err)
	}
	d.remove("haskell")
	d.write("haskell", "")
	if _, err := r.Shown(d.course, haskell, third.Hash, ""); !errors.Is(err, kits.ErrUnreadable) || !errors.Is(err, kits.ErrPlace) {
		t.Errorf("over a file: %v", err)
	}
	quiet(t)
	d.remove("")
	if err := os.WriteFile(d.dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Shown(d.course, haskell, third.Hash, ""); !errors.Is(err, kits.ErrUnreadable) {
		t.Errorf("with a folder of kits that cannot be read: %v", err)
	}
}

// A draft is read as strictly as a kit of the learner's folder, and through no link on the way to it.
func TestADraftIsReadStrictly(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	if _, err := r.ReadDraft(d.course, haskell); !errors.Is(err, kits.ErrNoDraft) {
		t.Errorf("with no folder of drafts: %v", err)
	}
	hash := version(d.drafts(), "1")
	draft, err := r.ReadDraft(d.course, haskell)
	if err != nil || draft.Err != nil || draft.ID != haskell || draft.Hash != hash || draft.Kit.ID != haskell || draft.Kit.Usable() || draft.Confirmed() {
		t.Errorf("the draft is %s of %q, %v, %v", draft.ID, draft.Hash, draft.Err, err)
	}
	linked := func(what string) {
		t.Helper()
		draft, err := r.ReadDraft(d.course, haskell)
		if err != nil || draft.Err == nil || !strings.Contains(draft.Err.Error(), "is a link") {
			t.Errorf("%s: %v, %v", what, draft.Err, err)
		}
		if _, err := r.ConfirmDraft(d.course, haskell, hash, ""); !errors.Is(err, kits.ErrUnreadable) {
			t.Errorf("%s is confirmed: %v", what, err)
		}
	}
	d.drafts().link("beads.txt", "haskell/image/link")
	linked("a link in the draft")
	real := filepath.Join(d.course, "real")
	d.drafts().remove("haskell/image/link")
	if err := os.Rename(filepath.Join(d.drafts().dir, "haskell"), real); err != nil {
		t.Fatal(err)
	}
	d.drafts().link("../real", "haskell")
	linked("a draft that is a link")
	d.drafts().remove("haskell")
	d.drafts().remove("")
	if err := os.MkdirAll(filepath.Join(d.course, "elsewhere"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(real, filepath.Join(d.course, "elsewhere", "haskell")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", d.drafts().dir); err != nil {
		t.Fatal(err)
	}
	linked("a folder of drafts that is a link")
}

// scene is a replacement to be stopped or refused at each of its steps.
type scene struct {
	name string
	// set puts everything in place, and gives the versions the learner confirmed or confirms by the
	// action, those that may not be lost, and the action, which may be asked for again.
	set func(d desk, r *kits.Registry) (confirmed, precious []string, act func(r *kits.Registry) error)
}

func scenes() []scene {
	confirm := func(d desk, hash string) func(r *kits.Registry) error {
		return func(r *kits.Registry) error {
			own, _ := r.Now().OwnKit(haskell)
			_, err := r.ConfirmDraft(d.course, haskell, hash, own.Hash)
			return err
		}
	}
	return []scene{
		{"the first version", func(d desk, _ *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			hash := version(d.drafts(), "1")
			return []string{hash}, []string{hash}, confirm(d, hash)
		}},
		{"a version confirmed", func(d desk, r *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			first, second := d.draft(r, "1"), version(d.drafts(), "2")
			return []string{first, second}, []string{first, second}, confirm(d, second)
		}},
		{"a folder never confirmed", func(d desk, _ *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			byHand, first := version(d.shelf, "by hand"), version(d.drafts(), "1")
			return []string{first}, []string{byHand, first}, confirm(d, first)
		}},
		{"a second replacement", func(d desk, r *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			first, second, third := d.draft(r, "1"), d.draft(r, "2"), version(d.drafts(), "3")
			return []string{first, second, third}, []string{first, third}, confirm(d, third)
		}},
		{"a second replacement, of an edit", func(d desk, r *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			first, second := d.draft(r, "1"), d.draft(r, "2")
			edited, third := version(d.shelf, "edited"), version(d.drafts(), "3")
			return []string{first, second, third}, []string{first, edited, third}, confirm(d, third)
		}},
		{"the earlier version again", func(d desk, r *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			first, second := d.draft(r, "1"), d.draft(r, "2")
			version(d.drafts(), "1")
			return []string{first, second}, []string{first}, confirm(d, first)
		}},
		{"put back", func(d desk, r *kits.Registry) ([]string, []string, func(*kits.Registry) error) {
			first, second := d.draft(r, "1"), d.draft(r, "2")
			return []string{first, second}, []string{first}, func(r *kits.Registry) error {
				own, _ := r.Now().OwnKit(haskell)
				if own.Hash == first {
					_, err := r.Confirm(haskell, first)
					return err
				}
				_, err := r.PutBack(haskell, first, own.Hash)
				return err
			}
		}},
	}
}

// Gradus stopped before any step of a replacement, and started again: no version is ready but one the
// learner confirmed, none that matters is lost, the kit is there if it was, and the action done again
// ends as one that was not stopped. A step the disk refuses leaves the same, with no start between.
func TestAReplacementCutShortAnywhere(t *testing.T) {
	quiet(t)
	type stopped struct{}
	for _, scene := range scenes() {
		for _, how := range []string{"stopped", "refused"} {
			t.Run(scene.name+", "+how, func(t *testing.T) {
				t.Parallel()
				whole := newDesk(t)
				r := whole.registry()
				_, _, act := scene.set(whole, r)
				if err := act(r); err != nil {
					t.Fatal(err)
				}
				want := whole.where()
				moves := 0
				for at := 0; ; at++ {
					d := newDesk(t)
					r := d.registry()
					confirmed, precious, act := scene.set(d, r)
					before, _ := r.Now().OwnKit(haskell)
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
						return act(r)
					}()
					if step == "" {
						if err != nil {
							t.Fatal(err)
						}
						break
					}
					if strings.HasPrefix(step, "move") {
						moves++
					}
					if how == "stopped" {
						r = d.registry()
						r.Recover()
					} else {
						r.OnStep(nil)
					}
					held := d.where()
					own, found := r.Now().OwnKit(haskell)
					if own.Confirmed() && !slices.Contains(confirmed, own.Hash) {
						t.Errorf("at %q: a version never confirmed is ready: %v", step, held)
					}
					if before.Hash != "" && !found {
						t.Errorf("at %q: the kit is gone: %v", step, held)
					}
					if how == "refused" && err != nil && own.Hash != before.Hash {
						t.Errorf("at %q: refused with %v, and the kit is another: %v", step, err, held)
					}
					for _, hash := range precious {
						there := false
						for _, each := range held {
							there = there || each == hash
						}
						if !there {
							t.Errorf("at %q: the version %.12s is lost: %v", step, hash, held)
						}
					}
					if how == "stopped" && (held["scrap"] != "" || held["replaced"] != "") {
						t.Errorf("at %q: started again, there is left %v", step, held)
					}
					if how == "stopped" || err != nil {
						if err := act(r); err != nil {
							t.Errorf("at %q: done again: %v", step, err)
						}
					}
					if standing(r, haskell) != kits.Ready {
						t.Errorf("at %q: done again, the kit is %q", step, standing(r, haskell))
					}
					// A step refused after the mark leaves what the next action on the kit settles.
					r.Recover()
					got := d.where()
					// Stopped after the mark, gradus knows no more that the learner had confirmed the
					// version replaced, and keeps what it would have erased.
					for at := range got {
						if _, wanted := want[at]; how == "stopped" && !wanted && strings.HasPrefix(at, "kept ") {
							delete(got, at)
						}
					}
					if fmt.Sprint(got) != fmt.Sprint(want) && (how == "stopped" || err != nil) {
						t.Errorf("at %q: done again, the folder holds\n%v, want\n%v", step, got, want)
					}
				}
				if moves < 2 {
					t.Errorf("the replacement was cut short at %d moves", moves)
				}
			})
		}
	}
}

// A kit the learner removed by hand is not brought back from its earlier version; a folder of courses
// with no kits is given none; and a start waits for no other gradus.
func TestARecoveryBringsNothingElse(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	first := d.draft(r, "1")
	d.draft(r, "2")
	d.remove("haskell")
	d.registry().Recover()
	d.holds("removed by hand", map[string]string{"previous": first})

	none := kits.OwnFolder(t.TempDir())
	kits.NewRegistry(nil, none).Recover()
	kits.NewRegistry(nil, "").Recover()
	if _, err := os.Lstat(none); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a folder of kits was made: %v", err)
	}
}

// kits/ may be a link, to a folder beside other courses too, or to the folder of courses itself.
func TestAReplacementThroughALink(t *testing.T) {
	d := newDesk(t)
	real := t.TempDir()
	d.remove("")
	if err := os.Symlink(real, d.dir); err != nil {
		t.Fatal(err)
	}
	r := d.registry()
	first := d.draft(r, "1")
	second := d.draft(r, "2")
	d.holds("through a link", map[string]string{"place": second, "previous": first})
	if _, err := os.Lstat(filepath.Join(real, "haskell")); err != nil {
		t.Error(err)
	}
	if info, err := os.Lstat(d.dir); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Error("the link was replaced")
	}
	// A link that leads nowhere is an error, and stays.
	d.remove("")
	if err := os.Symlink(filepath.Join(real, "none"), d.dir); err != nil {
		t.Fatal(err)
	}
	draft := version(d.drafts(), "3")
	if _, err := r.ConfirmDraft(d.course, haskell, draft, ""); err == nil || errors.Is(err, kits.ErrAnotherHash) {
		t.Errorf("through a link that leads nowhere the draft is confirmed: %v", err)
	}
	if _, err := r.PutBack(haskell, first, ""); !errors.Is(err, kits.ErrNoOwn) {
		t.Errorf("through a link that leads nowhere a version is put back: %v", err)
	}
	if read, err := r.ReadDraft(d.course, haskell); err != nil || read.Hash != draft {
		t.Errorf("refused, the draft is %q, %v", read.Hash, err)
	}
	d.remove("")
	if err := os.Symlink(".", d.dir); err != nil {
		t.Fatal(err)
	}
	d.registry().Recover()
}

// Two graduses replace and put back at once, while the kits are read: each action ends whole or is
// refused, and in the gradus that replaces, a kit is never seen gone or waiting.
func TestReplacementsAtOnce(t *testing.T) {
	quiet(t)
	d := newDesk(t)
	registries := []*kits.Registry{d.registry(), d.registry()}
	first := d.draft(registries[0], "1")
	done := make(chan struct{})
	var reading, acting sync.WaitGroup
	reading.Go(func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			if got := standing(registries[0], haskell); got != kits.Ready {
				t.Errorf("while it is replaced the kit is %q", got)
				return
			}
		}
	})
	second := version(d.drafts(), "2")
	for range 10 {
		acting.Go(func() {
			_, err := registries[0].ConfirmDraft(d.course, haskell, second, first)
			if err != nil && !errors.Is(err, kits.ErrAnotherHash) && !errors.Is(err, kits.ErrNoDraft) {
				t.Error(err)
			}
		})
		acting.Go(func() { registries[0].Built(kits.Kit{ID: haskell}) })
		acting.Go(func() { registries[1].Recover() })
	}
	acting.Wait()
	close(done)
	reading.Wait()
	d.holds("replaced at once", map[string]string{"place": second, "previous": first})
}
