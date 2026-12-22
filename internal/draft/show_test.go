package draft

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// A draft that reads as a kit is shown, and gradus makes its card from what the tool said, of the very
// files it showed; one with a fault is not, and every fault is said.
func TestADraftIsShown(t *testing.T) {
	b := newBench(t)
	b.call(WriteName, in{"kit": "own-haskell", "from": kittest.ID})
	b.call(WriteName, in{"kit": "own-haskell", "files": files("prompt.md", " ", "teacher.yaml", "limits: 1m")})
	text, failed := b.call(ShowName, in{"kit": "own-haskell"})
	if !failed || Card(b.drafts(), text) != nil {
		t.Errorf("with faults it gave %q", text)
	}
	holds(t, text, "Nothing is shown: the draft of own-haskell has faults, and gradus cannot read it as a kit yet:", "\n- prompt.md: the prompt is blank", "\n- teacher.yaml: ")

	list, _ := kits.Find(b.drafts().Kits(), kittest.ID)
	for _, file := range list.Files {
		if file.Path == "teacher.yaml" {
			b.call(WriteName, in{"kit": "own-haskell", "files": files("prompt.md", "Zebra.", "teacher.yaml", string(file.Content))})
		}
	}
	text, failed = b.call(ShowName, in{"kit": "haskell"})
	card := Card(b.drafts(), text)
	if failed || card == nil {
		t.Fatalf("it gave %q, %v, and the card %+v", text, failed, card)
	}
	holds(t, text, "The draft of own-haskell is shown to the learner as a card, its files by their hash "+card.Hash+". The learner confirms it or asks for a change in a later turn.")
	if card.ID != "own-haskell" || card.Name != "Abacus" || len(card.Files) != 8 || card.Replaces != nil {
		t.Errorf("the card is %+v", card)
	}

	// Of files changed since, of a draft given up and of another text there is no card.
	b.call(WriteName, in{"kit": "own-haskell", "files": files("prompt.md", "Another.")})
	if card := Card(b.drafts(), text); card != nil {
		t.Errorf("of a draft changed the card is %+v", card)
	}
	if err := os.RemoveAll(filepath.Join(b.course, "kits")); err != nil {
		t.Fatal(err)
	}
	for _, said := range []string{text, "", "The draft is shown."} {
		if card := Card(b.drafts(), said); card != nil {
			t.Errorf("of %q the card is %+v", said, card)
		}
	}
}

func TestWhatShowKitRefuses(t *testing.T) {
	b := newBench(t)
	refused := func(input in, want ...string) {
		t.Helper()
		text, failed := b.call(ShowName, input)
		if !failed || !strings.HasPrefix(text, "Nothing is shown: ") || Card(b.drafts(), text) != nil {
			t.Errorf("%v gave %q, %v", input, text, failed)
		}
		holds(t, text, want...)
	}
	refused(in{"kit": "haskell"}, "this course holds no draft of own-haskell.")
	refused(in{"kit": "go"}, `"go" is no id of a kit of the learner's own`)
	refused(in{}, "kit")
	b.call(WriteName, in{"kit": "own-linked", "from": kittest.ID})
	if err := os.Symlink("prompt.md", filepath.Join(b.course, "kits", "linked", "link")); err != nil {
		t.Fatal(err)
	}
	refused(in{"kit": "own-linked"}, "the draft of own-linked cannot be read: link is a link, and gradus follows none.")

	// What lies in the kit's place in the learner's folder: not confirmed, no word of it is said;
	// confirmed, the same files are not shown again; and one that cannot be read is not replaced.
	kittest.PutOwn(t, b.own, "haskell")
	b.call(WriteName, in{"kit": "own-haskell", "from": kittest.ID})
	b.call(WriteName, in{"kit": "own-haskell", "files": files("prompt.md", "Mine.")})
	text, failed := b.call(ShowName, in{"kit": "own-haskell"})
	if card := Card(b.drafts(), text); failed || card == nil || card.Replaces == nil || card.Replaces.WasConfirmed {
		t.Errorf("over a kit not confirmed it gave %q, and the card %+v", text, card)
	}
	holds(t, text, "whose files, as they are now, they have not confirmed. The learner confirms it or asks")
	own, _ := b.registry().Now().OwnKit("own-haskell")
	if _, err := b.registry().Confirm(own.ID, own.Hash); err != nil {
		t.Fatal(err)
	}
	text, failed = b.call(ShowName, in{"kit": "own-haskell"})
	if card := Card(b.drafts(), text); failed || card == nil || card.Replaces == nil || !card.Replaces.WasConfirmed {
		t.Errorf("over a kit confirmed it gave %q, and the card %+v", text, card)
	}
	holds(t, text, "it replaces the kit as the learner confirmed it before")
	if err := os.RemoveAll(filepath.Join(b.course, "kits", "haskell")); err != nil {
		t.Fatal(err)
	}
	b.call(WriteName, in{"kit": "own-haskell"})
	refused(in{"kit": "own-haskell"}, "the draft holds the very files of the kit the learner confirmed.")
	if err := os.Symlink("prompt.md", filepath.Join(b.own, "haskell", "image", "link")); err != nil {
		t.Fatal(err)
	}
	refused(in{"kit": "own-haskell"}, "is no folder gradus can read, and a draft does not replace it, until the learner moves it.")
	if err := os.RemoveAll(b.own); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b.own, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	refused(in{"kit": "own-haskell"}, "the folder of the learner's own kits cannot be read now.")
}
