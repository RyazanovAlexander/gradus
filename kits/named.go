package kits

import "fmt"

// Standing is what the kit a course's goal names is to the course as things are now (DECISIONS.md,
// entries 41 and 45).
type Standing string

const (
	// NoKit: the goal names no kit, as one confirmed before the kits.
	NoKit Standing = ""
	// Ready: the kit is there and may be built, run and told to the model.
	Ready Standing = "ready"
	// Unconfirmed: a kit of the learner's own whose files, as they are, the learner did not confirm.
	Unconfirmed Standing = "unconfirmed"
	// Unreadable: a kit of the learner's own gradus cannot read.
	Unreadable Standing = "unreadable"
	// Gone: gradus has no kit of that id.
	Gone Standing = "gone"
)

// Named is the kit an id names, as a snapshot has it. Whoever builds a kit, runs it or tells the model
// of it takes it from here or from the snapshot's Kits: this is where gradus decides whether a kit may
// be used.
type Named struct {
	ID       string
	Standing Standing
	// Kit is the kit if it is Ready, and the zero Kit otherwise.
	Kit Kit
}

// Named is the kit the id names, "" for a goal that names none.
func (s Snapshot) Named(id string) Named {
	if id == "" {
		return Named{}
	}
	if kit, found := Find(s.Kits, id); found {
		return Named{ID: id, Standing: Ready, Kit: kit}
	}
	named := Named{ID: id, Standing: Gone}
	if !(Kit{ID: id}).Own() {
		return named
	}
	switch own, found := s.OwnKit(id); {
	// A folder of kits that cannot be read does not say that the kit is gone.
	case s.Fault != nil, found && own.Err != nil:
		named.Standing = Unreadable
	case found:
		named.Standing = Unconfirmed
	}
	return named
}

// OwnKit is the kit of the learner's own with the id, whatever its state, and whether there is one.
func (s Snapshot) OwnKit(id string) (Own, bool) {
	for _, own := range s.Own {
		if own.ID == id {
			return own, true
		}
	}
	return Own{}, false
}

// Why says in English, as a clause, why the course whose goal names the kit has none; "" for a Ready
// one. The tutor is told it, and a command refused says it, so it holds no word of the kit's files: not
// its name, nor why it cannot be read, which may quote them.
func (n Named) Why() string {
	const own = "the goal confirmed last names the learner's own kit %q, "
	switch {
	case n.Standing == Ready:
		return ""
	case n.Standing == NoKit:
		return "the goal confirmed last names no kit: it was confirmed before a course had one"
	case n.Standing == Unconfirmed:
		return fmt.Sprintf(own+"whose files, as they are now, the learner has not confirmed", n.ID)
	case n.Standing == Unreadable:
		return fmt.Sprintf(own+"which gradus cannot read", n.ID)
	case (Kit{ID: n.ID}).Own():
		return fmt.Sprintf(own+"whose folder is no longer there", n.ID)
	}
	return fmt.Sprintf("the goal confirmed last names the kit %q, which this gradus does not have", n.ID)
}
