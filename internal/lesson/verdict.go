package lesson

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// VerdictName is the name of the tool that gives the verdict on the open lesson.
const VerdictName = "give_verdict"

// The learner's entries of a lesson (DECISIONS.md, entry 32), each of which calls the model.
const (
	// TypeChecked is the learner's check: the solution of the open lesson handed in, with the
	// snapshot of its folder. Its data is Checked.
	TypeChecked = "lesson.checked"
	// TypeSkipped is the learner's skip: the open lesson closed with no verdict. Its data is
	// Skipped.
	TypeSkipped = "lesson.skipped"
)

// Checked is the data of TypeChecked: the lesson, by the seq of the call of the tool that opened
// it, the task handed in, its current one by its number from 1 — none for a lesson of no steps, and
// in an entry of an earlier gradus, which handed the lesson in whole (entry 40) —, and its folder as
// it was then.
type Checked struct {
	Lesson int64 `json:"lesson"`
	Step   int   `json:"step,omitempty"`
	workspace.Snapshot
}

// Skipped is the data of TypeSkipped: the lesson, by the seq of the call of the tool that opened it,
// and the task skipped, its current one by its number from 1 — none for a lesson of no steps, and in
// an entry of an earlier gradus, which skipped the lesson whole (entry 40).
type Skipped struct {
	Lesson int64 `json:"lesson"`
	Step   int   `json:"step,omitempty"`
}

// ErrAnother refuses the check and the skip of a lesson that is not the open one: a page left open
// while the lesson was replaced or closed.
var ErrAnother = errors.New("the lesson named is not the open one: it was replaced or closed since")

// ErrAnotherTask refuses the check and the skip of a task that is not the open lesson's current one:
// a page left open while a verdict or a skip moved the lesson on.
var ErrAnotherTask = errors.New("the task named is not the open lesson's current one: the lesson moved on since")

// ErrFolder refuses the check when the open lesson's folder cannot be read as read_file reads: a
// link on the way to it, a file in its place, a folder the learner may not read.
var ErrFolder = errors.New("the lesson's folder cannot be read")

// SayChecked is the solution handed in, as the learner's turn gives it to the model: the lesson,
// and the snapshot of its folder as JSON.
func SayChecked(c Checked) string {
	snapshot := plain(c.Snapshot)
	return "Asked to check the solution of " + handed(c.Lesson, c.Step) + ": «Проверить». The files of its " +
		"folder as they were then, as JSON: files, each with its path, counted from the workspace, and its text; " +
		"omitted, the files whose text is not given — too large, not text, or a link — with their sizes; more, how " +
		"many files more the folder held, not named:\n" + snapshot
}

// SayCheckedShort is the solution handed in as an earlier lesson of a long course gives it to the
// model (DECISIONS.md, entry 33): the lesson, and the files of the snapshot by their paths and sizes
// alone, as JSON, after mark, which says what is left out: the bytes of text the snapshot held,
// which TextSize counts.
func SayCheckedShort(c Checked, mark string) string {
	files := make([]workspace.File, 0, len(c.Files)+len(c.Omitted))
	for _, f := range c.Files {
		files = append(files, workspace.File{Path: f.Path, Size: int64(len(f.Text))})
	}
	files = append(files, c.Omitted...)
	listing := plain(struct {
		Files []workspace.File `json:"files"`
		More  int              `json:"more"`
	}{files, c.More})
	return "Asked to check the solution of " + handed(c.Lesson, c.Step) + ": «Проверить». The files of its " +
		"folder then, each with its path, counted from the workspace, and its size; more, how many files more the " +
		"folder held, not named. Their text " + mark + "\n" + listing
}

// TextSize is how many bytes of text the snapshot holds.
func TextSize(s workspace.Snapshot) int {
	n := 0
	for _, f := range s.Files {
		n += len(f.Text)
	}
	return n
}

// plain is v as JSON for the model to read: <, > and & as they are, not escaped for HTML, since the
// text holds code — a channel's <- among it.
func plain(v any) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(v)
	return strings.TrimSuffix(out.String(), "\n")
}

