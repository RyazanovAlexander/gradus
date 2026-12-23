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
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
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

// near is how many lessons before the current one the context gives shortened, and window how many
// before those it gives as lines; the lessons before them it does not give (entry 43).
const (
	near   = 1
	window = 10
)

// tier is how the context gives an entry of the journal (entries 33 and 43).
type tier int

const (
	// whole: the course's opening, before the first lesson, and the current lesson.
	whole tier = iota
	// shortened: the lessons before the current one, as many as near, without their raw evidence.
	shortened
	// lined: the lessons before those, as many as window, each a line of gradus's and the learner's
	// words.
	lined
	// dropped: the lessons before those, not given; search_journal finds them.
	dropped
)

// cut is the journal cut into the lessons of the projection of the lessons (package lesson): each
// lesson runs from the call of start_lesson that opened it up to the one that opened the next.
type cut []lesson.Opened

// of is the tier of the entry numbered seq and the index of its lesson, -1 in the opening. The
// lessons are in the order of their calls; the last one, the open one if one is, is whole.
func (c cut) of(seq int64) (tier, int) {
	i := sort.Search(len(c), func(i int) bool { return c[i].Seq > seq }) - 1
	last := len(c) - 1
	switch {
	case i < 0 || i == last || c[i].Closed == "":
		return whole, i
	case i >= last-near:
		return shortened, i
	case i >= last-near-window:
		return lined, i
	}
	return dropped, i
}

// current is the seq of the call that opened the current lesson, 0 while there is none.
func (c cut) current() int64 {
	if len(c) == 0 {
		return 0
	}
	return c[len(c)-1].Seq
}

