package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// script is a provider whose n-th call gives the n-th events, the request's tools run on each call
// of a tool, as an API's loop runs them.
type script struct {
	calls [][]provider.Event

	mu       sync.Mutex
	requests []provider.Request
}

func (*script) Name() string { return fake.Name }

func (s *script) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	s.mu.Lock()
	n := len(s.requests)
	s.requests = append(s.requests, req)
	s.mu.Unlock()
	return (&fake.Provider{Events: s.calls[n], RunTools: true}).Call(ctx, req, emit)
}

func (s *script) Requests() []provider.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

func toolNames(tools []provider.Tool) []string {
	out := make([]string, len(tools))
	for i, tool := range tools {
		out[i] = tool.Name
	}
	return out
}

func TestConfirmingTheGoalBuildsTheRoute(t *testing.T) {
	s := &script{calls: [][]provider.Event{
		// The course created: the goal drafted, the entry 3.
		{provider.ToolUse{ID: "a", Name: widget.Goal, Input: json.RawMessage(goalInput)}},
		// The goal confirmed: the route, in two changes, the second on the first; a change refused.
		{
			provider.Message{Text: "Строю маршрут"},
			provider.ToolUse{ID: "a", Name: route.Name, Input: json.RawMessage(`{"reason":"К цели","add":[{"node":"goroutines","title":"Горутины"},{"node":"design","title":"Проектирование","area":true,"after":["goroutines"]}]}`)},
			provider.ToolUse{ID: "b", Name: route.Name, Input: json.RawMessage(`{"reason":"Знает горутины","add":[{"node":"sync","title":"sync","after":["goroutines"]}],"said":["goroutines"]}`)},
			provider.ToolUse{ID: "c", Name: route.Name, Input: json.RawMessage(`{"reason":"r","remove":["channels"]}`)},
		},
		// A message after.
		{provider.Message{Text: "Начнём"}},
	}}
	tu, _, _ := newTutor(t, s)
	tu.Execute(nil, "http://127.0.0.1:8158")
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	waitEnded(t, tu, id, 2)
	confirmed, err := tu.Confirm(id, 3)
	if err != nil {
		t.Fatal(err)
	}
	if end := waitEnded(t, tu, id, confirmed.Seq+1); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	want := strings.Join([]string{
		`7 gradus call.started {"cause":6,"provider":"fake"}`,
		`8 model call.message {"call":7,"text":"Строю маршрут"}`,
		`9 model call.tool {"call":7,"name":"change_route","input":{"reason":"К цели",`,
		`10 gradus call.result {"call":7,"tool":9,"text":"The route is changed: it has 2 nodes.","failed":false}`,
		`11 model call.tool {"call":7,"name":"change_route","input":{"reason":"Знает горутины",`,
		`12 gradus call.result {"call":7,"tool":11,"text":"The route is changed: it has 3 nodes.","failed":false}`,
		`13 model call.tool {"call":7,"name":"change_route","input":{"reason":"r","remove":["channels"]}}`,
		`14 gradus call.result {"call":7,"tool":13,"text":"Nothing is changed: there is no node \"channels\" to remove.","failed":true}`,
		`15 gradus call.ended {"call":7,"outcome":"answered"}`,
	}, "\n")
	got := entries(t, tu, id)
	for line := range strings.SplitSeq(want, "\n") {
		if !strings.Contains(got, line) {
			t.Errorf("the journal is\n%s\nwant in it\n%s", got, line)
		}
	}
	if _, err := tu.Confirm(id, 3); !errors.Is(err, widget.ErrConfirmed) {
		t.Errorf("Confirm again = %v, want ErrConfirmed", err)
	}

	// The graph is the journal's projection.
	all, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	graph, err := route.Read(all)
	if err != nil {
		t.Fatal(err)
	}
	nodes := graph.Nodes()
	if len(nodes) != 3 || nodes[0].Key != "goroutines" || !nodes[0].Said || !nodes[1].Area || nodes[2].Key != "sync" {
		t.Errorf("the route is %+v", nodes)
	}

	if _, err := tu.Send(id, "Дальше"); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, 17)

	requests := s.Requests()
	chat := append(toolNames(widget.Tools([]string{kittest.ID})), memory.Name, SearchName)
	// Before the goal is confirmed: the chat's tools, the teacher's prompt with the list of the kits,
	// the learner's turn last.
	if first := requests[0]; !slices.Equal(toolNames(first.Tools), append(slices.Clone(chat), draft.ReadName, draft.WriteName, draft.ShowName)) || first.System != teacher.Prompt+"\n\n"+kits.Say(kittest.Kits(t))+"\n\n"+teacher.Kit ||
		first.Turns[len(first.Turns)-1].By != provider.Learner {
		t.Errorf("the first call was given %v, %q, %+v", toolNames(first.Tools), first.System, first.Turns)
	}
	// Once it is: change_route too, the teacher's part for the route and the subject's, that of the
	// kit the goal names, the kit of the tests, and the route as it stands after the conversation,
	// gradus's.
	building := requests[1]
	if !slices.Equal(toolNames(building.Tools), append(chat, route.Name, lesson.Name, lesson.VerdictName, pages.Name, finish.Name, workspace.WriteName, workspace.ReadName, workspace.RunName)) || building.System != teacher.Prompt+"\n\n"+teacher.Route+"\n\n"+abacus(t).Prompt {
		t.Errorf("the call on the goal confirmed was given %v, %q", toolNames(building.Tools), building.System)
	}
	if last := building.Turns[len(building.Turns)-1]; last.By != provider.Gradus || last.Text != route.New().Say("", nil)+"\n\nNo lesson is open."+noFinish {
		t.Errorf("the last turn of the call on the goal confirmed is %+v", last)
	}
	if want := (toolset.Server{Folder: tu.Store().Folder(id), Call: 7, Gradus: "http://127.0.0.1:8158", Tools: toolNames(building.Tools)}).Args(); !slices.Equal(building.Server, want) {
		t.Errorf("the server's arguments are %q, want %q", building.Server, want)
	}
	// The next call is given the route the journal leaves.
	if last := requests[2].Turns[len(requests[2].Turns)-1]; last.By != provider.Gradus || last.Text != graph.Say("", nil)+"\n\nNo lesson is open."+noFinish ||
		!strings.Contains(last.Text, `{"node":"sync","title":"sync","after":["goroutines"]}`) {
		t.Errorf("the last turn of the next call is %+v", last)
	}
}

