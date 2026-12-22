package tutor

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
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

	all := kittest.Registry(t).Now()
	req, err := request("/course", toolset.Execution{}, all, c.entries, teacher.Prompt, c.at)
	if err != nil {
		t.Fatal(err)
	}
	said := req.Turns[len(req.Turns)-1]
	if req.System != teacher.Prompt+"\n\n"+kits.Say(all.Kits)+"\n\n"+teacher.Route+"\n\n"+teacher.Kit || said.By != provider.Gradus ||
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
	req, err = request("/course", toolset.Execution{}, kits.NewRegistry(kits.Builtin, "").Now(), c.entries, teacher.Prompt, c.at)
	if err != nil {
		t.Fatal(err)
	}
	if said := req.Turns[len(req.Turns)-1]; !strings.Contains(said.Text, `The goal confirmed last names the kit "abacus", which this gradus does not have.`) {
		t.Errorf("a course of a kit this gradus lacks is told %q", said.Text)
	}
}
