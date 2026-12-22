package tutor

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// TestTheFinishConfirmedCallsNoModel: the tutor proposes the finish twice in a call; the learner
// confirms the latest, which is written, given to the watchers and calls no model; the earlier, a
// number that is no proposal and the latest again are refused and not written. The next call is
// given the confirmation as the learner's turn, and gradus's turn says the finish.
func TestTheFinishConfirmedCallsNoModel(t *testing.T) {
	propose := func(id string) provider.Event {
		return provider.ToolUse{ID: id, Name: finish.Name, Input: json.RawMessage(`{"summary":"Цель достигнута."}`)}
	}
	s := &script{calls: [][]provider.Event{
		// The course created: the goal drafted, the entry 3.
		{provider.ToolUse{ID: "a", Name: widget.Goal, Input: json.RawMessage(goalInput)}},
		// The goal confirmed (6): the route (8), and the finish proposed twice (10, 12).
		{
			provider.ToolUse{ID: "a", Name: route.Name, Input: json.RawMessage(`{"reason":"r","add":[{"node":"race","title":"Гонки"}]}`)},
			propose("b"),
			propose("c"),
		},
		// The learner's message after the finish.
		{},
	}}
	tu, _, _ := newTutor(t, s)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	waitEnded(t, tu, id, 2)
	if _, err := tu.Finish(id, 3); !errors.Is(err, finish.ErrNoProposal) {
		t.Errorf("Finish of a draft of the goal = %v, want ErrNoProposal", err)
	}
	if _, err := tu.Confirm(id, 3); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, 7)
	w, err := tu.Watch(id, 14)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for seq, want := range map[int64]error{10: finish.ErrNotLatest, 99: finish.ErrNoProposal} {
		if _, err := tu.Finish(id, seq); !errors.Is(err, want) {
			t.Errorf("Finish(%d) = %v, want %v", seq, err, want)
		}
	}
	confirmed, err := tu.Finish(id, 12)
	if err != nil {
		t.Fatal(err)
	}
	if confirmed.Seq != 15 || confirmed.Type != finish.TypeConfirmed || string(confirmed.Data) != `{"tool":12}` || confirmed.By != "learner" {
		t.Fatalf("Finish wrote %+v", confirmed)
	}
	// The watcher is told first that no call runs, then given the entry.
	event, _ := next(t, w)
	if _, ok := event.(Call); ok {
		event, _ = next(t, w)
	}
	if !reflect.DeepEqual(event, Entry{confirmed}) {
		t.Errorf("the watcher was given %+v", event)
	}
	if _, err := tu.Finish(id, 12); !errors.Is(err, finish.ErrConfirmed) {
		t.Errorf("Finish again = %v, want ErrConfirmed", err)
	}
	if got := entries(t, tu, id); !strings.HasSuffix(strings.TrimSpace(got), `15 learner finish.confirmed {"tool":12}`) {
		t.Errorf("the finish confirmed called the model, or a refusal was written:\n%s", got)
	}
	if n := len(s.Requests()); n != 2 {
		t.Errorf("%d calls of the model", n)
	}

	if _, err := tu.Send(id, "Что дальше?"); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, 17)
	turns := s.Requests()[2].Turns
	if confirming := turns[len(turns)-3]; confirming.By != provider.Learner || confirming.Text != finish.SayConfirmed(12, "") {
		t.Errorf("the learner's confirmation is %+v", confirming)
	}
	said := turns[len(turns)-1].Text
	if !strings.Contains(said, `"proposal":"t12","goal":"t3"}`) || !strings.HasSuffix(said, "The goal confirmed last, t3, has reached its finish: the learner confirmed it. The course stays open."+kitSaid) {
		t.Errorf("gradus's turn says %q", said)
	}
}

