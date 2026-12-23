// Package route is the course's route (DECISIONS.md, entry 32): the graph of topics the model
// builds from the confirmed goal and changes by one tool, change_route, whose one call is one
// change of the graph. The graph is a projection of the journal: the changes whose result did not
// fail, in order. No entry of its own records it: a change is a call of a tool, as every call is
// (entry 29).
//
// gradus checks the graph a change leaves — every key it names is there, a new one is new, no
// cycle, the bounds that keep the graph drawable — and applies the change whole or not at all.
// These are checks of the state, not rules of teaching: what the route holds is the model's.
package route

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// Name is the name of the tool that changes the route.
const Name = "change_route"

// MaxNodes is how many nodes the route holds at most, large topics among them: a bound that keeps
// the graph drawable on the course's page, no rule of teaching. The schema bounds the rest.
const MaxNodes = 60

// description is what the tool is for, as the model is given it: what the graph is and what a
// change does, nothing of what to put in it.
const description = "Change the course's route: the graph of topics that leads the learner to the confirmed goal. " +
	"The goal is the finish, not a node: every node no other builds on leads to it. One call is one change, " +
	"applied whole or not at all, with its reason. add gives new nodes, each with a key of yours — unique in the " +
	"course and never given again, even after its node is removed —, a title, area true for a large topic to be " +
	"split into nodes later, after the nodes it builds on, and from the node whose gap or question it was added " +
	"from. change gives nodes that are there: what it gives replaces what was. remove takes nodes away, and out " +
	"of what the rest build on. said marks the nodes the learner's words cover. The route holds 60 nodes at " +
	"most, with no cycle. The result says whether the change was made, and if not, why."

//go:embed change_route.json
var rawSchema []byte

// changeSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var changeSchema = func() *schema.Schema {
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

// Node is a node of the route: the key the model gave it, its title, whether it is a large topic,
// the nodes it builds on, the node it was added from, if any, and whether the model marked it as
// covered by the learner's words.
type Node struct {
	Key   string   `json:"node"`
	Title string   `json:"title"`
	Area  bool     `json:"area,omitempty"`
	After []string `json:"after,omitempty"`
	From  string   `json:"from,omitempty"`
	Said  bool     `json:"said,omitempty"`
}

// The marks of a verdict, gradus's (entry 32): reached by running, when the verdict names runs of
// its call in the lesson's folder, or by judging, when it names none.
const (
	Executed = "executed"
	Judged   = "judged"
)

// Verdict is a verdict on a lesson: whether the solution was right, its mark, and when it was given
// — the time of its result's entry in the journal, which is the date of its node while it is the
// node's last verdict (entry 33). The date is the journal's alone: a verdict given in a call under
// way has none, its result not written yet, and is not told to the model before the next call reads
// it from the journal.
type Verdict struct {
	Passed bool
	Mark   string
	At     time.Time
}

// toldVerdict is a verdict as gradus tells the model of it: passed, mark and at, in the layout of
// the time of a turn; at is left out with no time.
type toldVerdict struct {
	Passed bool   `json:"passed"`
	Mark   string `json:"mark"`
	At     string `json:"at,omitempty"`
}

// tell is the verdict as gradus tells the model of it.
func tell(v Verdict) toldVerdict {
	told := toldVerdict{Passed: v.Passed, Mark: v.Mark}
	if !v.At.IsZero() {
		told.At = v.At.Format(provider.TimeLayout)
	}
	return told
}

// Told is the verdict as gradus tells the model of it, as JSON: passed, mark and at, in the layout
// of the time of a turn; at is left out with no time.
func (v Verdict) Told() json.RawMessage {
	raw, _ := json.Marshal(tell(v)) // a struct of a bool and two strings always marshals
	return raw
}

// What is known of the learner on a node, as Known gives it.
const (
	Proven      = "proven"
	JudgedRight = "judged"
	SaidSo      = "said"
)

// Known is what is known of the learner on the node, from the last verdict on a lesson of it, if
// there is one (entry 32): Proven, proven by a run, for a verdict that the solution is right
// reached by running; JudgedRight, checked by reading, for one reached by judging; nothing for a
// verdict that it is wrong. With no verdict, SaidSo, known from the learner's words, when the model
// marked the node so: a mark said never overrides a verdict.
func Known(n Node, v Verdict, ok bool) string {
	switch {
	case !ok && n.Said:
		return SaidSo
	case !ok || !v.Passed:
		return ""
	case v.Mark == Executed:
		return Proven
	}
	return JudgedRight
}

