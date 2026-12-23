// Package lesson is the course's lesson (DECISIONS.md, entry 32): the model opens one on a node of
// the route with start_lesson — the card of the lesson in the course's chat, its theory and its
// task, and a folder of its own in the course's workspace/, which gradus makes and the model writes
// the files of the task into with write_file. One lesson is open at a time: a new one replaces the
// open one, and a change of the route that removes the open lesson's node closes it.
//
// The lesson is a projection of the journal, as the route is: no entry of its own records it, a
// lesson opened is a call of a tool, as every call is (entry 29). The open lesson is the last
// start_lesson whose result did not fail and whose input meets this gradus's schema, while its
// node is in the route; since a key of the route is never given again, a node removed never comes
// back, and a lesson it closed stays closed. A verdict that the solution is right, give_verdict, and
// the learner's skip, lesson.skipped, close it too; the learner's check, lesson.checked, hands its
// solution in. A lesson opened with steps gives them as its tasks, one at a time (entry 40): the
// check, the verdict and the skip are on its current task, and it is closed on its last one.
// The last verdict a node took from its lessons is what is known of the learner on it, marked by
// gradus executed when a run it names checked the solution, else judged.
//
// gradus checks what keeps the learner's work whole — the node is in the route, the folder lies
// inside the workspace, is new, and neither holds nor lies inside an earlier lesson's folder —, not
// what the lesson teaches: that is the model's.
package lesson

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// Name is the name of the tool that opens a lesson.
const Name = "start_lesson"

// TypeAsked is the learner's: the action that continues the lesson, taken with no lesson open,
// which calls the model for the next lesson (entry 32). Its data is Asked.
const TypeAsked = "lesson.asked"

// Asked is the data of TypeAsked: nothing.
type Asked struct{}

// The refusals of a lesson asked for, and of the open lesson's folder read with none open.
var (
	ErrNoGoal = errors.New("the course's goal is not confirmed yet, and a lesson is taken on the route to it")
	ErrOpen   = errors.New("a lesson is open: «Продолжить урок» opens it and asks for no other")
	ErrClosed = errors.New("no lesson is open")
)

// SayAsked is a lesson asked for, as the learner's turn gives it to the model.
func SayAsked() string {
	return "Asked for the next lesson: «Продолжить урок»."
}

// description is what the tool is for, as the model is given it: what a lesson is and what gradus
// does with it, nothing of what to teach.
const description = "Open a lesson on a node of the course's route. The learner sees its card in the chat: title " +
	"names the task in a line, theory and task are text, drawn as your words are. steps, if you give them, are the " +
	"lesson's tasks in their order, each a thing the learner does, given one at a time: the learner sees task, and " +
	"under it the tasks done or skipped and the current one, the first that is neither, while the later ones are " +
	"hidden; «Проверить» hands in the current task, and your verdict is on it. With steps, task stands under " +
	"«Об уроке» above every task, from the first to the last, and a step's text is seen from when its task is current. " +
	"The node becomes the current " +
	"one. dir is the lesson's folder, counted from the course's workspace, named by you: gradus makes it, new, and " +
	"the learner works in it in the IDE beside the chat; write the files of the task into it with write_file, one call " +
	"each; the learner sees a file in the IDE from when it is written. A folder that is there already, or holds or lies inside an earlier lesson's folder, is refused. One lesson is " +
	"open at a time: a new one replaces the open one, and a change of the route that removes its node closes it. " +
	"previous is your summary of the lesson this one follows, however it closed, 2000 characters at most: once that " +
	"lesson is no longer the one before the current lesson, gradus gives it in short, as a line that holds the summary. " +
	"The result says whether the lesson is open, and if not, why."

//go:embed start_lesson.json
var rawSchema []byte

// startSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var startSchema = func() *schema.Schema {
	s, err := schema.Parse(rawSchema)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Name, err))
	}
	return s
}()

// compactSchema is the schema as the model is given it.
var compactSchema = func() json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, rawSchema); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Name, err))
	}
	return out.Bytes()
}()

// Lesson is a lesson opened: the seq of the call of the tool that opened it — 0 for one the call
// under way opened, whose entry is not read —, the node it is on, the line that names its task, its
// folder, relative to the workspace, with slashes, its theory and task, and the steps of its task,
// none when the model gave none.
type Lesson struct {
	Seq    int64    `json:"seq"`
	Node   string   `json:"node"`
	Title  string   `json:"title"`
	Dir    string   `json:"dir"`
	Theory string   `json:"theory"`
	Task   string   `json:"task"`
	Steps  []string `json:"steps,omitempty"`
}

