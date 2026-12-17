package tutor

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// notShown is the result of a call of a tool that has none in the journal, as a crash of gradus
// between the two entries leaves it: every format pairs a call of a tool with its result.
const notShown = "gradus has no result of this call: nothing was shown."

// near is how many lessons before the current one a long course gives shortened rather than as a
// line (entry 33).
const near = 3

// tier is how the context gives an entry of the journal (entry 33).
type tier int

const (
	// whole: the course's opening, before the first lesson, and the current lesson.
	whole tier = iota
	// shortened: the lessons before the current one, as many as near, without their raw evidence.
	shortened
	// lined: an older lesson, as a line of gradus's and the learner's words.
	lined
)

// cut is the journal cut into the lessons of the projection of the lessons (package lesson): each
// lesson runs from the call of start_lesson that opened it up to the one that opened the next.
type cut []lesson.Opened

// of is the tier of the entry numbered seq and the index of its lesson, -1 in the opening. The
// lessons are in the order of their calls; the last one, the open one if one is, is whole.
func (c cut) of(seq int64) (tier, int) {
	i := sort.Search(len(c), func(i int) bool { return c[i].Seq > seq }) - 1
	switch {
	case i < 0 || i == len(c)-1 || c[i].Closed == "":
		return whole, i
	case i >= len(c)-1-near:
		return shortened, i
	}
	return lined, i
}

// index is the index of the lesson opened by the call numbered seq, -1 if no lesson is.
func (c cut) index(seq int64) int {
	return slices.IndexFunc(c, func(o lesson.Opened) bool { return o.Seq == seq })
}

// pathsBudget is how many characters of paths an older lesson's line names at most, so that a line
// stays a line whatever its paths; the files past it are counted, not named.
const pathsBudget = 300

// lessonPaths are the files of the lessons, by their index, that an older lesson's line names, so
// that read_file can read them (entry 33): those of its last check whose text it held, or with
// none, those of the calls of write_file in it that did not fail.
type lessonPaths struct {
	checked map[int]checkedFiles
	written map[int][]int64
	paths   map[int64]string
}

// checkedFiles are the files of a snapshot: the paths of those whose text it holds, which read_file
// reads, and how many more it had — named with their size alone, which may be a link or a file
// read_file refuses, or not named at all.
type checkedFiles struct {
	paths []string
	more  int
}

// check keeps the files of the snapshot of a check of the lesson i, in place of an earlier
// one's.
func (p lessonPaths) check(i int, snapshot workspace.Snapshot) {
	files := checkedFiles{paths: []string{}, more: len(snapshot.Omitted) + snapshot.More}
	for _, file := range snapshot.Files {
		files.paths = append(files.paths, file.Path)
	}
	p.checked[i] = files
}

// write keeps the path of the call of write_file numbered seq in the lesson i, with slashes and
// cleaned, as a snapshot has it; an input it cannot read names none.
func (p lessonPaths) write(i int, seq int64, input json.RawMessage) {
	var in struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(input, &in) != nil || in.Path == "" {
		return
	}
	p.written[i] = append(p.written[i], seq)
	p.paths[seq] = filepath.ToSlash(filepath.Clean(filepath.FromSlash(in.Path)))
}

// of are the paths the line of the lesson i names, each once, in order, as many as fit pathsBudget
// characters, and how many files more there are; a write whose result failed or is not in the
// journal wrote nothing.
func (p lessonPaths) of(i int, results map[int64]provider.Turn) ([]string, int) {
	files, checked := p.checked[i]
	if !checked {
		for _, seq := range p.written[i] {
			if result, ok := results[seq]; ok && !result.Result.Failed {
				files.paths = append(files.paths, p.paths[seq])
			}
		}
	}
	var once []string
	for _, path := range files.paths {
		if !slices.Contains(once, path) {
			once = append(once, path)
		}
	}
	named, size := 0, 0
	for _, path := range once {
		if size += utf8.RuneCountInString(path); size > pathsBudget {
			break
		}
		named++
	}
	return once[:named], len(once) - named + files.more
}