func TestNoFinishConfirmedWhileTheTutorAnswers(t *testing.T) {
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Finish(created.ID, 1); !errors.Is(err, ErrBusy) {
		t.Errorf("Finish during a call = %v, want ErrBusy", err)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 2)
	if _, err := tu.Finish("2026-12-08-153012-zzzz", 1); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Finish of no course = %v", err)
	}
}

// A finish confirmed in an older lesson of a long course, whose calls of tools and the learner's
// confirmation are not given, is said by gradus's turn after the journal. One confirmed in the
// current lesson is the learner's turn; when its proposal was made in an older lesson, whose call is
// not given, the turn gives the proposal's words.
func TestAFinishOfAnOlderLessonIsSaidByGradus(t *testing.T) {
	c := &longCourse{t: t, at: time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)}
	c.learner(course.TypeCreated, course.Created{Request: "Go"})
	draft := c.draft("Конкурентность в Go")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	c.change("Маршрут", []string{"L1", "L2", "L3", "L4", "L5", "L6"}, nil)
	c.end()
	var proposals []int64
	for k := 1; k <= 6; k++ {
		name := fmt.Sprintf("%02d", k)
		c.learner(lesson.TypeAsked, lesson.Asked{})
		c.tool(lesson.Name, map[string]string{"node": fmt.Sprintf("L%d", k), "title": "Урок " + name, "dir": "lessons/" + name,
			"theory": "Теория", "task": "Задача"}, "The lesson is open.")
		if k <= 2 {
			proposals = append(proposals, c.tool(finish.Name, map[string]string{"summary": "Финиш " + name}, "The proposal is shown."))
		}
		c.end()
		if k == 1 {
			c.add("learner", finish.TypeConfirmed, finish.Confirmed{Tool: proposals[0]})
		}
	}
	// The proposal of the second lesson, an older one by now, confirmed in the sixth.
	c.add("learner", finish.TypeConfirmed, finish.Confirmed{Tool: proposals[1]})
	req, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), c.entries, "system", c.at)
	if err != nil {
		t.Fatal(err)
	}
	var older, current bool
	for _, turn := range req.Turns {
		older = older || strings.HasPrefix(turn.Text, finish.SayConfirmed(proposals[0], "")) ||
			(turn.Tool != nil && (turn.Tool.ID == widget.ID(proposals[0]) || turn.Tool.ID == widget.ID(proposals[1])))
		current = current || turn.Text == finish.SayConfirmed(proposals[1], "Финиш 02")
	}
	if older || !current {
		t.Errorf("the finish of the older lesson is given: %v; the one confirmed now with the proposal's words: %v", older, current)
	}
	if !strings.Contains(finish.SayConfirmed(proposals[1], "Финиш 02"), "Финиш 02") {
		t.Error("the proposal's words are not in the turn")
	}
	said := req.Turns[len(req.Turns)-1].Text
	for _, proposal := range proposals {
		if !strings.Contains(said, fmt.Sprintf(`"proposal":"%s","goal":"%s"}`, widget.ID(proposal), widget.ID(draft))) {
			t.Errorf("gradus's turn does not say the finish of %d: %q", proposal, said)
		}
	}
}

// A finish confirmed in the lesson of its proposal names it alone: the proposal is given.
func TestAFinishOfTheCurrentLessonNamesItsProposal(t *testing.T) {
	c := &longCourse{t: t, at: time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)}
	c.learner(course.TypeCreated, course.Created{Request: "Go"})
	draft := c.draft("Конкурентность в Go")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	c.change("Маршрут", []string{"L1"}, nil)
	proposal := c.tool(finish.Name, map[string]string{"summary": "Финиш"}, "The proposal is shown.")
	c.end()
	c.add("learner", finish.TypeConfirmed, finish.Confirmed{Tool: proposal})
	req, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), c.entries, "system", c.at)
	if err != nil {
		t.Fatal(err)
	}
	if confirming := req.Turns[len(req.Turns)-2]; confirming.Text != finish.SayConfirmed(proposal, "") {
		t.Errorf("the learner's turn is %q", confirming.Text)
	}
}
