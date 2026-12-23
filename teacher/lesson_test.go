// An external test package: it reads the teacher's prompts beside the packages of the tools they
// name and the prompts of the kits.
package teacher_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/codex"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The teacher's part for the route and the lesson names the tool that opens a lesson, the one that
// writes its files, the one that runs a check, the one that gives the verdict and the one that
// shows the lesson's page, by their names, and says what a reading of code misses that a run finds,
// as a fact, not a rule (DECISIONS.md, entries 6, 24, 32 and 38).
func TestTheRoutesPartNamesTheToolsOfTheLesson(t *testing.T) {
	for _, name := range []string{lesson.Name, workspace.WriteName, workspace.RunName, lesson.VerdictName, pages.Name, tutor.SearchName} {
		if !strings.Contains(teacher.Route, "`"+name+"`") {
			t.Errorf("the teacher's part for the route does not name %s", name)
		}
	}
	route := strings.Join(strings.Fields(teacher.Route), " ")
	for _, want := range []string{
		"A reading of code misses what shows only while it runs",
		"misses what a run that would show it wrong finds",
	} {
		if !strings.Contains(route, want) {
			t.Errorf("the teacher's part for the route does not say %q", want)
		}
	}
	// The tasks of a lesson, the field steps of start_lesson, given one at a time, and the verdict on
	// the current one (entry 40).
	for _, want := range []string{
		"A lesson may hold several tasks, given as `steps`",
		"the tasks after it are hidden",
		"the verdict is on the current task",
		"skip the current task with «Пропустить»",
		// What the learner sees when: each task on its own step (entry 40, "the description of each task on
		// its step").
		"`task` stands under «Об уроке» above every task",
		"the text of a step stands before the learner from when its task becomes current",
		"fits in its step, up to 8000 characters",
		"The theory is seen whole from the start of the lesson.",
		"The learner sees a file of the folder in the IDE from when it is written.",
	} {
		if !strings.Contains(route, want) {
			t.Errorf("the teacher's part for the route does not say %q", want)
		}
	}
}

// The limits of a call the teacher's part tells the model are those of its providers (entry 27):
// one number for all, the turns of an engine or of an API's loop and the calls of tools Codex allows. A
// limit changed in code and not in the prompt would have the model plan a lesson that is stopped.
func TestTheRoutesPartSaysTheLimitsOfACall(t *testing.T) {
	for name, limit := range map[string]int{claudecode.Name: claudecode.DefaultMaxTurns, codex.Name: codex.DefaultMaxCalls} {
		if limit != api.MaxTurns {
			t.Errorf("the limit of %s is %d, that of the API %d: want one for all", name, limit, api.MaxTurns)
		}
	}
	limit := fmt.Sprintf("at most %d turns and %d calls of tools", min(api.MaxTurns, claudecode.DefaultMaxTurns), codex.DefaultMaxCalls)
	if !strings.Contains(strings.Join(strings.Fields(teacher.Route), " "), limit) {
		t.Errorf("the teacher's part for the route does not say %q", limit)
	}
}

// The teacher's part for a kit of the learner's own names the tools that write one, says the limits of a
// call as its providers hold them (DECISIONS.md, entries 27 and 45).
func TestTheKitsPartNamesItsToolsAndTheLimits(t *testing.T) {
	said := strings.Join(strings.Fields(teacher.Kit), " ")
	for _, name := range []string{draft.ReadName, draft.WriteName, draft.ShowName, widget.Goal} {
		if !strings.Contains(said, "`"+name+"`") {
			t.Errorf("the teacher's part for a kit does not name %s", name)
		}
	}
	limits := fmt.Sprintf("at most %d turns, %d calls of tools and %d minutes", min(api.MaxTurns, claudecode.DefaultMaxTurns), codex.DefaultMaxCalls,
		int(min(api.DefaultTimeout, claudecode.DefaultTimeout, codex.DefaultTimeout).Minutes()))
	if !strings.Contains(said, limits) {
		t.Errorf("the teacher's part for a kit does not say %q", limits)
	}
}

