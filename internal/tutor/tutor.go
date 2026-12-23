// Package tutor calls the model in a course: on the triggers of the course's chat (DECISIONS.md,
// entries 29, 32 and 45) — the course created, a message of the learner, an answer to a widget, the
// goal confirmed, a kit confirmed by its card, a failure of one given, a lesson asked for, a solution handed in and a lesson
// skipped — it puts the context of the call together from the course's journal, calls the provider with the tools of the
// call, package toolset, and writes into the journal what happened: the call started, each
// message of the model, each call of a tool and its result, and how the call ended. Whoever watches
// a course is given the entries as they are written, and between them the pieces of the text the
// model is writing and the share of the learner's subscription that is used.
//
// A call runs in the context gradus was started with, not in that of the request that made it: a
// tab closed does not end it, and only gradus stopping does (entry 27). A course has one call at a
// time: a message, an answer, a confirmation, a lesson asked for, checked or skipped while
// one runs is refused. The finish confirmed is written as the learner's other entries are, and
// calls no model (entry 34).
package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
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
// if the provider said them, the outcome, for one but OutcomeAnswered what the provider said, and
// the tokens the call took, if the provider reported them (DECISIONS.md, entry 42): what it
// reported, added up, however the call ended.
type CallEnded struct {
	Call    int64           `json:"call"`
	Model   string          `json:"model,omitempty"`
	Version string          `json:"version,omitempty"`
	Outcome Outcome         `json:"outcome"`
	Detail  string          `json:"detail,omitempty"`
	Usage   *provider.Usage `json:"usage,omitempty"`
}

// The errors of Create, Send and Watch, besides those of course.Store.
var (
	ErrBusy     = errors.New("the tutor is still answering: send the message once the answer is written")
	ErrStopping = errors.New("gradus is stopping: no call of the model is started")
)

// Tutor calls the model in the learner's courses.
type Tutor struct {
	ctx      context.Context
	store    *course.Store
	provider provider.Provider
	system   string
	// kits is the registry of the kits a course may take (DECISIONS.md, entries 41 and 45).
	kits *kits.Registry
	now  func() time.Time
	logf func(format string, args ...any)
	// containers are the courses' containers, and execution how run reaches the course's: in gradus
	// itself by Run, and through gradus's own address from gradus mcp. With neither, run is refused.
	containers Containers
	execution  toolset.Execution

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
	// cancel interrupts the call under way, and done is closed once it has ended; both nil while no
	// call runs.
	cancel context.CancelFunc
	done   chan struct{}
	// deleted is set while the course is being deleted: nothing is written into it. deletions is how many
	// deletions of it have begun and not given it back; one that erased some of it never does.
	deleted   bool
	deletions int
	// cut is the end of the call a deletion interrupted, nil if none did: it is written if the course is
	// given back.
	cut *interrupted
}

// New is the tutor of the courses of the store, calling the model through the provider; a course
// takes one of the kits of the registry, as its goal names it. Its calls run in ctx, and end once it
// is done.
func New(ctx context.Context, store *course.Store, p provider.Provider, registry *kits.Registry) *Tutor {
	return &Tutor{
		ctx:      ctx,
		store:    store,
		provider: p,
		system:   teacher.Prompt,
		kits:     registry,
		now:      time.Now,
		logf:     log.Printf,
		rooms:    map[string]*room{},
	}
}

// Registry is the registry of the kits a course may take.
func (t *Tutor) Registry() *kits.Registry {
	return t.kits
}

// Kit is the kit of the course with the id, the one its goal confirmed last names (DECISIONS.md,
// entries 41 and 45), as the kits are now: kits.NoKit before its goal is confirmed and while that goal
// names none, and usable only when it is kits.Ready.
func (t *Tutor) Kit(id string) (kits.Named, error) {
	name, err := t.KitID(id)
	if err != nil {
		return kits.Named{}, err
	}
	return t.kits.Now().Named(name), nil
}

// KitID is the id of the kit of the course with the id, whether gradus has the kit or not: "" for none.
func (t *Tutor) KitID(id string) (string, error) {
	entries, err := t.store.Entries(id)
	if err != nil {
		return "", err
	}
	widgets, err := widget.Read(entries)
	if err != nil {
		return "", err
	}
	name, _ := widgets.Kit()
	return name, nil
}