// input is the input of the tool.
type input struct {
	Node     string   `json:"node"`
	Title    string   `json:"title"`
	Dir      string   `json:"dir"`
	Theory   string   `json:"theory"`
	Task     string   `json:"task"`
	Previous string   `json:"previous"`
	Steps    []string `json:"steps"`
}

// read checks the input against the schema and reads it.
func read(raw json.RawMessage) (input, error) {
	var in input
	if err := startSchema.Check(raw); err != nil {
		return in, err
	}
	err := json.Unmarshal(raw, &in)
	return in, err
}

// How a lesson was closed, as its history tells it: by a verdict that its solution is right,
// skipped, replaced by the next lesson opened while it was open, or by a change of the route that
// removed its node.
const (
	ClosedRight    = "right"
	ClosedSkipped  = "skipped"
	ClosedReplaced = "replaced"
	ClosedRoute    = "route"
)

// Opened is a lesson of the journal with its history: the verdicts on it, in order, each with the
// time of its result's entry and its task, the progress through its tasks (entry 40), and how it was
// closed — empty while it is open. removed says that a change of the route removed its node while
// nothing else had closed it: the lesson is closed so once nothing else closes it before the next
// lesson is opened, or the journal ends, as the projection, which knows the route as the journal
// leaves it alone, keeps it. node are the verdicts its node took from it, in order. Summary is the
// tutor's summary of it, the previous of the start_lesson that opened the lesson after it (entry
// 43), empty when that one gave none or no lesson follows it; previous is the summary its own
// start_lesson gave of the lesson before it.
type Opened struct {
	Lesson
	Verdicts []Given
	Progress
	Closed   string
	Summary  string
	removed  bool
	node     []route.Verdict
	previous string
}

// clone is o with slices of its own.
func (o Opened) clone() Opened {
	o.Verdicts = slices.Clone(o.Verdicts)
	o.Steps = slices.Clone(o.Steps)
	o.Progress = o.Progress.clone()
	o.node = slices.Clone(o.node)
	return o
}

// Lessons are the lessons of a course, on its route: the last one opened, whether it is closed, the
// progress through its tasks, the folders of all, the last verdict on the lessons of each node, and
// the lessons of the journal with their history. It is safe to use from several goroutines.
type Lessons struct {
	graph *route.Graph

	mu       sync.Mutex
	last     *Lesson
	closed   bool
	progress Progress
	dirs     []string
	verdicts map[string]route.Verdict
	history  []Opened
}

// Read are the lessons of a course's journal, on its route, the graph the same journal leaves: each
// start_lesson and give_verdict whose result did not fail and whose input meets this gradus's
// schema, and each lesson.skipped. A call whose input it refuses, written by another gradus, is
// passed over, as a widget whose input no longer meets its schema is not shown (entry 29). An entry
// of a call, a result or a skip whose data cannot be read fails it.
//
// A lesson is opened at its result, and the lessons are in the order of the calls that opened them:
// the last one opened is that of the latest call, and one whose result comes after that of a later
// call is closed, replaced by it — the provider may give the results of the calls of one call of the
// model in another order than they were made, and the cards stand in the chat where their calls
// are. A verdict is on the lesson its
// result names by the lesson's folder, which is that lesson's alone (VerdictFolder), not on the last
// one opened before it: the provider may give the results of the calls of one call of the model in
// another order than gradus ran them, and a verdict on a lesson the same call opened may come before
// that lesson's result. A result that names no folder, written by an earlier gradus, is on the last
// lesson opened while it is not closed. A change of the route that the graph says it applied, and
// that removes a lesson's node, closes the lesson in its history, whichever of the two results comes
// first.
func Read(entries []journal.Entry, graph *route.Graph) (*Lessons, error) {
	r := NewReader(graph.Applied)
	for _, entry := range entries {
		if err := r.Add(entry); err != nil {
			return nil, err
		}
	}
	return r.Lessons(graph), nil
}

// Reader reads the lessons entry by entry, as Read reads a journal whole, for the lessons as the
// journal left them at several points of it: one walk of the journal gives them all.
type Reader struct {
	l *reading
	// calls are the calls of the tools the lessons are read from whose results are not read yet.
	calls map[int64]widget.ToolCall
}

