package kits_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// marksOf is the file of the marks beside the folder of the kits.
func (s shelf) marksOf() string { return filepath.Join(filepath.Dir(s.dir), kits.MarksFile) }

// confirmed confirms the kit as it is, which has to be the only one or be found by its id.
func confirmed(t *testing.T, r *kits.Registry, id string) kits.Kit {
	t.Helper()
	own, found := r.Now().OwnKit(id)
	if !found {
		t.Fatalf("there is no kit %s", id)
	}
	kit, err := r.Confirm(id, own.Hash)
	if err != nil {
		t.Fatal(err)
	}
	return kit
}

func standing(r *kits.Registry, id string) kits.Standing { return r.Now().Named(id).Standing }

// A kit of the learner's own is one a course may take from its confirmation until any of its files
// changes, appears or goes, the list of the commands alone too; and again once they are those the
// learner confirmed.
func TestAKitIsConfirmedByItsVeryFiles(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	const id = "own-haskell"
	if got := standing(r, id); got != kits.Unconfirmed {
		t.Fatalf("before it is confirmed the kit is %q", got)
	}
	first := confirmed(t, r, id)
	if first.ID != id || first.Confirmed != only(t, r).Hash || !first.Usable() {
		t.Fatalf("the kit confirmed is %s of %q", first.ID, first.Confirmed)
	}
	now := r.Now()
	kit, found := kits.Find(now.Kits, id)
	if !found || !kit.Is(first) || now.Named(id).Standing != kits.Ready || !now.Named(id).Kit.Is(first) ||
		len(now.Kits) != len(kits.Builtin)+1 || !slices.IsSorted(kits.IDs(now.Kits)) {
		t.Fatalf("confirmed, a course may take %v", kits.IDs(now.Kits))
	}
	// Another gradus over the same folder reads the mark.
	if got := standing(kits.NewRegistry(kits.Builtin, s.dir), id); got != kits.Ready {
		t.Errorf("another registry says %q", got)
	}

	var paths []string
	for _, file := range now.Own[0].Files {
		paths = append(paths, file.Path)
	}
	refused := func(what string) {
		t.Helper()
		if got := r.Now().Named(id); got.Standing != kits.Unconfirmed || got.Kit.ID != "" {
			t.Errorf("%s, the kit is %q", what, got.Standing)
		}
		if _, found := kits.Find(r.Now().Kits, id); found {
			t.Errorf("%s, a course may take the kit", what)
		}
	}
	ready := func(what string) {
		t.Helper()
		if got := standing(r, id); got != kits.Ready {
			t.Errorf("%s, the kit is %q", what, got)
		}
	}
	for _, path := range paths {
		was := s.read("haskell/" + path)
		s.write("haskell/"+path, was+"\n")
		refused(path + " changed")
		s.write("haskell/"+path, was)
		ready(path + " put back")
	}
	s.write("haskell/image/more", "x")
	refused("a file added")
	s.remove("haskell/image/more")
	ready("the file removed")
	beads := s.read("haskell/image/beads.txt")
	s.remove("haskell/image/beads.txt")
	refused("a file removed")
	s.write("haskell/image/beads.txt", beads)

	// A folder removed is a kit that is gone, and one put back as it was is confirmed.
	s.remove("haskell")
	if got := standing(r, id); got != kits.Gone {
		t.Errorf("removed, the kit is %q", got)
	}
	s.put("haskell")
	ready("the folder put back")

	// The kit taken before is as it was, whatever the folder has become.
	prompt := kit.Prompt
	s.write("haskell/prompt.md", "Another.\n")
	if r.Now(); kit.Prompt != prompt || first.Prompt != prompt {
		t.Error("a kit taken before the change has changed with it")
	}
}

// The kits given to the interface to be confirmed are none that may be run, one confirmed among them:
// a course takes its kit from Kits or Named alone.
func TestTheKitsToConfirmMayNotBeRun(t *testing.T) {
	s := newShelf(t)
	s.put("alpha")
	s.put("beta")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	confirmed(t, r, "own-alpha")
	for _, own := range r.Now().Own {
		if own.Kit.Confirmed != "" || own.Kit.Usable() || own.Confirmed() != (own.ID == "own-alpha") {
			t.Errorf("%s may be run: %q, %v", own.ID, own.Kit.Confirmed, own.Confirmed())
		}
	}
	for _, kit := range r.Now().Kits {
		if !kit.Usable() || kit.Own() != (kit.Confirmed != "") {
			t.Errorf("%s may not be run, or is confirmed: %q", kit.ID, kit.Confirmed)
		}
	}
}

