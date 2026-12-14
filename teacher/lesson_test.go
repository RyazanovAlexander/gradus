// An external test package: package lesson reaches teacher through package workspace.
package teacher_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/codex"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The teacher's part for the route and the lesson names the tool that opens a lesson, the one that
// writes its files, the one that runs a check, the one that gives the verdict and the one that
// shows the lesson's page, by their names, and says to run rather than judge where the answer can
// be run (DECISIONS.md, entries 6, 24 and 32).
func TestTheRoutesPartNamesTheToolsOfTheLesson(t *testing.T) {
	for _, name := range []string{lesson.Name, workspace.WriteName, workspace.RunName, lesson.VerdictName, pages.Name} {
		if !strings.Contains(teacher.Route, "`"+name+"`") {
			t.Errorf("the teacher's part for the route does not name %s", name)
		}
	}
	if !strings.Contains(teacher.Route, "run it rather than judge the text") {
		t.Error("the teacher's part for the route does not say to run rather than judge")
	}
	// The steps of a task, which start_lesson takes and give_verdict marks, by the name of their field.
	if strings.Count(teacher.Route, "`steps`") < 2 {
		t.Error("the teacher's part for the route does not name the steps of the lesson and of the verdict")
	}
}

// The limits of a call the teacher's part tells the model are those of its providers (entry 27):
// the fewest turns of an engine or an API's loop, and the calls of tools Codex allows. A limit
// changed in code and not in the prompt would have the model plan a lesson that is stopped.
func TestTheRoutesPartSaysTheLimitsOfACall(t *testing.T) {
	limit := fmt.Sprintf("at most %d turns and %d calls of tools", min(api.MaxTurns, claudecode.DefaultMaxTurns), codex.DefaultMaxCalls)
	if !strings.Contains(strings.Join(strings.Fields(teacher.Route), " "), limit) {
		t.Errorf("the teacher's part for the route does not say %q", limit)
	}
}

// The teacher's part for the route names the tool that proposes the finish and the mark `said`, and
// says the facts of the finish and of "I know this" (DECISIONS.md, entry 34): no rule of what comes
// first, which is the model's by the goal.
func TestTheRoutesPartSaysTheFinish(t *testing.T) {
	route := strings.Join(strings.Fields(teacher.Route), " ")
	for _, want := range []string{
		"`" + finish.Name + "`",
		"`said`",
		"What goes first, speed or proof, you decide by the goal.",
		"gradus blocks no finish by what is known of the nodes.",
		"The finish locks nothing",
	} {
		if !strings.Contains(route, want) {
			t.Errorf("the teacher's part for the route does not say %q", want)
		}
	}
}
