// An external test package: package lesson reaches teacher through package workspace.
package teacher_test

import (
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The teacher's part for the route and the lesson names the tool that opens a lesson and the one
// that writes its files, by their names.
func TestTheRoutesPartNamesTheToolsOfTheLesson(t *testing.T) {
	for _, name := range []string{lesson.Name, workspace.WriteName} {
		if !strings.Contains(teacher.Route, "`"+name+"`") {
			t.Errorf("the teacher's part for the route does not name %s", name)
		}
	}
}
