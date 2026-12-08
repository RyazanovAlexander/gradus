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