// Choose makes p the provider of the calls that start from now on, as the learner chose on the page
// of the settings (DECISIONS.md, entry 27); a call under way ends with the one it started with.
func (t *Tutor) Choose(p provider.Provider) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.provider = p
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
// call of the course runs, and with course.ErrElsewhere in a course another gradus has taken, as every
// action of the learner's in a course is, and then not written. Once the message is written, it is returned: a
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
	if r.deleted {
		return journal.Entry{}, course.ErrNotFound
	}
	if r.call != 0 {
		return journal.Entry{}, ErrBusy
	}
	if err := t.open(); err != nil {
		return journal.Entry{}, err
	}
	if err := t.take(id, r); err != nil {
		return journal.Entry{}, err
	}
	entry, err := t.append(id, r, journal.Learner, course.TypeMessage, course.Message{Text: text})
	if err != nil {
		return journal.Entry{}, err
	}
	t.startOrSay(id, r, entry.Seq)
	return entry, nil
}

// Answer writes the learner's answer to the widget whose call of a tool is numbered tool into the
// course's journal, and calls the model on it (entry 29). A widget may be answered, and answered
// again, whenever no call runs. It is refused with widget.ErrNoWidget for a number that is no
// scale, choice or free text shown, with widget.ErrBadAnswer for an answer that does not fit the
// widget, and with ErrBusy while a call of the course runs; a refused answer is not written. Once
// the answer is written, it is returned: a call that could not be started is said on the log.
func (t *Tutor) Answer(id string, tool int64, answer json.RawMessage) (journal.Entry, error) {
	return t.write(id, func(_ []journal.Entry, widgets *widget.Widgets) (string, any, error) {
		call, err := widgets.Answerable(tool)
		if err != nil {
			return "", nil, err
		}
		kept, err := widget.CheckAnswer(call.Name, call.Input, answer)
		if err != nil {
			return "", nil, err
		}
		return widget.TypeAnswered, widget.Answered{Tool: tool, Answer: kept}, nil
	})
}

// Confirm writes into the course's journal that the learner confirmed the draft of the goal whose
// call of a tool is numbered tool, and calls the model on it, which builds the route to the goal
// (entry 32). Only the latest draft may be confirmed, and only once: an earlier one is refused
// with widget.ErrNotLatest, one confirmed with widget.ErrConfirmed, a number that is no draft
// shown with widget.ErrNoDraft, and any while a call of the course runs with ErrBusy, since the
// call may draft another. Once the confirmation is written, it is returned: a call that could not
// be started is said on the log.
func (t *Tutor) Confirm(id string, tool int64) (journal.Entry, error) {
	return t.write(id, func(_ []journal.Entry, widgets *widget.Widgets) (string, any, error) {
		if err := widgets.Confirmable(tool); err != nil {
			return "", nil, err
		}
		return widget.TypeConfirmed, widget.Confirmed{Tool: tool}, nil
	})
}

// ConfirmKit is the learner's confirmation of the draft of a kit by its card, that of the call of show_kit
// numbered tool, whose files have the hash (DECISIONS.md, entry 45): the draft takes the place of the
// kit in the learner's folder, the confirmation is written into the course's journal, and the model is
// called on it, with the kit in its list. The build is the caller's to start, and waits for no call.
//
// While a call of the course runs it is refused with ErrBusy, since the call may change the draft, and
// none starts before it is done. A number that is no card is refused with draft.ErrNoCard, a card a later
// one of its kit replaced with draft.ErrNotLatest, one confirmed with draft.ErrConfirmed, and a draft, or
// what it replaces, that is no longer what the card said as kits.Registry.ConfirmDraft refuses it. A
// refusal changes nothing.
//
// A kit confirmed whose entry could not be written is given with the error: its card still waits, and
// the same confirmation, sent again, writes the entry, as it does after a stop of gradus between the two.
func (t *Tutor) ConfirmKit(id string, tool int64, hash string) (journal.Entry, kits.Kit, error) {
	var kit kits.Kit
	entry, err := t.write(id, func(entries []journal.Entry, _ *widget.Widgets) (string, any, error) {
		card, err := confirmable(entries, tool, hash)
		if err != nil {
			return "", nil, err
		}
		if kit, err = t.kits.ConfirmDraft(t.store.Folder(id), card.ID, card.Hash, replacedBy(card)); err != nil {
			return "", nil, err
		}
		return draft.TypeConfirmed, draft.Confirmed{Tool: tool, Kit: card.ID, Hash: card.Hash}, nil
	})
	return entry, kit, err
}

