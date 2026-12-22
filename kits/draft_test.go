package kits_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// writer are the drafts of the desk's course, over the kits of the binary, that of the tests and the
// learner's own of the desk.
func (d desk) writer() *kits.Drafts {
	return kits.NewDrafts(d.course, kits.NewRegistry(kittest.Kits(d.t), d.dir).Now())
}

func (d desk) change(change kits.Change) kits.Written {
	d.t.Helper()
	done, err := d.writer().Write(haskell, change)
	if err != nil {
		d.t.Fatal(err)
	}
	return done
}

func file(path, content string) kits.File { return kits.File{Path: path, Content: []byte(content)} }

func paths(files []kits.File) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}

func why(outcomes []kits.Outcome) []string {
	var out []string
	for _, o := range outcomes {
		said := o.Path
		if o.Refused != nil {
			said += ": " + o.Refused.Error()
		}
		out = append(out, said)
	}
	return out
}

// A draft begins as a copy of a kit of the list under an id of its own, without that kit's description
// of its environment, and is read with every fault at once: the example the binary does not hold.
func TestADraftBeginsAsACopy(t *testing.T) {
	d := newDesk(t)
	done := d.change(kits.Change{From: kittest.ID})
	if done.Began != kittest.ID || !slices.Equal(done.Left, []string{"image/README.md", "image/README.ru.md"}) {
		t.Errorf("it began as %q, without %v", done.Began, done.Left)
	}
	if got := paths(done.Draft.Files); !slices.Equal(got, []string{"example/sums.txt", "image/Dockerfile", "image/abacus.go", "image/beads.txt", "kit.svg", "kit.yaml", "prompt.md", "teacher.yaml"}) {
		t.Errorf("the draft holds %v", got)
	}
	if done.Draft.Err != nil || done.Draft.Kit.ID != haskell {
		t.Errorf("the draft is %q: %v", done.Draft.Kit.ID, done.Draft.Err)
	}
	if of, same := d.writer().Same(done.Draft); of != kittest.ID || slices.Contains(same, "kit.yaml") || len(same) != 7 {
		t.Errorf("the draft is as %s in %v", of, same)
	}
	// The description it left out may be removed in the same change: it is not there, as asked.
	if done := newDesk(t).change(kits.Change{From: kittest.ID, Remove: []string{"image/README.md", "kit.svg", "none"}}); !slices.Equal(why(done.Removed), []string{
		"image/README.md", "kit.svg", "none: the draft holds no such file",
	}) {
		t.Errorf("removed as the draft began: %v", why(done.Removed))
	}
	// Begun already: what from names is passed over.
	if done := d.change(kits.Change{From: "go"}); !done.Passed || done.Began != "" || len(done.Draft.Files) != 8 {
		t.Errorf("a from given again: %+v", done)
	}
	// Of a kit of the binary there is no example.
	course := newDesk(t)
	done, err := kits.NewDrafts(course.course, kits.NewRegistry(kits.Builtin, "").Now()).Write("own-mine", kits.Change{From: "go"})
	if err != nil || len(done.Draft.Faults) != 1 || done.Draft.Faults[0].Error() != "there is no folder example" {
		t.Errorf("a draft begun from a kit of the binary: %v, %v", err, done.Draft.Faults)
	}
}