// NewReader is a reader before the first entry of a journal. applied says whether a call of
// change_route changed the route, as route.Graph.Applied does; it is asked at the result of the
// call, so a route.Reader that gives it reads each entry before this reader does.
func NewReader(applied func(seq int64) bool) *Reader {
	l := &reading{Lessons: &Lessons{}, applied: applied, removed: map[string]bool{}, pending: map[string][]given{}}
	return &Reader{l: l, calls: map[int64]widget.ToolCall{}}
}

// Add reads the next entry of the journal. After an error the reader is not used again.
func (r *Reader) Add(entry journal.Entry) error {
	switch entry.Type {
	case widget.TypeTool:
		var data widget.ToolCall
		if err := decode(entry, &data); err != nil {
			return err
		}
		if data.Name == Name || data.Name == VerdictName || data.Name == route.Name {
			r.calls[entry.Seq] = data
		}
	case widget.TypeResult:
		var data widget.Result
		if err := decode(entry, &data); err != nil {
			return err
		}
		call, ok := r.calls[data.Tool]
		delete(r.calls, data.Tool)
		if ok && !data.Failed {
			r.l.replay(data.Tool, call, data.Text, entry.At)
		}
	case TypeSkipped:
		var data Skipped
		if err := decode(entry, &data); err != nil {
			return err
		}
		r.l.skip(data.Lesson, data.Step)
	}
	return nil
}

// Lessons are the lessons as the entries read so far leave them, on graph, the route the same
// entries leave, a copy of their own: the entries read after them do not change them.
func (r *Reader) Lessons(graph *route.Graph) *Lessons {
	l := &Lessons{graph: graph, last: r.l.last, closed: r.l.closed, dirs: slices.Clone(r.l.dirs)}
	l.history = make([]Opened, len(r.l.history))
	// The last verdict the lessons of each node gave it, in the order of the lessons and of their
	// verdicts.
	l.verdicts = map[string]route.Verdict{}
	for i, h := range r.l.history {
		l.history[i] = h.clone()
		for _, v := range h.node {
			l.verdicts[h.Node] = v
		}
	}
	// The last lesson opened is the last of the history.
	if n := len(l.history); n > 0 {
		l.progress = l.history[n-1].Progress.clone()
	}
	return l
}

// reading is the lessons as a Reader reads them, on no route, with what it keeps while it reads:
// which changes of the route were applied, the keys of the nodes that those read so far removed, and
// the verdicts whose results named the folder of a lesson whose own result is not read yet, by the
// folder.
type reading struct {
	*Lessons
	applied func(seq int64) bool
	removed map[string]bool
	pending map[string][]given
}

// replay applies the call of a tool numbered seq, whose result, text, did not fail and was written
// at, as Read reads it, and keeps the history of the lessons; the lessons are not shared yet. A
// verdict whose input is read here is one gradus kept, its runs checked.
func (l *reading) replay(seq int64, call widget.ToolCall, text string, at time.Time) {
	switch call.Name {
	case Name:
		in, err := read(call.Input)
		if err != nil {
			return
		}
		lesson := Lesson{Seq: seq, Node: in.Node, Title: in.Title, Dir: clean(in.Dir), Theory: in.Theory, Task: in.Task, Steps: in.Steps}
		opened := Opened{Lesson: lesson, Progress: progressOf(len(in.Steps)), removed: l.removed[in.Node], previous: in.Previous}
		i := len(l.history)
		if l.last == nil || seq > l.last.Seq {
			l.close(l.ended())
			l.open(lesson)
			l.history = append(l.history, opened)
		} else {
			// Its call came before that of the last lesson opened, its result after: the later call
			// replaced it, or the route closed it.
			opened.Closed = ClosedReplaced
			if opened.removed {
				opened.Closed = ClosedRoute
			}
			l.dirs = append(l.dirs, lesson.Dir)
			i, _ = slices.BinarySearchFunc(l.history, seq, func(o Opened, seq int64) int { return cmp.Compare(o.Seq, seq) })
			l.history = slices.Insert(l.history, i, opened)
		}
		for _, g := range l.pending[lesson.Dir] {
			l.verdict(i, g)
		}
		delete(l.pending, lesson.Dir)
	case VerdictName:
		in, err := readKeptVerdict(call.Input)
		if err != nil {
			return
		}
		g := given{Given: Given{Verdict: route.Verdict{Passed: in.Passed, Mark: keptMark(in, text)}}, steps: in.Steps}
		g.At = at
		g.Task, _, _ = VerdictTask(text)
		dir, named := VerdictFolder(text)
		switch {
		case !named && l.last != nil && !l.closed:
			l.verdict(len(l.history)-1, g)
		case named:
			if i := l.lessonIn(dir); i >= 0 {
				l.verdict(i, g)
			} else {
				l.pending[dir] = append(l.pending[dir], g)
			}
		}
	case route.Name:
		brief, err := route.BriefOf(call.Input)
		if err != nil || !l.applied(seq) {
			return
		}
		for _, key := range brief.Remove {
			l.removed[key] = true
		}
		if l.last != nil && slices.Contains(brief.Remove, l.last.Node) {
			l.history[len(l.history)-1].removed = true
		}
	}
}