// StandingError is a kit of the learner's own refused because gradus may not use it now, as Standing says.
type StandingError struct {
	Standing kits.Standing
}

func (e *StandingError) Error() string {
	switch e.Standing {
	case kits.Unconfirmed:
		return "the files of this kit, as they are now, are not confirmed"
	case kits.Unreadable:
		return "gradus cannot read this kit"
	}
	return "there is no such kit"
}

// GiveFailure is the learner's action that gives the tutor a failure of the build or of the example of the
// kit with the id, whose files have the hash (DECISIONS.md, entry 45): it is written into the course's
// journal, and the model is called on it. What failed is gradus's own word, which failure gives of the
// kit, asking nothing of Docker, or draft.ErrNoFailure and draft.ErrLostOutput.
//
// The kit is the one the course's goal names, or one confirmed by a card of the course, while the course's
// tutor may write kits: any other is refused with draft.ErrAnotherKit; one gradus may not use now with a
// *StandingError, another version of it with kits.ErrAnotherHash, a failure given already,
// which the tutor is given whole still (draft.AtHand), with draft.ErrGiven, and any while a call of the course runs with ErrBusy; a refusal is not written.
func (t *Tutor) GiveFailure(id, kit, hash string, stage draft.Stage, failure func(kits.Kit, draft.Stage) (draft.Failed, error)) (journal.Entry, error) {
	return t.write(id, func(entries []journal.Entry, widgets *widget.Widgets) (string, any, error) {
		cards, err := draft.Read(entries)
		if err != nil {
			return "", nil, err
		}
		now := t.kits.Now()
		name, _ := widgets.Kit()
		writes := toolset.Set{Kit: now.Named(name)}.WritesKits()
		named := now.Named(kit)
		switch {
		case !writes, kit != name && !cards.Took(kit):
			return "", nil, draft.ErrAnotherKit
		case named.Standing != kits.Ready:
			return "", nil, &StandingError{Standing: named.Standing}
		case named.Kit.Confirmed != hash:
			return "", nil, kits.ErrAnotherHash
		}
		data, err := failure(named.Kit, stage)
		if err != nil {
			return "", nil, err
		}
		data.Kit, data.Hash, data.Stage = kit, hash, stage
		lessons, err := lessonsIn(entries)
		if err != nil {
			return "", nil, err
		}
		held, err := draft.AtHand(entries, cut(lessons.All()).current())
		if err != nil {
			return "", nil, err
		}
		if held[kit].Same(data) {
			return "", nil, draft.ErrGiven
		}
		return draft.TypeFailed, data, nil
	})
}

// ShownKit is the kit whose card the call of show_kit numbered tool showed, with its files, which the
// journal does not hold, while the learner may confirm it; else the refusal ConfirmKit would give, but
// for a call that runs. It changes nothing.
func (t *Tutor) ShownKit(id string, tool int64) (kits.Own, error) {
	entries, err := t.store.Entries(id)
	if err != nil {
		return kits.Own{}, err
	}
	card, err := confirmable(entries, tool, "")
	if err != nil {
		return kits.Own{}, err
	}
	return t.kits.Shown(t.store.Folder(id), card.ID, card.Hash, replacedBy(card))
}

// confirmable is the card of the call numbered tool, if the journal lets the learner confirm it and its
// files have the hash, any for "".
func confirmable(entries []journal.Entry, tool int64, hash string) (kits.Card, error) {
	cards, err := draft.Read(entries)
	if err != nil {
		return kits.Card{}, err
	}
	card, err := cards.Confirmable(tool)
	if err == nil && hash != "" && hash != card.Hash {
		err = kits.ErrAnotherHash
	}
	return card, err
}

