package teacher

import (
	"regexp"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

func TestThePromptIsNotBlank(t *testing.T) {
	if strings.TrimSpace(Prompt) == "" {
		t.Fatal("the teacher's prompt is blank")
	}
}

// The tools the prompt names in backquotes are the ones the model is given: a tool renamed or
// removed would leave the prompt telling the model of a tool it has not, and a tool added one the
// prompt does not say what it is for.
func TestThePromptNamesTheChatsTools(t *testing.T) {
	tools := map[string]bool{}
	for _, tool := range widget.Tools() {
		tools[tool.Name] = true
	}
	named := map[string]bool{}
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(Prompt, -1) {
		named[m[1]] = true
	}
	for name := range named {
		if !tools[name] {
			t.Errorf("the prompt names %q, which is no tool of the chat", name)
		}
	}
	for name := range tools {
		if !named[name] {
			t.Errorf("the prompt does not name %q, a tool of the chat", name)
		}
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

// The subject's part names the command that checks code with goroutines, and every command it
// names in backquotes is one the teacher's list allows: a command the list refuses would send the
// model to a run that fails.
func TestTheSubjectsPartNamesCommandsTheListAllows(t *testing.T) {
	if strings.TrimSpace(Go) == "" {
		t.Fatal("the subject's part is blank")
	}
	programs := map[string]bool{}
	for _, command := range Commands.Commands {
		programs[command.Run[0]] = true
	}
	named := map[string]bool{}
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(Go, -1) {
		argv := strings.Fields(m[1])
		if len(argv) == 0 || !programs[argv[0]] {
			continue
		}
		named[m[1]] = true
		if err := Commands.Allow(argv); err != nil {
			t.Errorf("the subject's part names %q, which the list refuses: %v", m[1], err)
		}
	}
	if !named["go test -race"] {
		t.Errorf("the subject's part does not name go test -race; it names %v", named)
	}
}