// lessonIn is the index in the history of the lesson whose folder is dir, -1 if none is: a folder is
// one lesson's alone.
func (l *reading) lessonIn(dir string) int {
	for i := len(l.history) - 1; i >= 0; i-- {
		if l.history[i].Dir == dir {
			return i
		}
	}
	return -1
}

// given is a verdict as its call and its result gave it: the verdict and its task, and the marks of
// the steps of the lesson's task that an earlier gradus's verdict gave, none when the call gave none.
type given struct {
	Given
	steps []bool
}

// verdict keeps the verdict in the history of the lesson numbered i, as take applies it: the marks of
// an earlier gradus's verdict when there is one for each step of the lesson's task — its tool refused
// others, so a call that gives another number is not of a gradus —, the progress through the tasks,
// and the verdict the node takes. A verdict that closes the lesson closed it when it was given, before
// the next lesson was opened or a change of the route closed it, whichever result the journal holds
// first; a lesson skipped stays skipped.
func (l *reading) verdict(i int, g given) {
	h := &l.history[i]
	h.Verdicts = append(h.Verdicts, g.Given)
	closed, node := take(&h.Progress, len(h.Steps), g.Given, g.steps)
	if node != nil {
		h.node = append(h.node, *node)
	}
	if closed == "" {
		return
	}
	if i == len(l.history)-1 {
		l.closed = true
	}
	if h.Closed != ClosedSkipped {
		h.Closed = closed
	}
}

// close says in the history how the last lesson opened was closed, unless it was closed before; l
// is not shared yet.
func (l *Lessons) close(how string) {
	if n := len(l.history); n > 0 && l.history[n-1].Closed == "" {
		l.history[n-1].Closed = how
	}
}

// ended is how the last lesson opened is closed when another is opened while nothing else closed it:
// by the route, if a change removed its node, else replaced.
func (l *Lessons) ended() string {
	if n := len(l.history); n > 0 && l.history[n-1].removed {
		return ClosedRoute
	}
	return ClosedReplaced
}

// All are the lessons of the journal Read read, with their history, in the order of the calls
// that opened them, which is where each begins in the journal. The one left open, if any, is the last
// one and the open one; a lesson the call under way opens is not among them. Each but the last has
// the summary the lesson after it gave of it, if it gave one.
func (l *Lessons) All() []Opened {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Opened, len(l.history))
	for i, h := range l.history {
		h = h.clone()
		if h.Closed == "" && h.removed {
			h.Closed = ClosedRoute
		}
		out[i] = h
	}
	slices.SortStableFunc(out, func(a, b Opened) int { return cmp.Compare(a.Seq, b.Seq) })
	for i := 1; i < len(out); i++ {
		out[i-1].Summary = out[i].previous
	}
	return out
}

// ProgressOf is the progress through the tasks of the lesson opened by the call of the tool numbered
// seq (entry 40): no marks for a lesson of no steps, or one the journal Read read does not hold.
func (l *Lessons) ProgressOf(seq int64) Progress {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, h := range l.history {
		if h.Seq == seq {
			return h.Progress.clone()
		}
	}
	return Progress{}
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}

// clean is a folder of a lesson as it is kept: cleaned, with slashes.
func clean(dir string) string {
	return filepath.ToSlash(filepath.Clean(filepath.FromSlash(dir)))
}

// overlap says whether two folders of lessons are one, or one lies inside the other: a lesson's
// folder that holds an earlier one, made anew after the learner deleted its parents, would let the
// new lesson write into the earlier one's. Folders are compared in one case, since the learner's
// disk may not tell cases apart, as macOS's does not: on one that does, a name in another case is
// refused too, and the model names another folder.
func overlap(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return a == b || workspace.Within(a, b) || workspace.Within(b, a)
}

