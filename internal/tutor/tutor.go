// Package tutor calls the model in a course: on the triggers of the course's chat (DECISIONS.md,
// entry 29) — the course created and a message of the learner — it puts the context of the call
// together from the course's journal, calls the provider, and writes into the journal what
// happened: the call started, each message of the model, and how the call ended. Whoever watches
// a course is given the entries as they are written, and between them the pieces of the text the
// model is writing and the share of the learner's subscription that is used.
//
// A call runs in the context gradus was started with, not in that of the request that made it: a
// tab closed does not end it, and only gradus stopping does (entry 27). A course has one call at a
// time: a message sent while one runs is refused.
package tutor

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// The types of the entries of a call (entry 30: a new kind of event is a new type).
const (
	// TypeCallStarted is gradus's: a call of the model begun, what called it and the provider.
	TypeCallStarted = "call.started"
	// TypeCallMessage is the model's: a message it wrote, whole.
	TypeCallMessage = "call.message"
	// TypeCallEnded is gradus's: how the call ended, and the model and its version, once the
	// provider said them.
	TypeCallEnded = "call.ended"
)

// CallStarted is the data of TypeCallStarted: the seq of the entry that called the model, and the
// provider's name.
type CallStarted struct {
	Cause    int64  `json:"cause"`
	Provider string `json:"provider"`
}

// CallMessage is the data of TypeCallMessage: the seq of the call's TypeCallStarted, and the text.
type CallMessage struct {
	Call int64  `json:"call"`
	Text string `json:"text"`
}

// CallEnded is the data of TypeCallEnded: the call's seq, the model and the version of the engine
// if the provider said them, the outcome, and for one but OutcomeAnswered what the provider said.
type CallEnded struct {
	Call    int64   `json:"call"`
	Model   string  `json:"model,omitempty"`
	Version string  `json:"version,omitempty"`
	Outcome Outcome `json:"outcome"`
	Detail  string  `json:"detail,omitempty"`
}

// The errors of Create, Send and Watch, besides those of course.Store.
var (
	ErrBusy     = errors.New("the tutor is still answering: send the message once the answer is written")
	ErrStopping = errors.New("gradus is stopping: no call of the model is started")
)

// systemPrompt is the system prompt of every call until the teacher's prompt comes: it says who
// the model is and nothing of how to teach.
//
//go:embed system.md
var systemPrompt string

// Tutor calls the model in the learner's courses.
type Tutor struct {
	ctx      context.Context
	store    *course.Store
	provider provider.Provider
	system   string
	now      func() time.Time
	logf     func(format string, args ...any)

	calls sync.WaitGroup

	mu       sync.Mutex
	stopping bool
	rooms    map[string]*room
	quota    *provider.Quota
}

// room is what the tutor keeps of a course while gradus runs: its call, if one runs, the text of
// the message the model is writing, and those who watch the course. Its lock is held over an
// append to the journal and the sending of what was appended, so that a watcher that comes sees
// every entry once, in order.
type room struct {
	mu       sync.Mutex
	call     int64
	partial  strings.Builder
	watchers map[*Watch]struct{}
}

// New is the tutor of the courses of the store, calling the model through the provider. Its calls
// run in ctx, and end once it is done.
func New(ctx context.Context, store *course.Store, p provider.Provider) *Tutor {
	return &Tutor{
		ctx:      ctx,
		store:    store,
		provider: p,
		system:   systemPrompt,
		now:      time.Now,
		logf:     log.Printf,
		rooms:    map[string]*room{},
	}
}

// Store is the store of the courses.
func (t *Tutor) Store() *course.Store {
	return t.store
}

func (t *Tutor) room(id string) *room {
	t.mu.Lock()
	defer t.mu.Unlock()
	r, ok := t.rooms[id]
	if !ok {
		r = &room{watchers: map[*Watch]struct{}{}}
		t.rooms[id] = r
	}
	return r
}

// Create makes a course with the request, as course.Store.Create does, and calls the model on it.
// Once the course is made, it is returned: a call that could not be started is said on the log,
// and the learner's next message calls the model.
func (t *Tutor) Create(request string) (course.Course, error) {
	if err := t.open(); err != nil {
		return course.Course{}, err
	}
	created, err := t.store.Create(request)
	if err != nil {
		return course.Course{}, err
	}
	r := t.room(created.ID)
	r.mu.Lock()
	defer r.mu.Unlock()
	// The course created is its journal's first entry.
	t.startOrSay(created.ID, r, 1)
	return created, nil
}

// Send writes the learner's message into the course's journal and calls the model on it. The
// message is trimmed, and refused as course.CheckMessage says; it is refused with ErrBusy while a
// call of the course runs, and then not written. Once the message is written, it is returned: a
// call that could not be started is said on the log, and the next message calls the model.
func (t *Tutor) Send(id, text string) (journal.Entry, error) {
	text, err := course.CheckMessage(text)
	if err != nil {
		return journal.Entry{}, err
	}
	if !t.store.Has(id) {
		return journal.Entry{}, course.ErrNotFound
	}
	r := t.room(id)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.call != 0 {
		return journal.Entry{}, ErrBusy
	}
	if err := t.open(); err != nil {
		return journal.Entry{}, err
	}
	entry, err := t.append(id, r, journal.Learner, course.TypeMessage, course.Message{Text: text})
	if err != nil {
		return journal.Entry{}, err
	}
	t.startOrSay(id, r, entry.Seq)
	return entry, nil
}

