package widget

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The types of the entries of the tools and the widgets (DECISIONS.md, entry 30: a new kind of
// event is a new type).
const (
	// TypeTool is the model's: a call of a tool, under the seq of the call of the model it came in.
	// Its own seq is gradus's id of the call of the tool (entry 29).
	TypeTool = "call.tool"
	// TypeResult is gradus's: the result of a call of a tool, naming the call's seq.
	TypeResult = "call.result"
	// TypeAnswered is the learner's: an answer to a widget, naming the seq of the call of its
	// tool. A widget answered again has another such entry.
	TypeAnswered = "widget.answered"
	// TypeConfirmed is the learner's: a draft of the goal confirmed, naming the seq of the call of
	// its tool. Confirming calls the model, which builds the route (entry 32).
	TypeConfirmed = "goal.confirmed"
)

// ToolCall is the data of TypeTool: the seq of the call of the model's call.started, the tool's
// name, and its input as the model gave it.
type ToolCall struct {
	Call  int64           `json:"call"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// Result is the data of TypeResult: the seq of the call of the model and of the call of the tool,
// the text the model was given, and whether the input was refused, in which case nothing is shown. Card
// is of a call of show_kit alone (DECISIONS.md, entry 45): the card of the draft of a kit gradus shows the
// learner, which the model is not given; nil if gradus shows none, and in a journal older than it.
type Result struct {
	Call   int64      `json:"call"`
	Tool   int64      `json:"tool"`
	Text   string     `json:"text"`
	Failed bool       `json:"failed"`
	Card   *kits.Card `json:"card,omitempty"`
}

// Answered is the data of TypeAnswered: the seq of the call of the widget's tool, and the answer.
type Answered struct {
	Tool   int64           `json:"tool"`
	Answer json.RawMessage `json:"answer"`
}

// Confirmed is the data of TypeConfirmed: the seq of the call of the draft's tool.
type Confirmed struct {
	Tool int64 `json:"tool"`
}

// ID is gradus's id of the call of a tool whose entry is numbered seq, as the conversation of a
// call gives it to the model: the same whichever provider made the call.
func ID(seq int64) string {
	return "t" + strconv.FormatInt(seq, 10)
}

// The refusals of an answer and of a confirmation.
var (
	ErrNoWidget  = errors.New("there is no such widget to answer in the course")
	ErrBadAnswer = errors.New("the answer does not fit its widget")
	ErrNoDraft   = errors.New("there is no such draft of the goal in the course")
	ErrNotLatest = errors.New("a later draft of the goal has replaced this one")
	ErrConfirmed = errors.New("this draft of the goal is confirmed already")
)

// Widgets is what the journal of a course says of its tools: the calls, which of them are shown,
// the drafts of the goal in order, and which drafts were confirmed, in order.
type Widgets struct {
	calls     map[int64]ToolCall
	results   map[int64]bool
	shown     map[int64]bool
	drafts    []int64
	confirmed []int64
}

// Read reads the entries of the tools and the widgets from a course's journal; the others are
// passed over. An entry of these types whose data cannot be read, or that names a call of a tool
// it should not, fails the read with its number.
func Read(entries []journal.Entry) (*Widgets, error) {
	w := &Widgets{calls: map[int64]ToolCall{}, results: map[int64]bool{}, shown: map[int64]bool{}}
	for _, entry := range entries {
		switch entry.Type {
		case TypeTool:
			var data ToolCall
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			w.calls[entry.Seq] = data
		case TypeResult:
			var data Result
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			call, ok := w.calls[data.Tool]
			if !ok {
				return nil, fmt.Errorf("the journal's entry %d is the result of %d, which is no call of a tool", entry.Seq, data.Tool)
			}
			if w.results[data.Tool] {
				return nil, fmt.Errorf("the journal's entry %d is a second result of %d", entry.Seq, data.Tool)
			}
			w.results[data.Tool] = true
			// A widget is shown if its result says so and its input meets the schema of this
			// gradus: a provider may say otherwise, or the schema may have changed since.
			if !data.Failed && CheckInput(call.Name, call.Input) == nil {
				w.shown[data.Tool] = true
				if w.calls[data.Tool].Name == Goal {
					w.drafts = append(w.drafts, data.Tool)
				}
			}
		case TypeConfirmed:
			var data Confirmed
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			// Whether the draft was shown is not asked again: it was when it was confirmed, and a
			// schema changed since does not undo that.
			if w.calls[data.Tool].Name != Goal || !w.results[data.Tool] {
				return nil, fmt.Errorf("the journal's entry %d confirms %d, which is no draft of the goal", entry.Seq, data.Tool)
			}
			w.confirmed = append(w.confirmed, data.Tool)
		}
	}
	return w, nil
}

// Call is the call of a tool numbered seq, if there is one.
func (w *Widgets) Call(seq int64) (ToolCall, bool) {
	call, ok := w.calls[seq]
	return call, ok
}

// Answerable is the widget numbered seq, if the learner may answer it: a scale, a choice or a
// free text, shown. Any such widget may be answered, and answered again, at any time.
func (w *Widgets) Answerable(seq int64) (ToolCall, error) {
	call, ok := w.calls[seq]
	if !ok || !w.shown[seq] {
		return ToolCall{}, ErrNoWidget
	}
	switch call.Name {
	case Scale, Choice, Text:
		return call, nil
	}
	return ToolCall{}, ErrNoWidget
}

// Confirmable says whether the draft of the goal numbered seq may be confirmed: it is the latest
// one shown, and not confirmed yet.
func (w *Widgets) Confirmable(seq int64) error {
	switch {
	case w.calls[seq].Name != Goal || !w.shown[seq]:
		return ErrNoDraft
	case seq != w.drafts[len(w.drafts)-1]:
		return ErrNotLatest
	case len(w.confirmed) > 0 && w.confirmed[len(w.confirmed)-1] == seq:
		return ErrConfirmed
	}
	return nil
}

// Confirmed says whether a draft of the goal was confirmed: the course has a goal to build its route
// to (entry 32).
func (w *Widgets) Confirmed() bool {
	return len(w.confirmed) > 0
}

// IsConfirmed says whether the draft of the goal numbered seq was ever confirmed.
func (w *Widgets) IsConfirmed(seq int64) bool {
	return slices.Contains(w.confirmed, seq)
}

// Name is the course's name that its goal gives (entry 28): the subject of the draft confirmed
// last, or, if none is, of the latest draft. There is none before the first draft.
func (w *Widgets) Name() (string, bool) {
	var seq int64
	switch {
	case len(w.confirmed) > 0:
		seq = w.confirmed[len(w.confirmed)-1]
	case len(w.drafts) > 0:
		seq = w.drafts[len(w.drafts)-1]
	default:
		return "", false
	}
	draft, ok := w.draft(seq)
	return draft.Subject, ok
}

// Goal is the course's goal, the draft confirmed last, which the route leads to (entry 32): its
// subject, why, term and finish. There is none before a draft is confirmed.
func (w *Widgets) Goal() (GoalInput, bool) {
	if len(w.confirmed) == 0 {
		return GoalInput{}, false
	}
	return w.draft(w.confirmed[len(w.confirmed)-1])
}

// Kit is the id of the course's kit, which the goal confirmed last names (DECISIONS.md, entry 41):
// there is none before a draft is confirmed, nor when that draft names no kit, written before the
// kits. Whether this gradus has the kit is the registry's to say.
func (w *Widgets) Kit() (string, bool) {
	goal, ok := w.Goal()
	return goal.Kit, ok && goal.Kit != ""
}

// draft is the input of the draft of the goal numbered seq.
func (w *Widgets) draft(seq int64) (GoalInput, bool) {
	var draft GoalInput
	if err := json.Unmarshal(w.calls[seq].Input, &draft); err != nil {
		return GoalInput{}, false
	}
	return draft, true
}

// GoalInput is the input of a draft of the goal, as the learner confirms it: what to learn, why, the
// term, the finish, what the learner will be able to do, and the course's kit, by its id (entry
// 41), empty in a draft written before the kits.
type GoalInput struct {
	Subject string   `json:"subject"`
	Why     string   `json:"why"`
	Term    string   `json:"term"`
	Finish  []string `json:"finish"`
	Kit     string   `json:"kit,omitempty"`
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
