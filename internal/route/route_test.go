package route

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// first is a first route, as a model would build it: two chains to the finish, and a large topic.
const first = `{"reason":"Маршрут к цели","add":[
	{"node":"goroutines","title":"Горутины и планировщик"},
	{"node":"sync","title":"sync: Mutex, WaitGroup","after":["goroutines"]},
	{"node":"channels","title":"Каналы и select"},
	{"node":"context","title":"context и отмена","after":["channels"]},
	{"node":"design","title":"Проектирование под ограничения","area":true,"after":["sync","context"]}],
	"said":["goroutines"]}`

func built(t *testing.T) *Graph {
	t.Helper()
	g := New()
	if n, err := g.Change(json.RawMessage(first)); err != nil || n != 5 {
		t.Fatalf("Change of the first route = %d, %v", n, err)
	}
	return g
}

func keys(g *Graph) string {
	var out []string
	for _, n := range g.Nodes() {
		out = append(out, n.Key+"<"+strings.Join(n.After, ","))
	}
	return strings.Join(out, " ")
}

func TestAChangeBuildsTheRoute(t *testing.T) {
	g := built(t)
	want := []Node{
		{Key: "goroutines", Title: "Горутины и планировщик", Said: true},
		{Key: "sync", Title: "sync: Mutex, WaitGroup", After: []string{"goroutines"}},
		{Key: "channels", Title: "Каналы и select"},
		{Key: "context", Title: "context и отмена", After: []string{"channels"}},
		{Key: "design", Title: "Проектирование под ограничения", Area: true, After: []string{"sync", "context"}},
	}
	if got := g.Nodes(); !reflect.DeepEqual(got, want) {
		t.Errorf("Nodes = %+v\nwant %+v", got, want)
	}
}

