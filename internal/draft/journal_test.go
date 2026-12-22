package draft

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
)

// shownCard is the result of the call of show_kit numbered tool, with the card of the kit, or with none.
func shownCard(tool int64, kit, hash string) journal.Entry {
	data := widget.Result{Call: 2, Tool: tool, Text: "shown"}
	if kit != "" {
		data.Card = &kits.Card{ID: kit, Hash: hash}
	}
	return written(tool+100, widget.TypeResult, data)
}

func written(seq int64, typ string, data any) journal.Entry {
	raw, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	return journal.Entry{Seq: seq, Type: typ, Data: raw}
}

// Of each kit the latest card may be confirmed, once, by the order of the calls that showed them; a call
// that showed none takes the place of nothing.
func TestTheLatestCardOfAKitIsConfirmed(t *testing.T) {
	entries := []journal.Entry{
		written(1, "course.created", map[string]string{"request": "Haskell"}),
		shownCard(3, "own-haskell", "one"),
		shownCard(4, "own-prolog", "two"),
		shownCard(9, "own-haskell", "four"), // Its result came before that of the call before it.
		shownCard(8, "own-haskell", "three"),
		shownCard(10, "", ""),
		written(120, widget.TypeResult, widget.Result{Call: 2, Tool: 11, Text: "Nothing is shown", Failed: true}),
	}
	check := func(what string, want map[int64]error) {
		t.Helper()
		cards, err := Read(entries)
		if err != nil {
			t.Fatal(err)
		}
		for tool, refused := range want {
			card, err := cards.Confirmable(tool)
			if !errors.Is(err, refused) || (refused == nil) != (card.Hash != "") {
				t.Errorf("%s, the card of %d is %+v, %v, want %v", what, tool, card, err, refused)
			}
		}
	}
	check("shown", map[int64]error{3: ErrNotLatest, 4: nil, 8: ErrNotLatest, 9: nil, 10: ErrNoCard, 11: ErrNoCard, 1: ErrNoCard, 99: ErrNoCard})
	entries = append(entries, written(121, TypeConfirmed, Confirmed{Tool: 9, Kit: "own-haskell", Hash: "four"}))
	check("one confirmed", map[int64]error{3: ErrNotLatest, 4: nil, 9: ErrConfirmed})
	entries = append(entries, shownCard(30, "own-haskell", "five"))
	check("shown again", map[int64]error{4: nil, 9: ErrConfirmed, 30: nil})
}

func TestAJournalOfCardsThatCannotBeRead(t *testing.T) {
	for want, entry := range map[string]journal.Entry{
		"the journal's entry 5 confirms 3, which is no card of a kit": written(5, TypeConfirmed, Confirmed{Tool: 3, Kit: "own-haskell", Hash: "one"}),
		"the journal's entry 6, kit.confirmed: ":                      written(6, TypeConfirmed, "own-haskell"),
		"the journal's entry 7, call.result: ":                        written(7, widget.TypeResult, []int{1}),
	} {
		if _, err := Read([]journal.Entry{entry}); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("it reads with %v, want %s", err, want)
		}
	}
}

// The model is called before Docker answers, which may be missing: the turn says that the build was asked
// for, never that it goes on.
func TestWhatTheTutorIsToldOfAConfirmation(t *testing.T) {
	const want = "Confirmed the draft of the kit own-prolog by its latest card: «Подтвердить и собрать». With that the kit " +
		"came into the list of kits and its draft left this course. The confirmation asks for the build of the kit's image " +
		"too, and for a run of its example after it; whether they began, which needs Docker on their machine, and how they " +
		"ended is not told here."
	if got := SayConfirmed(Confirmed{Tool: 7, Kit: "own-prolog", Hash: "a"}); got != want {
		t.Errorf("SayConfirmed = %q, want %q", got, want)
	}
}