// request is the context of a call, put together from the course's journal (entries 29, 32 and 33):
// the system prompt, the conversation in order with the time of each turn, now, and the tools of
// the call, on the course in the folder. The request, the messages of the learner, the answers to
// the widgets, the goal confirmed, a lesson asked for, a solution handed in with the snapshot of its
// folder, a lesson skipped and the finish confirmed are the learner's turns; the messages of the model and its calls of
// tools the tutor's; the result of a call of a tool gradus's, under gradus's id of the call; the
// starts and ends of calls, and a line cut off that gradus set aside, are no turn. An entry of a type
// gradus does not know fails the call, as a line it cannot read fails the journal: the model would be
// given a conversation with a hole in it.
//
// The journal is cut by the lessons of the projection of the lessons, always, the same way for
// every provider (entry 33). The opening, before the first lesson, and the current lesson — the
// open one or, with none open, the last one opened — are given whole. The three lessons before the
// current one are given without their raw evidence: the text of the files of a check, the
// content of write_file, the theory and the task of start_lesson, the output of run after its first
// line and the text of read_file, each in its place a mark of gradus's that says how many bytes were
// left out; a result that failed is given whole. An older lesson is a line of gradus's in the place
// of its first entry — its node and title, its folder and the paths of its files, its verdicts with
// their marks and times, how it was closed and the changes of the route made in it —, and after it
// the learner's messages and answers in it; a draft of the goal the learner confirmed, with its
// result and the confirmation, is given whole wherever it is.
//
// Until the goal is confirmed, the system prompt adds the list of the kits, all, one of which the
// draft of the goal names (entry 41). Once it is, the system prompt adds the teacher's part for the
// route and the lesson and the subject's part, that of the course's kit, and the conversation ends
// with a turn of gradus's: the route as it stands, with the last verdict on each node and the node
// of the open lesson marked, the open lesson, and each finish confirmed and whether the goal
// confirmed last has one (entry 34); an older lesson's finish confirmed is said there alone. A
// course whose goal names no kit of the binary — confirmed before the kits — has no subject's part
// and no run: its system prompt keeps the list of the kits, and gradus's turn says, as a fact, that
// the goal names no kit, so that the tutor drafts it again with one.
//
// The turns before the current lesson's first entry are settled: they stay the same, byte for byte,
// in every call until another lesson opens, and a provider puts them where its cache holds them;
// before the first lesson none are (entry 33).
//
// Every format gives the result of a call of a tool before anything else the model says or is
// told, so each call is followed at once by its result, wherever the journal has it, or by one
// that says nothing was shown if it has none; a call left out is left out with its result.
func request(folder string, ex toolset.Execution, all []kits.Kit, entries []journal.Entry, system string, now time.Time) (provider.Request, error) {
	set, err := toolset.For(folder, ex, all, entries)
	if err != nil {
		return provider.Request{}, err
	}
	req := provider.Request{System: system, Now: now, Tools: set.Tools}
	widgets, err := widget.Read(entries)
	if err != nil {
		return provider.Request{}, err
	}
	var lessons cut
	if set.Lessons != nil {
		lessons = set.Lessons.All()
	}
	results := map[int64]provider.Turn{}
	changes := map[int][]route.Brief{}
	files := lessonPaths{checked: map[int]checkedFiles{}, written: map[int][]int64{}, paths: map[int64]string{}}
	for _, entry := range entries {
		switch entry.Type {
		case lesson.TypeChecked:
			// The files an older lesson's line names: those of its last check.
			var data lesson.Checked
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			if i := lessons.index(data.Lesson); i >= 0 {
				files.check(i, data.Snapshot)
			}
		case widget.TypeResult:
			var data widget.Result
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			results[data.Tool] = provider.Turn{By: provider.Gradus, At: entry.At, Result: &provider.ToolResult{ID: widget.ID(data.Tool), Text: data.Text, Failed: data.Failed}}
		case widget.TypeTool:
			// The changes of the route an older lesson's line names: those that changed it.
			call, _ := widgets.Call(entry.Seq)
			if t, i := lessons.of(entry.Seq); t == lined && call.Name == route.Name && set.Route.Applied(entry.Seq) {
				if brief, err := route.BriefOf(call.Input); err == nil {
					changes[i] = append(changes[i], brief)
				}
			} else if t == lined && call.Name == workspace.WriteName {
				// Or, with none, those written in it.
				files.write(i, entry.Seq, call.Input)
			}
		}
	}
	// The turns before the current lesson are the same in every call until another lesson opens: a
	// provider puts them where its cache holds them (DECISIONS.md, entry 33).
	settling := len(lessons) > 0
	legend := true
	for _, entry := range entries {
		if settling && entry.Seq >= lessons[len(lessons)-1].Seq {
			req.Settled, settling = len(req.Turns), false
		}
		t, i := lessons.of(entry.Seq)
		if t == lined && entry.Seq == lessons[i].Seq {
			paths, more := files.of(i, results)
			req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: entry.At, Text: sayLesson(lessons[i], paths, more, changes[i], legend)})
			legend = false
		}
		turn := provider.Turn{At: entry.At}
		switch entry.Type {
		case course.TypeCreated:
			var data course.Created
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, data.Request
		case course.TypeMessage:
			var data course.Message
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, data.Text
		case TypeCallMessage:
			var data CallMessage
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			if t == lined {
				continue
			}
			turn.By, turn.Text = provider.Tutor, data.Text
		case widget.TypeTool:
			call, _ := widgets.Call(entry.Seq)
			if t == lined && (call.Name != widget.Goal || !widgets.IsConfirmed(entry.Seq)) {
				continue
			}
			id := widget.ID(entry.Seq)
			input := provider.Object(call.Input)
			result, ok := results[entry.Seq]
			if !ok {
				result = provider.Turn{By: provider.Gradus, At: entry.At, Result: &provider.ToolResult{ID: id, Text: notShown, Failed: true}}
			}
			switch {
			case t == shortened:
				input = shortInput(call.Name, input)
				result.Result = shortResult(call.Name, input, result.Result)
			case call.Name == pages.Name:
				// A page is left out wherever its call is given (DECISIONS.md, entry 33, amended by the page
				// of a lesson): the model wrote it, and sends it again to change it.
				input = shortInput(call.Name, input)
			}
			turn.By, turn.Tool = provider.Tutor, &provider.ToolUse{ID: id, Name: call.Name, Input: input}
			req.Turns = append(req.Turns, turn, result)
			continue
		case widget.TypeResult, TypeCallStarted, TypeCallEnded, journal.TypeSetAside:
			// A result follows its call; the starts and ends of calls are no turn, nor is a line cut off
			// that gradus set aside (DECISIONS.md, entry 30).
			continue
		case widget.TypeAnswered:
			var data widget.Answered
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			call, ok := widgets.Call(data.Tool)
			if !ok {
				return provider.Request{}, fmt.Errorf("the journal's entry %d answers %d, which is no call of a tool", entry.Seq, data.Tool)
			}
			turn.By, turn.Text = provider.Learner, widget.Say(data.Tool, call.Name, call.Input, data.Answer)
		case widget.TypeConfirmed:
			var data widget.Confirmed
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, widget.SayConfirmed(data.Tool)
		case finish.TypeConfirmed:
			// In an older lesson gradus's turn after the journal says it (entry 33).
			var data finish.Confirmed
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			if t == lined {
				continue
			}
			// A proposal in an older lesson is not given: the turn says its words.
			var summary string
			if proposed, _ := lessons.of(data.Tool); proposed == lined {
				call, _ := widgets.Call(data.Tool)
				var in finish.Input
				if json.Unmarshal(call.Input, &in) == nil {
					summary = in.Summary
				}
			}
			turn.By, turn.Text = provider.Learner, finish.SayConfirmed(data.Tool, summary)
		case lesson.TypeAsked:
			if t == lined {
				continue
			}
			turn.By, turn.Text = provider.Learner, lesson.SayAsked()
		case lesson.TypeChecked:
			var data lesson.Checked
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			switch t {
			case lined:
				continue
			case shortened:
				turn.Text = lesson.SayCheckedShort(data, leftOut(lesson.TextSize(data.Snapshot)))
			default:
				turn.Text = lesson.SayChecked(data)
			}
			turn.By = provider.Learner
		case lesson.TypeSkipped:
			var data lesson.Skipped
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			if t == lined {
				continue
			}
			turn.By, turn.Text = provider.Learner, lesson.SaySkipped(data)
		default:
			return provider.Request{}, fmt.Errorf("the journal's entry %d is of the type %q, which gradus does not know", entry.Seq, entry.Type)
		}
		req.Turns = append(req.Turns, turn)
	}
	// The route, the open lesson and the finish are said as the journal leaves them, before the call's
	// tools change them.
	if set.Route != nil {
		finishes, err := finish.Read(entries)
		if err != nil {
			return provider.Request{}, err
		}
		open, _ := set.Lessons.Open()
		said := set.Route.Say(open.Node, set.Lessons.Verdicts()) + "\n\n" + set.Lessons.Say() + "\n\n" + finishes.Say()
		if set.Kit != nil {
			req.System += "\n\n" + teacher.Route + "\n\n" + set.Kit.Prompt
			said += "\n\n" + sayKit(*set.Kit)
		} else {
			req.System += "\n\n" + kits.Say(all) + "\n\n" + teacher.Route
			said += "\n\n" + sayNoKit(widgets)
		}
		req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: now, Text: said})
	} else {
		req.System += "\n\n" + kits.Say(all)
	}
	return req, nil
}