// replacedBy is the hash of the version the card said the draft replaces, "" for none.
func replacedBy(card kits.Card) string {
	if card.Replaces == nil {
		return ""
	}
	return card.Replaces.Hash
}

// Ask writes into the course's journal that the learner asked for the next lesson — the action that
// continues the lesson, taken with no lesson open —, and calls the model on it, which opens one
// (entry 32). It is refused with lesson.ErrNoGoal before a goal is confirmed, with lesson.ErrOpen
// while a lesson is open, which that action opens and calls nothing, and with ErrBusy while a call
// of the course runs; a refusal is not written. Once the entry is written, it is returned: a call
// that could not be started is said on the log.
func (t *Tutor) Ask(id string) (journal.Entry, error) {
	return t.write(id, func(entries []journal.Entry, widgets *widget.Widgets) (string, any, error) {
		if !widgets.Confirmed() {
			return "", nil, lesson.ErrNoGoal
		}
		lessons, err := lessonsIn(entries)
		if err != nil {
			return "", nil, err
		}
		if _, open := lessons.Open(); open {
			return "", nil, lesson.ErrOpen
		}
		return lesson.TypeAsked, lesson.Asked{}, nil
	})
}

// Check writes into the course's journal that the learner handed in the solution of the open lesson
// — the check —, with the snapshot of the lesson's folder as it is, and calls the model on it,
// which checks it and gives its verdict (entry 32). The lesson is named by the seq of the call of
// the tool that opened it, and the task handed in by its number from 1, step, the lesson's current
// one — 0 for a lesson of no steps (entry 40): with no lesson open it is refused with
// lesson.ErrClosed, on another with lesson.ErrAnother, on another task with lesson.ErrAnotherTask,
// with a folder that cannot be read with lesson.ErrFolder, and while a call of the course runs with
// ErrBusy; a refusal is not written.
// Once the entry is written, it is returned: a call that could not be started is said on the log.
func (t *Tutor) Check(id string, seq int64, step int) (journal.Entry, error) {
	return t.write(id, func(entries []journal.Entry, _ *widget.Widgets) (string, any, error) {
		open, err := t.named(entries, seq, step)
		if err != nil {
			return "", nil, err
		}
		snapshot, err := workspace.Snap(course.WorkspacePath(t.store.Folder(id)), open.Dir)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %w", lesson.ErrFolder, err)
		}
		return lesson.TypeChecked, lesson.Checked{Lesson: seq, Step: step, Snapshot: snapshot}, nil
	})
}

// Skip writes into the course's journal that the learner skipped the current task of the open
// lesson, or the lesson whole when it has no steps — the skip —, which makes the next task current
// or closes the lesson (entry 40), and calls the model on it: what the skip means for the node is
// the model's (entry 32). It is refused as Check is.
func (t *Tutor) Skip(id string, seq int64, step int) (journal.Entry, error) {
	return t.write(id, func(entries []journal.Entry, _ *widget.Widgets) (string, any, error) {
		if _, err := t.named(entries, seq, step); err != nil {
			return "", nil, err
		}
		return lesson.TypeSkipped, lesson.Skipped{Lesson: seq, Step: step}, nil
	})
}

// Finish writes into the course's journal that the learner confirmed the proposal of the finish
// whose call of a tool is numbered tool — the learner's confirmation — and calls no model: there is
// nothing to build (DECISIONS.md, entry 34). Only the latest proposal shown may be confirmed, once,
// and one made after the latest goal confirmed: a number that is no proposal shown is refused with
// finish.ErrNoProposal, an earlier one with finish.ErrNotLatest, one confirmed with
// finish.ErrConfirmed, one before the latest goal with finish.ErrBeforeGoal, and any while a call
// of the course runs with ErrBusy, since the call may propose another. An open lesson stops nothing
// and is not closed.
func (t *Tutor) Finish(id string, tool int64) (journal.Entry, error) {
	return t.record(id, false, func(entries []journal.Entry, _ *widget.Widgets) (string, any, error) {
		finishes, err := finish.Read(entries)
		if err != nil {
			return "", nil, err
		}
		if err := finishes.Confirmable(tool); err != nil {
			return "", nil, err
		}
		return finish.TypeConfirmed, finish.Confirmed{Tool: tool}, nil
	})
}

