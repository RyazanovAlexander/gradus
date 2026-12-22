package kits_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/kits"
)

// The card of a kit is what the learner decides by: what the model will run, from where the build
// downloads, what widens the boundary, and every file, the Dockerfile first.
func TestTheCardOfAKit(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	s.write("haskell/image/picture.bin", "\x00\xff")
	s.write("haskell/image/bidi.txt", "a\u202eb")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	own := only(t, r)
	card := own.Card()
	if card.ID != "own-haskell" || card.Hash != own.Hash || card.Name != "Abacus" || card.Purpose != own.Kit.Purpose ||
		!strings.Contains(card.Picture, "<svg") || card.LimitSeconds != own.Kit.Commands.LimitSeconds() ||
		len(card.Commands) != len(own.Kit.Commands.Commands) || card.Replaces != nil {
		t.Errorf("the card is %+v", card)
	}
	var paths []string
	for _, file := range card.Files {
		paths = append(paths, file.Path)
		wantText, wantUnseen := file.Path != "image/picture.bin", file.Path == "image/bidi.txt"
		if file.Text != wantText || file.Unseen != wantUnseen || file.Size == 0 {
			t.Errorf("the card lists %+v", file)
		}
	}
	if len(paths) != len(own.Files) || paths[0] != "image/Dockerfile" || !slices.IsSorted(paths[1:]) {
		t.Errorf("the files of the card are %v", paths)
	}
	texts := own.Texts()
	if _, found := texts["image/picture.bin"]; found || len(texts) != len(own.Files)-1 || texts["image/Dockerfile"] != s.read("haskell/image/Dockerfile") {
		t.Errorf("the contents given are %d", len(texts))
	}
	s.write("haskell/notes.md", "x")
	if broken := only(t, r); broken.Card().ID != "" {
		t.Errorf("a kit that cannot be read has a card: %+v", broken.Card())
	}
}

// A kit that says nothing of its downloads is told apart from one that says there are none.
func TestTheCardTellsAKitThatDoesNotSayItsHosts(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	before, rest, _ := strings.Cut(s.read("haskell/kit.yaml"), "hosts:\n")
	_, after, found := strings.Cut(rest, ".com]\n")
	if !found {
		t.Fatal("the kit's description has no hosts where the test looks")
	}
	for hosts, want := range map[string]string{"": `"hosts":null`, "hosts: []\n": `"hosts":[]`} {
		s.write("haskell/kit.yaml", before+hosts+after)
		own := only(t, r)
		if own.Err != nil {
			t.Fatal(own.Err)
		}
		if raw, err := json.Marshal(own.Card()); err != nil || !strings.Contains(string(raw), want) {
			t.Errorf("with %q the card is %s, %v", hosts, raw, err)
		}
	}
}

// The card of a version that replaces one confirmed says which files differ from it; that of the
// version confirmed says nothing.
func TestTheCardSaysWhatAVersionReplaces(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	was := confirmed(t, r, "own-haskell")
	if card := only(t, r).Card(); card.Replaces != nil {
		t.Errorf("the version confirmed replaces %+v", card.Replaces)
	}
	s.write("haskell/image/more.txt", "x")
	s.write("haskell/teacher.yaml", s.read("haskell/teacher.yaml")+"# more\n")
	s.remove("haskell/image/beads.txt")
	got := only(t, r).Card().Replaces
	if got == nil || !got.WasConfirmed || got.Hash != was.Confirmed || !slices.Equal(got.Added, []string{"image/more.txt"}) ||
		!slices.Equal(got.Changed, []string{"teacher.yaml"}) || !slices.Equal(got.Removed, []string{"image/beads.txt"}) {
		t.Errorf("the card says it replaces %+v", got)
	}
}

// The characters that hide what a text holds, or show it in another order, are marked; the ends of
// lines, the tab and the mark of the byte order are not.
func TestTheCharactersThatAreNotSeen(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	for text, want := range map[string]bool{
		"plain\ttext\nи ещё\n": false, "a\r\nb\r\n": false, "\ufeffabc": false, "": false,
		"a\rb": true, "a\x1b[2Kb": true, "a\u200bb": true, "a\u202eb": true, "a\u2028b": true, "a\ufeffb": true, "a\u0085b": true,
		"a\ufe00b": true, "a\U000e0100b": true, "a\u3164b": true, "a\u115fb": true, "a\u034fb": true,
	} {
		s.write("haskell/image/text", text)
		card := only(t, r).Card()
		at := slices.IndexFunc(card.Files, func(file kits.CardFile) bool { return file.Path == "image/text" })
		if at < 0 || !card.Files[at].Text || card.Files[at].Unseen != want {
			t.Errorf("%q is marked %+v, want %v", text, card.Files, want)
		}
	}
}
