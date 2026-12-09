// An external test package: package lesson reaches teacher through package workspace.
package teacher_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/codex"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The teacher's part for the route and the lesson names the tool that opens a lesson, the one that
// writes its files, the one that runs a check and the one that gives the verdict, by their names,
// and says to run rather than judge where the answer can be run (DECISIONS.md, entries 6 and 32).
func TestTheRoutesPartNamesTheToolsOfTheLesson(t *testing.T) {
	for _, name := range []string{lesson.Name, workspace.WriteName, workspace.RunName, lesson.VerdictName} {
		if !strings.Contains(teacher.Route, "`"+name+"`") {
			t.Errorf("the teacher's part for the route does not name %s", name)
		}
	}
	if !strings.Contains(teacher.Route, "run it rather than judge the text") {
		t.Error("the teacher's part for the route does not say to run rather than judge")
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
