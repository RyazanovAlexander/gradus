// Package finish is the finish of a course (DECISIONS.md, entry 34): the model proposes it with
// propose_finish, a card in the course's chat with its words of why the goal is reached, and the
// learner confirms it, finish.confirmed, as a draft of the goal is drafted and confirmed (entry 29).
// The confirmation calls no model.
//
// The finish is a projection of the journal, as the route and the lesson are: a proposal is a call
// of a tool, as every call is, and the course is at its finish when its latest confirmation comes
// after its latest goal confirmed. It locks nothing: the course goes on after it, and a later goal
// confirmed has no finish until one is confirmed for it.
//
// gradus checks the state — the route has a node, the proposal confirmed is the latest one shown,
// once, and made after the latest goal confirmed —, not whether the goal is reached: that is the
// model's, by the goal, and the learner's. gradus blocks no finish by what is known of the nodes.
package finish

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// Name is the name of the tool that proposes the finish.
const Name = "propose_finish"

// TypeConfirmed is the learner's: the proposal of the finish confirmed by the learner's action,
// naming the seq of the call of its tool. It calls no model. Its data is Confirmed.
const TypeConfirmed = "finish.confirmed"

// Confirmed is the data of TypeConfirmed: the seq of the call of the proposal's tool.
type Confirmed struct {
	Tool int64 `json:"tool"`
}

// The refusals of a confirmation: a number that is no proposal shown, a proposal a later one
// replaced, one confirmed already, and one made before the latest goal confirmed, which was about
// another goal.
var (
	ErrNoProposal = errors.New("there is no such proposal of the finish in the course")
	ErrNotLatest  = errors.New("a later proposal of the finish has replaced this one")
	ErrConfirmed  = errors.New("this proposal of the finish is confirmed already")
	ErrBeforeGoal = errors.New("this proposal of the finish was made before the latest goal was confirmed")
)

// description is what the tool is for, as the model is given it: what the card shows and what the
// learner does with it, nothing of when the goal is reached.
const description = "Propose the finish of the course: the learner sees a card in the chat with your words in " +
	"summary — why the goal confirmed last is reached — and beside them what gradus knows of each node of the " +
	"route: proven by doing, judged by eye, the learner's word, not begun, a large topic. The learner confirms " +
	"it, which comes as a turn of theirs, or says in a message that they are not ready. A later proposal " +
	"replaces it: only the latest can be confirmed. The finish locks nothing: the course stays open after it. " +
	"With no node in the route it is refused. The result says whether the card is shown, and if not, why."

// shown is the result of a proposal shown.
const shown = "The proposal of the finish is shown to the learner, who may confirm it or say they are not " +
	"ready in a later turn."

//go:embed propose_finish.json
var rawSchema []byte

// proposeSchema is the schema of the tool, read once: one that cannot be read is a fault of
// gradus, found by its first test.
var proposeSchema = func() *schema.Schema {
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

// Input is the input of the tool: the tutor's words of why the goal is reached.
type Input struct {
	Summary string `json:"summary"`
}

// CheckInput says how the input of a proposal does not meet the schema.
func CheckInput(raw json.RawMessage) error {
	return proposeSchema.Check(raw)
}

// Tool is propose_finish on the route of the call: its schema, and its Run, which shows the card,
// or refuses an input that does not meet the schema, or a route with no node, and nothing is shown.
func Tool(graph *route.Graph) provider.Tool {
	return provider.Tool{
		Name:        Name,
		Description: description,
		Schema:      compactSchema,
		Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			if err := CheckInput(raw); err != nil {
				return "Nothing is shown: " + err.Error() + ".", true
			}
			if len(graph.Nodes()) == 0 {
				return "Nothing is shown: the route has no node yet, and the finish is the end of a route.", true
			}
			return shown, false
		},
	}
}

// Finish is a finish confirmed: the seq of its entry and its time, the proposal it confirmed by the
// seq of the call of its tool, and the goal it reached, by the seq of the call of the draft of the
// goal confirmed last before it — the id the model knows the goal by; a draft is confirmed once.
type Finish struct {
	Seq      int64
	At       time.Time
	Proposal int64
	Goal     int64
}

// goal is a goal confirmed: the seq of its goal.confirmed, and of the call of its draft.
type goal struct {
	seq   int64
	draft int64
}

// Finishes is what the journal of a course says of its finish: the proposals, the goals confirmed
// and the finishes confirmed, each in order.
type Finishes struct {
	proposals map[int64]bool
	shown     []int64
	results   map[int64]int64
	// in is the call of the model each proposal came in, and ended the entry each call ended with.
	in       map[int64]int64
	ended    map[int64]int64
	goals    []goal
	finishes []Finish
}