// named is the open lesson of the journal, if it is the one opened by the call of the tool
// numbered seq and step is its current task: lesson.ErrClosed with none open, the goal not
// confirmed among the reasons, lesson.ErrAnother with another, and lesson.ErrAnotherTask with
// another task.
func (t *Tutor) named(entries []journal.Entry, seq int64, step int) (lesson.Lesson, error) {
	lessons, err := lessonsIn(entries)
	if err != nil {
		return lesson.Lesson{}, err
	}
	return lessons.Named(seq, step)
}

// lessonsIn are the lessons of the journal.
func lessonsIn(entries []journal.Entry) (*lesson.Lessons, error) {
	graph, err := route.Read(entries)
	if err != nil {
		return nil, err
	}
	return lesson.Read(entries, graph)
}

// write writes the learner's entry that entryOf gives from the course's journal and its widgets,
// while no call runs, and calls the model on it.
func (t *Tutor) write(id string, entryOf func([]journal.Entry, *widget.Widgets) (string, any, error)) (journal.Entry, error) {
	return t.record(id, true, entryOf)
}

// record writes the learner's entry that entryOf gives from the course's journal and its widgets,
// while no call runs, and, if calls, calls the model on it.
func (t *Tutor) record(id string, calls bool, entryOf func([]journal.Entry, *widget.Widgets) (string, any, error)) (journal.Entry, error) {
	if !t.store.Has(id) {
		return journal.Entry{}, course.ErrNotFound
	}
	r := t.room(id)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleted {
		return journal.Entry{}, course.ErrNotFound
	}
	if r.call != 0 {
		return journal.Entry{}, ErrBusy
	}
	if err := t.open(); err != nil {
		return journal.Entry{}, err
	}
	// Taken before it is read: what another gradus wrote is in what the action is checked against.
	if err := t.take(id, r); err != nil {
		return journal.Entry{}, err
	}
	entries, err := t.store.Entries(id)
	if err != nil {
		return journal.Entry{}, err
	}
	widgets, err := widget.Read(entries)
	if err != nil {
		return journal.Entry{}, err
	}
	typ, data, err := entryOf(entries, widgets)
	if err != nil {
		return journal.Entry{}, err
	}
	entry, err := t.append(id, r, journal.Learner, typ, data)
	if err != nil {
		return journal.Entry{}, err
	}
	if calls {
		t.startOrSay(id, r, entry.Seq)
	}
	return entry, nil
}

// input is the input of a call of a tool as the journal keeps it: JSON as the model gave it, an
// empty one as an empty object, and one that is no JSON as a string of it, since an entry holds
// JSON alone.
func input(raw json.RawMessage) json.RawMessage {
	switch {
	case len(raw) == 0:
		return json.RawMessage("{}")
	case json.Valid(raw):
		return raw
	}
	quoted, _ := json.Marshal(string(raw))
	return quoted
}

// startOrSay starts the call caused by the entry, or says on the log why it could not; r's lock
// is held. The entry that called the model stays in the journal with no call after it, and the
// watchers are told that no call is under way: no entry says so.
func (t *Tutor) startOrSay(id string, r *room, cause int64) {
	if err := t.start(id, r, cause); err != nil {
		// A course being deleted is not to be written to again.
		if !r.deleted {
			t.logf("gradus: the model was not called in the course %s: %v — write to the tutor again", id, err)
		}
		r.send(Call{})
	}
}

// Take takes the course with the id for this gradus, as the learner's actions in it do (course.Store.Take):
// for what acts in the course and writes nothing into its journal, as the start of its container. A course
// another gradus has is course.ErrElsewhere.
func (t *Tutor) Take(id string) error {
	if !t.store.Has(id) {
		return course.ErrNotFound
	}
	r := t.room(id)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleted {
		return course.ErrNotFound
	}
	return t.take(id, r)
}