// sayKit is what gradus tells the tutor of the course's kit, the one its goal confirmed last names: a
// later draft of the goal names it again to keep it (DECISIONS.md, entry 41).
func sayKit(kit kits.Kit) string {
	return fmt.Sprintf("The course's kit, which the goal confirmed last names, is %q, %s.", kit.ID, kit.Name)
}

// sayNoKit is what gradus tells the tutor of a course whose goal names no kit of the binary: none,
// as a goal confirmed before the kits, or one this gradus does not have (DECISIONS.md, entry 41).
func sayNoKit(widgets *widget.Widgets) string {
	const until = " Until the learner confirms a draft of the goal that names one of the kits, the course has no " +
		"subject's part of the prompt and no run."
	if id, ok := widgets.Kit(); ok {
		return fmt.Sprintf("The goal confirmed last names the kit %q, which this gradus does not have.", id) + until
	}
	return "The goal confirmed last names no kit: it was confirmed before a course had one." + until
}

// leftOut is the mark of gradus's in the place of what a shortened lesson leaves out of a file or of
// what a run or read_file gave, n bytes.
func leftOut(n int) string {
	return fmt.Sprintf("[gradus: %d bytes are left out of this context; read_file reads a file of the workspace as it is now]", n)
}

// leftOutText is the mark of gradus's in the place of the theory or the task of a shortened lesson,
// n bytes: they are no file of the workspace.
func leftOutText(n int) string {
	return fmt.Sprintf("[gradus: %d bytes are left out of this context]", n)
}