// Only what the learner was shown is confirmed: another hash, a kit that cannot be read, one that is
// not there and one of the binary are refused, and no mark is written.
func TestWhatIsNotConfirmed(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	shown := only(t, r).Hash
	s.write("haskell/teacher.yaml", s.read("haskell/teacher.yaml")+"# more\n")
	if _, err := r.Confirm("own-haskell", shown); !errors.Is(err, kits.ErrAnotherHash) {
		t.Errorf("files changed since they were shown: %v", err)
	}
	for _, id := range []string{"own-none", "haskell", kits.Builtin[0].ID, "", "own-"} {
		if _, err := r.Confirm(id, shown); !errors.Is(err, kits.ErrNoOwn) {
			t.Errorf("%q: %v", id, err)
		}
	}
	if _, err := kits.NewRegistry(kits.Builtin, "").Confirm("own-haskell", shown); !errors.Is(err, kits.ErrNoOwn) {
		t.Errorf("with no folder of kits: %v", err)
	}
	// Nor does a kit confirm itself: the file of the marks in its folder is none a kit holds.
	s.write("haskell/"+kits.MarksFile, `{"kits":{}}`)
	broken := only(t, r)
	if broken.Err == nil || broken.Hash == "" {
		t.Fatalf("a kit with a file of marks reads: %v", broken.Err)
	}
	if _, err := r.Confirm("own-haskell", broken.Hash); !errors.Is(err, kits.ErrUnreadable) {
		t.Errorf("a kit that cannot be read: %v", err)
	}
	if got := r.Now().Named("own-haskell"); got.Standing != kits.Unreadable {
		t.Errorf("it is %q", got.Standing)
	}
	if _, err := os.Lstat(s.marksOf()); !os.IsNotExist(err) {
		t.Errorf("a mark was written: %v", err)
	}
	// A mark of such files confirms nothing either.
	mark(t, s, "own-haskell", broken.Hash)
	if got := standing(r, "own-haskell"); got != kits.Unreadable {
		t.Errorf("with a mark it is %q", got)
	}
}