// handed is what the learner handed in or skipped, as their turn names it: the task numbered step of
// the lesson, or the lesson whole with no step.
func handed(lesson int64, step int) string {
	if step > 0 {
		return fmt.Sprintf("the task %d of the lesson %s", step, widget.ID(lesson))
	}
	return "the lesson " + widget.ID(lesson)
}

// SaySkipped is the lesson, or its task, skipped, as the learner's turn gives it to the model.
func SaySkipped(s Skipped) string {
	if s.Step > 0 {
		return "Skipped " + handed(s.Lesson, s.Step) + ": «Пропустить». The next task is current, or, after the " +
			"last one, the lesson is closed."
	}
	return "Skipped the lesson " + widget.ID(s.Lesson) + ": «Пропустить». The lesson is closed."
}

// verdictDescription is what the tool is for, as the model is given it: what a verdict records and
// what gradus does with it, nothing of how to verify.
const verdictDescription = "Give the verdict on the solution of the open lesson: passed, whether it is right, and " +
	"runs, the ids of the runs of this call of yours it rests on, as the results of run say them, each run in the " +
	"lesson's folder or below it. gradus marks the verdict: executed when it names a run of a command that checks, " +
	"judged when it names none, or only runs of commands that only read, as run says of them. On a lesson opened with steps, its tasks, the verdict is on the current task: one that it is right marks " +
	"it done and makes the next one current, and on the last one closes the lesson; one that it is wrong leaves it " +
	"current. On a lesson of no steps, a verdict that the solution is right closes the lesson; one that it is wrong " +
	"leaves it open. What you say of it is your words. With no lesson open, or an id that is no run of this call or " +
	"ran elsewhere, it is refused, and you may give it again. The result says the verdict kept, the folder of the " +
	"lesson it is on, the task, and its mark, or why it was refused."

//go:embed give_verdict.json
var rawVerdictSchema []byte

// verdictSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var verdictSchema = parseVerdictSchema(rawVerdictSchema)

// rawMarksSchema is the schema of the tool as an earlier gradus gave it (entry 32, the steps of a
// task): a verdict on the lesson whole that marked each step of its task, which the journal of a
// course begun then holds, read there alone (entry 40).
//
//go:embed give_verdict_marks.json
var rawMarksSchema []byte

// marksSchema is rawMarksSchema, read once.
var marksSchema = parseVerdictSchema(rawMarksSchema)

// parseVerdictSchema reads a schema of the tool: one that cannot be read is a fault of gradus, found
// by its first test.
func parseVerdictSchema(raw []byte) *schema.Schema {
	s, err := schema.Parse(raw)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", VerdictName, err))
	}
	return s
}

// compactVerdictSchema is the schema as the model is given it.
var compactVerdictSchema = func() json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, rawVerdictSchema); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", VerdictName, err))
	}
	return out.Bytes()
}()

// verdictInput is the input of the tool.
type verdictInput struct {
	Passed bool     `json:"passed"`
	Runs   []string `json:"runs"`
	Steps  []bool   `json:"steps"`
}

// readVerdict checks the input against the schema the model is given and reads it.
func readVerdict(raw json.RawMessage) (verdictInput, error) {
	return readVerdictBy(verdictSchema, raw)
}

// readKeptVerdict reads the input of a verdict the journal holds: by the schema the model is given,
// or by that of an earlier gradus, whose verdict marked the steps of the lesson's task.
func readKeptVerdict(raw json.RawMessage) (verdictInput, error) {
	in, err := readVerdictBy(verdictSchema, raw)
	if err != nil {
		return readVerdictBy(marksSchema, raw)
	}
	return in, nil
}

// readVerdictBy checks the input against the schema s and reads it.
func readVerdictBy(s *schema.Schema, raw json.RawMessage) (verdictInput, error) {
	var in verdictInput
	if err := s.Check(raw); err != nil {
		return in, err
	}
	err := json.Unmarshal(raw, &in)
	return in, err
}

