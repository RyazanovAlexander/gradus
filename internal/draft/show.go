package draft

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/RyazanovAlexander/gradus/kits"
)

// notShown begins a refusal of show_kit.
const notShown = "Nothing is shown: "

// NoCard is what later calls are told in the place of a result of show_kit that gradus made no card
// after: by then the draft, or what lies in the kit's place, was another than the tool found.
const NoCard = notShown + "by the time gradus drew the card, the draft was no longer as show_kit found it."

// shown is what show_kit says of a draft that is shown: its id, the hash of its files and what it
// replaces. The tool may run in another process than the gradus that makes the card, and its text is all
// that comes back: Card reads the id and the hash from it.
const shown = "The draft of %s is shown to the learner as a card, its files by their hash %s.%s The learner confirms " +
	"it or asks for a change in a later turn."

var shownAs = regexp.MustCompile(`^The draft of (own-[a-z0-9-]+) is shown to the learner as a card, its files by their hash ([0-9a-f]{64})\.`)

// show is the result of show_kit, and whether nothing is shown: every reason there is, in words.
func show(drafts *kits.Drafts, name string) (string, bool) {
	id, ok := drafts.ID(name)
	if !ok {
		return notShown + noID(name), true
	}
	draft, err := drafts.Draft(id)
	switch {
	case errors.Is(err, kits.ErrNoDraft):
		return fmt.Sprintf(notShown+"this course holds no draft of %s.", id), true
	case err != nil:
		return notShown + clip(err.Error()) + ".", true
	case draft.Hash == "":
		return fmt.Sprintf(notShown+"the draft of %s cannot be read: %s.", id, clip(draft.Err.Error())), true
	case len(draft.Faults) > 0:
		return fmt.Sprintf(notShown+"the draft of %s has faults, and ", id) + sayFaults(draft), true
	}
	card, err := drafts.Card(draft)
	switch {
	case errors.Is(err, kits.ErrPlace):
		return fmt.Sprintf(notShown+"%s, until the learner moves it. A draft under another id has a place of its own.", err), true
	case err != nil:
		return notShown + clip(err.Error()) + ".", true
	}
	replaces := ""
	switch {
	case card.Replaces == nil:
	case card.Replaces.WasConfirmed:
		replaces = " Once confirmed, it replaces the kit as the learner confirmed it before, and the card says which files differ."
	default:
		replaces = " Once confirmed, it replaces a kit of the learner's own by this id, whose files, as they are now, they have not confirmed."
	}
	return fmt.Sprintf(shown, id, card.Hash, replaces), false
}

// Card is the card of the draft that show_kit, by the text of its result, showed: made by gradus once the
// result has come, of the files as they are then. nil if they are no longer the ones shown, or the draft
// can no longer be: the learner would confirm another kit than the tutor speaks of.
func Card(drafts *kits.Drafts, text string) *kits.Card {
	said := shownAs.FindStringSubmatch(text)
	if said == nil {
		return nil
	}
	draft, err := drafts.Draft(said[1])
	if err != nil || draft.Hash != said[2] {
		return nil
	}
	card, err := drafts.Card(draft)
	if err != nil {
		return nil
	}
	return &card
}