// take takes the course for this gradus, unless it has it, and gives its watchers what another gradus
// wrote into it since they came, and the containers its kit, which may be another by now; r's lock is held.
func (t *Tutor) take(id string, r *room) error {
	taken, err := t.store.Take(id)
	if err != nil || !taken {
		return err
	}
	entries, err := t.store.Entries(id)
	if err != nil {
		// What reads the journal next says why; the watchers come again for what they missed.
		for w := range r.watchers {
			r.drop(w)
		}
		return nil
	}
	for w := range r.watchers {
		r.catchUp(w, entries)
	}
	if widgets, err := widget.Read(entries); err == nil && t.containers != nil {
		kit, _ := widgets.Kit()
		t.containers.Rekit(id, kit)
	}
	return nil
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
	if r.deleted {
		return course.ErrNotFound
	}
	// The count of calls grows under the same lock as Wait stops it, so that Wait never misses one.
	t.mu.Lock()
	if t.stopping {
		t.mu.Unlock()
		return ErrStopping
	}
	t.calls.Add(1)
	// The call keeps the provider it starts with, the one its start names, whatever is chosen
	// while it runs.
	p := t.provider
	t.mu.Unlock()
	entry, err := t.append(id, r, journal.Gradus, TypeCallStarted, CallStarted{Cause: cause, Provider: p.Name()})
	if err != nil {
		t.calls.Done()
		return err
	}
	r.call = entry.Seq
	r.partial.Reset()
	// The call runs in a context of its own, so that the course's deletion interrupts it alone.
	ctx, cancel := context.WithCancel(t.ctx)
	r.cancel, r.done = cancel, make(chan struct{})
	go t.run(ctx, id, r, entry.Seq, p)
	return nil
}

// run is the call of the course numbered call, in ctx, from the context to its end written.
func (t *Tutor) run(ctx context.Context, id string, r *room, call int64, p provider.Provider) {
	defer t.calls.Done()
	c := &running{tutor: t, ctx: ctx, provider: p, id: id, room: r, call: call}
	err := c.do()
	c.cut = err != nil && ctx.Err() != nil
	if err == nil {
		err = c.lost
	}
	if err == nil && len(c.tools) > 0 {
		// A provider gives the result of each call of a tool; the context of the next call makes
		// one up for a call that has none, and this call did not go as it should.
		err = &provider.FailedError{Detail: "the provider gave no result of a call of a tool the model made"}
	}
	c.end(err)
}

// running is a call under way.
type running struct {
	tutor *Tutor
	// ctx is the call's, which the course's deletion cancels.
	ctx      context.Context
	provider provider.Provider
	id       string
	room     *room
	call     int64
	started  provider.Started
	// lost is the first failure to write what the model said or did into the journal, or a result
	// of a tool the provider gave for no call of it: the call ends with it, since the journal no
	// longer holds all of the call.
	lost error
	// tools are the call's calls of tools by the ids the provider gave them, until their results are
	// written.
	tools map[string]used
	// usage is the tokens the provider reported so far, added up; nil while it has reported none.
	usage *provider.Usage
	// drafted says that the call wrote a draft of a kit, which stays whatever the call ends with.
	drafted bool
	// dropped says that the provider said something once the course's deletion had begun, which is not
	// written; cut that the call was still running when the deletion interrupted it.
	dropped, cut bool
}

// used is a call of a tool: the seq of its entry, and the tool's name.
type used struct {
	seq  int64
	name string
}

func (c *running) do() error {
	t := c.tutor
	entries, err := t.store.Entries(c.id)
	if err != nil {
		return err
	}
	folder := t.store.Folder(c.id)
	// The kits are those of one moment for the whole of the call: what it is told and what its tools
	// take are of the same.
	req, err := request(folder, t.execution, t.kits.Now(), entries, t.system, t.now())
	if err != nil {
		return err
	}
	// An engine runs the tools in gradus's MCP server, which builds them from the same journal, up
	// to this call's start (entry 32), and gives the engine those of this request.
	names := make([]string, len(req.Tools))
	for i, tool := range req.Tools {
		names[i] = tool.Name
	}
	req.Server = toolset.Server{Folder: folder, Call: c.call, Gradus: t.execution.Gradus, Tools: names}.Args()
	return c.provider.Call(c.ctx, req, c.take)
}