// The teacher's part for a kit says the facts of a failure of its build or of its example (DECISIONS.md, entry
// 45): it calls nobody by itself, what the learner can do beside it without the tutor, the learner may give it,
// and the draft after it begins as the kit they confirmed, which its card and their confirmation replace.
func TestTheKitsPartSaysWhatAFailureGivenIs(t *testing.T) {
	said := strings.Join(strings.Fields(teacher.Kit), " ")
	want := "neither calls anybody when it ends or fails. Until the image is built a lesson has no IDE and no `run`. Beside " +
		"a build that failed the learner has an action that builds the same files again and, while the image of the version " +
		"before is there, one that puts that version back; beside an example that failed, one that runs it again. They may " +
		"also give you a failure of either: it is a turn of theirs, and after it gradus says what failed and gives the end " +
		"of its output. A draft you write then begins as the kit they confirmed, and a card and their confirmation follow it " +
		"as before."
	if !strings.Contains(said, want) {
		t.Errorf("the teacher's part for a kit does not say %q", want)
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

// The teacher's part for the route says what the tutor's writes in the lesson's folder are, as
// facts (DECISIONS.md, entry 38): the files the learner hands in hold them, gradus does not tell
// who wrote a file, write_file replaces a file only as the tutor last saw it, the IDE saves the
// learner's edits where read_file reads them, a path in the tutor's words shows the file in the IDE
// (entry 35), and the IDE's settings are the kit's, not a folder's (entry 35).
func TestTheRoutesPartSaysWhatTheTutorWrites(t *testing.T) {
	route := strings.Join(strings.Fields(teacher.Route), " ")
	for _, want := range []string{
		"whatever you wrote in it among them; gradus does not tell who wrote a file",
		"is replaced while it holds what you last saw in it", "one changed since, by the learner or by a run, stays as it is, and `read_file` gives it as it is now, a long file in pages",
		"The IDE saves the learner's edits about a second after they type them",
		"where `read_file` reads them",
		"is a link that shows that file in the IDE",
		"a `.vscode/` of the workspace has no effect",
	} {
		if !strings.Contains(route, want) {
			t.Errorf("the teacher's part for the route does not say %q", want)
		}
	}
}

// The teacher's prompt states facts, not prohibitions (DECISIONS.md, entry 38): a prohibition makes
// the model work worse, and what must not happen is held by code — the boundary of entry 35, the
// limits of a call of entry 27 —, not by a line of the prompt.
func TestThePromptStatesFactsNotProhibitions(t *testing.T) {
	prohibition := regexp.MustCompile(`(?i)\b(do not|don['’]t|never|must not|should not|shouldn['’]t|avoid|write nothing)\b`)
	texts := map[string]string{"prompt.md": teacher.Prompt, "route.md": teacher.Route, "kit.md": teacher.Kit, "the list of the kits": kits.Say(kits.Builtin)}
	for _, kit := range kits.Builtin {
		texts["kits/"+kit.ID+"/prompt.md"] = kit.Prompt
		texts["kits/"+kit.ID+"/kit.yaml, tutor"] = kit.Tutor
	}
	for name, text := range texts {
		for _, found := range prohibition.FindAllString(strings.Join(strings.Fields(text), " "), -1) {
			t.Errorf("%s says %q, a prohibition", name, found)
		}
	}
}

// The tools the prompt names in backquotes are the ones the model is given before the goal is
// confirmed — the chat's, the memory's and the search of the journal: a tool renamed or
// removed would leave the prompt telling the model of a tool it has not, and a tool added one the
// prompt does not say what it is for.
func TestThePromptNamesTheChatsTools(t *testing.T) {
	tools := map[string]bool{}
	for _, tool := range widget.Tools([]string{kittest.ID}) {
		tools[tool.Name] = true
	}
	tools[memory.Name], tools[tutor.SearchName] = true, true
	named := map[string]bool{}
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(teacher.Prompt, -1) {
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
