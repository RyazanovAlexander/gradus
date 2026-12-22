package tutor

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// A course whose goal names no kit — confirmed before the kits — is told so, as a fact, with the
// list of the kits in place of a subject's part, and has no run; once the learner confirms a draft
// that names a kit, the next call has that kit's part and its commands, on the route the course
// had (DECISIONS.md, entry 41).
func TestACourseWithNoKitIsToldSoAndChoosesOne(t *testing.T) {
	c := &longCourse{t: t, at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	c.add(journal.Learner, course.TypeCreated, map[string]string{"request": "Счёт"})
	c.call = c.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
	old := c.tool(widget.Goal, map[string]any{"subject": "Счёт", "why": "W", "term": "T", "finish": []string{"F"}}, "shown")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: old})
	c.change("К цели", []string{"sum"}, nil)
	c.end()
	c.learner(course.TypeMessage, map[string]string{"text": "Продолжим"})

	all := kittest.Kits(t)
	req, err := request("/course", toolset.Execution{}, all, c.entries, teacher.Prompt, c.at)
	if err != nil {
		t.Fatal(err)
	}
	said := req.Turns[len(req.Turns)-1]
	if req.System != teacher.Prompt+"\n\n"+kits.Say(all)+"\n\n"+teacher.Route || said.By != provider.Gradus ||
		!strings.HasSuffix(said.Text, "The goal confirmed last names no kit: it was confirmed before a course had one. "+
			"Until the learner confirms a draft of the goal that names one of the kits, the course has no subject's part of "+
			"the prompt and no run.") {
		t.Errorf("a course with no kit is given %q and %q", req.System, said.Text)
	}
	if slices.Contains(toolNames(req.Tools), workspace.RunName) || !slices.Contains(toolNames(req.Tools), route.Name) {
		t.Errorf("a course with no kit has the tools %v", toolNames(req.Tools))
	}

	// The tutor drafts the goal again, with the kit of the tests, and the learner confirms it.
	draft := c.tool(widget.Goal, map[string]any{"subject": "Счёт", "why": "W", "term": "T", "finish": []string{"F"}, "kit": kittest.ID}, "shown")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	req, err = request("/course", toolset.Execution{}, all, c.entries, teacher.Prompt, c.at)
	if err != nil {
		t.Fatal(err)
	}
	said = req.Turns[len(req.Turns)-1]
	if req.System != teacher.Prompt+"\n\n"+teacher.Route+"\n\n"+abacus(t).Prompt || !strings.HasSuffix(said.Text, kitSaid) ||
		!strings.Contains(said.Text, `{"node":"sum","title":"Тема sum"}`) {
		t.Errorf("the course of the kit of the tests is given %q and %q", req.System, said.Text)
	}
	if !slices.Contains(toolNames(req.Tools), workspace.RunName) {
		t.Errorf("the course of the kit of the tests has the tools %v", toolNames(req.Tools))
	}

	// A goal that names a kit this gradus does not have is said so.
	req, err = request("/course", toolset.Execution{}, kits.Builtin, c.entries, teacher.Prompt, c.at)
	if err != nil {
		t.Fatal(err)
	}
	if said := req.Turns[len(req.Turns)-1]; !strings.Contains(said.Text, `The goal confirmed last names the kit "abacus", which this gradus does not have.`) {
		t.Errorf("a course of a kit this gradus lacks is told %q", said.Text)
	}
}

// The tutor is told no word of a kit of the learner's own (DECISIONS.md, entry 45), before the goal or
// once a goal names it: not its `tutor`, not its prompt.md, not its id among those of the draft of the
// goal. A course whose goal names it is told that gradus does not have it.
func TestTheTutorIsToldNothingOfAnOwnKit(t *testing.T) {
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	own := kits.OwnFolder(store.Dir())
	kittest.PutOwn(t, own, "haskell")
	registry := kits.NewRegistry(kits.Builtin, own)
	if now := registry.Now(); len(now.Own) != 1 || now.Own[0].Err != nil {
		t.Fatalf("the learner's own kits are %+v", now.Own)
	}
	p := &fake.Provider{Events: answer}
	tu := New(t.Context(), store, p, registry)
	tu.logf = t.Logf
	created, err := tu.Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	draft, err := store.Append(created.ID, journal.Model, widget.TypeTool, widget.ToolCall{Call: 2, Name: widget.Goal,
		Input: json.RawMessage(`{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(created.ID, journal.Gradus, widget.TypeResult, widget.Result{Call: 2, Tool: draft.Seq, Text: "shown"}); err != nil {
		t.Fatal(err)
	}
	confirmed, err := tu.Confirm(created.ID, draft.Seq)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, confirmed.Seq+1)

	requests := p.Requests()
	if len(requests) != 2 {
		t.Fatalf("the model was called %d times, want twice", len(requests))
	}
	if want := teacher.Prompt + "\n\n" + kits.Say(kits.Builtin); requests[0].System != want {
		t.Errorf("before the goal the prompt is %q", requests[0].System)
	}
	if want := teacher.Prompt + "\n\n" + kits.Say(kits.Builtin) + "\n\n" + teacher.Route; requests[1].System != want {
		t.Errorf("after it the prompt is %q", requests[1].System)
	}
	if said := requests[1].Turns[len(requests[1].Turns)-1].Text; !strings.Contains(said, `names the kit "own-haskell", which this gradus does not have.`) {
		t.Errorf("the tutor is told %q", said)
	}
	for i, req := range requests {
		for _, tool := range req.Tools {
			if strings.Contains(string(tool.Schema), "own-") {
				t.Errorf("the tool %s of the call %d is %s", tool.Name, i+1, tool.Schema)
			}
		}
		if slices.Contains(toolNames(req.Tools), workspace.RunName) {
			t.Errorf("the call %d has run", i+1)
		}
	}
}