// take is what the provider says during the call. Once the course's deletion has begun, nothing of it is written or
// sent: the call is being interrupted, and its course erased.
func (c *running) take(event provider.Event) {
	t, r := c.tutor, c.room
	switch e := event.(type) {
	case provider.Started:
		c.started = e
	case provider.Delta:
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.deleted {
			c.dropped = true
			return
		}
		r.partial.WriteString(e.Text)
		r.send(Delta{Call: c.call, Text: e.Text})
	case provider.Message:
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.deleted {
			c.dropped = true
			return
		}
		r.partial.Reset()
		// Once a message is lost, none after it is written: the journal would hold the call's
		// messages with a hole in them, and the next call would be given that conversation.
		if c.lost != nil {
			return
		}
		if _, err := t.append(c.id, r, journal.Model, TypeCallMessage, CallMessage{Call: c.call, Text: e.Text}); err != nil {
			c.lost = fmt.Errorf("the model's message could not be written into the journal: %w", err)
		}
	case provider.ToolUse:
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.deleted {
			c.dropped = true
			return
		}
		if c.lost != nil {
			return
		}
		entry, err := t.append(c.id, r, journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: e.Name, Input: input(e.Input)})
		if err != nil {
			c.lost = fmt.Errorf("the model's call of %s could not be written into the journal: %w", e.Name, err)
			return
		}
		if c.tools == nil {
			c.tools = map[string]used{}
		}
		c.tools[e.ID] = used{entry.Seq, e.Name}
	case provider.ToolResult:
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.deleted {
			c.dropped = true
			return
		}
		if c.lost != nil {
			return
		}
		tool, ok := c.tools[e.ID]
		if !ok {
			c.lost = fmt.Errorf("the provider gave a result of the call of a tool %q, which the model did not make", e.ID)
			return
		}
		delete(c.tools, e.ID)
		result := widget.Result{Call: c.call, Tool: tool.seq, Text: e.Text, Failed: e.Failed}
		if tool.name == draft.ShowName && !e.Failed {
			// gradus makes the card itself, whichever process ran the tool, of the files as they are now.
			result.Card = draft.Card(kits.NewDrafts(t.store.Folder(c.id), t.kits.Now()), e.Text)
		}
		c.drafted = c.drafted || tool.name == draft.WriteName && !e.Failed
		if _, err := t.append(c.id, r, journal.Gradus, widget.TypeResult, result); err != nil {
			c.lost = fmt.Errorf("the result of a tool could not be written into the journal: %w", err)
		}
	case provider.Quota:
		t.share(e)
	case provider.Usage:
		all := e
		if c.usage != nil {
			all = c.usage.Add(e)
		}
		c.usage = &all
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
// learner can do about a call that did not answer. Of a call the course's deletion interrupted
// nothing is written and nothing said, since its course is being erased: its end is kept, in case the
// course is given back — its own, if it had come to it before the deletion.
func (c *running) end(err error) {
	t, r := c.tutor, c.room
	r.mu.Lock()
	defer r.mu.Unlock()
	partial := r.partial.String()
	r.call = 0
	r.partial.Reset()
	r.cancel()
	close(r.done)
	r.cancel, r.done = nil, nil
	ended := CallEnded{Call: c.call, Model: c.started.Model, Version: c.started.Version, Outcome: outcomeOf(t.ctx, err), Usage: c.usage}
	if ended.Outcome != OutcomeAnswered {
		ended.Detail = err.Error()
	}
	if r.deleted {
		r.cut = &interrupted{ended: ended, drafted: c.drafted}
		if c.cut || c.dropped {
			r.cut.partial, r.cut.ended.Outcome = partial, OutcomeInterrupted
		}
		r.send(Call{})
		return
	}
	t.ended(c.id, r, ended, c.drafted)
}

// ended writes the end of a call into the course's journal, and says on the log what the learner can do
// about one that did not answer; drafted says that it wrote a draft of a kit. r's lock is held.
func (t *Tutor) ended(id string, r *room, ended CallEnded, drafted bool) {
	if ended.Outcome != OutcomeAnswered {
		t.logf("gradus: the call of the model in the course %s: %s — %s", id, ended.Detail, ended.Outcome.advice(drafted))
	}
	if _, err := t.append(id, r, journal.Gradus, TypeCallEnded, ended); err != nil {
		t.logf("gradus: the end of the call in the course %s is not in its journal: %v", id, err)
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