// dropped is how many lessons the context does not give.
func (c cut) dropped() int {
	return max(len(c)-1-near-window, 0)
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

// history is what the context reads of a course's journal before it tells it: the widgets, the
// lessons, the result of each call of a tool, and of each lesson the changes of the route made in
// it and its files, which its line names. The context and the search of the journal tell the
// journal by it alike.
type history struct {
	entries []journal.Entry
	widgets *widget.Widgets
	lessons cut
	results map[int64]provider.Turn
	changes map[int][]route.Brief
	files   lessonPaths
	// failures are the failures of kits given whole, by the kit.
	failures map[string]draft.Given

	// settled is what the journal held at the current lesson's first entry, of which the turns before
	// it are told (entry 43): its widgets, which say which drafts of the goal were confirmed then, its
	// memory, and the draft of the goal confirmed last then when no lesson given holds it, goal, 0 if
	// none, which the context gives after the opening with its confirmation, confirmed.
	settled   *widget.Widgets
	memory    *memory.Memory
	goal      int64
	confirmed journal.Entry
}

// readHistory reads the history of the journal's entries, on the route and the lessons of the set,
// nil before the goal is confirmed.
func readHistory(entries []journal.Entry, set toolset.Set) (*history, error) {
	h := &history{entries: entries, results: map[int64]provider.Turn{}, changes: map[int][]route.Brief{},
		files: lessonPaths{checked: map[int]checkedFiles{}, written: map[int][]int64{}, paths: map[int64]string{}}}
	var err error
	if h.widgets, err = widget.Read(entries); err != nil {
		return nil, err
	}
	if set.Lessons != nil {
		h.lessons = set.Lessons.All()
	}
	for _, entry := range entries {
		switch entry.Type {
		case lesson.TypeChecked:
			// The files a lesson's line names: those of its last check.
			var data lesson.Checked
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			if i := h.lessons.index(data.Lesson); i >= 0 {
				h.files.check(i, data.Snapshot)
			}
		case widget.TypeResult:
			var data widget.Result
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			result := &provider.ToolResult{ID: widget.ID(data.Tool), Text: data.Text, Failed: data.Failed}
			if call, _ := h.widgets.Call(data.Tool); call.Name == draft.ShowName && !data.Failed && data.Card == nil {
				result.Text, result.Failed = draft.NoCard, true
			}
			h.results[data.Tool] = provider.Turn{By: provider.Gradus, At: entry.At, Result: result}
		case widget.TypeTool:
			_, i := h.lessons.of(entry.Seq)
			if i < 0 {
				continue
			}
			// The changes of the route a lesson's line names: those that changed it; or, with no
			// check, the files written in it.
			call, _ := h.widgets.Call(entry.Seq)
			switch {
			case call.Name == route.Name && set.Route.Applied(entry.Seq):
				if brief, err := route.BriefOf(call.Input); err == nil {
					h.changes[i] = append(h.changes[i], brief)
				}
			case call.Name == workspace.WriteName:
				h.files.write(i, entry.Seq, call.Input)
			}
		}
	}
	if h.failures, err = draft.AtHand(entries, h.lessons.current()); err != nil {
		return nil, err
	}
	return h, h.settle()
}

// settle reads what the journal held at the current lesson's first entry: the widgets; the memory,
// that of the calls of remember before it, wherever their results lie; and the goal the context gives after the opening — the draft confirmed last then, when its
// confirmation lies in a lesson the context does not give; its draft is given with it, unless the
// opening gives it.
func (h *history) settle() error {
	if len(h.lessons) == 0 {
		return nil
	}
	before := h.entries[:sort.Search(len(h.entries), func(i int) bool { return h.entries[i].Seq >= h.lessons[len(h.lessons)-1].Seq })]
	var err error
	if h.settled, err = widget.Read(before); err != nil {
		return err
	}
	if h.memory, err = memory.Before(h.entries, h.lessons[len(h.lessons)-1].Seq); err != nil {
		return err
	}
	for i := len(before) - 1; i >= 0; i-- {
		if before[i].Type != widget.TypeConfirmed {
			continue
		}
		if t, _ := h.lessons.of(before[i].Seq); t != dropped {
			return nil
		}
		var data widget.Confirmed
		if err := decode(before[i], &data); err != nil {
			return err
		}
		h.confirmed = before[i]
		if t, _ := h.lessons.of(data.Tool); t == dropped {
			h.goal = data.Tool
		}
		return nil
	}
	return nil
}

// given says whether the context gives the call of a tool numbered seq: in the opening, in the
// current lesson and in those shortened, every call; in a lesson given as a line, a draft of the goal
// confirmed before the current lesson opened; in a lesson not given, the draft of the goal the
// context gives after the opening. A confirmation of a draft, or of a proposal of the finish, the
// context does not give gives its words with it.
func (h *history) given(seq int64) bool {
	switch t, _ := h.lessons.of(seq); t {
	case whole, shortened:
		return true
	case lined:
		call, _ := h.widgets.Call(seq)
		return call.Name == widget.Goal && h.settled.IsConfirmed(seq)
	}
	return seq != 0 && seq == h.goal
}

// request is the context of a call, put together from the course's journal (entries 29, 32, 33 and
// 43): the system prompt, the conversation in order with the time of each turn, now, and the tools
// of the call, on the course in the folder. The request, the messages of the learner, the answers
// to the widgets, the goal confirmed, a kit confirmed by its card, a failure of a kit given, a lesson asked for, a solution handed in with the snapshot of
// its folder, a lesson skipped and the finish confirmed are the learner's turns; the messages of the
// model and its calls of tools the tutor's; the result of a call of a tool gradus's, under gradus's
// id of the call; the starts and ends of calls, and a line cut off that gradus set aside, are no
// turn. An entry of a type gradus does not know fails the call, as a line it cannot read fails the
// journal: the model would be given a conversation with a hole in it.
//
// The journal is cut by the lessons of the projection of the lessons, always, the same way for
// every provider, and given from what does not change to what does (entry 43). The opening, before
// the first lesson, is given whole; after it, once a lesson opened, the goal confirmed last before
// the current lesson when its confirmation lies in a lesson not given, with its draft, and the
// course's memory as the journal held it at the current lesson's first entry. Then the ten lessons
// before the previous one, each a line of gradus's in the place of its first entry — its node and
// title, its folder and the paths of its files, its verdicts with their marks and times, how it was
// closed, the changes of the route made in it and the tutor's summary of it —, and after it the
// learner's messages and answers in it and a draft of the goal in it confirmed before the current
// lesson opened, whole; before the first line a text says how many lessons before them are not
// given. Then the previous lesson, without its raw evidence: the text of the files of a check, the
// content of write_file, the theory, the task, the steps and the summary of start_lesson, the
// output of run after its head, the text of read_file and the result of search_journal, each in its
// place a mark of gradus's that says how many bytes were left out; a result that failed is given
// whole. Last, the current lesson — the open one or, with none open, the last one opened —, whole.
// A confirmation of a draft of the goal, or of a proposal of the finish, whose call is not given
// gives its words with it.
//
// Until the goal is confirmed, the system prompt adds the list of the kits a course may take, as all
// has them, one of which the draft of the goal names (entry 41). Once it is, the system prompt adds the teacher's part for the
// route and the lesson and the subject's part, that of the course's kit, and the conversation ends
// with a turn of gradus's: the route as it stands, with the last verdict on each node and the node
// of the open lesson marked, the open lesson, and each finish confirmed and whether the goal
// confirmed last has one (entry 34); an older lesson's finish confirmed is said there alone. A
// course whose goal names no kit it may use — confirmed before the kits, or naming a kit of the learner's
// own that is not confirmed as it is, cannot be read or is gone (entry 45) — has no subject's part
// and no run: its system prompt keeps the list of the kits, and gradus's turn says, as a fact, which
// it is, so that the tutor drafts the goal again with one, or the learner confirms the kit.
//
// The turns before the current lesson's first entry are settled: they stay the same, byte for byte,
// in every call until another lesson opens, and a provider puts them where its cache holds them;
// before the first lesson none are (entry 33). The turns the journal tells are kept: the next call
// gives them again before its new ones, and gradus's turns on the course as it stands come after them.
//
// Every format gives the result of a call of a tool before anything else the model says or is
// told, so each call is followed at once by its result, wherever the journal has it, or by one
// that says nothing was shown if it has none; a call left out is left out with its result.
//
// The contents of the files of a kit, which the tutor read or wrote in an earlier call, are left out
// wherever the call is given, the opening among it, each path and its size staying; and a call that has
// the tools that write a kit has the teacher's part for it last in its system prompt, and is told last,
// by gradus, which drafts the course holds (entry 45). Of a card of a draft it is given what show_kit
// said, or, where gradus made no card after it, that none was shown. A failure of a kit given is the
// learner's turn and one of gradus's after it, which holds what the programs wrote, as data, only while it
// is the last of its kit in the current lesson, or in the opening before the first, and the kit was not
// confirmed again after it; so a call that ended with no answer leaves it to the next one.
func request(folder string, ex toolset.Execution, all kits.Snapshot, entries []journal.Entry, system string, now time.Time) (provider.Request, error) {
	set, err := toolset.For(folder, ex, all, entries, Recall)
	if err != nil {
		return provider.Request{}, err
	}
	req := provider.Request{System: system, Now: now, Tools: set.Tools}
	h, err := readHistory(entries, set)
	if err != nil {
		return provider.Request{}, err
	}
	if req.Turns, req.Settled, err = h.conversation(); err != nil {
		return provider.Request{}, err
	}
	// The turns after these are said anew in each call: the route, and the drafts of a kit.
	req.Kept = len(req.Turns)
	// The route, the open lesson and the finish are said as the journal leaves them, before the call's
	// tools change them.
	if set.Route != nil {
		finishes, err := finish.Read(entries)
		if err != nil {
			return provider.Request{}, err
		}
		open, _ := set.Lessons.Open()
		said := set.Route.Say(open.Node, set.Lessons.Verdicts()) + "\n\n" + set.Lessons.Say() + "\n\n" + finishes.Say()
		if set.Kit.Standing == kits.Ready {
			req.System += "\n\n" + teacher.Route + "\n\n" + set.Kit.Kit.Prompt
			about, err := sayKit(set.Kit.Kit, entries)
			if err != nil {
				return provider.Request{}, err
			}
			said += "\n\n" + about
		} else {
			req.System += "\n\n" + kits.Say(all.Kits) + "\n\n" + teacher.Route
			said += "\n\n" + sayNoKit(set.Kit)
		}
		req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: now, Text: said})
	} else {
		req.System += "\n\n" + kits.Say(all.Kits)
	}
	if set.WritesKits() {
		req.System += "\n\n" + teacher.Kit
		if said := draft.Say(kits.NewDrafts(folder, all).All()); said != "" {
			req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: now, Text: said})
		}
	}
	return req, nil
}

