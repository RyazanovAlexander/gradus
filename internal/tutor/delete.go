package tutor

import (
	"errors"
	"fmt"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
)

// Deleted is the course deleted: the last event its watchers are given before they are let go.
type Deleted struct{}

func (Deleted) event() {}

// interrupted is the end of a call that a deletion of its course interrupted, or that came once the
// deletion had begun: the words of the message the model was writing, as the learner saw them, none for a
// call that had come to its own end, the end, and whether the call wrote a draft of a kit.
type interrupted struct {
	partial string
	ended   CallEnded
	drafted bool
}

// Delete deletes the course with the id (DECISIONS.md, entry 37). From its start nothing more is
// written into the course — a message, an answer, an action are refused as for a course that is
// not there, and no call starts —; the call under way, if any, is interrupted and waited for, and
// nothing of it is written. Then remove, which removes the course's container, and the erasure of
// the course's folder, whole; once that is done, the course's watchers are given Deleted and let go.
//
// A removal that failed gives the course back, once no other deletion of it is under way: nothing of it
// is erased yet, and the call interrupted is written to its end. An erasure
// that failed leaves the course refused, since part of it may be gone; the deletion may be asked
// again, and finds the course's watchers though its journal is erased already. A course that is not
// there, with no folder left of it, is course.ErrNotFound. One another gradus has taken is
// course.ErrElsewhere, and nothing of it is touched: its call and its container are that gradus's, which
// remove would not find. Once gradus stops, a deletion is ErrStopping.
func (t *Tutor) Delete(id string, remove func() error) error {
	if err := t.open(); err != nil {
		return err
	}
	t.mu.Lock()
	r, kept := t.rooms[id]
	t.mu.Unlock()
	// No room is made for an id that names no course, as for a watcher.
	if !kept && t.store.Has(id) {
		r = t.room(id)
	}
	if r != nil {
		// A course whose journal is erased already is taken by the erasure of the rest.
		if err := t.takeToDelete(id, r); err != nil && !errors.Is(err, course.ErrNotFound) {
			return err
		}
		t.interrupt(r)
	}
	if err := remove(); err != nil {
		if r != nil {
			t.giveBack(id, r, err)
		}
		return err
	}
	if err := t.store.Delete(id); err != nil {
		return err
	}
	if r == nil {
		return nil
	}
	r.mu.Lock()
	r.send(Deleted{})
	for w := range r.watchers {
		r.drop(w)
	}
	r.mu.Unlock()
	t.mu.Lock()
	if t.rooms[id] == r {
		delete(t.rooms, id)
	}
	t.mu.Unlock()
	return nil
}

// takeToDelete is take for a deletion.
func (t *Tutor) takeToDelete(id string, r *room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return t.take(id, r)
}

// interrupt marks the course deleted, so that nothing more is written into it, and interrupts the
// call under way, if any, and waits for its end.
func (t *Tutor) interrupt(r *room) {
	r.mu.Lock()
	r.deleted = true
	r.deletions++
	cancel, done := r.cancel, r.done
	r.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

// giveBack ends a deletion of the course that erased nothing, since the removal of its container failed
// with why. While another deletion of it is under way nothing is given back; the last of them does it: the call
// interrupted, if one was, is written to its end — the words the learner saw, then that it was
// interrupted —, and the course takes the learner's actions again. The course is this gradus's still
// (takeToDelete), so its journal is.
func (t *Tutor) giveBack(id string, r *room, why error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deletions--; r.deletions > 0 {
		return
	}
	r.deleted = false
	c := r.cut
	if c == nil {
		return
	}
	r.cut = nil
	if strings.TrimSpace(c.partial) != "" {
		if _, err := t.append(id, r, journal.Model, TypeCallMessage, CallMessage{Call: c.ended.Call, Text: c.partial}); err != nil {
			t.logf("gradus: the last words of the call in the course %s are not in its journal: %v", id, err)
		}
	}
	if c.ended.Outcome == OutcomeInterrupted {
		c.ended.Detail = fmt.Sprintf("the deletion of the course interrupted the call, and failed: %v", why)
	}
	t.ended(id, r, c.ended, c.drafted)
}