func TestAChangeOfADraftGoesFileByFile(t *testing.T) {
	d := newDesk(t)
	d.change(kits.Change{From: kittest.ID})
	done := d.change(kits.Change{
		Remove: []string{"image/beads.txt", "none.txt"},
		// A folder of the name of a file taken away.
		Files: []kits.File{file("image/beads.txt/one", "1"), file("Dockerfile", ""), file("image/../kit.yaml", ""), file("/etc/passwd", ""),
			file("src/a", ""), file("image/a.swp", ""), file("image/Dockerfile/x", ""), file("image/a\u202eb", ""), file(`image\x`, ""),
			file("prompt.md", strings.Repeat("x", 64<<10+1)), file("image/"+strings.Repeat("n", 256), ""), file("image/big", strings.Repeat("x", 256<<10+1))},
		Edits: []kits.Edit{{Path: "prompt.md", Old: "nowhere", New: ""}, {Path: "example/sums.txt", Old: "", New: "x"}, {Path: "gone", Old: "a", New: "b"},
			{Path: "kit.yaml", Old: "name: Abacus", New: "name: Haskell"}, {Path: "kit.yaml", Old: "name: Haskell", New: "name: Haskell 98"}},
	})
	if got := why(done.Removed); !slices.Equal(got, []string{"image/beads.txt", "none.txt: the draft holds no such file"}) {
		t.Errorf("removed %q", got)
	}
	const outside = "it is no path of a file in the kit's folder, with slashes, counted from it"
	want := []string{
		"image/beads.txt/one",
		"Dockerfile: the top of a kit's folder holds kit.yaml, kit.svg, prompt.md, teacher.yaml, image/ and example/ alone",
		"image/../kit.yaml: " + outside, "/etc/passwd: " + outside,
		"src/a: the folder src is not one a kit holds",
		"image/a.swp: it is the name of a file an editor or a system leaves behind it, which gradus passes over",
		"image/Dockerfile/x: image/Dockerfile is a file of the draft, not a folder",
		"image/a\u202eb: the path is not UTF-8, or holds a character that is not seen",
		`image\x: ` + outside,
		"prompt.md: it is 65537 bytes, more than 64 KB",
		"image/" + strings.Repeat("n", 256) + ": a name in it is longer than 255 bytes",
		"image/big: it is 262145 bytes, more than 256 KB",
	}
	if got := why(done.Wrote); !slices.Equal(got, want) {
		t.Errorf("wrote %q", got)
	}
	const times = ": the file holds the old text %d times, and an edit is of a text it holds once"
	if got := why(done.Edited); len(got) != 5 || got[0] != "prompt.md"+fmt.Sprintf(times, 0) || !strings.HasPrefix(got[1], "example/sums.txt: the file holds the old text ") ||
		got[2] != "gone: the draft holds no such file" || got[3] != "kit.yaml" || got[4] != "kit.yaml" {
		t.Errorf("edited %q", got)
	}
	if got := d.drafts().read("haskell/kit.yaml"); !strings.Contains(got, "\nid: haskell\nname: Haskell 98\n") {
		t.Errorf("kit.yaml is %q", got)
	}
	if done.Draft.Err != nil || !slices.Contains(paths(done.Draft.Files), "image/beads.txt/one") {
		t.Errorf("the draft holds %v: %v", paths(done.Draft.Files), done.Draft.Err)
	}
	// And a file of the name of a folder whose files went.
	done = d.change(kits.Change{Remove: []string{"image/beads.txt/one"}, Files: []kits.File{file("image/beads.txt", "beads")}})
	if d.drafts().read("haskell/image/beads.txt") != "beads" || done.Wrote[0].Refused != nil {
		t.Errorf("wrote %q", why(done.Wrote))
	}
	// Nothing of the writing is left beside the draft.
	if entries, err := os.ReadDir(d.drafts().dir); err != nil || len(entries) != 1 {
		t.Errorf("the folder of the drafts holds %v, %v", entries, err)
	}
}