// conversation is the journal told as the context gives it, and how many of its turns are settled:
// those before the current lesson's first entry, none before the first lesson.
func (h *history) conversation() ([]provider.Turn, int, error) {
	var turns []provider.Turn
	settled, settling := 0, len(h.lessons) > 0
	layered := len(h.lessons) == 0
	for _, entry := range h.entries {
		if !layered && entry.Seq >= h.lessons[0].Seq {
			layer, err := h.layers()
			if err != nil {
				return nil, 0, err
			}
			turns, layered = append(turns, layer...), true
		}
		// The turns before the current lesson are the same in every call until another lesson opens: a
		// provider puts them where its cache holds them (DECISIONS.md, entries 33 and 43).
		if settling && entry.Seq >= h.lessons[len(h.lessons)-1].Seq {
			settled, settling = len(turns), false
		}
		t, i := h.lessons.of(entry.Seq)
		if t == lined && entry.Seq == h.lessons[i].Seq {
			text := h.line(i)
			if i == h.lessons.dropped() {
				text = lessonLegend(h.lessons.dropped()) + text
			}
			turns = append(turns, provider.Turn{By: provider.Gradus, At: entry.At, Text: text})
		}
		// An entry of a lesson not given is read all the same: one gradus cannot read fails the call
		// wherever it lies.
		told, err := h.tell(entry, t, h.given)
		if err != nil {
			return nil, 0, err
		}
		if t != dropped {
			turns = append(turns, told...)
		}
	}
	return turns, settled, nil
}