// shortInput is the input of a call of the tool named name in a shortened lesson: the content of
// write_file, and the theory, the task and the steps of start_lesson, left out, each a mark in its
// place — the steps one mark, of all of them —; and the html of show_page, which is left out of a
// call in any lesson.
func shortInput(name string, input json.RawMessage) json.RawMessage {
	var fields []string
	mark := leftOut
	switch name {
	case workspace.WriteName:
		fields = []string{"content"}
	case lesson.Name:
		fields, mark = []string{"theory", "task"}, leftOutText
	case pages.Name:
		fields, mark = []string{"html"}, leftOutText
	default:
		return input
	}
	var in map[string]json.RawMessage
	if json.Unmarshal(input, &in) != nil {
		return input
	}
	for _, field := range fields {
		var text string
		if raw, ok := in[field]; ok && json.Unmarshal(raw, &text) == nil {
			in[field] = json.RawMessage(plain(mark(len(text))))
		}
	}
	var steps []string
	if raw, ok := in["steps"]; ok && name == lesson.Name && json.Unmarshal(raw, &steps) == nil {
		n := 0
		for _, step := range steps {
			n += len(step)
		}
		in["steps"] = json.RawMessage(plain(leftOutText(n)))
	}
	return json.RawMessage(plain(in))
}

// shortResult is the result of a call of the tool named name, with the input, in a shortened lesson:
// the output of run after the head that names the run, its command and its code of exit, and the
// text of read_file left out, a mark in their place. A result that failed is a refusal, short, and
// stays; so does a run with no output, and one gradus cannot read so.
func shortResult(name string, input json.RawMessage, result *provider.ToolResult) *provider.ToolResult {
	if result.Failed {
		return result
	}
	short := *result
	switch name {
	case workspace.RunName:
		head, ok := runHead(input, result.Text)
		if !ok {
			return result
		}
		short.Text = head + leftOut(len(result.Text)-len(head))
	case workspace.ReadName:
		short.Text = leftOut(len(result.Text))
	default:
		return result
	}
	return &short
}

