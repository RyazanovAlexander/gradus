package tutor

import (
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Event is what a watcher of a course is given: Entry, Call, Delta, Partial or Quota.
type Event interface {
	event()
}

// Entry is an entry of the course's journal, once it is written.
type Entry struct {
	journal.Entry
}

// Call is the call of the model under way in the course, Call being the seq of its
// TypeCallStarted, or 0 when none is. A watcher is given it after the entries of its backlog, so
// that a TypeCallStarted with no TypeCallEnded, which a crash of gradus leaves in the journal (entry
// 29), is known for a call that no longer runs. The calls after it are known by their entries, but
// where no entry can say it: a call that could not start after the entry that called it, and one
// whose end could not be written, are followed by Call 0.
type Call struct {
	Call int64
}

// Delta is the next piece of the text the model is writing in the call numbered Call. The pieces
// of a message are followed by the message itself, an Entry of TypeCallMessage.
type Delta struct {
	Call int64
	Text string
}

// Partial is the whole text of the message the model is writing in the call numbered Call, so
// far: what a watcher who comes during the message missed of its pieces. It replaces what the
// watcher has of the message; the Deltas after it add to it.
type Partial struct {
	Call int64
	Text string
}

// Quota is how much of the learner's subscription is used, as the provider last said it. It is
// the subscription's, not the course's: a watcher of any course is given the last one gradus knows,
// then each new one, whichever course's call it came with.
type Quota struct {
	provider.Quota
}

func (Entry) event()   {}
func (Call) event()    {}
func (Delta) event()   {}
func (Partial) event() {}
func (Quota) event()   {}

// watchBuffer is how many events a watcher may be behind before it is let go.
const watchBuffer = 256

// Watch is a watcher of a course: what was there when it came, then what comes.
type Watch struct {
	// Backlog is what the watcher is given first: the entries of the journal after the one it
	// asked for; then the call under way, if any, as Call, always; then the text of the message
	// the model is writing, if one is under way, and the last share of the subscription, if gradus
	// knows one.
	Backlog []Event
	// Events are the events after the backlog, in order. It is closed when the watcher is let go:
	// by Close, or because it fell behind by more than it holds, and then comes again for what it
	// missed.
	Events <-chan Event

	room   *room
	events chan Event
	// last is the seq of the last entry given; the room's lock is held.
	last int64
}

// Watch is a watcher of the course with the id, given its entries after the one numbered after.
// A course that is not there is course.ErrNotFound.
func (t *Tutor) Watch(id string, after int64) (*Watch, error) {
	// No room is kept for an id that names no course: ids asked for in vain take no memory.
	if !t.store.Has(id) {
		return nil, course.ErrNotFound
	}
	r := t.room(id)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleted {
		return nil, course.ErrNotFound
	}
	entries, err := t.store.Entries(id)
	if err != nil {
		return nil, err
	}
	w := &Watch{room: r, events: make(chan Event, watchBuffer), last: after}
	w.Events = w.events
	for _, entry := range entries {
		if entry.Seq > after {
			w.Backlog = append(w.Backlog, Entry{entry})
			w.last = entry.Seq
		}
	}
	w.Backlog = append(w.Backlog, Call{Call: r.call})
	if r.call != 0 && r.partial.Len() > 0 {
		w.Backlog = append(w.Backlog, Partial{Call: r.call, Text: r.partial.String()})
	}
	t.mu.Lock()
	if t.quota != nil {
		w.Backlog = append(w.Backlog, Quota{*t.quota})
	}
	t.mu.Unlock()
	r.watchers[w] = struct{}{}
	return w, nil
}

// Close lets the watcher go; it may be called more than once.
func (w *Watch) Close() {
	w.room.mu.Lock()
	defer w.room.mu.Unlock()
	w.room.drop(w)
}

// send gives the event to every watcher of the room, and lets go one that has no room for it;
// r's lock is held.
func (r *room) send(event Event) {
	for w := range r.watchers {
		r.give(w, event)
	}
}

// give gives the event to the watcher, or lets it go if it has no room for it, and says whether it was
// given; r's lock is held.
func (r *room) give(w *Watch, event Event) bool {
	select {
	case w.events <- event:
	default:
		r.drop(w)
		return false
	}
	if entry, ok := event.(Entry); ok {
		w.last = entry.Seq
	}
	return true
}

// catchUp gives the watcher the entries it has not been given, which another gradus wrote, and then that no
// call is under way: one of that gradus's may have been cut off with it. r's lock is held.
func (r *room) catchUp(w *Watch, entries []journal.Entry) {
	missed := false
	for _, entry := range entries {
		if entry.Seq <= w.last {
			continue
		}
		missed = true
		if !r.give(w, Entry{entry}) {
			return
		}
	}
	if missed {
		r.give(w, Call{})
	}
}

// drop lets the watcher go, if it is still watching; r's lock is held.
func (r *room) drop(w *Watch) {
	if _, ok := r.watchers[w]; ok {
		delete(r.watchers, w)
		close(w.events)
	}
}