// layers are the turns the context gives after the opening once a lesson opened (entry 43): the
// goal confirmed last before the current lesson, when no lesson given holds its confirmation, with
// its draft unless the opening gives it; then the course's memory as it stood when the current
// lesson opened.
func (h *history) layers() ([]provider.Turn, error) {
	var turns []provider.Turn
	if h.confirmed.Seq != 0 {
		if h.goal != 0 {
			i := sort.Search(len(h.entries), func(i int) bool { return h.entries[i].Seq >= h.goal })
			draft, err := h.tell(h.entries[i], whole, h.given)
			if err != nil {
				return nil, err
			}
			turns = append(turns, draft...)
		}
		confirmation, err := h.tell(h.confirmed, whole, h.given)
		if err != nil {
			return nil, err
		}
		turns = append(turns, confirmation...)
	}
	opened := h.entries[sort.Search(len(h.entries), func(i int) bool { return h.entries[i].Seq >= h.lessons[len(h.lessons)-1].Seq })]
	return append(turns, provider.Turn{By: provider.Gradus, At: opened.At, Text: h.memory.Say()}), nil
}

// line is the line of the lesson numbered i, as an older lesson is told.
func (h *history) line(i int) string {
	paths, more := h.files.of(i, h.results)
	return sayLesson(h.lessons[i], paths, more, h.changes[i])
}