// markOf is the mark of a verdict: executed when a run it names checked the solution, else judged.
func markOf(checked bool) string {
	if checked {
		return route.Executed
	}
	return route.Judged
}

// keptMark is the mark of a verdict the journal holds, whose result is result: the one the result says,
// since the runs it names do not say whether their commands only read, and the kit's list may say it
// otherwise by now; of a result that says none, by whether the verdict names runs.
func keptMark(in verdictInput, result string) string {
	if mark, ok := VerdictMark(result); ok {
		return mark
	}
	return markOf(len(in.Runs) > 0)
}

// VerdictTool is give_verdict on these lessons: its schema, and its Run, which checks the verdict
// against the open lesson and the runs of the call, which ran says by their ids, marks it and
// keeps it — a verdict that the solution is right closes the lesson.
func (l *Lessons) VerdictTool(ran func(id string) (workspace.Run, bool)) provider.Tool {
	return provider.Tool{
		Name:        VerdictName,
		Description: verdictDescription,
		Schema:      compactVerdictSchema,
		Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			j, err := l.judge(raw, ran)
			if err != nil {
				return "No verdict is given: " + err.Error() + ".", true
			}
			return j.say(), false
		},
	}
}

// judged is a verdict kept: the verdict, the folder of its lesson, the task it is on with how many
// the lesson has — none for a verdict on the lesson whole —, how it closed the lesson — empty if it
// did not —, and the task current after it.
type judged struct {
	route.Verdict
	dir      string
	task, of int
	closed   string
	next     int
}

// say is the verdict kept, as its result says it.
func (j judged) say() string {
	right := "wrong"
	if j.Passed {
		right = "right"
	}
	if j.task == 0 {
		closed := "The lesson stays open."
		if j.closed != "" {
			closed = "The lesson is closed."
		}
		return fmt.Sprintf("%s%s: the solution is %s, %s. %s", keptOn, plain(j.dir), right, j.Mark, closed)
	}
	var after string
	switch {
	case !j.Passed:
		after = "The task stays current."
	case j.closed == ClosedRight:
		after = "The task is done, and so is every task of the lesson: the lesson is closed."
	case j.closed == ClosedSkipped:
		after = "The task is done; every task is done or skipped, and the lesson is closed."
	default:
		after = fmt.Sprintf("The task is done; the task %d is current.", j.next)
	}
	return fmt.Sprintf("%s%s"+onTask+" the solution is %s, %s. %s", keptOn, plain(j.dir), j.task, j.of, right, j.Mark, after)
}

// keptOn begins the result of a verdict kept, before the folder of its lesson as a string of JSON;
// keptBare begins that of an earlier gradus, which named no folder.
const (
	keptOn   = "The verdict is kept on the lesson in the folder "
	keptBare = "The verdict is kept: "
)

// afterFolder is the result of a verdict kept after the folder it names, and the folder; not ok for one
// that names none.
func afterFolder(result string) (dir, after string, ok bool) {
	rest, ok := strings.CutPrefix(result, keptOn)
	if !ok {
		return "", "", false
	}
	decoder := json.NewDecoder(strings.NewReader(rest))
	if decoder.Decode(&dir) != nil {
		return "", "", false
	}
	return dir, rest[decoder.InputOffset():], true
}

// VerdictMark is the mark the result of a verdict kept says, executed or judged, whether it names the
// folder of its lesson or, an earlier gradus's, does not.
func VerdictMark(result string) (string, bool) {
	_, after, ok := afterFolder(result)
	if !ok {
		if after, ok = strings.CutPrefix(result, keptBare); !ok {
			return "", false
		}
	}
	// After the folder, or the task, comes "the solution is right, executed. …".
	_, after, _ = strings.Cut(after, "the solution is ")
	_, after, _ = strings.Cut(after, ", ")
	mark, _, _ := strings.Cut(after, ".")
	return mark, mark == route.Executed || mark == route.Judged
}

// VerdictFolder is the folder of the lesson, relative to the workspace, with slashes, that the
// result of a verdict kept names: a folder is one lesson's alone (entry 32), so it ties the verdict
// to its lesson whatever the order of the results in the journal. A result written by an earlier
// gradus names none.
func VerdictFolder(result string) (string, bool) {
	dir, _, ok := afterFolder(result)
	return dir, ok
}

