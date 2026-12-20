package teacher

import (
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/route"
)

func TestThePromptIsNotBlank(t *testing.T) {
	if strings.TrimSpace(Prompt) == "" {
		t.Fatal("the teacher's prompt is blank")
	}
}

// The teacher's part for the route names the tool that changes it, by its name.
func TestTheRoutesPartNamesItsTool(t *testing.T) {
	if strings.TrimSpace(Route) == "" {
		t.Fatal("the teacher's part for the route is blank")
	}
	if !strings.Contains(Route, "`"+route.Name+"`") {
		t.Errorf("the teacher's part for the route does not name %s", route.Name)
	}
}

// The prompt stays true once the goal is confirmed: what the tutor cannot do in the chat is said of
// the time before it, when the teacher's part for the route, which gives the tools of execution,
// is not added yet.
func TestThePromptLimitsTheChatToTheTimeBeforeTheGoal(t *testing.T) {
	if !strings.Contains(Prompt, "Until the goal is confirmed you cannot see the learner's files, run code, or set tasks") {
		t.Error("the prompt does not say that the tutor cannot run code until the goal is confirmed")
	}
	if strings.Contains(Prompt, "This is the start of a course") {
		t.Error("the prompt says it is the start of a course, which it is not once the goal is confirmed")
	}
}