// change is the input of the tool.
type change struct {
	Reason string    `json:"reason"`
	Add    []added   `json:"add"`
	Change []changed `json:"change"`
	Remove []string  `json:"remove"`
	Said   []string  `json:"said"`
}

// added is a node a change adds.
type added struct {
	Node  string   `json:"node"`
	Title string   `json:"title"`
	Area  bool     `json:"area"`
	After []string `json:"after"`
	From  string   `json:"from"`
}

// changed is a node a change changes: what it gives replaces what was, and what it leaves out
// stays.
type changed struct {
	Node  string    `json:"node"`
	Title *string   `json:"title"`
	Area  *bool     `json:"area"`
	After *[]string `json:"after"`
}

// Graph is the route of a course: its nodes in the order they were added, every key ever given, so
// that none is given twice, and the calls of change_route of the journal it was read from that it
// applied, by their seq. It is safe to use from several goroutines.
type Graph struct {
	mu      sync.Mutex
	nodes   []Node
	given   map[string]bool
	applied map[int64]bool
}

// New is a route with no node.
func New() *Graph {
	return &Graph{given: map[string]bool{}, applied: map[int64]bool{}}
}

// Read is the route of a course's journal: each change_route whose result did not fail, applied in
// order. A change that this gradus does not apply — an input its schema refuses, or a change its
// checks refuse, since the gradus that wrote the journal was another — is passed over, as a widget
// whose input no longer meets its schema is not shown (entry 29), and the changes after it are
// applied to the route as it is. An entry of a call or a result whose data cannot be read fails it.
func Read(entries []journal.Entry) (*Graph, error) {
	r := NewReader()
	for _, entry := range entries {
		if err := r.Add(entry); err != nil {
			return nil, err
		}
	}
	return r.Graph(), nil
}

// Reader reads the route entry by entry, as Read reads a journal whole, for the route as the journal
// left it at several points of it: one walk of the journal gives them all.
type Reader struct {
	graph *Graph
	// calls are the inputs of the calls of change_route whose results are not read yet.
	calls map[int64]json.RawMessage
}

// NewReader is a reader before the first entry of a journal.
func NewReader() *Reader {
	return &Reader{graph: New(), calls: map[int64]json.RawMessage{}}
}

// Add reads the next entry of the journal. After an error the reader is not used again.
func (r *Reader) Add(entry journal.Entry) error {
	switch entry.Type {
	case widget.TypeTool:
		var data widget.ToolCall
		if err := decode(entry, &data); err != nil {
			return err
		}
		if data.Name == Name {
			r.calls[entry.Seq] = data.Input
		}
	case widget.TypeResult:
		var data widget.Result
		if err := decode(entry, &data); err != nil {
			return err
		}
		input, ok := r.calls[data.Tool]
		delete(r.calls, data.Tool)
		if !ok || data.Failed {
			return nil
		}
		if _, err := r.graph.Change(input); err == nil {
			r.graph.applied[data.Tool] = true
		}
	}
	return nil
}

// Graph is the route as the entries read so far leave it, a copy of its own: the entries read after
// it do not change it.
func (r *Reader) Graph() *Graph {
	return &Graph{nodes: clone(r.graph.nodes), given: maps.Clone(r.graph.given), applied: maps.Clone(r.graph.applied)}
}

// Applied is Graph.Applied of the route as the entries read so far leave it.
func (r *Reader) Applied(seq int64) bool {
	return r.graph.Applied(seq)
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}

// Applied says whether the call of change_route numbered seq, in the journal the route was read
// from, changed the route: its result did not fail, and this gradus applied it.
func (g *Graph) Applied(seq int64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.applied[seq]
}

// Brief is a change of the route in short, as an older lesson of a long course tells it
// (DECISIONS.md, entry 33): the keys it adds, changes, removes and marks as covered by the
// learner's words, and its reason.
type Brief struct {
	Add    []string `json:"add,omitempty"`
	Change []string `json:"change,omitempty"`
	Remove []string `json:"remove,omitempty"`
	Said   []string `json:"said,omitempty"`
	Reason string   `json:"reason"`
}

// BriefOf is the change the input of change_route gives, in short, or why its input is refused.
func BriefOf(input json.RawMessage) (Brief, error) {
	if err := changeSchema.Check(input); err != nil {
		return Brief{}, err
	}
	var c change
	if err := json.Unmarshal(input, &c); err != nil {
		return Brief{}, err
	}
	b := Brief{Remove: c.Remove, Said: c.Said, Reason: c.Reason}
	for _, a := range c.Add {
		b.Add = append(b.Add, a.Node)
	}
	for _, ch := range c.Change {
		b.Change = append(b.Change, ch.Node)
	}
	return b, nil
}