// judge checks the verdict the input gives and keeps it on the open lesson, whose folder it gives,
// or says why not. The verdict has no time: its time is that of its result's entry, which is not
// written yet, and Read keeps it when it reads the journal (DECISIONS.md, entry 33). The route of
// this call was told to the model before it, so the verdict is not told with a date until the next
// call.
func (l *Lessons) judge(raw json.RawMessage, ran func(string) (workspace.Run, bool)) (judged, error) {
	in, err := readVerdict(raw)
	if err != nil {
		return judged{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	open, ok := l.openLocked()
	if !ok {
		return judged{}, errors.New("no lesson is open, and a verdict is on the open lesson's solution")
	}
	checked := false
	for _, id := range in.Runs {
		var run workspace.Run
		ok := false
		if ran != nil {
			run, ok = ran(id)
		}
		switch {
		case !ok:
			return judged{}, fmt.Errorf("%q is no run of this call: a verdict names the runs whose results it was given", id)
		case run.Dir != open.Dir && !workspace.Within(open.Dir, run.Dir):
			return judged{}, fmt.Errorf("the run %s ran in %q, not in the open lesson's folder, %q", id, run.Dir, open.Dir)
		}
		checked = checked || !run.Reads
	}
	j := judged{Verdict: route.Verdict{Passed: in.Passed, Mark: markOf(checked)}, dir: open.Dir}
	if task := l.progress.Task(); task > 0 {
		j.task, j.of = task, len(open.Steps)
	}
	j.closed = l.give(open, Given{Verdict: j.Verdict, Task: j.task})
	j.next = l.progress.Current() + 1
	return j, nil
}

// give keeps the verdict on the open lesson, on its task when it names one: the node takes it, or
// not, and it closes the lesson, or not, as take says; it gives how it closed the lesson, empty if it
// did not. l's lock is held.
func (l *Lessons) give(open Lesson, g Given) string {
	closed, node := take(&l.progress, len(open.Steps), g, nil)
	if node != nil {
		if l.verdicts == nil {
			l.verdicts = map[string]route.Verdict{}
		}
		l.verdicts[open.Node] = *node
	}
	if closed != "" {
		l.closed = true
	}
	return closed
}

// skip applies the learner's skip of the task numbered step — 0, the lesson whole — of the lesson
// opened by the call of the tool numbered seq, if it is the last one opened and is not closed; the
// skip closes it on its last task, or skipped whole. l is not shared yet.
func (l *Lessons) skip(seq int64, step int) {
	n := len(l.history)
	if l.last == nil || l.last.Seq != seq || l.closed || n == 0 {
		return
	}
	h := &l.history[n-1]
	if closed := skipTask(&h.Progress, len(h.Steps), step); closed != "" {
		l.closed = true
		l.close(closed)
	}
}

// Named is the open lesson, if it is the one opened by the call of the tool numbered seq and step is
// its current task, Progress.Task — 0 for a lesson of no steps —: with none open it fails
// with ErrClosed, with another with ErrAnother, and with another task with ErrAnotherTask.
func (l *Lessons) Named(seq int64, step int) (Lesson, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	open, ok := l.openLocked()
	switch {
	case !ok:
		return Lesson{}, ErrClosed
	case open.Seq != seq:
		return Lesson{}, ErrAnother
	}
	if step != l.progress.Task() {
		return Lesson{}, ErrAnotherTask
	}
	return open, nil
}

// Verdicts are the last verdicts on the lessons of each node, by the node's key; the time of each,
// as Read keeps it, is the node's date (DECISIONS.md, entry 33). A verdict given in the call under
// way has no time until its result is written to the journal: it takes the node's place with none,
// and keeps no date of the verdict it replaced.
func (l *Lessons) Verdicts() map[string]route.Verdict {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[string]route.Verdict, len(l.verdicts))
	for node, v := range l.verdicts {
		out[node] = v
	}
	return out
}