// runHead is the head of the result of a run, as package workspace writes it, up to its output and
// the line break after it: «Run <id>: <command> exited with code <n>. Its output:», or «… The last
// <n> bytes of its output:» for one killed at its limit. The command is the input's, and may hold a
// line break of its own. A result of no such shape, or of a run with no output, has none.
func runHead(input json.RawMessage, text string) (string, bool) {
	var in struct {
		Command []string `json:"command"`
	}
	if json.Unmarshal(input, &in) != nil {
		return "", false
	}
	command := strings.Join(in.Command, " ")
	after, ok := strings.CutPrefix(text, "Run ")
	if !ok {
		return "", false
	}
	id, after, ok := strings.Cut(after, ": ")
	if !ok {
		return "", false
	}
	if after, ok = strings.CutPrefix(after, command); !ok {
		return "", false
	}
	line, _, ok := strings.Cut(after, "\n")
	if !ok || !strings.HasSuffix(line, " output:") {
		return "", false
	}
	return "Run " + id + ": " + command + line + "\n", true
}

// lessonLegend says, once, before the line of the first older lesson, what such a line holds: the
// last four are the current lesson and those near it.
var lessonLegend = "The lessons before the last four are given in short by gradus, each as a line of JSON in the " +
	"place where it was opened: the id of the call that opened it (lesson), its node and title; its folder (dir) " +
	"and the paths of its files (files) — those of its last «Проверить» whose text it held, or with none those " +
	"written in it —, as many as fit in " + strconv.Itoa(pathsBudget) + " characters, and how many files more it had, " +
	"not named (more): past those characters, or named by «Проверить» without their text, which read_file may " +
	"refuse; each verdict on " +
	"it — whether the solution was right (passed), its mark, executed when it rests on runs, judged when on none, " +
	"when it was given (at), and, in a lesson of steps, the task it was on, by its number from 1 (task); how it was " +
	"closed (closed: right, by a verdict that the solution is right — in a lesson of steps, on its last task, none " +
	"skipped —; skipped, by «Пропустить», or by a verdict on its last task after one was skipped; replaced, by the " +
	"next lesson; route, by a change of the route that removed its node); and each change of the route made in it — the keys it added, changed, removed and marked as said, and " +
	"its reason. Its calls of tools, their results and the tutor's words are not given; the learner's messages " +
	"and answers in it follow its line, and a draft of the goal confirmed in it is given whole. The files of its " +
	"folder are in the workspace, as read_file reads them now.\n\n"

// sayLesson is an older lesson as gradus tells it, with the legend before it if legend is true: its
// folder and the paths of its files, more of them left unnamed, and each verdict as the route tells
// it, with its time.
func sayLesson(o lesson.Opened, files []string, more int, changes []route.Brief, legend bool) string {
	told := struct {
		Lesson   string            `json:"lesson"`
		Node     string            `json:"node"`
		Title    string            `json:"title"`
		Dir      string            `json:"dir"`
		Files    []string          `json:"files,omitempty"`
		More     int               `json:"more,omitempty"`
		Verdicts []json.RawMessage `json:"verdicts,omitempty"`
		Closed   string            `json:"closed"`
		Changes  []route.Brief     `json:"changes,omitempty"`
	}{Lesson: widget.ID(o.Seq), Node: o.Node, Title: o.Title, Dir: o.Dir, Files: files, More: more, Closed: o.Closed, Changes: changes}
	for _, v := range o.Verdicts {
		told.Verdicts = append(told.Verdicts, toldOn(v))
	}
	text := "Lesson " + widget.ID(o.Seq) + ", in short:\n" + plain(told)
	if legend {
		text = lessonLegend + text
	}
	return text
}

// toldOn is a verdict of an older lesson as gradus tells it: as the route tells it, and, when it is
// on a task of the lesson (entry 40), with that task by its number from 1.
func toldOn(g lesson.Given) json.RawMessage {
	raw := g.Told()
	if g.Task == 0 {
		return raw
	}
	// The object as the route tells it, with one key more before its closing brace.
	return fmt.Appendf(raw[:len(raw)-1:len(raw)-1], `,"task":%d}`, g.Task)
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

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