// Nodes are the route's nodes, in the order they were added.
func (g *Graph) Nodes() []Node {
	g.mu.Lock()
	defer g.mu.Unlock()
	return clone(g.nodes)
}

func clone(nodes []Node) []Node {
	out := make([]Node, len(nodes))
	for i, n := range nodes {
		n.After = slices.Clone(n.After)
		out[i] = n
	}
	return out
}

// Change applies the change the input of change_route gives, whole, and says how many nodes the
// route has after it; or it says why not, and the route stays as it was.
func (g *Graph) Change(input json.RawMessage) (int, error) {
	if err := changeSchema.Check(input); err != nil {
		return 0, err
	}
	var c change
	if err := json.Unmarshal(input, &c); err != nil {
		return 0, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	next, err := g.apply(c)
	if err != nil {
		return 0, err
	}
	g.nodes = next
	for _, a := range c.Add {
		g.given[a.Node] = true
	}
	return len(next), nil
}

// apply is the route the change leaves, or why the change is refused; g's lock is held.
func (g *Graph) apply(c change) ([]Node, error) {
	if len(c.Add)+len(c.Change)+len(c.Remove)+len(c.Said) == 0 {
		return nil, errors.New("it adds, changes, removes and marks no node")
	}
	named := map[string]bool{}
	for _, key := range keysOf(c) {
		if named[key] {
			return nil, fmt.Errorf("the node %q is named twice in add, change and remove", key)
		}
		named[key] = true
	}

	nodes := clone(g.nodes)
	at := map[string]int{}
	for i, n := range nodes {
		at[n.Key] = i
	}
	for _, a := range c.Add {
		if g.given[a.Node] {
			return nil, fmt.Errorf("the key %q was given before: a key is never given again, even after its node is removed", a.Node)
		}
		at[a.Node] = len(nodes)
		nodes = append(nodes, Node{Key: a.Node, Title: a.Title, Area: a.Area, After: a.After, From: a.From})
	}
	for _, ch := range c.Change {
		i, ok := at[ch.Node]
		switch {
		case !ok:
			return nil, fmt.Errorf("there is no node %q to change", ch.Node)
		case ch.Title == nil && ch.Area == nil && ch.After == nil:
			return nil, fmt.Errorf("the change of %q gives nothing to change", ch.Node)
		}
		if ch.Title != nil {
			nodes[i].Title = *ch.Title
		}
		if ch.Area != nil {
			nodes[i].Area = *ch.Area
		}
		if ch.After != nil {
			nodes[i].After = *ch.After
		}
	}
	removed := map[string]bool{}
	for _, key := range c.Remove {
		if _, ok := at[key]; !ok {
			return nil, fmt.Errorf("there is no node %q to remove", key)
		}
		removed[key] = true
	}
	// What the change gives names only nodes that stay; the rest no longer build on those removed.
	// A node added from one removed keeps its from: it was added so, which the mark of a node
	// added says (entry 32), and the key is never given again to another node.
	gives := map[string]bool{}
	for _, a := range c.Add {
		gives[a.Node] = true
	}
	for _, ch := range c.Change {
		gives[ch.Node] = ch.After != nil
	}
	kept := nodes[:0]
	for _, n := range nodes {
		if removed[n.Key] {
			continue
		}
		if !gives[n.Key] {
			n.After = slices.DeleteFunc(n.After, func(key string) bool { return removed[key] })
		}
		kept = append(kept, n)
	}
	nodes = kept
	at = map[string]int{}
	for i, n := range nodes {
		at[n.Key] = i
	}
	for _, n := range nodes {
		if !gives[n.Key] {
			continue
		}
		for _, key := range n.After {
			if _, ok := at[key]; !ok {
				return nil, fmt.Errorf("the node %q builds on %q, which is not in the route", n.Key, key)
			}
		}
	}
	for _, a := range c.Add {
		_, ok := at[a.From]
		switch {
		case a.From == "":
		case a.From == a.Node:
			return nil, fmt.Errorf("the node %q is added from itself", a.Node)
		case !ok:
			return nil, fmt.Errorf("the node %q is added from %q, which is not in the route", a.Node, a.From)
		}
	}
	for _, key := range c.Said {
		i, ok := at[key]
		if !ok {
			return nil, fmt.Errorf("there is no node %q to mark as covered by the learner's words", key)
		}
		nodes[i].Said = true
	}
	if len(nodes) > MaxNodes {
		return nil, fmt.Errorf("the route would have %d nodes, more than %d", len(nodes), MaxNodes)
	}
	if cycle := cycleOf(nodes, at); cycle != nil {
		return nil, fmt.Errorf("the nodes build on each other in a cycle: %s", strings.Join(cycle, " → "))
	}
	return nodes, nil
}

// keysOf are the keys the change adds, changes and removes, in that order.
func keysOf(c change) []string {
	var keys []string
	for _, a := range c.Add {
		keys = append(keys, a.Node)
	}
	for _, ch := range c.Change {
		keys = append(keys, ch.Node)
	}
	return append(keys, c.Remove...)
}

// cycleOf is a cycle of the nodes by what they build on, its first node repeated at its end, or nil
// if there is none. Every key a node builds on is one of the nodes, at its place in at.
func cycleOf(nodes []Node, at map[string]int) []string {
	const (
		unseen = iota
		open
		done
	)
	state := make([]int, len(nodes))
	var path []string
	var visit func(i int) []string
	visit = func(i int) []string {
		state[i] = open
		path = append(path, nodes[i].Key)
		for _, key := range nodes[i].After {
			j := at[key]
			switch state[j] {
			case open:
				start := slices.Index(path, key)
				return append(slices.Clone(path[start:]), key)
			case unseen:
				if cycle := visit(j); cycle != nil {
					return cycle
				}
			}
		}
		path = path[:len(path)-1]
		state[i] = done
		return nil
	}
	for i := range nodes {
		if state[i] == unseen {
			if cycle := visit(i); cycle != nil {
				return cycle
			}
		}
	}
	return nil
}

// Tool is change_route on this route: its schema, and its Run, which applies a change to the route
// and keeps it, so that a later call of the same call of the model builds on it.
func (g *Graph) Tool() provider.Tool {
	return provider.Tool{
		Name:        Name,
		Description: description,
		Schema:      compactSchema,
		Run: func(_ context.Context, input json.RawMessage) (string, bool) {
			n, err := g.Change(input)
			if err != nil {
				return "Nothing is changed: " + err.Error() + ".", true
			}
			return fmt.Sprintf("The route is changed: it has %d nodes.", n), false
		},
	}
}

// Has says whether the route has the node with the key.
func (g *Graph) Has(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.ContainsFunc(g.nodes, func(n Node) bool { return n.Key == key })
}

// Hold runs f while the route has the node with the key and does not change: a change of the route
// at the same time waits for f to end. With no such node, f does not run, and Hold says so. f does
// not call the route.
func (g *Graph) Hold(key string, f func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !slices.ContainsFunc(g.nodes, func(n Node) bool { return n.Key == key }) {
		return fmt.Errorf("there is no node %q in the route", key)
	}
	return f()
}

// said is a node as gradus tells the model of it: its marks, the last verdict on a lesson of it, and
// whether it is the current one.
type said struct {
	Node
	Verdict *toldVerdict `json:"verdict,omitempty"`
	Current bool         `json:"current,omitempty"`
}

// Say is the route as gradus tells the model of it, after the conversation (entry 32): each node's
// key, title, what it builds on, its marks and the last verdict on a lesson of it with its date,
// from verdicts by the node's key, one node a line, as JSON; the node with the key current, that of
// the open lesson, is marked so. With no lesson open, current is empty.
func (g *Graph) Say(current string, verdicts map[string]Verdict) string {
	nodes := g.Nodes()
	if len(nodes) == 0 {
		return "The route of the course, as it stands: it has no node yet."
	}
	var b strings.Builder
	b.WriteString("The route of the course, as it stands: one node on each line, as JSON — its key, its title, " +
		"the nodes it builds on (after), whether it is a large topic (area), the node it was added from (from), " +
		"whether the learner's words cover it (said), the last verdict on a lesson of it (verdict: whether the " +
		"solution was right, passed, its mark, executed when it rests on a run that checks, judged when on none, and when it was " +
		"given, at), and whether it is the node of the open lesson (current). " +
		"The finish is the confirmed goal, which every node no other builds on leads to.\n")
	// One node a line, <, > and & as they are: the model reads the titles, not a page.
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	for _, n := range nodes {
		node := said{Node: n, Current: current != "" && n.Key == current}
		if v, ok := verdicts[n.Key]; ok {
			told := tell(v)
			node.Verdict = &told
		}
		_ = encoder.Encode(node)
	}
	return strings.TrimSuffix(b.String(), "\n")
}