// mark writes the file of the marks by hand, with one mark.
func mark(t *testing.T, s shelf, id, hash string) {
	t.Helper()
	content := fmt.Sprintf(`{"kits": {%q: {"hash": %q, "confirmedAt": "2026-12-22T10:00:00Z", "files": {}}}}`, id, hash)
	if err := os.WriteFile(s.marksOf(), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A file of the marks gradus cannot read confirms no kit, is said in the log once, takes nothing from
// the kits of the binary, and is written anew by the next confirmation.
func TestMarksThatCannotBeReadConfirmNothing(t *testing.T) {
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	hash := confirmed(t, r, "own-haskell").Confirmed
	good, err := os.ReadFile(s.marksOf())
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{
		"", "{", string(good) + "{}", `{"kits": {}, "more": 1}`, `{"kits": []}`,
		strings.Replace(string(good), `"confirmedAt"`, `"when"`, 1),
		strings.Replace(string(good), hash, hash[1:], 1),
		strings.Replace(string(good), "own-haskell", "haskell", 1),
		strings.Replace(string(good), `"confirmedAt"`, `"previous": {"hash": "none"}, "confirmedAt"`, 1),
		strings.Replace(string(good), `"confirmedAt"`, `"previous": {"hash": "`+hash+`", "previous": {"hash": "`+hash+`"}}, "confirmedAt"`, 1),
	} {
		said.Reset()
		if err := os.WriteFile(s.marksOf(), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			now := r.Now()
			if now.MarksFault == nil || now.Named("own-haskell").Standing != kits.Unconfirmed || len(now.Kits) != len(kits.Builtin) || now.Fault != nil {
				t.Errorf("%q: %v, the kit is %q", content, now.MarksFault, now.Named("own-haskell").Standing)
			}
		}
		if n := strings.Count(said.String(), "none of the kits is confirmed"); n != 1 {
			t.Errorf("%q: the log says it %d times:\n%s", content, n, said.String())
		}
		confirmed(t, r, "own-haskell")
		if now := r.Now(); now.MarksFault != nil || now.Named("own-haskell").Standing != kits.Ready {
			t.Errorf("%q: confirmed anew, the kit is %q, %v", content, now.Named("own-haskell").Standing, now.MarksFault)
		}
	}
}

// A confirmation that cannot be written is an error, and confirms nothing.
func TestAConfirmationThatCannotBeWritten(t *testing.T) {
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(os.Stderr)
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	// A folder in the file's place is not replaced by a file.
	if err := os.MkdirAll(filepath.Join(s.marksOf(), "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := r.Confirm("own-haskell", only(t, r).Hash)
	if err == nil || errors.Is(err, kits.ErrAnotherHash) || errors.Is(err, kits.ErrNoOwn) || errors.Is(err, kits.ErrUnreadable) {
		t.Errorf("the confirmation gives %v", err)
	}
	if got := standing(r, "own-haskell"); got != kits.Unconfirmed {
		t.Errorf("the kit is %q", got)
	}
	left, err := os.ReadDir(filepath.Dir(s.dir))
	if err != nil || len(left) != 2 {
		t.Errorf("beside the kits there are %v, %v", left, err)
	}
}

// Two graduses, and two pages of one, confirm at once: no mark is lost. The reader meanwhile finds
// whole marks alone.
func TestConfirmationsAtOnceKeepEachOther(t *testing.T) {
	s := newShelf(t)
	const each = 6
	registries := []*kits.Registry{kits.NewRegistry(kits.Builtin, s.dir), kits.NewRegistry(kits.Builtin, s.dir)}
	hash := map[string]string{}
	for i := range len(registries) * each {
		s.put(fmt.Sprintf("kit-%d", i))
	}
	for _, own := range registries[0].Now().Own {
		hash[own.ID] = own.Hash
	}
	var confirming sync.WaitGroup
	for i, r := range registries {
		for n := range each {
			confirming.Go(func() {
				id := fmt.Sprintf("own-kit-%d", i*each+n)
				if _, err := r.Confirm(id, hash[id]); err != nil {
					t.Errorf("%s: %v", id, err)
				}
				if fault := r.Now().MarksFault; fault != nil {
					t.Error(fault)
				}
			})
		}
	}
	confirming.Wait()
	for id := range hash {
		if got := standing(registries[0], id); got != kits.Ready {
			t.Errorf("%s is %q", id, got)
		}
	}
}

// The mark is what the next confirmation is compared with: the hash, when, and the sha256 of each file.
// The same files confirmed again leave it as it is.
func TestTheMarkOfAConfirmation(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	began := time.Now().Add(-time.Second)
	confirmed(t, r, "own-haskell")
	content, err := os.ReadFile(s.marksOf())
	if err != nil {
		t.Fatal(err)
	}
	var marks struct {
		Kits map[string]struct {
			Hash        string
			ConfirmedAt time.Time
			Files       map[string]string
		}
	}
	if err := json.Unmarshal(content, &marks); err != nil {
		t.Fatal(err)
	}
	own, mark := only(t, r), marks.Kits["own-haskell"]
	if len(marks.Kits) != 1 || mark.Hash != own.Hash || mark.ConfirmedAt.Before(began) || len(mark.Files) != len(own.Files) {
		t.Errorf("the marks are %s", content)
	}
	for _, file := range own.Card().Files {
		if mark.Files[file.Path] != file.Hash || len(file.Hash) != 64 {
			t.Errorf("%s is marked %q, want %q", file.Path, mark.Files[file.Path], file.Hash)
		}
	}
	confirmed(t, r, "own-haskell")
	if again, err := os.ReadFile(s.marksOf()); err != nil || !bytes.Equal(again, content) {
		t.Errorf("confirmed again, the marks are %s, %v", again, err)
	}
}

// Why the course has no kit names the kit by its id alone: nothing its files say, nor why they cannot
// be read, which may quote them.
func TestWhyAKitIsNotUsedHoldsNoWordOfItsFiles(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	s.edit("haskell/kit.yaml", "name: ", "name: Zebra")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	said := func(id string, want string) {
		t.Helper()
		if got := r.Now().Named(id).Why(); got != want {
			t.Errorf("of %q it is said %q, want %q", id, got, want)
		}
	}
	const own = `the goal confirmed last names the learner's own kit "own-haskell", `
	said("own-haskell", own+"whose files, as they are now, the learner has not confirmed")
	confirmed(t, r, "own-haskell")
	said("own-haskell", "")
	s.write("haskell/Zebra.md", "Zebra")
	if err := only(t, r).Err; err == nil || !strings.Contains(err.Error(), "Zebra") {
		t.Fatalf("the reason quotes no word of the kit: %v", err)
	}
	said("own-haskell", own+"which gradus cannot read")
	s.remove("haskell")
	said("own-haskell", own+"whose folder is no longer there")
	said("own-none", `the goal confirmed last names the learner's own kit "own-none", whose folder is no longer there`)
	said("none", `the goal confirmed last names the kit "none", which this gradus does not have`)
	said("", "the goal confirmed last names no kit: it was confirmed before a course had one")
	said(kits.Builtin[0].ID, "")

	// A folder of kits that cannot be read does not say that the kit is gone.
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(os.Stderr)
	s.remove("")
	if err := os.WriteFile(s.dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	said("own-haskell", own+"which gradus cannot read")
}
