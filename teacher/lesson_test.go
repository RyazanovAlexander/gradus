// An external test package: package lesson reaches teacher through package workspace.
package teacher_test

import (
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/lesson"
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
