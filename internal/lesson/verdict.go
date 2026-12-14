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
// it, and its folder as it was then.
type Checked struct {
	Lesson int64 `json:"lesson"`
	workspace.Snapshot
}

// Skipped is the data of TypeSkipped: the lesson, by the seq of the call of the tool that opened it.
type Skipped struct {
	Lesson int64 `json:"lesson"`
}

// ErrAnother refuses the check and the skip of a lesson that is not the open one: a page left open
// while the lesson was replaced or closed.
var ErrAnother = errors.New("the lesson named is not the open one: it was replaced or closed since")

// ErrFolder refuses the check when the open lesson's folder cannot be read as read_file reads: a
// link on the way to it, a file in its place, a folder the learner may not read.
var ErrFolder = errors.New("the lesson's folder cannot be read")

// SayChecked is the solution handed in, as the learner's turn gives it to the model: the lesson,
// and the snapshot of its folder as JSON.
func SayChecked(c Checked) string {
	snapshot := plain(c.Snapshot)
	return "Asked to check the solution of the lesson " + widget.ID(c.Lesson) + ": «Проверить». The files of its " +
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
	return "Asked to check the solution of the lesson " + widget.ID(c.Lesson) + ": «Проверить». The files of its " +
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

// SaySkipped is the lesson skipped, as the learner's turn gives it to the model.
func SaySkipped(s Skipped) string {
	return "Skipped the lesson " + widget.ID(s.Lesson) + ": «Пропустить». The lesson is closed."
}

// verdictDescription is what the tool is for, as the model is given it: what a verdict records and
// what gradus does with it, nothing of how to verify.
const verdictDescription = "Give the verdict on the solution of the open lesson: passed, whether it is right, and " +
	"runs, the ids of the runs of this call of yours it rests on, as the results of run say them, each run in the " +
	"lesson's folder or below it. gradus marks the verdict: executed when it names runs, judged when it names " +
	"none. A verdict that the solution is right closes the lesson; one that it is wrong leaves it open. steps, for a " +
	"lesson opened with steps, says of each step of its task, in their order, whether the solution shows it done: " +
	"the learner sees the steps marked so. What you say of it is your words. With no lesson open, an id that is no " +
	"run of this call or ran elsewhere, or steps that are not one for each step of the lesson's task, it is " +
	"refused, and you may give it again. The result says the verdict kept, the folder of the lesson it is on and its " +
	"mark, or why it was refused."

//go:embed give_verdict.json
var rawVerdictSchema []byte

// verdictSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var verdictSchema = func() *schema.Schema {
	s, err := schema.Parse(rawVerdictSchema)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", VerdictName, err))
	}
	return s
}()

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

// readVerdict checks the input against the schema and reads it.
func readVerdict(raw json.RawMessage) (verdictInput, error) {
	var in verdictInput
	if err := verdictSchema.Check(raw); err != nil {
		return in, err
	}
	err := json.Unmarshal(raw, &in)
	return in, err
}

// markOf is the mark of a verdict that names the runs: the runs are checked already.
func markOf(in verdictInput) route.Verdict {
	if len(in.Runs) > 0 {
		return route.Verdict{Passed: in.Passed, Mark: route.Executed}
	}
	return route.Verdict{Passed: in.Passed, Mark: route.Judged}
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
			v, dir, err := l.judge(raw, ran)
			if err != nil {
				return "No verdict is given: " + err.Error() + ".", true
			}
			right, closed := "wrong", "The lesson stays open."
			if v.Passed {
				right, closed = "right", "The lesson is closed."
			}
			return fmt.Sprintf("%s%s: the solution is %s, %s. %s", keptOn, plain(dir), right, v.Mark, closed), false
		},
	}
}

// keptOn begins the result of a verdict kept, before the folder of its lesson as a string of JSON.
const keptOn = "The verdict is kept on the lesson in the folder "

// VerdictFolder is the folder of the lesson, relative to the workspace, with slashes, that the
// result of a verdict kept names: a folder is one lesson's alone (entry 32), so it ties the verdict
// to its lesson whatever the order of the results in the journal. A result written by an earlier
// gradus names none.
func VerdictFolder(result string) (string, bool) {
	rest, ok := strings.CutPrefix(result, keptOn)
	if !ok {
		return "", false
	}
	var dir string
	if err := json.NewDecoder(strings.NewReader(rest)).Decode(&dir); err != nil {
		return "", false
	}
	return dir, true
}

// judge checks the verdict the input gives and keeps it on the open lesson, whose folder it gives,
// or says why not. The verdict has no time: its time is that of its result's entry, which is not
// written yet, and Read keeps it when it reads the journal (DECISIONS.md, entry 33). The route of
// this call was told to the model before it, so the verdict is not told with a date until the next
// call.
func (l *Lessons) judge(raw json.RawMessage, ran func(string) (workspace.Run, bool)) (route.Verdict, string, error) {
	in, err := readVerdict(raw)
	if err != nil {
		return route.Verdict{}, "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	open, ok := l.openLocked()
	if !ok {
		return route.Verdict{}, "", errors.New("no lesson is open, and a verdict is on the open lesson's solution")
	}
	switch {
	case len(in.Steps) > 0 && len(open.Steps) == 0:
		return route.Verdict{}, "", errors.New("the open lesson was opened with no steps, so a verdict marks none")
	case len(in.Steps) > 0 && len(in.Steps) != len(open.Steps):
		return route.Verdict{}, "", fmt.Errorf("the open lesson's task has %d steps, and steps marks %d: one mark each, in their order", len(open.Steps), len(in.Steps))
	}
	for _, id := range in.Runs {
		var run workspace.Run
		ok := false
		if ran != nil {
			run, ok = ran(id)
		}
		switch {
		case !ok:
			return route.Verdict{}, "", fmt.Errorf("%q is no run of this call: a verdict names the runs whose results it was given", id)
		case run.Dir != open.Dir && !workspace.Within(open.Dir, run.Dir):
			return route.Verdict{}, "", fmt.Errorf("the run %s ran in %q, not in the open lesson's folder, %q", id, run.Dir, open.Dir)
		}
	}
	v := markOf(in)
	l.give(open.Node, v)
	return v, open.Dir, nil
}

// give keeps the verdict on the open lesson, of the node: the node's last verdict, and a verdict
// that the solution is right closes the lesson; l's lock is held, or l is not shared yet.
func (l *Lessons) give(node string, v route.Verdict) {
	if l.verdicts == nil {
		l.verdicts = map[string]route.Verdict{}
	}
	l.verdicts[node] = v
	if v.Passed {
		l.closed = true
	}
}

// skip closes the lesson opened by the call of the tool numbered seq, if it is the last one
// opened; l's lock is held, or l is not shared yet.
func (l *Lessons) skip(seq int64) {
	if l.last != nil && l.last.Seq == seq {
		l.closed = true
		l.close(ClosedSkipped)
	}
}

// Named is the open lesson, if it is the one opened by the call of the tool numbered seq: with none
// open it fails with ErrClosed, and with another with ErrAnother.
func (l *Lessons) Named(seq int64) (Lesson, error) {
	open, ok := l.Open()
	switch {
	case !ok:
		return Lesson{}, ErrClosed
	case open.Seq != seq:
		return Lesson{}, ErrAnother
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