// Past the bounds of a kit's folder nothing of a change is written, not even the copy a draft begins as.
func TestAChangePastTheBoundsWritesNothing(t *testing.T) {
	d := newDesk(t)
	var many, large, deep []kits.File
	for i := range 201 {
		many = append(many, file(fmt.Sprintf("image/f%d", i), ""))
	}
	for i := range 5 {
		large = append(large, file(fmt.Sprintf("image/l%d", i), strings.Repeat("x", 250<<10)))
	}
	for i := range 150 {
		deep = append(deep, file(fmt.Sprintf("image/a%d/b/f", i), ""))
	}
	for _, c := range []struct {
		files []kits.File
		want  string
	}{{many, "209 files, more than 200"}, {large, "more than 1024 KB"}, {deep, "302 folders, more than 200"}} {
		_, err := d.writer().Write(haskell, kits.Change{From: kittest.ID, Files: c.files})
		if !errors.Is(err, kits.ErrTooMuch) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("the change gave %v, want %q", err, c.want)
		}
		if _, err := d.writer().Draft(haskell); !errors.Is(err, kits.ErrNoDraft) {
			t.Errorf("a draft is there: %v", err)
		}
	}
	d.change(kits.Change{From: kittest.ID})
	before := d.drafts().read("haskell/prompt.md")
	if _, err := d.writer().Write(haskell, kits.Change{Files: append(many, file("prompt.md", "another"))}); !errors.Is(err, kits.ErrTooMuch) {
		t.Errorf("the change gave %v", err)
	}
	if d.drafts().read("haskell/prompt.md") != before {
		t.Error("a file of a change refused is written")
	}
}