// startOrSay starts the call caused by the entry, or says on the log why it could not; r's lock
// is held. The entry that called the model stays in the journal with no call after it, and the
// watchers are told that no call is under way: no entry says so.
func (t *Tutor) startOrSay(id string, r *room, cause int64) {
	if err := t.start(id, r, cause); err != nil {
		t.logf("gradus: the model was not called in the course %s: %v — write to the tutor again", id, err)
		r.send(Call{})
	}
}

// open says whether a call may still be started.
func (t *Tutor) open() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stopping {
		return ErrStopping
	}
	return nil
}

// append writes the entry into the course's journal and sends it to the course's watchers; r's
// lock is held.
func (t *Tutor) append(id string, r *room, by journal.Author, typ string, data any) (journal.Entry, error) {
	entry, err := t.store.Append(id, by, typ, data)
	if err != nil {
		return journal.Entry{}, err
	}
	r.send(Entry{entry})
	return entry, nil
}

// start writes the call started, caused by the entry, and runs it; r's lock is held.
func (t *Tutor) start(id string, r *room, cause int64) error {
	// The count of calls grows under the same lock as Wait stops it, so that Wait never misses one.
	t.mu.Lock()
	if t.stopping {
		t.mu.Unlock()
		return ErrStopping
	}
	t.calls.Add(1)
	t.mu.Unlock()
	entry, err := t.append(id, r, journal.Gradus, TypeCallStarted, CallStarted{Cause: cause, Provider: t.provider.Name()})
	if err != nil {
		t.calls.Done()
		return err
	}
	r.call = entry.Seq
	r.partial.Reset()
	go t.run(id, r, entry.Seq)
	return nil
}

// run is the call of the course numbered call, from the context to its end written.
func (t *Tutor) run(id string, r *room, call int64) {
	defer t.calls.Done()
	c := &running{tutor: t, id: id, room: r, call: call}
	err := c.do()
	if err == nil {
		err = c.lost
	}
	c.end(err)
}

// running is a call under way.
type running struct {
	tutor   *Tutor
	id      string
	room    *room
	call    int64
	started provider.Started
	// lost is the first failure to write a message of the model into the journal: the call ends
	// with it, since the journal no longer holds all the model said.
	lost error
}

func (c *running) do() error {
	t := c.tutor
	entries, err := t.store.Entries(c.id)
	if err != nil {
		return err
	}
	req, err := request(entries, t.system, t.now())
	if err != nil {
		return err
	}
	return t.provider.Call(t.ctx, req, c.take)
}

// take is what the provider says during the call.
func (c *running) take(event provider.Event) {
	t, r := c.tutor, c.room
	switch e := event.(type) {
	case provider.Started:
		c.started = e
	case provider.Delta:
		r.mu.Lock()
		defer r.mu.Unlock()
		r.partial.WriteString(e.Text)
		r.send(Delta{Call: c.call, Text: e.Text})
	case provider.Message:
		r.mu.Lock()
		defer r.mu.Unlock()
		r.partial.Reset()
		// Once a message is lost, none after it is written: the journal would hold the call's
		// messages with a hole in them, and the next call would be given that conversation.
		if c.lost != nil {
			return
		}
		if _, err := t.append(c.id, r, journal.Model, TypeCallMessage, CallMessage{Call: c.call, Text: e.Text}); err != nil {
			c.lost = fmt.Errorf("the model's message could not be written into the journal: %w", err)
		}
	case provider.Quota:
		t.share(e)
	}
}

// share keeps the quota as the last one gradus knows, and gives it to the watchers of every
// course: it is the subscription's.
func (t *Tutor) share(q provider.Quota) {
	t.mu.Lock()
	t.quota = &q
	rooms := make([]*room, 0, len(t.rooms))
	for _, r := range t.rooms {
		rooms = append(rooms, r)
	}
	t.mu.Unlock()
	for _, r := range rooms {
		r.mu.Lock()
		r.send(Quota{q})
		r.mu.Unlock()
	}
}

// end writes how the call ended, frees the course for the next one, and says on the log what the
// learner can do about a call that did not answer.
func (c *running) end(err error) {
	t, r := c.tutor, c.room
	outcome := outcomeOf(t.ctx, err)
	ended := CallEnded{Call: c.call, Model: c.started.Model, Version: c.started.Version, Outcome: outcome}
	if outcome != OutcomeAnswered {
		ended.Detail = err.Error()
		t.logf("gradus: the call of the model in the course %s: %s — %s", c.id, ended.Detail, outcome.advice())
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.call = 0
	r.partial.Reset()
	if _, err := t.append(c.id, r, journal.Gradus, TypeCallEnded, ended); err != nil {
		t.logf("gradus: the end of the call in the course %s is not in its journal: %v", c.id, err)
		// No entry tells the watchers that the call ended: they are told so.
		r.send(Call{})
	}
}

// Wait stops the starting of calls and waits for those under way to end, which they do once the
// context of the tutor is done. It gives up once ctx is done, and says so.
func (t *Tutor) Wait(ctx context.Context) error {
	t.mu.Lock()
	t.stopping = true
	t.mu.Unlock()
	done := make(chan struct{})
	go func() {
		t.calls.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("the calls of the model under way did not end: %w", ctx.Err())
	}
}