// TestTheContextGivesTheRouteTheJournalLeaves: a change of the route this gradus does not apply — an
// operation it does not know, written by another — is passed over, and the course goes on.
func TestTheContextGivesTheRouteTheJournalLeaves(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	var all []journal.Entry
	add := func(by journal.Author, typ string, data any) int64 {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		seq := int64(len(all) + 1)
		all = append(all, journal.Entry{Seq: seq, At: at, By: by, Type: typ, Data: raw})
		return seq
	}
	change := func(call int64, input string) {
		tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: route.Name, Input: json.RawMessage(input)})
		add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool, Text: "The route is changed."})
	}
	add(journal.Learner, course.TypeCreated, course.Created{Request: "Go"})
	call := add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
	draft := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: widget.Goal, Input: json.RawMessage(goalInput)})
	add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: draft, Text: "shown"})
	add(journal.Gradus, TypeCallEnded, CallEnded{Call: call, Outcome: OutcomeAnswered})
	cause := add(journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	call = add(journal.Gradus, TypeCallStarted, CallStarted{Cause: cause, Provider: "fake"})
	change(call, `{"reason":"r","add":[{"node":"a","title":"A"}]}`)
	change(call, `{"reason":"r","merge":["a"]}`)
	change(call, `{"reason":"r","add":[{"node":"b","title":"B","after":["a"]}]}`)
	add(journal.Gradus, TypeCallEnded, CallEnded{Call: call, Outcome: OutcomeAnswered})
	add(journal.Learner, course.TypeMessage, course.Message{Text: "Дальше"})

	req, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), all, "system", at)
	if err != nil {
		t.Fatal(err)
	}
	last := req.Turns[len(req.Turns)-1]
	want := "The route of the course, as it stands:"
	if last.By != provider.Gradus || !strings.HasPrefix(last.Text, want) ||
		!strings.HasSuffix(last.Text, `{"node":"a","title":"A"}`+"\n"+`{"node":"b","title":"B","after":["a"]}`+"\n\nNo lesson is open."+noFinish) {
		t.Errorf("the last turn is %+v", last)
	}
	// The call of the operation it does not know is still in the conversation, as the model made it.
	if !slices.ContainsFunc(req.Turns, func(turn provider.Turn) bool {
		return turn.Tool != nil && strings.Contains(string(turn.Tool.Input), "merge")
	}) {
		t.Error("the call of an operation gradus does not know is not in the conversation")
	}
}

// kitSaid is what gradus says of the course's kit, the kit of the tests, at the end of its turn.
const kitSaid = "\n\nThe course's kit, which the goal confirmed last names, is \"abacus\", Abacus."

// noFinish is how gradus's turn ends on a course whose goal, the draft t3, has no finish yet (entry
// 34), and names the kit of the tests.
const noFinish = "\n\nThe goal confirmed last, t3, has no finish confirmed yet." + kitSaid

// abacus is the kit of the tests, which the goals of these tests name.
func abacus(t *testing.T) kits.Kit {
	t.Helper()
	kit, ok := kits.Find(kittest.Kits(t), kittest.ID)
	if !ok {
		t.Fatal("no kit of the tests")
	}
	return kit
}
