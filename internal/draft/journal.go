package draft

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TypeConfirmed is the learner's: the draft of a kit confirmed by the card show_kit showed, which calls
// the model (DECISIONS.md, entries 7 and 45). By then the draft is the kit in the learner's folder. Its
// data is Confirmed.
const TypeConfirmed = "kit.confirmed"

// Confirmed is the data of TypeConfirmed: the seq of the call of show_kit whose card it was, the id of the
// kit, own-…, and the hash of its files.
type Confirmed struct {
	Tool int64  `json:"tool"`
	Kit  string `json:"kit"`
	Hash string `json:"hash"`
}

// The refusals of a confirmation by what the journal says; what the disk says is package kits's.
var (
	ErrNoCard    = errors.New("there is no such card of a kit in the course")
	ErrNotLatest = errors.New("a later card of the kit has replaced this one")
	ErrConfirmed = errors.New("the kit of this card is confirmed already")
)

// Cards are the cards of drafts a course's journal holds, by the seq of the call of show_kit of each, and
// which of them were confirmed.
type Cards struct {
	cards map[int64]kits.Card
	// latest is the latest card of each kit, by the kit's id: the last call, whose result may have come
	// before that of an earlier one.
	latest    map[string]int64
	confirmed map[int64]bool
	// last is the hash of the files the learner confirmed last by a card, by the kit's id.
	last map[string]string
}

// Read reads the cards and their confirmations from a course's journal; the other entries are passed
// over. An entry of these types whose data cannot be read, or a confirmation that names no card, fails
// the read with its number.
func Read(entries []journal.Entry) (*Cards, error) {
	c := &Cards{cards: map[int64]kits.Card{}, latest: map[string]int64{}, confirmed: map[int64]bool{}, last: map[string]string{}}
	for _, entry := range entries {
		switch entry.Type {
		case widget.TypeResult:
			var data widget.Result
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			if data.Failed || data.Card == nil {
				continue
			}
			c.cards[data.Tool] = *data.Card
			c.latest[data.Card.ID] = max(c.latest[data.Card.ID], data.Tool)
		case TypeConfirmed:
			var data Confirmed
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			if _, shown := c.cards[data.Tool]; !shown {
				return nil, fmt.Errorf("the journal's entry %d confirms %d, which is no card of a kit", entry.Seq, data.Tool)
			}
			c.confirmed[data.Tool] = true
			c.last[data.Kit] = data.Hash
		}
	}
	return c, nil
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}

// Confirmable is the card of the call numbered tool, if the learner may confirm it: not confirmed yet,
// and the latest of its kit — a card of another kit takes the place of none. Whether its files are still
// those it was made of, the disk says.
func (c *Cards) Confirmable(tool int64) (kits.Card, error) {
	card, shown := c.cards[tool]
	switch {
	case !shown:
		return kits.Card{}, ErrNoCard
	case c.confirmed[tool]:
		return kits.Card{}, ErrConfirmed
	case c.latest[card.ID] != tool:
		return kits.Card{}, ErrNotLatest
	}
	return card, nil
}

// SayOther is what the tutor is told of the learner's own kit whose files, as they confirmed them, have the
// hash: "" where the last card of it confirmed in the course has the same, or none was; else, as a fact,
// that they are others. The version before put back, and a kit confirmed on its page or in another course,
// call nobody and are not in this journal, which says the other (DECISIONS.md, entry 45).
func (c *Cards) SayOther(kit, hash string) string {
	if last, confirmed := c.last[kit]; !confirmed || last == hash {
		return ""
	}
	return "Its files are not those of the card of it the learner confirmed last in this course: since then they put the " +
		"version before it back, or confirmed other files elsewhere. `read_kit` gives them as they are, or a draft of it while this course holds one."
}

// SayConfirmed is a draft confirmed, as the learner's turn gives it to the model. It names the kit, not
// the call that showed it, which a long course may no longer give; and it stays true in every later call,
// whatever became of the kit since. The build is asked for after the call begins, and Docker may refuse
// it, so the turn says only that much of it.
func SayConfirmed(data Confirmed) string {
	return "Confirmed the draft of the kit " + data.Kit + " by its latest card: «Подтвердить и собрать». With that the " +
		"kit came into the list of kits and its draft left this course. The confirmation asks for the build of the kit's " +
		"image too, and for a run of its example after it; whether they began, which needs Docker on their machine, and " +
		"how they ended is not told here."
}