// Read reads the proposals of the finish, the goals confirmed and the finishes confirmed from a
// course's journal; the other entries are passed over. A proposal is shown when its result did not
// fail and its input meets this gradus's schema. An entry of these types whose data cannot be read,
// or a confirmation that names no proposal, fails the read with its number.
func Read(entries []journal.Entry) (*Finishes, error) {
	f := &Finishes{proposals: map[int64]bool{}, results: map[int64]int64{}, in: map[int64]int64{}, ended: map[int64]int64{}}
	calls := map[int64]json.RawMessage{}
	for _, entry := range entries {
		switch entry.Type {
		case widget.TypeTool:
			var data widget.ToolCall
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			if data.Name == Name {
				calls[entry.Seq] = data.Input
				f.in[entry.Seq] = data.Call
			}
		case TypeCallEnded:
			var data struct {
				Call int64 `json:"call"`
			}
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			f.ended[data.Call] = entry.Seq
		case widget.TypeResult:
			var data widget.Result
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			input, ok := calls[data.Tool]
			if !ok {
				continue
			}
			delete(calls, data.Tool)
			f.proposals[data.Tool] = true
			if !data.Failed && CheckInput(input) == nil {
				f.shown = append(f.shown, data.Tool)
				f.results[data.Tool] = entry.Seq
			}
		case widget.TypeConfirmed:
			var data widget.Confirmed
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			f.goals = append(f.goals, goal{seq: entry.Seq, draft: data.Tool})
		case TypeConfirmed:
			var data Confirmed
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			// Whether the proposal was shown is not asked again: it was when it was confirmed, and a
			// schema changed since does not undo that.
			if !f.proposals[data.Tool] {
				return nil, fmt.Errorf("the journal's entry %d confirms %d, which is no proposal of the finish", entry.Seq, data.Tool)
			}
			var reached int64
			if len(f.goals) > 0 {
				reached = f.goals[len(f.goals)-1].draft
			}
			f.finishes = append(f.finishes, Finish{Seq: entry.Seq, At: entry.At, Proposal: data.Tool, Goal: reached})
		}
	}
	return f, nil
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}

// Latest is the latest proposal shown, by the order of the calls of its tool, not of their results:
// a card stands where its call is. There is none before the first.
func (f *Finishes) Latest() (int64, bool) {
	if len(f.shown) == 0 {
		return 0, false
	}
	return slices.Max(f.shown), true
}

// Shown says whether the proposal numbered seq is shown.
func (f *Finishes) Shown(seq int64) bool {
	return slices.Contains(f.shown, seq)
}

// Confirmable says whether the proposal numbered seq may be confirmed: it is the latest one shown,
// not confirmed yet, and made after the latest goal confirmed. An open lesson does not stop it.
func (f *Finishes) Confirmable(seq int64) error {
	latest, _ := f.Latest()
	switch {
	case !f.Shown(seq):
		return ErrNoProposal
	case seq != latest:
		return ErrNotLatest
	case slices.ContainsFunc(f.finishes, func(done Finish) bool { return done.Proposal == seq }):
		return ErrConfirmed
	case len(f.goals) > 0 && seq < f.goals[len(f.goals)-1].seq:
		return ErrBeforeGoal
	}
	return nil
}

// All are the finishes confirmed, in order.
func (f *Finishes) All() []Finish {
	return slices.Clone(f.finishes)
}

// Reached is the finish of the goal confirmed last, if the learner confirmed one after it: the
// latest. A goal confirmed after the finish has none until one is confirmed for it.
func (f *Finishes) Reached() (Finish, bool) {
	if len(f.finishes) == 0 {
		return Finish{}, false
	}
	last := f.finishes[len(f.finishes)-1]
	if len(f.goals) > 0 && last.Seq < f.goals[len(f.goals)-1].seq {
		return Finish{}, false
	}
	return last, true
}

// told is a finish as gradus tells the model of it.
type told struct {
	At       string `json:"at"`
	Proposal string `json:"proposal"`
	Goal     string `json:"goal"`
}

