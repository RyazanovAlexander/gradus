package tutor

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// notShown is the result of a call of a tool that has none in the journal, as a crash of gradus
// between the two entries leaves it: every format pairs a call of a tool with its result.
const notShown = "gradus has no result of this call: nothing was shown."

// near is how many lessons before the current one a long course gives shortened rather than as a
// line (entry 33).
const near = 3

// timeLayout is the time of a verdict in an older lesson's line, the layout of the time of a turn.
const timeLayout = "2006-01-02 15:04 -07:00"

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
// lessons are in the order of their calls; the last one and the open one are whole — the same one
// but when the provider gave the results of two lessons opened in one call in the other order.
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

// request is the context of a call, put together from the course's journal (entries 29, 32 and 33):
// the system prompt, the conversation in order with the time of each turn, now, and the tools of
// the call, on the course in the folder. The request, the messages of the learner, the answers to
// the widgets, the goal confirmed, a lesson asked for, a solution handed in with the snapshot of its
// folder and a lesson skipped are the learner's turns; the messages of the model and its calls of
// tools the tutor's; the result of a call of a tool gradus's, under gradus's id of the call; the
// starts and ends of calls are no turn. An entry of a type gradus does not know fails the call, as a
// line it cannot read fails the journal: the model would be given a conversation with a hole in it.
//
// The journal is cut by the lessons of the projection of the lessons, always, the same way for
// every provider (entry 33). The opening, before the first lesson, and the current lesson — the
// open one or, with none open, the last one opened — are given whole. The three lessons before the
// current one are given without their raw evidence: the text of the files of «Проверить», the
// content of write_file, the theory and the task of start_lesson, the output of run after its first
// line and the text of read_file, each in its place a mark of gradus's that says how many bytes were
// left out; a result that failed is given whole. An older lesson is a line of gradus's in the place
// of its first entry — its node and title, its verdicts with their marks and times, how it was
// closed and the changes of the route made in it —, and after it the learner's messages and answers
// in it; a draft of the goal the learner confirmed, with its result and the confirmation, is given
// whole wherever it is.
//
// Once the goal is confirmed, the system prompt adds the teacher's part for the route and the
// lesson and the subject's part, and the conversation ends with a turn of gradus's: the route as it
// stands, with the last verdict on each node and the node of the open lesson marked, and the open
// lesson.
//
// Every format gives the result of a call of a tool before anything else the model says or is
// told, so each call is followed at once by its result, wherever the journal has it, or by one
// that says nothing was shown if it has none; a call left out is left out with its result.
func request(folder string, ex toolset.Execution, entries []journal.Entry, system string, now time.Time) (provider.Request, error) {
	set, err := toolset.For(folder, ex, entries)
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
	for _, entry := range entries {
		switch entry.Type {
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
			}
		}
	}
	legend := true
	for _, entry := range entries {
		t, i := lessons.of(entry.Seq)
		if t == lined && entry.Seq == lessons[i].Seq {
			req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: entry.At, Text: sayLesson(lessons[i], changes[i], legend)})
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
			if t == shortened {
				input = shortInput(call.Name, input)
				result.Result = shortResult(call.Name, input, result.Result)
			}
			turn.By, turn.Tool = provider.Tutor, &provider.ToolUse{ID: id, Name: call.Name, Input: input}
			req.Turns = append(req.Turns, turn, result)
			continue
		case widget.TypeResult, TypeCallStarted, TypeCallEnded:
			// A result follows its call; the starts and ends of calls are no turn.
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
	// The route and the open lesson are said as the journal leaves them, before the call's tools
	// change them.
	if set.Route != nil {
		open, _ := set.Lessons.Open()
		req.System += "\n\n" + teacher.Route + "\n\n" + teacher.Go
		req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: now, Text: set.Route.Say(open.Node, set.Lessons.Verdicts()) + "\n\n" + set.Lessons.Say()})
	}
	return req, nil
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
// write_file, and the theory and the task of start_lesson, left out, each a mark in its place.
func shortInput(name string, input json.RawMessage) json.RawMessage {
	var fields []string
	mark := leftOut
	switch name {
	case workspace.WriteName:
		fields = []string{"content"}
	case lesson.Name:
		fields, mark = []string{"theory", "task"}, leftOutText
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
const lessonLegend = "The lessons before the last four are given in short by gradus, each as a line of JSON in the " +
	"place where it was opened: the id of the call that opened it (lesson), its node and title; each verdict on " +
	"it — whether the solution was right (passed), its mark, executed when it rests on runs, judged when on none, " +
	"and when it was given (at); how it was closed (closed: right, by a verdict that the solution is right; " +
	"skipped, by «Пропустить»; replaced, by the next lesson; route, by a change of the route that removed its " +
	"node); and each change of the route made in it — the keys it added, changed, removed and marked as said, and " +
	"its reason. Its calls of tools, their results and the tutor's words are not given; the learner's messages " +
	"and answers in it follow its line, and a draft of the goal confirmed in it is given whole. The files of its " +
	"folder are in the workspace, as read_file reads them now.\n\n"

// toldVerdict is a verdict in an older lesson's line.
type toldVerdict struct {
	Passed bool   `json:"passed"`
	Mark   string `json:"mark"`
	At     string `json:"at"`
}

// sayLesson is an older lesson as gradus tells it, with the legend before it if legend is true.
func sayLesson(o lesson.Opened, changes []route.Brief, legend bool) string {
	told := struct {
		Lesson   string        `json:"lesson"`
		Node     string        `json:"node"`
		Title    string        `json:"title"`
		Verdicts []toldVerdict `json:"verdicts,omitempty"`
		Closed   string        `json:"closed"`
		Changes  []route.Brief `json:"changes,omitempty"`
	}{Lesson: widget.ID(o.Seq), Node: o.Node, Title: o.Title, Closed: o.Closed, Changes: changes}
	for _, v := range o.Verdicts {
		told.Verdicts = append(told.Verdicts, toldVerdict{Passed: v.Passed, Mark: v.Mark, At: v.At.Format(timeLayout)})
	}
	text := "Lesson " + widget.ID(o.Seq) + ", in short:\n" + plain(told)
	if legend {
		text = lessonLegend + text
	}
	return text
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