// open makes the lesson the open one; l's lock is held, or l is not shared yet.
func (l *Lessons) open(lesson Lesson) {
	l.last = &lesson
	l.closed = false
	l.progress = progressOf(len(lesson.Steps))
	l.dirs = append(l.dirs, lesson.Dir)
}

// Open is the open lesson, if one is: the last one opened, while it is not closed — by a verdict
// that its solution is right, or skipped — and its node is in the route.
func (l *Lessons) Open() (Lesson, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.openLocked()
}

// openLocked is Open; l's lock is held.
func (l *Lessons) openLocked() (Lesson, bool) {
	if l.last == nil || l.closed || !l.graph.Has(l.last.Node) {
		return Lesson{}, false
	}
	return *l.last, true
}

// Dir is the open lesson's folder, relative to the workspace, or empty with no lesson open: where
// write_file writes (package workspace).
func (l *Lessons) Dir() string {
	open, _ := l.Open()
	return open.Dir
}

// Begun says whether a lesson was ever opened in the course.
func (l *Lessons) Begun() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.last != nil
}

// Say is the open lesson as gradus tells the model of it, after the route (entry 32): its id, its
// node, the line of its task and its folder, as JSON; or that none is open.
func (l *Lessons) Say() string {
	l.mu.Lock()
	open, ok := l.openLocked()
	progress := l.progress.clone()
	l.mu.Unlock()
	if !ok {
		return "No lesson is open."
	}
	told := struct {
		Lesson  string `json:"lesson"`
		Node    string `json:"node"`
		Title   string `json:"title"`
		Dir     string `json:"dir"`
		Task    int    `json:"task,omitempty"`
		Tasks   int    `json:"tasks,omitempty"`
		Skipped []int  `json:"skipped,omitempty"`
	}{Lesson: widget.ID(open.Seq), Node: open.Node, Title: open.Title, Dir: open.Dir}
	if task := progress.Task(); task > 0 {
		told.Task, told.Tasks = task, len(open.Steps)
		for i, skipped := range progress.Skipped {
			if skipped {
				told.Skipped = append(told.Skipped, i+1)
			}
		}
	}
	return "The open lesson, as JSON — the id of the call that opened it, its node, its task in a line and its " +
		"folder in the workspace; for a lesson of steps, its tasks, the current task by its number from 1, how many " +
		"there are, and those the learner skipped, the tasks before the current one being done or skipped:\n" + plain(told)
}

// Tool is start_lesson on these lessons, in the course's workspace, absolute: its schema, and its
// Run, which opens the lesson, makes its folder and keeps it open, so that a later call of the same
// call of the model writes into it.
func (l *Lessons) Tool(workspaceDir string) provider.Tool {
	return provider.Tool{
		Name:        Name,
		Description: description,
		Schema:      compactSchema,
		Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			lesson, err := l.start(workspaceDir, raw)
			if err != nil {
				return "No lesson is opened: " + err.Error() + ".", true
			}
			return fmt.Sprintf("The lesson is open on the node %q, in the folder %s of the workspace: write the files "+
				"of its task there with write_file.", lesson.Node, lesson.Dir), false
		},
	}
}

// makeDir makes the folder of a lesson, as workspace.MakeDir does: a test sees what runs while it is
// made.
var makeDir = workspace.MakeDir

// start opens the lesson the input gives, or says why not, and nothing is made. The node is
// checked, the folder made and the lesson opened under the lock of the lessons and that of the
// route together: a change of the route that runs at the same time comes before them or after,
// never between, so a lesson is opened on a node that is in the route when it opens.
func (l *Lessons) start(workspaceDir string, raw json.RawMessage) (Lesson, error) {
	in, err := read(raw)
	if err != nil {
		return Lesson{}, err
	}
	// The lock is held while the folder is made: two lessons opened at once do not both take it.
	l.mu.Lock()
	defer l.mu.Unlock()
	var lesson Lesson
	err = l.graph.Hold(in.Node, func() error {
		dir := clean(in.Dir)
		if i := slices.IndexFunc(l.dirs, func(earlier string) bool { return overlap(earlier, dir) }); i >= 0 {
			return fmt.Errorf("%q is, holds or lies in the folder of an earlier lesson, %q, which is not written again", in.Dir, l.dirs[i])
		}
		made, err := makeDir(workspaceDir, in.Dir)
		if err != nil {
			return err
		}
		lesson = Lesson{Node: in.Node, Title: in.Title, Dir: made, Theory: in.Theory, Task: in.Task, Steps: in.Steps}
		l.open(lesson)
		return nil
	})
	return lesson, err
}