// tell are the turns of the entry as the context gives it in the tier: none for an entry the tier
// leaves out. given says whether the call of a tool numbered seq is given beside it: a confirmation
// of a draft of the goal or of a proposal of the finish whose call is not gives its words with it,
// and in a lesson given as a line only the calls given are told.
func (h *history) tell(entry journal.Entry, t tier, given func(int64) bool) ([]provider.Turn, error) {
	turn := provider.Turn{At: entry.At}
	switch entry.Type {
	case course.TypeCreated:
		var data course.Created
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		turn.By, turn.Text = provider.Learner, data.Request
	case course.TypeMessage:
		var data course.Message
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		turn.By, turn.Text = provider.Learner, data.Text
	case TypeCallMessage:
		var data CallMessage
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		if t == lined {
			return nil, nil
		}
		turn.By, turn.Text = provider.Tutor, data.Text
	case widget.TypeTool:
		if t == lined && !given(entry.Seq) {
			return nil, nil
		}
		call, _ := h.widgets.Call(entry.Seq)
		id := widget.ID(entry.Seq)
		input := provider.Object(call.Input)
		result, ok := h.results[entry.Seq]
		if !ok {
			text := notShown
			if call.Name == draft.WriteName {
				text = draft.NoResult
			}
			result = provider.Turn{By: provider.Gradus, At: entry.At, Result: &provider.ToolResult{ID: id, Text: text, Failed: true}}
		}
		switch {
		case t == shortened, draft.Is(call.Name):
			input = shortInput(call.Name, input)
			result.Result = shortResult(call.Name, input, result.Result)
		case call.Name == pages.Name:
			// A page is left out wherever its call is given (DECISIONS.md, entry 33, amended by the page
			// of a lesson): the model wrote it, and sends it again to change it.
			input = shortInput(call.Name, input)
		}
		turn.By, turn.Tool = provider.Tutor, &provider.ToolUse{ID: id, Name: call.Name, Input: input}
		return []provider.Turn{turn, result}, nil
	case widget.TypeResult, TypeCallStarted, TypeCallEnded, journal.TypeSetAside:
		// A result follows its call; the starts and ends of calls are no turn, nor is a line cut off
		// that gradus set aside (DECISIONS.md, entry 30).
		return nil, nil
	case widget.TypeAnswered:
		var data widget.Answered
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		call, ok := h.widgets.Call(data.Tool)
		if !ok {
			return nil, fmt.Errorf("the journal's entry %d answers %d, which is no call of a tool", entry.Seq, data.Tool)
		}
		turn.By, turn.Text = provider.Learner, widget.Say(data.Tool, call.Name, call.Input, data.Answer)
	case widget.TypeConfirmed:
		var data widget.Confirmed
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		// A draft whose call is not given — in a lesson given as a line and confirmed in the current
		// one, or in a lesson not given — is given by its confirmation, so that the settled turns stay
		// as they are (entry 43).
		var draft json.RawMessage
		if !given(data.Tool) {
			call, _ := h.widgets.Call(data.Tool)
			draft = provider.Object(call.Input)
		}
		turn.By, turn.Text = provider.Learner, widget.SayConfirmed(data.Tool, draft)
	case finish.TypeConfirmed:
		// In an older lesson gradus's turn after the journal says it (entry 33).
		var data finish.Confirmed
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		if t == lined {
			return nil, nil
		}
		// A proposal whose call is not given: the turn says its words.
		var summary string
		if !given(data.Tool) {
			call, _ := h.widgets.Call(data.Tool)
			var in finish.Input
			if json.Unmarshal(call.Input, &in) == nil {
				summary = in.Summary
			}
		}
		turn.By, turn.Text = provider.Learner, finish.SayConfirmed(data.Tool, summary)
	case draft.TypeConfirmed:
		// In an older lesson, as a lesson asked for: the list of the kits says what a course may take.
		var data draft.Confirmed
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		if t == lined {
			return nil, nil
		}
		turn.By, turn.Text = provider.Learner, draft.SayConfirmed(data)
	case draft.TypeFailed:
		var data draft.Failed
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		if t == lined {
			return nil, nil
		}
		said := draft.SayFailedShort(data)
		if t == whole && h.failures[data.Kit].Seq == entry.Seq {
			said = draft.SayFailed(data)
		}
		turn.By, turn.Text = provider.Learner, draft.SayGiven(data)
		return []provider.Turn{turn, {By: provider.Gradus, At: entry.At, Text: said}}, nil
	case lesson.TypeAsked:
		if t == lined {
			return nil, nil
		}
		turn.By, turn.Text = provider.Learner, lesson.SayAsked()
	case lesson.TypeChecked:
		var data lesson.Checked
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		switch t {
		case lined:
			return nil, nil
		case shortened:
			turn.Text = lesson.SayCheckedShort(data, leftOut(lesson.TextSize(data.Snapshot)))
		default:
			turn.Text = lesson.SayChecked(data)
		}
		turn.By = provider.Learner
	case lesson.TypeSkipped:
		var data lesson.Skipped
		if err := decode(entry, &data); err != nil {
			return nil, err
		}
		if t == lined {
			return nil, nil
		}
		turn.By, turn.Text = provider.Learner, lesson.SaySkipped(data)
	default:
		return nil, fmt.Errorf("the journal's entry %d is of the type %q, which gradus does not know", entry.Seq, entry.Type)
	}
	return []provider.Turn{turn}, nil
}

// sayKit is what gradus tells the tutor of the course's kit, the one its goal confirmed last names: a
// later draft of the goal names it again to keep it (DECISIONS.md, entry 41); and of one of the learner's
// own, that its files are not those of the last card of it confirmed in the course, and that its example did
// not pass (entry 45).
func sayKit(kit kits.Kit, entries []journal.Entry) (string, error) {
	said := fmt.Sprintf("The course's kit, which the goal confirmed last names, is %q, %s.", kit.ID, kit.Name)
	if kit.Own() {
		cards, err := draft.Read(entries)
		if err != nil {
			return "", err
		}
		if other := cards.SayOther(kit.ID, kit.Confirmed); other != "" {
			said += " " + other
		}
	}
	if failed := kit.Checked.Say(); failed != "" {
		said += " " + failed
	}
	return said, nil
}