// Say is the finish as gradus tells the model of it, after the route and the open lesson (entry
// 34): each finish confirmed, one a line as JSON — when, the proposal confirmed and the goal it
// reached, by gradus's ids of their calls —, and whether the goal confirmed last has one yet. It is
// said once a goal is confirmed: before, there is no route and no finish.
func (f *Finishes) Say() string {
	var b strings.Builder
	if len(f.finishes) > 0 {
		b.WriteString("The finishes the learner confirmed, one on each line, as JSON — when they confirmed it (at), " +
			"your proposal of the finish they confirmed (proposal) and the goal it reached, by the id of its draft " +
			"(goal):\n")
		encoder := json.NewEncoder(&b)
		encoder.SetEscapeHTML(false)
		for _, done := range f.finishes {
			_ = encoder.Encode(told{At: done.At.Format(provider.TimeLayout), Proposal: widget.ID(done.Proposal), Goal: widget.ID(done.Goal)})
		}
	}
	if len(f.goals) == 0 {
		b.WriteString("No goal is confirmed yet.")
		return b.String()
	}
	last := " " + widget.ID(f.goals[len(f.goals)-1].draft) + ","
	if _, ok := f.Reached(); ok {
		b.WriteString("The goal confirmed last," + last + " has reached its finish: the learner confirmed it. The " +
			"course stays open.")
	} else {
		b.WriteString("The goal confirmed last," + last + " has no finish confirmed yet.")
	}
	return b.String()
}

// SayConfirmed is a finish confirmed, as the learner's turn gives it to the model. With summary,
// the words of the proposal, the turn gives them too: the proposal's call is in an older lesson of a
// long course, whose calls of tools are not given (entry 33), and the turn would name an id the model
// cannot see.
func SayConfirmed(tool int64, summary string) string {
	said := "Confirmed the proposal of the finish " + widget.ID(tool) + ": «Подтвердить финиш»."
	if summary != "" {
		said += " The proposal, whose call is not given here, said:\n" + summary
	}
	return said
}

// TypeCallEnded is the entry gradus writes when a call of the model ends, as internal/tutor names
// it (tutor.TypeCallEnded, which this package cannot import): its data names the call.
const TypeCallEnded = "call.ended"

// Card is a proposal shown, by the seq of the call of its tool, and the route its card in the
// chat shows, as the projection of the journal up to the entry numbered Upto, 0 for the journal as
// it stands (DECISIONS.md, entry 34, as decided when the finish's screen was built): a proposal
// confirmed shows what is known at its finish, up to the confirmation; one that may still be
// confirmed, the route as it stands, since that is what a confirmation records; any other — replaced
// by a later proposal or made before the latest goal confirmed — the route as the call it came in
// left it, up to the end of that call: within a call the results of its tools may come in another
// order than their calls, and a verdict whose lesson's result comes after the proposal's is the
// call's all the same, as it is at a confirmation, which comes after the call. A call with no end in
// the journal — a crash of gradus — is cut at the proposal's result.
type Card struct {
	Tool int64
	Upto int64
}

// Cards are the proposals shown, in the order of their calls, each with the route its card shows.
func (f *Finishes) Cards() []Card {
	tools := slices.Sorted(slices.Values(f.shown))
	out := make([]Card, 0, len(tools))
	for _, tool := range tools {
		card := Card{Tool: tool, Upto: f.results[tool]}
		if end, ok := f.ended[f.in[tool]]; ok && end > card.Upto {
			card.Upto = end
		}
		if i := slices.IndexFunc(f.finishes, func(done Finish) bool { return done.Proposal == tool }); i >= 0 {
			card.Upto = f.finishes[i].Seq
		} else if f.Confirmable(tool) == nil {
			card.Upto = 0
		}
		out = append(out, card)
	}
	return out
}

// Point is a course at a point of its journal: its route and its lessons as the journal left them
// there.
type Point struct {
	Route   *route.Graph
	Lessons *lesson.Lessons
}

// Upto are the points of the journal at the entries numbered seqs, each with its entry, by the
// number; 0 is the journal as it stands. Up to a finish confirmed, a point is what is known of each
// node at the finish (entry 34): what came after it does not change it. The journal is walked once,
// however many the points are, and no further than the last of them.
func Upto(entries []journal.Entry, seqs ...int64) (map[int64]Point, error) {
	points := slices.Compact(slices.Sorted(slices.Values(seqs)))
	// The journal as it stands is the last point.
	if len(points) > 0 && points[0] == 0 {
		points = append(points[1:], 0)
	}
	out := make(map[int64]Point, len(points))
	routes := route.NewReader()
	lessons := lesson.NewReader(routes.Applied)
	// reach keeps the first of the points left as the entries read so far leave the course.
	reach := func() {
		graph := routes.Graph()
		out[points[0]] = Point{Route: graph, Lessons: lessons.Lessons(graph)}
		points = points[1:]
	}
	for _, entry := range entries {
		for len(points) > 0 && points[0] != 0 && points[0] < entry.Seq {
			reach()
		}
		if len(points) == 0 {
			break
		}
		// The route first: the lessons ask it which of its changes were applied.
		if err := routes.Add(entry); err != nil {
			return nil, err
		}
		if err := lessons.Add(entry); err != nil {
			return nil, err
		}
	}
	for len(points) > 0 {
		reach()
	}
	return out, nil
}
