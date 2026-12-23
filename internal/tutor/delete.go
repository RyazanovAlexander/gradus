package tutor

import (
	"errors"

	"github.com/RyazanovAlexander/gradus/internal/course"
)

// Deleted is the course deleted: the last event its watchers are given before they are let go.
type Deleted struct{}

func (Deleted) event() {}

// Delete deletes the course with the id (DECISIONS.md, entry 37). From its start nothing more is
// written into the course — a message, an answer, an action are refused as for a course that is
// not there, and no call starts —; the call under way, if any, is interrupted and waited for, and
// nothing of it is written. Then remove, which removes the course's container, and the erasure of
// the course's folder, whole; once that is done, the course's watchers are given Deleted and let go.
//
// A removal that failed gives the course back as it was: nothing of it is erased yet. An erasure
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
			r.mu.Lock()
			r.deleted = false
			r.mu.Unlock()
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
	cancel, done := r.cancel, r.done
	r.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}
