package tutor

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// TestALessonAskedForCallsTheModelWhichOpensIt: the learner's action that continues the lesson,
// with no lesson open, writes lesson.asked and calls the model, which opens a lesson and writes the
// files of its task into its folder; the lesson is then open, and the next call is told so.
func TestALessonAskedForCallsTheModelWhichOpensIt(t *testing.T) {
	start := `{"node":"memory","title":"тест падает под детектором гонок","dir":"01-race","theory":"Гонка данных — …","task":"Исправьте counter.go."}`
	s := &script{calls: [][]provider.Event{
		// The course created: the goal drafted, the entry 3.
		{provider.ToolUse{ID: "a", Name: widget.Goal, Input: json.RawMessage(goalInput)}},
		// The goal confirmed: the route.
		{provider.ToolUse{ID: "a", Name: route.Name, Input: json.RawMessage(`{"reason":"r","add":[{"node":"memory","title":"Модель памяти"}]}`)}},
		// The lesson asked for: opened, and the file of its task written into its folder.
		{
			provider.ToolUse{ID: "a", Name: lesson.Name, Input: json.RawMessage(start)},
			provider.ToolUse{ID: "b", Name: workspace.WriteName, Input: json.RawMessage(`{"path":"01-race/counter.go","content":"package counter\n"}`)},
			provider.Message{Text: "Урок готов"},
		},
		// A question in the lesson: the node removed, which closes it.
		{provider.ToolUse{ID: "a", Name: route.Name, Input: json.RawMessage(`{"reason":"r","add":[{"node":"cond","title":"sync.Cond"}],"remove":["memory"]}`)}},
		// The next lesson asked for.
		{},
	}}
	tu, _, _ := newTutor(t, s)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	waitEnded(t, tu, id, 2)
	if _, err := tu.Ask(id); !errors.Is(err, lesson.ErrNoGoal) {
		t.Fatalf("Ask before the goal is confirmed = %v, want ErrNoGoal", err)
	}
	if _, err := tu.Confirm(id, 3); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, 7)

	asked, err := tu.Ask(id)
	if err != nil {
		t.Fatal(err)
	}
	if asked.Seq != 11 || asked.Type != lesson.TypeAsked || string(asked.Data) != "{}" || asked.By != "learner" {
		t.Fatalf("Ask wrote %+v", asked)
	}
	if end := waitEnded(t, tu, id, 12); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	got := entries(t, tu, id)
	for _, line := range []string{
		`11 learner lesson.asked {}`,
		`12 gradus call.started {"cause":11,"provider":"fake"}`,
		`13 model call.tool {"call":12,"name":"start_lesson","input":` + start + `}`,
		`14 gradus call.result {"call":12,"tool":13,"text":"The lesson is open on the node \"memory\", in the folder 01-race of the workspace`,
		`15 model call.tool {"call":12,"name":"write_file"`,
		`16 gradus call.result {"call":12,"tool":15,"text":"01-race/counter.go is written: 16 bytes.","failed":false}`,
	} {
		if !strings.Contains(got, line) {
			t.Errorf("the journal is\n%s\nwant in it\n%s", got, line)
		}
	}
	data, err := os.ReadFile(filepath.Join(course.WorkspacePath(tu.Store().Folder(id)), "01-race", "counter.go"))
	if err != nil || string(data) != "package counter\n" {
		t.Errorf("the file of the task is %q, %v", data, err)
	}
	// The learner's turn that called the model, and the route with no lesson open after it.
	requests := s.Requests()
	turns := requests[2].Turns
	if asking := turns[len(turns)-2]; asking.By != provider.Learner || asking.Text != lesson.SayAsked() {
		t.Errorf("the learner's turn is %+v", asking)
	}
	if last := turns[len(turns)-1]; !strings.HasSuffix(last.Text, "\n\nNo lesson is open."+noFinish) {
		t.Errorf("the last turn is %q", last.Text)
	}

	// A lesson open: the action that continues the lesson opens it and calls nothing.
	if _, err := tu.Ask(id); !errors.Is(err, lesson.ErrOpen) {
		t.Fatalf("Ask with a lesson open = %v, want ErrOpen", err)
	}
	if _, err := tu.Send(id, "Почему без -race тест проходит?"); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, 20)
	last := s.Requests()[3].Turns
	said := last[len(last)-1].Text
	if !strings.Contains(said, `{"node":"memory","title":"Модель памяти","current":true}`) ||
		!strings.HasSuffix(said, `{"lesson":"t13","node":"memory","title":"тест падает под детектором гонок","dir":"01-race"}`+"\n\nThe goal confirmed last, t3, has no finish confirmed yet."+kitSaid) {
		t.Errorf("the route and the lesson are said as %q", said)
	}

	// The node removed closed the lesson: the next one may be asked for.
	if _, err := tu.Ask(id); err != nil {
		t.Fatalf("Ask once the lesson is closed = %v", err)
	}
	waitEnded(t, tu, id, 25)
}

func TestNoLessonAskedForWhileTheTutorAnswers(t *testing.T) {
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Ask(created.ID); !errors.Is(err, ErrBusy) {
		t.Errorf("Ask during a call = %v, want ErrBusy", err)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 2)
	if _, err := tu.Ask("2026-12-08-153012-zzzz"); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Ask of no course = %v", err)
	}
}
