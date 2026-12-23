package finish

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// base is the time of the first entry; each entry is a minute after the one before it.
var base = time.Date(2026, 12, 9, 18, 0, 0, 0, time.FixedZone("MSK", 3*60*60))

// course is a journal written as gradus writes it, for the tests.
type course struct {
	t       *testing.T
	entries []journal.Entry
}

func newCourse(t *testing.T) *course {
	c := &course{t: t}
	c.add(journal.Learner, "course.created", map[string]string{"request": "Go"})
	return c
}

func (c *course) add(by journal.Author, typ string, data any) int64 {
	c.t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		c.t.Fatal(err)
	}
	seq := int64(len(c.entries) + 1)
	c.entries = append(c.entries, journal.Entry{Seq: seq, At: base.Add(time.Duration(seq) * time.Minute), By: by, Type: typ, Data: raw})
	return seq
}

// call is a call of the tool with its result, failed or not; it gives the seq of the call.
func (c *course) call(name, input string, failed bool) int64 {
	tool := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: tool, Text: "…", Failed: failed})
	return tool
}

// goal is a draft of the goal confirmed; it gives the seq of the draft's call.
func (c *course) goal() int64 {
	draft := c.call(widget.Goal, `{"subject":"Go","why":"писать конкурентный код","term":"месяц","finish":["гонки"]}`, false)
	c.add(journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	return draft
}

func (c *course) propose() int64 {
	return c.call(Name, `{"summary":"Цель достигнута: гонки находите запуском."}`, false)
}

func (c *course) confirm(tool int64) int64 {
	return c.add(journal.Learner, TypeConfirmed, Confirmed{Tool: tool})
}

// read is the finishes of the journal, once Upto is seen to give, for every point of it at once, what
// a reading of the journal up to that point gives.
func (c *course) read() *Finishes {
	c.t.Helper()
	f, err := Read(c.entries)
	if err != nil {
		c.t.Fatal(err)
	}
	seqs := []int64{0}
	for _, entry := range c.entries {
		seqs = append(seqs, entry.Seq)
	}
	points, err := Upto(c.entries, seqs...)
	if err != nil || len(points) != len(seqs) {
		c.t.Fatalf("Upto gives %d points of %d, %v", len(points), len(seqs), err)
	}
	for _, seq := range seqs {
		before := c.entries
		if seq > 0 {
			before = c.entries[:seq]
		}
		graph, err := route.Read(before)
		if err != nil {
			c.t.Fatal(err)
		}
		lessons, err := lesson.Read(before, graph)
		if err != nil {
			c.t.Fatal(err)
		}
		if !reflect.DeepEqual(points[seq], Point{Route: graph, Lessons: lessons}) {
			c.t.Errorf("up to the entry %d the route is %+v, the lessons %+v; want %+v and %+v", seq,
				points[seq].Route.Nodes(), points[seq].Lessons.All(), graph.Nodes(), lessons.All())
		}
	}
	return f
}

// upto is the one point of the journal at the entry numbered seq.
func (c *course) upto(seq int64) (*route.Graph, *lesson.Lessons) {
	c.t.Helper()
	points, err := Upto(c.entries, seq)
	if err != nil || len(points) != 1 {
		c.t.Fatalf("Upto %d gives %d points, %v", seq, len(points), err)
	}
	return points[seq].Route, points[seq].Lessons
}

const buildRoute = `{"reason":"r","add":[{"node":"race","title":"Гонки"},{"node":"mutex","title":"Mutex","after":["race"]}]}`

func TestTheSchemaIsReadAndGiven(t *testing.T) {
	if !json.Valid(compactSchema) || proposeSchema == nil {
		t.Fatal("the schema is not read")
	}
	tool := Tool(route.New())
	if tool.Name != Name || tool.Description == "" || string(tool.Schema) != string(compactSchema) {
		t.Errorf("the tool is %+v", tool)
	}
}

func TestTheToolShowsTheCardOrRefuses(t *testing.T) {
	g := route.New()
	run := func(input string) (string, bool) {
		return Tool(g).Run(context.Background(), json.RawMessage(input))
	}
	if text, failed := run(`{"summary":"Готово."}`); !failed || !strings.Contains(text, "the route has no node yet") {
		t.Errorf("a proposal on a route with no node = %q, %v", text, failed)
	}
	if _, err := g.Change(json.RawMessage(buildRoute)); err != nil {
		t.Fatal(err)
	}
	if text, failed := run(`{"summary":"Готово."}`); failed || text != shown {
		t.Errorf("a proposal = %q, %v", text, failed)
	}
	for _, input := range []string{
		`{}`,
		`{"summary":"   "}`,
		`{"summary":"Готово.","why":"x"}`,
		`{"summary":"` + strings.Repeat("я", 16385) + `"}`,
		`not json`,
	} {
		if text, failed := run(input); !failed || !strings.HasPrefix(text, "Nothing is shown: ") {
			t.Errorf("propose_finish %.40s = %q, %v; want it refused", input, text, failed)
		}
	}
	if _, failed := run(`{"summary":"` + strings.Repeat("я", 16384) + `"}`); failed {
		t.Error("a summary of 16384 characters is refused")
	}
}

func TestAFinishIsProposedAndConfirmed(t *testing.T) {
	c := newCourse(t)
	draft := c.goal()
	c.call(route.Name, buildRoute, false)
	// A lesson open does not stop the finish.
	c.call(lesson.Name, `{"node":"race","title":"t","dir":"a","theory":"т","task":"з"}`, false)
	if _, ok := c.read().Latest(); ok {
		t.Fatal("a proposal before any")
	}
	failed := c.call(Name, `{"summary":"Готово."}`, true)
	other := c.call(Name, `{"summary":"Готово.","why":"another gradus"}`, false)
	first := c.propose()
	latest := c.propose()
	f := c.read()
	if got, ok := f.Latest(); !ok || got != latest || f.Shown(failed) || f.Shown(other) || !f.Shown(first) {
		t.Fatalf("the latest proposal is %d, %v", got, ok)
	}
	for _, refused := range []struct {
		seq  int64
		want error
	}{
		{failed, ErrNoProposal}, {other, ErrNoProposal}, {draft, ErrNoProposal}, {999, ErrNoProposal},
		{first, ErrNotLatest},
	} {
		if err := f.Confirmable(refused.seq); !errors.Is(err, refused.want) {
			t.Errorf("Confirmable(%d) = %v, want %v", refused.seq, err, refused.want)
		}
	}
	if err := f.Confirmable(latest); err != nil {
		t.Fatalf("the latest proposal is not confirmable: %v", err)
	}
	if _, ok := f.Reached(); ok {
		t.Error("the finish is reached before it is confirmed")
	}
	confirmed := c.confirm(latest)
	f = c.read()
	want := Finish{Seq: confirmed, At: base.Add(time.Duration(confirmed) * time.Minute), Proposal: latest, Goal: draft}
	if got, ok := f.Reached(); !ok || got != want {
		t.Errorf("Reached = %+v, %v; want %+v", got, ok, want)
	}
	if err := f.Confirmable(latest); !errors.Is(err, ErrConfirmed) {
		t.Errorf("a proposal confirmed again: %v", err)
	}
	// The finish of the same goal proposed and confirmed again is a second finish: nothing forbids it.
	again := c.propose()
	c.confirm(again)
	if all := c.read().All(); len(all) != 2 || all[1].Proposal != again || all[1].Goal != draft {
		t.Errorf("the finishes are %+v", all)
	}
}

func TestANewGoalHasNoFinish(t *testing.T) {
	c := newCourse(t)
	first := c.goal()
	c.call(route.Name, buildRoute, false)
	proposal := c.propose()
	c.confirm(proposal)
	late := c.propose()
	second := c.goal()
	f := c.read()
	if _, ok := f.Reached(); ok {
		t.Error("a goal confirmed after the finish has reached it")
	}
	// A proposal made before the latest goal confirmed was about another goal.
	if err := f.Confirmable(late); !errors.Is(err, ErrBeforeGoal) {
		t.Errorf("a proposal before the latest goal: %v", err)
	}
	if all := f.All(); len(all) != 1 || all[0].Goal != first {
		t.Errorf("the earlier finish is %+v", all)
	}
	got := f.Say()
	if !strings.Contains(got, `{"at":"2026-12-09 18:`) || !strings.Contains(got, `"proposal":"`+widget.ID(proposal)+`","goal":"`+widget.ID(first)+`"}`) ||
		!strings.HasSuffix(got, "The goal confirmed last, "+widget.ID(second)+", has no finish confirmed yet.") {
		t.Errorf("Say = %q", got)
	}
	// Its own finish reaches it.
	c.confirm(c.propose())
	if done, ok := c.read().Reached(); !ok || done.Goal != second {
		t.Errorf("Reached = %+v, %v", done, ok)
	}
}

func TestSay(t *testing.T) {
	c := newCourse(t)
	if got := c.read().Say(); got != "No goal is confirmed yet." {
		t.Errorf("Say before a goal = %q", got)
	}
	draft := c.goal()
	if got := c.read().Say(); got != "The goal confirmed last, "+widget.ID(draft)+", has no finish confirmed yet." {
		t.Errorf("Say with no finish = %q", got)
	}
	proposal := c.propose()
	confirmed := c.confirm(proposal)
	at := base.Add(time.Duration(confirmed) * time.Minute).Format("2006-01-02 15:04 -07:00")
	want := "The finishes the learner confirmed, one on each line, as JSON — when they confirmed it (at), your " +
		"proposal of the finish they confirmed (proposal) and the goal it reached, by the id of its draft (goal):\n" +
		`{"at":"` + at + `","proposal":"` + widget.ID(proposal) + `","goal":"` + widget.ID(draft) + `"}` + "\n" +
		"The goal confirmed last, " + widget.ID(draft) + ", has reached its finish: the learner confirmed it. The course stays open."
	if got := c.read().Say(); got != want {
		t.Errorf("Say =\n%s\nwant\n%s", got, want)
	}
	if got := SayConfirmed(12, ""); got != "Confirmed the proposal of the finish t12: «Подтвердить финиш»." {
		t.Errorf("SayConfirmed = %q", got)
	}
}

func TestReadFails(t *testing.T) {
	c := newCourse(t)
	c.goal()
	c.confirm(2) // the draft's call, no proposal
	if _, err := Read(c.entries); err == nil || !strings.Contains(err.Error(), "which is no proposal of the finish") {
		t.Errorf("a confirmation of no proposal: %v", err)
	}
	for _, typ := range []string{widget.TypeTool, widget.TypeResult, widget.TypeConfirmed, TypeConfirmed} {
		entries := []journal.Entry{{Seq: 1, Type: typ, Data: json.RawMessage(`[]`)}}
		if _, err := Read(entries); err == nil || !strings.Contains(err.Error(), "entry 1") {
			t.Errorf("%s that cannot be read: %v", typ, err)
		}
	}
}

// What is known of the nodes at the finish is the route's projection up to the confirmation: a
// verdict after it does not change it.
func TestUptoTheFinishIsTheRouteAtIt(t *testing.T) {
	c := newCourse(t)
	c.goal()
	c.call(route.Name, buildRoute, false)
	c.call(lesson.Name, `{"node":"race","title":"t","dir":"a","theory":"т","task":"з"}`, false)
	c.confirm(c.propose())
	c.call(lesson.VerdictName, `{"passed":true,"runs":[]}`, false)
	c.call(route.Name, `{"reason":"r","said":["mutex"]}`, false)
	done, ok := c.read().Reached()
	if !ok {
		t.Fatal("no finish")
	}
	graph, lessons := c.upto(done.Seq)
	if len(lessons.Verdicts()) != 0 {
		t.Errorf("a verdict after the finish is known at it: %+v", lessons.Verdicts())
	}
	var said []bool
	for _, n := range graph.Nodes() {
		said = append(said, n.Said)
	}
	if !reflect.DeepEqual(said, []bool{false, false}) {
		t.Errorf("a mark after the finish is known at it: %v", said)
	}
	if _, open := lessons.Open(); !open {
		t.Error("the lesson open at the finish is not")
	}
	// Past the journal, and at 0, the whole journal knows them.
	if graph, lessons := c.upto(1000); len(lessons.Verdicts()) != 1 || !graph.Nodes()[1].Said {
		t.Errorf("past the journal the route is %+v, the verdicts %+v", graph.Nodes(), lessons.Verdicts())
	}
	// A change of the route that removes the open lesson's node closes the lesson from then on, not
	// before.
	c.call(lesson.Name, `{"node":"mutex","title":"t","dir":"b","theory":"т","task":"з"}`, false)
	open := int64(len(c.entries))
	c.call(route.Name, `{"reason":"r","remove":["mutex"]}`, false)
	c.call(lesson.Name, `{"node":"race","title":"t","dir":"c","theory":"т","task":"з"}`, false)
	c.read()
	if _, lessons := c.upto(open); lessons.All()[1].Closed != "" {
		t.Errorf("before its node was removed the lesson is closed: %+v", lessons.All()[1])
	}
	if _, lessons := c.upto(0); lessons.All()[1].Closed != lesson.ClosedRoute {
		t.Errorf("the lesson whose node was removed is closed by %q", lessons.All()[1].Closed)
	}
}

func TestSayConfirmedGivesTheProposalsWords(t *testing.T) {
	if got := SayConfirmed(12, "Цель достигнута."); got != "Confirmed the proposal of the finish t12: «Подтвердить финиш». The proposal, whose call is not given here, said:\nЦель достигнута." {
		t.Errorf("SayConfirmed = %q", got)
	}
}

// A card shows the route as the owner decided when the finish's screen was built: a replaced
// proposal as at its result, the latest one that may be confirmed as it stands, a confirmed one as
// at its confirmation, and one made before the latest goal as at its result.
func TestCardsSayWhichRouteEachShows(t *testing.T) {
	c := newCourse(t)
	c.goal()
	c.call(route.Name, buildRoute, false)
	if cards := c.read().Cards(); len(cards) != 0 {
		t.Errorf("the cards before a proposal are %+v", cards)
	}
	replaced := c.propose()
	c.call(Name, `{"summary":" "}`, false) // refused by the schema: no card
	c.call(Name, `{"summary":"Готово."}`, true)
	latest := c.propose()
	f := c.read()
	want := []Card{{Tool: replaced, Upto: replaced + 1}, {Tool: latest, Upto: 0}}
	if got := f.Cards(); !reflect.DeepEqual(got, want) {
		t.Errorf("the cards are %+v, want %+v", got, want)
	}
	confirmed := c.confirm(latest)
	late := c.propose()
	c.goal()
	want = []Card{{Tool: replaced, Upto: replaced + 1}, {Tool: latest, Upto: confirmed}, {Tool: late, Upto: late + 1}}
	if got := c.read().Cards(); !reflect.DeepEqual(got, want) {
		t.Errorf("the cards are %+v, want %+v", got, want)
	}
	// Upto 0 is the journal as it stands.
	if graph, _ := c.upto(0); len(graph.Nodes()) != 2 {
		t.Errorf("Upto 0 = %+v", graph.Nodes())
	}
	if graph, _ := c.upto(1); len(graph.Nodes()) != 0 {
		t.Errorf("Upto 1 = %+v", graph.Nodes())
	}
}

// An entry that cannot be read fails the points after it alone: the journal is read no further than
// the last point asked for.
func TestUptoReadsNoFurtherThanItsLastPoint(t *testing.T) {
	c := newCourse(t)
	c.call(route.Name, buildRoute, false)
	c.add(journal.Learner, lesson.TypeSkipped, []int{})
	last := c.add(journal.Model, widget.TypeTool, []int{})
	if graph, _ := c.upto(last - 2); len(graph.Nodes()) != 2 {
		t.Errorf("the route before the entries that cannot be read is %+v", graph.Nodes())
	}
	if _, err := Upto(c.entries, 1, 0); err == nil || !strings.Contains(err.Error(), "entry 4") {
		t.Errorf("the journal as it stands with a skip that cannot be read: %v", err)
	}
	c.entries = append(c.entries[:3], c.entries[4])
	if _, err := Upto(c.entries, 1, last); err == nil || !strings.Contains(err.Error(), "entry 5") {
		t.Errorf("a point past a call that cannot be read: %v", err)
	}
}

// A card replaced shows the route as the call it came in left it: within a call the results may
// come in another order than the calls, and a verdict whose lesson's result comes after the
// proposal's is known on its card all the same.
func TestACardReplacedShowsItsCallWhole(t *testing.T) {
	c := newCourse(t)
	c.goal()
	c.call(route.Name, buildRoute, false)
	call := c.add(journal.Gradus, "call.started", map[string]int64{"cause": 1})
	tool := func(name, input string) int64 {
		return c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: name, Input: json.RawMessage(input)})
	}
	result := func(tool int64, text string) {
		c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool, Text: text})
	}
	opened := tool(lesson.Name, `{"node":"race","title":"t","dir":"a","theory":"т","task":"з"}`)
	verdict := tool(lesson.VerdictName, `{"passed":true,"runs":[]}`)
	proposal := tool(Name, `{"summary":"Готово."}`)
	result(verdict, `The verdict is kept on the lesson in the folder "a": the solution is right, judged. The lesson is closed.`)
	result(proposal, "shown")
	result(opened, "open")
	ended := c.add(journal.Gradus, TypeCallEnded, map[string]int64{"call": call})
	c.propose()
	cards := c.read().Cards()
	if len(cards) != 2 || cards[0].Tool != proposal || cards[0].Upto != ended {
		t.Fatalf("the cards are %+v, want the first up to %d", cards, ended)
	}
	_, lessons := c.upto(cards[0].Upto)
	if _, ok := lessons.Verdicts()["race"]; !ok {
		t.Errorf("the verdict of the proposal's call is not known on its card: %+v", lessons.Verdicts())
	}
}