// sayNoKit is what gradus tells the tutor of a course whose goal names no kit it may use: none, as a
// goal confirmed before the kits, or one this gradus does not have (DECISIONS.md, entry 41); or a kit
// of the learner's own that is not confirmed, cannot be read or is gone (entry 45), which serves the
// course again once that has changed. It says nothing of what the kit's files hold.
func sayNoKit(named kits.Named) string {
	why := named.Why()
	until := " Until the learner confirms a draft of the goal that names one of the kits, the course has no "
	if (kits.Kit{ID: named.ID}).Own() {
		until = " Until that changes, or the learner confirms a draft of the goal that names one of the kits, the course has no "
	}
	return strings.ToUpper(why[:1]) + why[1:] + "." + until + "subject's part of the prompt and no run."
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

// leftOutSummary is the mark of gradus's in the place of the summary a shortened lesson's start_lesson
// gave of the lesson before it, n bytes: that lesson's line holds it (entry 43).
func leftOutSummary(n int) string {
	return fmt.Sprintf("[gradus: %d bytes are left out of this context: the line of the lesson they summarise holds them]", n)
}

// shortInput is the input of a call of the tool named name in a shortened lesson: the content of
// write_file, and the theory, the task, the steps and the summary of start_lesson, left out, each a
// mark in its place — the steps one mark, of all of them, and the summary one that says the line of
// the lesson it summarises holds it —; and the html of show_page and the contents of write_kit, which
// are left out of a call in any lesson.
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
	case draft.WriteName:
		return draft.ShortInput(name, input)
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
	var previous string
	if raw, ok := in["previous"]; ok && name == lesson.Name && json.Unmarshal(raw, &previous) == nil {
		in["previous"] = json.RawMessage(plain(leftOutSummary(len(previous))))
	}
	return json.RawMessage(plain(in))
}

// shortResult is the result of a call of the tool named name, with the input, in a shortened lesson:
// the output of run after the head that names the run, its command and its code of exit, and the
// text of read_file left out, a mark in their place, the result of search_journal, which it finds
// again, and the files of read_kit, which are left out in any lesson. A result that failed is a
// refusal, short, and stays; so does a run with no output, and one gradus cannot read so.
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
	case SearchName:
		short.Text = leftOutText(len(result.Text))
	case draft.ReadName:
		short.Text = draft.ShortResult(name, result.Text)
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

// lessonLegend says, once, before the line of the first lesson given as a line, what such a line
// holds, and how many lessons before them, dropped, are not given (entry 43).
func lessonLegend(dropped int) string {
	legend := "Up to " + strconv.Itoa(window) + " lessons before the previous one are given in short by gradus, each as a line of JSON in the " +
		"place where it was opened: the id of the call that opened it (lesson), its node and title; its folder (dir) " +
		"and the paths of its files (files) — those of its last «Проверить» whose text it held, or with none those " +
		"written in it —, as many as fit in " + strconv.Itoa(pathsBudget) + " characters, and how many files more it had, " +
		"not named (more): past those characters, or named by «Проверить» without their text, which read_file may " +
		"refuse; each verdict on " +
		"it — whether the solution was right (passed), its mark, executed when it rests on a run that checks, judged when on none, " +
		"when it was given (at), and, in a lesson of steps, the task it was on, by its number from 1 (task); how it was " +
		"closed (closed: right, by a verdict that the solution is right — in a lesson of steps, on its last task, none " +
		"skipped —; skipped, by «Пропустить», or by a verdict on its last task after one was skipped; replaced, by the " +
		"next lesson; route, by a change of the route that removed its node); each change of the route made in it — " +
		"the keys it added, changed, removed and marked as said, and its reason; and your summary of it, the previous " +
		"of the start_lesson that opened the lesson after it (summary), if you gave one. Its calls of tools, their " +
		"results and the tutor's words are not given; the learner's messages and answers in it follow its line, and a " +
		"draft of the goal in it confirmed before the current lesson opened is given whole. The files of its folder " +
		"are in the workspace, as read_file reads them now; search_journal gives the lesson as the previous one is " +
		"given.\n\n"
	if dropped > 0 {
		legend = fmt.Sprintf("The %d lessons before these are not given: search_journal finds them, and the route says "+
			"the last verdict on each node. ", dropped) + legend
	}
	return legend
}

// sayLesson is a lesson as gradus tells it in a line: its folder and the paths of its files, more of
// them left unnamed, each verdict as the route tells it, with its time, the changes of the route
// made in it, and the tutor's summary of it.
func sayLesson(o lesson.Opened, files []string, more int, changes []route.Brief) string {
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
		Summary  string            `json:"summary,omitempty"`
	}{Lesson: widget.ID(o.Seq), Node: o.Node, Title: o.Title, Dir: o.Dir, Files: files, More: more, Closed: o.Closed, Changes: changes, Summary: o.Summary}
	for _, v := range o.Verdicts {
		told.Verdicts = append(told.Verdicts, toldOn(v))
	}
	return "Lesson " + widget.ID(o.Seq) + ", in short:\n" + plain(told)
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