func TestAChangeChangesRemovesAndMarks(t *testing.T) {
	g := built(t)
	_, err := g.Change(json.RawMessage(`{"reason":"Пробел в sync",
		"add":[{"node":"cond","title":"sync.Cond","after":["goroutines"],"from":"sync"}],
		"change":[{"node":"design","area":false,"after":["sync","cond"]},{"node":"sync","title":"sync"}],
		"remove":["context"],
		"said":["channels"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := keys(g); got != "goroutines< sync<goroutines channels< design<sync,cond cond<goroutines" {
		t.Errorf("the route is %s", got)
	}
	nodes := g.Nodes()
	if nodes[1].Title != "sync" || nodes[3].Area || !nodes[2].Said || nodes[4].From != "sync" {
		t.Errorf("the nodes are %+v", nodes)
	}
}

func TestARemovedNodeIsTakenOutOfWhatTheRestBuildOn(t *testing.T) {
	g := built(t)
	if _, err := g.Change(json.RawMessage(`{"reason":"Уже знает","remove":["sync","channels"]}`)); err != nil {
		t.Fatal(err)
	}
	if got := keys(g); got != "goroutines< context< design<context" {
		t.Errorf("the route is %s", got)
	}
}

func TestAKeyIsNeverGivenAgain(t *testing.T) {
	g := built(t)
	if _, err := g.Change(json.RawMessage(`{"reason":"r","remove":["design"]}`)); err != nil {
		t.Fatal(err)
	}
	before := keys(g)
	_, err := g.Change(json.RawMessage(`{"reason":"r","add":[{"node":"design","title":"Снова"}]}`))
	if err == nil || !strings.Contains(err.Error(), `the key "design" was given before`) {
		t.Errorf("Change = %v, want the key refused", err)
	}
	if keys(g) != before {
		t.Errorf("a refused change changed the route: %s", keys(g))
	}
}

func TestAChangeThatFailsChangesNothing(t *testing.T) {
	cases := map[string]string{
		`{"reason":"r"}`: "it adds, changes, removes and marks no node",
		`{"reason":"r","add":[{"node":"x","title":"X"}],"remove":["x"]}`:                         `the node "x" is named twice`,
		`{"reason":"r","change":[{"node":"sync","title":"A"},{"node":"sync","title":"B"}]}`:      `the node "sync" is named twice`,
		`{"reason":"r","add":[{"node":"sync","title":"X"}]}`:                                     `the key "sync" was given before`,
		`{"reason":"r","add":[{"node":"x","title":"X"}],"change":[{"node":"nope","title":"Y"}]}`: `there is no node "nope" to change`,
		`{"reason":"r","change":[{"node":"sync"}]}`:                                              `the change of "sync" gives nothing to change`,
		`{"reason":"r","remove":["nope"]}`:                                                       `there is no node "nope" to remove`,
		`{"reason":"r","add":[{"node":"x","title":"X","after":["nope"]}]}`:                       `the node "x" builds on "nope", which is not in the route`,
		`{"reason":"r","add":[{"node":"x","title":"X","after":["sync"]}],"remove":["sync"]}`:     `the node "x" builds on "sync", which is not in the route`,
		`{"reason":"r","change":[{"node":"design","after":["sync"]}],"remove":["sync"]}`:         `the node "design" builds on "sync"`,
		`{"reason":"r","add":[{"node":"x","title":"X","from":"nope"}]}`:                          `the node "x" is added from "nope"`,
		`{"reason":"r","add":[{"node":"x","title":"X","from":"sync"}],"remove":["sync"]}`:        `the node "x" is added from "sync"`,
		`{"reason":"r","add":[{"node":"x","title":"X","from":"x"}]}`:                             `the node "x" is added from itself`,
		`{"reason":"r","said":["nope"]}`:                                                         `there is no node "nope" to mark`,
		`{"reason":"r","said":["sync"],"remove":["sync"]}`:                                       `there is no node "sync" to mark`,
		`{"reason":"r","change":[{"node":"goroutines","after":["design"]}]}`:                     "a cycle: goroutines → design → sync → goroutines",
		`{"reason":"r","add":[{"node":"x","title":"X","after":["x"]}]}`:                          "a cycle: x → x",
		`{"reason":"r","add":[{"node":"x","title":"X"}],"colour":"red"}`:                         `"colour", which the tool does not take`,
		`{"reason":" ","add":[{"node":"x","title":"X"}]}`:                                        "reason is blank",
		`{"reason":"r","add":[{"node":"x","title":"` + strings.Repeat("ж", 81) + `"}]}`:          "longer than 80 characters",
		`{"reason":"r","add":[{"node":"x","title":"X","after":["a","a"]}]}`:                      "repeats an item",
		`{"add":[{"node":"x","title":"X"}]}`:                                                     `has no "reason"`,
		`not json`:                                                                               "the input is not JSON",
	}
	for input, says := range cases {
		g := built(t)
		before := keys(g)
		_, err := g.Change(json.RawMessage(input))
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("Change(%s) = %v, want %q", input, err, says)
		}
		if keys(g) != before || !g.Nodes()[0].Said || len(g.given) != 5 {
			t.Errorf("Change(%s) that failed changed the route: %s", input, keys(g))
		}
	}
}

func TestTheRouteHoldsSoManyNodesAtMost(t *testing.T) {
	g := New()
	add := func(from, to int) string {
		var nodes []string
		for i := from; i < to; i++ {
			nodes = append(nodes, fmt.Sprintf(`{"node":"n%d","title":"N%d"}`, i, i))
		}
		return `{"reason":"r","add":[` + strings.Join(nodes, ",") + `]}`
	}
	if n, err := g.Change(json.RawMessage(add(0, MaxNodes))); err != nil || n != MaxNodes {
		t.Fatalf("Change of %d nodes = %d, %v", MaxNodes, n, err)
	}
	_, err := g.Change(json.RawMessage(add(MaxNodes, MaxNodes+1)))
	if err == nil || !strings.Contains(err.Error(), "the route would have 61 nodes, more than 60") {
		t.Errorf("Change past the bound = %v", err)
	}
	if _, err := g.Change(json.RawMessage(`{"reason":"r","remove":["n0"],"add":[{"node":"m","title":"M"}]}`)); err != nil {
		t.Errorf("a change that keeps the count = %v", err)
	}
}

func TestToolRunsAChangeAndKeepsIt(t *testing.T) {
	g := New()
	tool := g.Tool()
	if tool.Name != Name || tool.Description == "" || !json.Valid(tool.Schema) || strings.ContainsAny(string(tool.Schema), "\n ") {
		t.Fatalf("the tool is %+v", tool)
	}
	text, failed := tool.Run(context.Background(), json.RawMessage(`{"reason":"r","add":[{"node":"a","title":"A"}]}`))
	if failed || text != "The route is changed: it has 1 nodes." {
		t.Errorf("Run = %q, %v", text, failed)
	}
	// A later call of the same call of the model builds on the earlier.
	text, failed = tool.Run(context.Background(), json.RawMessage(`{"reason":"r","add":[{"node":"b","title":"B","after":["a"]}]}`))
	if failed || text != "The route is changed: it has 2 nodes." {
		t.Errorf("Run = %q, %v", text, failed)
	}
	text, failed = tool.Run(context.Background(), json.RawMessage(`{"reason":"r","remove":["c"]}`))
	if !failed || text != `Nothing is changed: there is no node "c" to remove.` {
		t.Errorf("Run = %q, %v", text, failed)
	}
}

func TestToolIsSafeToRunAtOnce(t *testing.T) {
	g := New()
	run := func(in json.RawMessage) (string, bool) { return g.Tool().Run(context.Background(), in) }
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			run(json.RawMessage(fmt.Sprintf(`{"reason":"r","add":[{"node":"n%d","title":"N"}]}`, i)))
			_ = g.Say("n1", nil)
			_ = g.Has("n1")
		})
	}
	wg.Wait()
	if len(g.Nodes()) != 20 {
		t.Errorf("the route has %d nodes", len(g.Nodes()))
	}
}

func TestSayGivesTheRouteAsItStands(t *testing.T) {
	if got := New().Say("", nil); got != "The route of the course, as it stands: it has no node yet." {
		t.Errorf("Say of no route = %q", got)
	}
	lines := strings.Split(built(t).Say("design", nil), "\n")
	if len(lines) != 6 || !strings.HasPrefix(lines[0], "The route of the course, as it stands:") {
		t.Fatalf("Say = %q", lines)
	}
	if lines[1] != `{"node":"goroutines","title":"Горутины и планировщик","said":true}` ||
		lines[5] != `{"node":"design","title":"Проектирование под ограничения","area":true,"after":["sync","context"],"current":true}` {
		t.Errorf("Say = %q", lines)
	}
}

func TestSayGivesTheVerdicts(t *testing.T) {
	// The date in the layout of the time of a turn, in the zone of the journal's entry; a verdict with
	// no time, given in a call under way, with no date.
	lines := strings.Split(built(t).Say("", map[string]Verdict{
		"goroutines": {Passed: false, Mark: Executed, At: time.Date(2026, 12, 8, 15, 30, 59, 0, time.FixedZone("MSK", 3*60*60))},
		"sync":       {Passed: true, Mark: Judged},
		"gone":       {Passed: true, Mark: Judged},
	}), "\n")
	if !strings.Contains(lines[0], "verdict") || !strings.Contains(lines[0], "when it was given, at") {
		t.Errorf("the verdict is not explained: %q", lines[0])
	}
	if lines[1] != `{"node":"goroutines","title":"Горутины и планировщик","said":true,"verdict":{"passed":false,"mark":"executed","at":"2026-12-08 15:30 +03:00"}}` ||
		lines[2] != `{"node":"sync","title":"sync: Mutex, WaitGroup","after":["goroutines"],"verdict":{"passed":true,"mark":"judged"}}` ||
		strings.Contains(strings.Join(lines[3:], "\n"), "verdict") {
		t.Errorf("Say = %q", lines)
	}
}

func TestToldIsTheVerdictAsTheModelIsGivenIt(t *testing.T) {
	at := time.Date(2026, 12, 8, 9, 5, 30, 0, time.FixedZone("", -5*60*60))
	if got := string(Verdict{Passed: true, Mark: Executed, At: at}.Told()); got != `{"passed":true,"mark":"executed","at":"2026-12-08 09:05 -05:00"}` {
		t.Errorf("Told = %s", got)
	}
	if got := string(Verdict{Mark: Judged}.Told()); got != `{"passed":false,"mark":"judged"}` {
		t.Errorf("Told of a verdict with no time = %s", got)
	}
}

func TestSayGivesTitlesAsTheyAre(t *testing.T) {
	g := New()
	if _, err := g.Change(json.RawMessage(`{"reason":"r","add":[{"node":"ch","title":"<-ch & select"}]}`)); err != nil {
		t.Fatal(err)
	}
	if got := g.Say("", nil); !strings.HasSuffix(got, "\n"+`{"node":"ch","title":"<-ch & select"}`) {
		t.Errorf("Say = %q", got)
	}
}

func TestKnown(t *testing.T) {
	plain, said := Node{Key: "n"}, Node{Key: "n", Said: true}
	for _, c := range []struct {
		node Node
		v    Verdict
		ok   bool
		want string
	}{
		{plain, Verdict{}, false, ""},
		{said, Verdict{}, false, SaidSo},
		{plain, Verdict{Passed: true, Mark: Executed}, true, Proven},
		{said, Verdict{Passed: true, Mark: Executed}, true, Proven},
		{said, Verdict{Passed: true, Mark: Judged}, true, JudgedRight},
		{said, Verdict{Passed: false, Mark: Executed}, true, ""},
		{plain, Verdict{Passed: false, Mark: Judged}, true, ""},
	} {
		if got := Known(c.node, c.v, c.ok); got != c.want {
			t.Errorf("Known(%+v, %+v, %v) = %q, want %q", c.node, c.v, c.ok, got, c.want)
		}
	}
}

// entries is a journal of the calls of tools and their results, each a pair: the name, the input,
// and whether the result failed.
type call struct {
	name, input string
	failed      bool
}

func entries(t *testing.T, calls ...call) []journal.Entry {
	t.Helper()
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	out := []journal.Entry{{Seq: 1, At: at, By: journal.Learner, Type: "course.created", Data: json.RawMessage(`{"request":"Go"}`)}}
	add := func(by journal.Author, typ string, data any) int64 {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		seq := int64(len(out) + 1)
		out = append(out, journal.Entry{Seq: seq, At: at, By: by, Type: typ, Data: raw})
		return seq
	}
	for _, c := range calls {
		tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 2, Name: c.name, Input: json.RawMessage(c.input)})
		add(journal.Gradus, widget.TypeResult, widget.Result{Call: 2, Tool: tool, Text: "…", Failed: c.failed})
	}
	return out
}

// read is the route of the journal, as Read reads it, once a Reader is seen to give what Read gives at
// every point of it.
func read(t *testing.T, entries []journal.Entry) *Graph {
	t.Helper()
	r := NewReader()
	points := []*Graph{r.Graph()}
	for _, entry := range entries {
		if err := r.Add(entry); err != nil {
			t.Fatal(err)
		}
		points = append(points, r.Graph())
	}
	// Compared once the walk is over: what is read after a point does not change it.
	var g *Graph
	for i, got := range points {
		var err error
		if g, err = Read(entries[:i]); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, g) {
			t.Errorf("after %d entries the reader gives %+v, a reading of them %+v", i, got.Nodes(), g.Nodes())
		}
	}
	return g
}

func TestReadIsTheChangesWhoseResultDidNotFail(t *testing.T) {
	g := read(t, entries(t,
		call{Name, first, false},
		call{widget.Goal, `{"subject":"S","why":"W","term":"T","finish":["F"]}`, false},
		call{Name, `{"reason":"r","remove":["design"]}`, true},
		call{Name, `{"reason":"r","add":[{"node":"cond","title":"sync.Cond","after":["sync"]}]}`, false},
	))
	if got := keys(g); got != "goroutines< sync<goroutines channels< context<channels design<sync,context cond<sync" {
		t.Errorf("the route is %s", got)
	}
	// The calls 2 and 8 changed the route; 6 failed, and 4 is no change of it.
	for seq, want := range map[int64]bool{2: true, 4: false, 6: false, 8: true} {
		if g.Applied(seq) != want {
			t.Errorf("Applied(%d) = %v", seq, !want)
		}
	}
}

func TestReadPassesOverAChangeThisGradusDoesNotApply(t *testing.T) {
	g := read(t, entries(t,
		call{Name, first, false},
		// An operation this gradus does not know, written by another.
		call{Name, `{"reason":"r","split":["design"]}`, false},
		// A change its checks refuse: a key given before.
		call{Name, `{"reason":"r","add":[{"node":"sync","title":"S"}]}`, false},
		// A change that builds on one passed over is passed over too.
		call{Name, `{"reason":"r","add":[{"node":"x","title":"X"}],"split":["x"]}`, false},
		call{Name, `{"reason":"r","add":[{"node":"y","title":"Y","after":["x"]}]}`, false},
		// The course goes on.
		call{Name, `{"reason":"r","said":["channels"]}`, false},
	))
	if got := keys(g); got != "goroutines< sync<goroutines channels< context<channels design<sync,context" || !g.Nodes()[2].Said {
		t.Errorf("the route is %s", got)
	}
	// Only the first change and the last were applied.
	for seq, want := range map[int64]bool{2: true, 4: false, 6: false, 8: false, 10: false, 12: true} {
		if g.Applied(seq) != want {
			t.Errorf("Applied(%d) = %v", seq, !want)
		}
	}
}

func TestReadFailsOnAnEntryItCannotRead(t *testing.T) {
	broken := entries(t, call{Name, first, false})
	broken[2].Data = json.RawMessage(`{"tool":"two"}`)
	if _, err := Read(broken); err == nil || !strings.Contains(err.Error(), "entry 3") {
		t.Errorf("Read of a result it cannot read = %v", err)
	}
	broken = entries(t, call{Name, first, false})
	broken[1].Data = json.RawMessage(`{"name":1}`)
	if _, err := Read(broken); err == nil || !strings.Contains(err.Error(), "entry 2") {
		t.Errorf("Read of a call it cannot read = %v", err)
	}
}

// A node added from one that is removed is still one added: its from stays, and names no other node,
// since the key is never given again.
func TestANodeAddedFromOneRemovedStaysAdded(t *testing.T) {
	g := built(t)
	if _, err := g.Change(json.RawMessage(`{"reason":"r","add":[{"node":"cond","title":"sync.Cond","from":"sync"}]}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Change(json.RawMessage(`{"reason":"r","remove":["sync"]}`)); err != nil {
		t.Fatal(err)
	}
	nodes := g.Nodes()
	if last := nodes[len(nodes)-1]; last.Key != "cond" || last.From != "sync" {
		t.Errorf("the node added is %+v", last)
	}
}

func TestHas(t *testing.T) {
	g := built(t)
	if !g.Has("design") || g.Has("nothing") || New().Has("design") {
		t.Error("Has says what the route does not hold")
	}
}

func TestBriefOfGivesTheKeysAndTheReason(t *testing.T) {
	b, err := BriefOf(json.RawMessage(`{"reason":"Пробел в sync",
		"add":[{"node":"cond","title":"sync.Cond","after":["goroutines"],"from":"sync"}],
		"change":[{"node":"design","area":false}],"remove":["channels"],"said":["sync"]}`))
	want := Brief{Add: []string{"cond"}, Change: []string{"design"}, Remove: []string{"channels"}, Said: []string{"sync"}, Reason: "Пробел в sync"}
	if err != nil || !reflect.DeepEqual(b, want) {
		t.Errorf("BriefOf = %+v, %v", b, err)
	}
	raw, _ := json.Marshal(Brief{Said: []string{"sync"}, Reason: "r"})
	if string(raw) != `{"said":["sync"],"reason":"r"}` {
		t.Errorf("a brief is given as %s", raw)
	}
	for _, input := range []string{`{"reason":"r","split":["x"]}`, `[]`} {
		if _, err := BriefOf(json.RawMessage(input)); err == nil {
			t.Errorf("BriefOf(%s) is not refused", input)
		}
	}
}

func TestHoldRunsWhileTheNodeIsThere(t *testing.T) {
	g := New()
	if _, err := g.Change(json.RawMessage(`{"reason":"r","add":[{"node":"a","title":"A"}]}`)); err != nil {
		t.Fatal(err)
	}
	ran := false
	if err := g.Hold("a", func() error { ran = true; return nil }); err != nil || !ran {
		t.Errorf("Hold on a node of the route = %v, ran %v", err, ran)
	}
	want := errors.New("refused")
	if err := g.Hold("a", func() error { return want }); !errors.Is(err, want) {
		t.Errorf("Hold gives %v, not what f gave", err)
	}
	ran = false
	if err := g.Hold("none", func() error { ran = true; return nil }); err == nil || ran || !strings.Contains(err.Error(), `there is no node "none" in the route`) {
		t.Errorf("Hold on no node = %v, ran %v", err, ran)
	}
}