// A draft with every file removed is none: the next write begins it again, from another kit too. So is a
// folder that holds no file, as a system or an editor may leave it.
func TestADraftIsBegunAgain(t *testing.T) {
	d := newDesk(t)
	begun := d.change(kits.Change{From: kittest.ID})
	done := d.change(kits.Change{Remove: paths(begun.Draft.Files)})
	if len(done.Draft.Files) != 0 || len(d.writer().All()) != 0 {
		t.Errorf("with every file removed: %+v, and the drafts are %v", done, d.writer().All())
	}
	if _, err := os.Lstat(filepath.Join(d.drafts().dir, "haskell")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("its folder: %v", err)
	}
	if _, err := d.writer().Draft(haskell); !errors.Is(err, kits.ErrNoDraft) {
		t.Errorf("the draft: %v", err)
	}
	for _, folder := range []string{"image", "example"} {
		if err := os.MkdirAll(filepath.Join(d.drafts().dir, "haskell", folder), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(d.drafts().dir, "haskell", ".DS_Store"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if done := d.change(kits.Change{From: "go"}); done.Began != "go" || done.Passed || len(done.Draft.Files) < 5 {
		t.Errorf("begun again: %+v", done)
	}
}

// A draft begins whole or not at all: one whose copy cannot be written is none, and the next write
// begins it.
func TestADraftCutShortIsNone(t *testing.T) {
	d := newDesk(t)
	scrap := filepath.Join(d.drafts().dir, ".scrap")
	if err := os.MkdirAll(d.drafts().dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// What a gradus killed in the middle of the copy leaves.
	if err := os.MkdirAll(filepath.Join(scrap, "x", "example"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scrap, "x", "example", "sums.txt"), []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if all := d.writer().All(); len(all) != 0 {
		t.Errorf("the drafts are %v", all)
	}
	if done := d.change(kits.Change{From: kittest.ID}); done.Began != kittest.ID || len(done.Draft.Files) != 8 || done.Draft.Err != nil {
		t.Errorf("begun after it: %+v", done)
	}
	if _, err := os.Lstat(scrap); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("what it left: %v", err)
	}
}

// A draft of a kit the learner confirmed begins as that kit; of one they did not, not at all, since
// neither its files nor an empty folder in its place would be what the tutor takes it for, but from
// another kit it may; and none begins from a kit not confirmed.
func TestADraftOfTheLearnersOwnKit(t *testing.T) {
	d := newDesk(t)
	version(d.shelf, "one")
	if _, err := d.writer().Write(haskell, kits.Change{Files: []kits.File{file("prompt.md", "Mine.")}}); err == nil || !strings.Contains(err.Error(), "own-haskell is the learner's own kit, not confirmed as it is now") {
		t.Errorf("a draft of a kit not confirmed: %v", err)
	}
	if _, err := d.writer().Draft(haskell); !errors.Is(err, kits.ErrNoDraft) {
		t.Errorf("the draft refused: %v", err)
	}
	if done := d.change(kits.Change{From: kittest.ID}); done.Began != kittest.ID {
		t.Errorf("from another kit beside one not confirmed: %+v", done)
	}
	if _, err := d.writer().Write("own-other", kits.Change{From: haskell}); err == nil || !strings.Contains(err.Error(), "not confirmed as it is now") {
		t.Errorf("a draft from a kit not confirmed: %v", err)
	}
	if _, err := d.writer().Write("own-other", kits.Change{From: "nothing"}); err == nil || !strings.Contains(err.Error(), "there is no such kit") {
		t.Errorf("a draft from no kit: %v", err)
	}
	if err := os.RemoveAll(d.drafts().dir); err != nil {
		t.Fatal(err)
	}
	r := kits.NewRegistry(kittest.Kits(t), d.dir)
	own, _ := r.Now().OwnKit(haskell)
	if _, err := r.Confirm(own.ID, own.Hash); err != nil {
		t.Fatal(err)
	}
	done := d.change(kits.Change{Edits: []kits.Edit{{Path: "teacher.yaml", Old: "# one", New: "# two"}}})
	if done.Began != haskell || len(done.Left) != 0 || !strings.Contains(d.drafts().read("haskell/teacher.yaml"), "# two") || !strings.Contains(d.read("haskell/teacher.yaml"), "# one") {
		t.Errorf("the draft of a kit confirmed: %+v", done)
	}
	if of, same := d.writer().Same(done.Draft); of != haskell || slices.Contains(same, "teacher.yaml") {
		t.Errorf("the draft is as %s in %v", of, same)
	}
	// Another kit may begin from it, named with own- or without.
	if done, err := d.writer().Write("own-other", kits.Change{From: "haskell"}); err != nil || done.Began != haskell || !strings.Contains(d.drafts().read("other/kit.yaml"), "\nid: other\n") {
		t.Errorf("a draft from the learner's kit: %v, %+v", err, done)
	}
	var ids []string
	for _, draft := range d.writer().All() {
		ids = append(ids, draft.ID)
	}
	if !slices.Equal(ids, []string{haskell, "own-other"}) {
		t.Errorf("the drafts are %v", ids)
	}
}

// Nothing is written through a link, in the draft or in the place of a folder on the way to it.
func TestADraftIsWrittenThroughNoLink(t *testing.T) {
	d := newDesk(t)
	outside := t.TempDir()
	link := func(to, at string) {
		t.Helper()
		if err := os.Symlink(to, at); err != nil {
			t.Fatal(err)
		}
	}
	empty := func(what string) {
		t.Helper()
		if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
			t.Errorf("%s: %v was written outside, %v", what, entries, err)
		}
	}
	change := kits.Change{From: kittest.ID}
	link(outside, d.drafts().dir)
	if _, err := d.writer().Write(haskell, change); err == nil {
		t.Error("written with the folder of the drafts a link")
	}
	empty("the folder of the drafts")
	if err := os.Remove(d.drafts().dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(d.drafts().dir, 0o700); err != nil {
		t.Fatal(err)
	}
	link(outside, filepath.Join(d.drafts().dir, "haskell"))
	if _, err := d.writer().Write(haskell, change); err == nil || !strings.Contains(err.Error(), "is a link") {
		t.Errorf("written with the draft a link: %v", err)
	}
	empty("the draft")
	if err := os.Remove(filepath.Join(d.drafts().dir, "haskell")); err != nil {
		t.Fatal(err)
	}
	d.change(change)
	link(outside, filepath.Join(d.drafts().dir, "haskell", "image", "more"))
	if _, err := d.writer().Write(haskell, kits.Change{Files: []kits.File{file("image/more/x", "x")}}); err == nil || !strings.Contains(err.Error(), "image/more is a link") {
		t.Errorf("written with a folder of it a link: %v", err)
	}
	empty("a folder of the draft")
}

func TestTheIDOfADraft(t *testing.T) {
	d := newDesk(t)
	for name, want := range map[string]string{
		"haskell": haskell, haskell: haskell, "go": "", kittest.ID: "", "own-go": "own-go", "Haskell": "", "own-": "", "": "", "../x": "", "own-../x": "",
		strings.Repeat("a", 61): "",
	} {
		if id, ok := d.writer().ID(name); id != want || ok != (want != "") {
			t.Errorf("%q is %q, %v", name, id, ok)
		}
	}
	if _, err := d.writer().Write("go", kits.Change{From: "go"}); !errors.Is(err, kits.ErrNoDraft) {
		t.Errorf("a draft by the id of a kit of the binary: %v", err)
	}
}

// The card of a draft names what it replaces, whatever lies in the learner's folder: a version they
// confirmed or not, by the files that differ; and there is no card where a confirmation would be
// refused, or would change nothing.
func TestTheCardOfADraft(t *testing.T) {
	d := newDesk(t)
	hash := version(d.drafts(), "two")
	card := func(want error) *kits.Card {
		t.Helper()
		draft, err := d.writer().Draft(haskell)
		if err != nil {
			t.Fatal(err)
		}
		card, err := d.writer().Card(draft)
		if !errors.Is(err, want) || (err == nil) != (card.Hash != "") {
			t.Fatalf("the card: %+v, %v; want %v", card, err, want)
		}
		return &card
	}
	if got := card(nil); got.Hash != hash || got.ID != haskell || got.Replaces != nil {
		t.Errorf("with no kit in its place the card is %+v", got)
	}
	was := version(d.shelf, "one")
	d.write("haskell/image/old.txt", "x")
	d.drafts().write("haskell/image/new.txt", "x")
	differs := func(confirmed bool) {
		t.Helper()
		own, _ := d.registry().Now().OwnKit(haskell)
		got := card(nil).Replaces
		if got == nil || got.Hash != own.Hash || got.Hash == was || got.WasConfirmed != confirmed || !slices.Equal(got.Added, []string{"image/new.txt"}) ||
			!slices.Equal(got.Changed, []string{"teacher.yaml"}) || !slices.Equal(got.Removed, []string{"image/old.txt"}) {
			t.Errorf("confirmed %v, the card says it replaces %+v", confirmed, got)
		}
	}
	differs(false)
	confirmed(t, d.registry(), haskell)
	differs(true)

	// The very files of the kit: not confirmed, they are shown to be; confirmed, there is nothing to.
	d.remove("haskell")
	version(d.shelf, "two")
	d.write("haskell/image/new.txt", "x")
	if got := card(nil); got.Replaces != nil {
		t.Errorf("of the same files the card says it replaces %+v", got.Replaces)
	}
	confirmed(t, d.registry(), haskell)
	card(kits.ErrSame)

	// A folder whose files cannot all be read is not replaced; one that is no kit is.
	d.write("haskell/prompt.md", " ")
	if got := card(nil).Replaces; got == nil || got.WasConfirmed || !slices.Equal(got.Changed, []string{"prompt.md"}) {
		t.Errorf("over a kit with a fault the card says it replaces %+v", got)
	}
	d.link("prompt.md", "haskell/image/link")
	card(kits.ErrPlace)
	// A file in its place is no kit, and is not replaced either: the confirmation refuses it alike.
	d.remove("haskell")
	d.write("haskell", "x")
	if own := d.registry().Now().Own; len(own) != 0 {
		t.Errorf("a file is the kit %+v", own)
	}
	card(kits.ErrPlace)
	draft, _ := d.writer().Draft(haskell)
	if _, err := d.registry().ConfirmDraft(d.course, haskell, draft.Hash, ""); !errors.Is(err, kits.ErrUnreadable) || d.read("haskell") != "x" {
		t.Errorf("a draft confirmed over a file: %v", err)
	}
	d.drafts().write("haskell/prompt.md", " ")
	card(kits.ErrUnreadable)
}
