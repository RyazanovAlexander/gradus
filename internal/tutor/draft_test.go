package tutor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The tutor writes a kit no kit of the list is (DECISIONS.md, entry 45): it reads one, begins a draft
// from it, is told a fault and mends it, in one call; the next call is given what was written by paths
// and sizes, with none of the contents, and which draft the course holds.
func TestTheTutorWritesAKit(t *testing.T) {
	const first = `{"kit":"own-haskell","from":"abacus","files":[{"path":"prompt.md","content":" "},{"path":"image/Zebra.txt","content":"Zebra stripes"}]}`
	const second = `{"kit":"own-haskell","files":[{"path":"prompt.md","content":"Zebra courses"}]}`
	use := func(id, name, input string) provider.Event {
		return provider.ToolUse{ID: id, Name: name, Input: json.RawMessage(input)}
	}
	p := &fake.Provider{RunTools: true, Events: []provider.Event{
		use("a", draft.ReadName, `{"kit":"abacus"}`),
		use("b", draft.WriteName, first),
	}, After: func(results []provider.ToolResult) []provider.Event {
		if len(results) != 2 || results[0].Failed || results[1].Failed || !strings.Contains(results[1].Text, "prompt.md: the prompt is blank") {
			t.Errorf("the results are %+v", results)
		}
		return []provider.Event{use("c", draft.WriteName, second), provider.Message{Text: "Набор готов"}}
	}}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Создай новый набор и курс на нём. Хочу изучить Haskell")
	if err != nil {
		t.Fatal(err)
	}
	if end := waitEnded(t, tu, created.ID, 2); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	folder := tu.Store().Folder(created.ID)
	own, err := tu.Registry().ReadDraft(folder, "own-haskell")
	if err != nil || own.Err != nil || own.Kit.Prompt != "Zebra courses" {
		t.Fatalf("the draft is %+v, %v", own, err)
	}

	entries, err := tu.Store().Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	req, err := request(folder, toolset.Execution{}, tu.Registry().Now(), entries, teacher.Prompt, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var told strings.Builder
	for _, turn := range req.Turns {
		told.WriteString(turn.Text + "\n")
		if turn.Tool != nil {
			told.WriteString(string(turn.Tool.Input) + "\n")
		}
		if turn.Result != nil {
			told.WriteString(turn.Result.Text + "\n")
		}
	}
	for _, none := range []string{"Zebra stripes", "Zebra courses", "CONTRACT", "id: abacus"} {
		if strings.Contains(told.String(), none) {
			t.Errorf("the next call is given %q", none)
		}
	}
	for _, want := range []string{"image/Zebra.txt", "- image/Dockerfile, ", "[gradus: 13 bytes are left out of this context; read_kit gives", "gradus reads it as a kit, with no fault."} {
		if !strings.Contains(told.String(), want) {
			t.Errorf("the next call is not given %q", want)
		}
	}
	last := req.Turns[len(req.Turns)-1]
	if last.By != provider.Gradus || !strings.HasPrefix(last.Text, "The course holds a draft of the kit own-haskell, 9 files, ") {
		t.Errorf("the conversation ends with %+v", last)
	}

	// The search of the journal finds the paths, not the contents.
	search := req.Tools[slices.Index(toolNames(req.Tools), SearchName)]
	for query, found := range map[string]bool{"Zebra.txt": true, "stripes": false, "bytes are left out": false} {
		if text, _ := search.Run(t.Context(), json.RawMessage(`{"text":"`+query+`"}`)); strings.HasPrefix(text, "No entry") == found {
			t.Errorf("the search of %q gave %q", query, text)
		}
	}
}

// The tutor shows the draft it wrote (DECISIONS.md, entry 45): with a fault it is told every one and mends
// it, in one call; the journal keeps with the result the card, of the draft as it is, with none of the
// files' contents; and neither that call nor the next is given it.
func TestTheTutorShowsAKit(t *testing.T) {
	use := func(id, name, input string) provider.Event {
		return provider.ToolUse{ID: id, Name: name, Input: json.RawMessage(input)}
	}
	const showing = `{"kit":"own-haskell"}`
	p := &fake.Provider{RunTools: true, Events: []provider.Event{
		use("a", draft.WriteName, `{"kit":"own-haskell","from":"abacus","files":[{"path":"prompt.md","content":" "},{"path":"image/Zebra.txt","content":"Zebra stripes"}]}`),
		use("b", draft.ShowName, showing),
	}, After: func(results []provider.ToolResult) []provider.Event {
		if len(results) != 2 || !results[1].Failed || !strings.Contains(results[1].Text, "prompt.md: the prompt is blank") {
			t.Errorf("the results are %+v", results)
		}
		return []provider.Event{
			use("c", draft.WriteName, `{"kit":"own-haskell","files":[{"path":"prompt.md","content":"Zebra courses"}]}`),
			use("d", draft.ShowName, showing), provider.Message{Text: "Посмотрите набор"},
		}
	}}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Хочу изучить Haskell")
	if err != nil {
		t.Fatal(err)
	}
	if end := waitEnded(t, tu, created.ID, 2); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	results, raw := resultsOf(t, tu, created.ID)
	if len(results) != 4 || results[0].Card != nil || results[1].Card != nil || results[2].Card != nil {
		t.Fatalf("the results are %+v", results)
	}
	own, err := tu.Registry().ReadDraft(tu.Store().Folder(created.ID), "own-haskell")
	if err != nil {
		t.Fatal(err)
	}
	if card := results[3].Card; card == nil || card.Hash != own.Hash || !reflect.DeepEqual(*card, own.Card()) {
		t.Errorf("the card is %+v, want %+v", card, own.Card())
	}
	if !strings.Contains(raw, `"path":"image/Zebra.txt"`) || strings.Contains(raw, "Zebra stripes") || strings.Contains(raw, "Zebra courses") {
		t.Errorf("the results in the journal are %s", raw)
	}

	told := func() string {
		t.Helper()
		entries, err := tu.Store().Entries(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		req, err := request(tu.Store().Folder(created.ID), toolset.Execution{}, tu.Registry().Now(), entries, teacher.Prompt, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(req.Turns)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if said := told(); !strings.Contains(said, "is shown to the learner as a card, its files by their hash "+own.Hash) || strings.Contains(said, "<svg") || strings.Contains(said, "limitSeconds") {
		t.Errorf("the next call is told %s", said)
	}
}

// changing is a provider whose tool show_kit is run, and the draft changed before its result comes, as
// an engine may that runs two tools the model called at once.
type changing struct {
	fake.Provider
	change func()
}

func (c *changing) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	return c.Provider.Call(ctx, req, func(event provider.Event) {
		if result, ok := event.(provider.ToolResult); ok && result.ID == "show" {
			c.change()
		}
		emit(event)
	})
}

// Of a draft changed since show_kit found it there is no card, and the next call is told so.
func TestADraftChangedSinceItWasShownHasNoCard(t *testing.T) {
	var tu *Tutor
	p := &changing{Provider: fake.Provider{RunTools: true, Events: []provider.Event{
		provider.ToolUse{ID: "write", Name: draft.WriteName, Input: json.RawMessage(`{"kit":"own-haskell","from":"abacus","files":[{"path":"example/one.txt","content":"1"}]}`)},
		provider.ToolUse{ID: "show", Name: draft.ShowName, Input: json.RawMessage(`{"kit":"own-haskell"}`)},
	}}}
	p.change = func() {
		courses, err := tu.Store().List()
		if err != nil || len(courses) != 1 {
			t.Errorf("the courses are %v, %v", courses, err)
			return
		}
		if _, err := kits.NewDrafts(tu.Store().Folder(courses[0].ID), kits.Snapshot{}).Write("own-haskell", kits.Change{Files: []kits.File{{Path: "prompt.md", Content: []byte("Another.")}}}); err != nil {
			t.Error(err)
		}
	}
	tu, _, _ = newTutor(t, p)
	created, err := tu.Create("Хочу изучить Haskell")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	results, raw := resultsOf(t, tu, created.ID)
	if len(results) != 2 || results[1].Failed || results[1].Card != nil || strings.Contains(raw, `"card"`) {
		t.Fatalf("the results are %s", raw)
	}
	entries, err := tu.Store().Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	req, err := request(tu.Store().Folder(created.ID), toolset.Execution{}, tu.Registry().Now(), entries, teacher.Prompt, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(req.Turns, func(turn provider.Turn) bool { return turn.Tool != nil && turn.Tool.Name == draft.ShowName })
	if result := req.Turns[at+1].Result; result == nil || !result.Failed || result.Text != draft.NoCard {
		t.Errorf("the next call is told %+v", result)
	}
}

// resultsOf are the results of tools in the journal of the course, in order, and as they are written.
func resultsOf(t *testing.T, tu *Tutor, id string) ([]widget.Result, string) {
	t.Helper()
	entries, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	var results []widget.Result
	var raw strings.Builder
	for _, entry := range entries {
		if entry.Type != widget.TypeResult {
			continue
		}
		var data widget.Result
		if err := json.Unmarshal(entry.Data, &data); err != nil {
			t.Fatal(err)
		}
		results = append(results, data)
		raw.Write(entry.Data)
		raw.WriteByte('\n')
	}
	return results, raw.String()
}

// The tools that write a kit are given before the goal, and after it on a course of no kit it may use or
// of one of the learner's own; a course on a kit of the binary has neither them nor a word of its
// drafts.
func TestWhoHasTheToolsThatWriteAKit(t *testing.T) {
	courses := t.TempDir()
	o := putOwnKit(t, courses)
	folder := filepath.Join(courses, "2026-12-22-100000-abcd")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := kits.NewDrafts(folder, o.registry.Now()).Write("own-other", kits.Change{From: kittest.ID}); err != nil {
		t.Fatal(err)
	}
	of := func(kit string) []journal.Entry {
		c := &longCourse{t: t, at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
		c.add(journal.Learner, course.TypeCreated, map[string]string{"request": "Счёт"})
		if kit == "none" {
			return c.entries
		}
		c.call = c.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
		goal := c.tool(widget.Goal, map[string]any{"subject": "S", "why": "W", "term": "T", "finish": []string{"F"}, "kit": kit}, "shown")
		c.end()
		c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: goal})
		return c.entries
	}
	check := func(what, kit string, want bool) {
		t.Helper()
		req, err := request(folder, toolset.Execution{}, o.registry.Now(), of(kit), teacher.Prompt, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		names := toolNames(req.Tools)
		said := strings.Contains(req.Turns[len(req.Turns)-1].Text, "a draft of the kit own-other")
		if slices.Contains(names, draft.ReadName) != want || slices.Contains(names, draft.WriteName) != want || slices.Contains(names, draft.ShowName) != want ||
			strings.HasSuffix(req.System, "\n\n"+teacher.Kit) != want || said != want {
			t.Errorf("%s: the tools are %v, the draft said %v; want %v", what, names, said, want)
		}
	}
	check("before the goal", "none", true)
	check("on a kit of the binary", kittest.ID, false)
	check("on a kit gradus lacks", "nothing", true)
	check("on the learner's own, not confirmed", "own-haskell", true)
	o.confirm()
	check("on the learner's own", "own-haskell", true)
}

// A call of write_kit with no result, as a crash of gradus leaves it, may have written.
func TestAWriteOfAKitWithNoResult(t *testing.T) {
	c := &longCourse{t: t, at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	c.add(journal.Learner, course.TypeCreated, map[string]string{"request": "Счёт"})
	c.call = c.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
	c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: draft.WriteName, Input: json.RawMessage(`{"kit":"own-x"}`)})
	req, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), c.entries, teacher.Prompt, c.at)
	if err != nil {
		t.Fatal(err)
	}
	if last := req.Turns[len(req.Turns)-1]; last.Result == nil || !last.Result.Failed || last.Result.Text != draft.NoResult {
		t.Errorf("the result is %+v", last.Result)
	}
}
