package lesson

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// startWithSteps is the input of start_lesson on the node, in the folder, with the steps of its task:
// its tasks (DECISIONS.md, entry 40).
func startWithSteps(node, dir string, steps ...string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{
		"node": node, "title": "тест падает под детектором гонок", "dir": dir,
		"theory": "Гонка данных — …", "task": "Исправьте **counter.go**.", "steps": steps,
	})
	return raw
}

// marking is the input of give_verdict with the marks of the steps, as an earlier gradus took it.
func marking(passed bool, steps []bool, runs ...string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"passed": passed, "runs": append([]string{}, runs...), "steps": steps})
	return raw
}

// withTasks is lessons on the graph with a lesson of three tasks open on memory, in the folder a.
func withTasks(t *testing.T) *Lessons {
	t.Helper()
	l := &Lessons{graph: graph(t)}
	if text, failed := l.Tool(t.TempDir()).Run(context.Background(), startWithSteps("memory", "a", "один", "два", "три")); failed {
		t.Fatalf("the lesson is refused: %s", text)
	}
	return l
}

func TestALessonIsOpenedWithTheStepsOfItsTask(t *testing.T) {
	l := &Lessons{graph: graph(t)}
	steps := []string{"Запустите `go test -race`.", "Найдите гонку.", "Исправьте её."}
	if text, failed := l.Tool(t.TempDir()).Run(context.Background(), startWithSteps("memory", "a", steps...)); failed {
		t.Fatalf("the lesson is refused: %s", text)
	}
	if open, ok := l.Open(); !ok || !reflect.DeepEqual(open.Steps, steps) {
		t.Errorf("the open lesson is %+v, %v", open, ok)
	}

	// Steps are optional, and each is a step: none of them, a blank one, a long one or too many are refused.
	for name, raw := range map[string]json.RawMessage{
		"no steps":   startWithSteps("memory", "b"),
		"blank step": startWithSteps("memory", "c", "Найдите гонку.", " "),
		"long step":  startWithSteps("memory", "d", strings.Repeat("ы", 8001)),
		"13 steps":   startWithSteps("memory", "e", strings.Split(strings.Repeat("шаг,", 12)+"шаг", ",")...),
	} {
		if _, err := read(raw); err == nil {
			t.Errorf("%s: the input is read", name)
		}
	}
	if _, err := read(start("memory", "f")); err != nil {
		t.Errorf("a lesson with no steps is refused: %v", err)
	}
	// A step holds what its task alone needs, up to 8000 characters (entry 40).
	if _, err := read(startWithSteps("memory", "g", strings.Repeat("ы", 8000))); err != nil {
		t.Errorf("a step of 8000 characters is refused: %v", err)
	}
}

func TestTheVerdictIsOnTheCurrentTask(t *testing.T) {
	l := withTasks(t)
	tool := l.VerdictTool(ran)
	open, _ := l.Open()

	// The tool takes no marks of steps any more: the verdict is on the current task.
	if text, failed := tool.Run(context.Background(), marking(false, []bool{true, false, false}, "run-a")); !failed {
		t.Errorf("a verdict with marks is kept: %q", text)
	}
	if !strings.Contains(string(tool.Schema), `"runs"`) || strings.Contains(string(tool.Schema), `"steps"`) {
		t.Errorf("the schema the model is given is %s", tool.Schema)
	}
	if got := l.Say(); !strings.HasSuffix(got, `"dir":"a","task":1,"tasks":3}`) {
		t.Errorf("Say = %q", got)
	}

	// Wrong on the first task: it stays current, and the node takes the verdict.
	steps := []struct {
		input  json.RawMessage
		saying string
		done   []bool
		node   route.Verdict
		open   bool
	}{
		{verdict(false, "run-a"), `"a", on its task 1 of 3: the solution is wrong, executed. The task stays current.`,
			[]bool{false, false, false}, route.Verdict{Passed: false, Mark: route.Executed}, true},
		// Right on it by running: done, the second current, the node as it was.
		{verdict(true, "run-a"), `"a", on its task 1 of 3: the solution is right, executed. The task is done; the task 2 is current.`,
			[]bool{true, false, false}, route.Verdict{Passed: false, Mark: route.Executed}, true},
		// Right on the second by reading.
		{verdict(true), `on its task 2 of 3: the solution is right, judged. The task is done; the task 3 is current.`,
			[]bool{true, true, false}, route.Verdict{Passed: false, Mark: route.Executed}, true},
		// Right on the last by reading: the lesson is closed, and the node proven, since a task was run.
		{verdict(true), `on its task 3 of 3: the solution is right, judged. The task is done, and so is every task of the lesson: the lesson is closed.`,
			[]bool{true, true, true}, route.Verdict{Passed: true, Mark: route.Executed}, false},
	}
	for i, s := range steps {
		text, failed := tool.Run(context.Background(), s.input)
		if failed || !strings.HasPrefix(text, keptOn) || !strings.Contains(text, s.saying) {
			t.Errorf("%d: give_verdict = %q, %v; want %q", i, text, failed, s.saying)
		}
		if got := l.Verdicts()["memory"]; got != s.node {
			t.Errorf("%d: the node's verdict is %+v, want %+v", i, got, s.node)
		}
		if _, ok := l.Open(); ok != s.open {
			t.Errorf("%d: the lesson open is %v", i, ok)
		}
		if got := l.progress.Done; !reflect.DeepEqual(got, s.done) {
			t.Errorf("%d: the tasks done are %v, want %v", i, got, s.done)
		}
		if task, of, ok := VerdictTask(text); !ok || of != 3 || task != []int{1, 1, 2, 3}[i] {
			t.Errorf("%d: VerdictTask = %d, %d, %v", i, task, of, ok)
		}
	}

	// A closed lesson takes no verdict.
	if _, failed := tool.Run(context.Background(), verdict(true)); !failed {
		t.Error("a verdict on a closed lesson is kept")
	}
	if _, err := l.Named(open.Seq, 3); !errors.Is(err, ErrClosed) {
		t.Errorf("Named on a closed lesson = %v", err)
	}
}

func TestALessonOfTasksJudgedByReadingAloneIsJudged(t *testing.T) {
	l := withTasks(t)
	for range 3 {
		if text, failed := l.VerdictTool(ran).Run(context.Background(), verdict(true)); failed {
			t.Fatalf("the verdict is refused: %s", text)
		}
	}
	if got := l.Verdicts()["memory"]; got != (route.Verdict{Passed: true, Mark: route.Judged}) {
		t.Errorf("the node's verdict is %+v", got)
	}
}

func TestNamedIsTheCurrentTask(t *testing.T) {
	l := withTasks(t)
	open, _ := l.Open()
	for step, want := range map[int]error{0: ErrAnotherTask, 1: nil, 2: ErrAnotherTask} {
		if _, err := l.Named(open.Seq, step); !errors.Is(err, want) {
			t.Errorf("Named(%d) = %v, want %v", step, err, want)
		}
	}
	if _, failed := l.VerdictTool(ran).Run(context.Background(), verdict(true)); failed {
		t.Fatal("the verdict is refused")
	}
	if _, err := l.Named(open.Seq, 2); err != nil {
		t.Errorf("Named on the second task after the first is done = %v", err)
	}
	// A lesson of no steps is named with none.
	plain := opened(t)
	seq := plain.last.Seq
	if _, err := plain.Named(seq, 0); err != nil {
		t.Errorf("Named of a lesson of no steps = %v", err)
	}
	if _, err := plain.Named(seq, 1); !errors.Is(err, ErrAnotherTask) {
		t.Errorf("Named of a lesson of no steps on a task = %v", err)
	}
}

// answered is a call of a tool with the text of its result.
type answered struct {
	name   string
	input  json.RawMessage
	result string
}

// journalSaying is a journal of the calls, each with its result as given, and of the learner's
// entries, each a type and its data, in their order: an item is an answered or an entry.
func journalSaying(t *testing.T, items ...any) []journal.Entry {
	t.Helper()
	out := []journal.Entry{{Seq: 1, At: at, By: journal.Learner, Type: "course.created", Data: json.RawMessage(`{"request":"Go"}`)}}
	add := func(by journal.Author, typ string, data any) int64 {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		seq := int64(len(out) + 1)
		out = append(out, journal.Entry{Seq: seq, At: at, By: by, Type: typ, Data: raw})
		return seq
	}
	for _, item := range items {
		switch c := item.(type) {
		case answered:
			tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: c.name, Input: c.input})
			add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: tool, Text: c.result})
		case journal.Entry:
			add(journal.Learner, c.Type, c.Data)
		default:
			t.Fatalf("an item of %T", item)
		}
	}
	return out
}

// onTaskSaying is the result of a verdict on the task of a lesson of three tasks in the folder a, as
// the tool says it, closed as given.
func onTaskSaying(passed bool, mark string, task int, closed string) string {
	return judged{Verdict: route.Verdict{Passed: passed, Mark: mark}, dir: "a", task: task, of: 3, closed: closed, next: task + 1}.say()
}

// skipOf is the learner's skip of the task step of the lesson seq.
func skipOf(seq int64, step int) journal.Entry {
	raw, _ := json.Marshal(Skipped{Lesson: seq, Step: step})
	return journal.Entry{Type: TypeSkipped, Data: raw}
}

func TestReadFollowsTheTasks(t *testing.T) {
	built := answered{route.Name, buildRoute.input, "…"}
	lesson := answered{Name, startWithSteps("memory", "a", "один", "два", "три"), "…"}
	const seq = 4 // the seq of the call that opened the lesson

	// Right on the first by running, the second skipped: the third current, the node untouched.
	l := project(t, journalSaying(t, built, lesson,
		answered{VerdictName, verdict(true, "run-a"), onTaskSaying(true, "executed", 1, "")},
		skipOf(seq, 2),
	))
	open, ok := l.Open()
	if !ok {
		t.Fatal("the lesson is closed")
	}
	p := l.ProgressOf(open.Seq)
	if !reflect.DeepEqual(p.Done, []bool{true, false, false}) || !reflect.DeepEqual(p.Skipped, []bool{false, true, false}) || p.Current() != 2 {
		t.Errorf("the progress is %+v, current %d", p, p.Current())
	}
	if _, err := l.Named(seq, 3); err != nil {
		t.Errorf("Named on the third task = %v", err)
	}
	if _, known := l.Verdicts()["memory"]; known {
		t.Errorf("the node took a verdict: %+v", l.Verdicts())
	}
	if got := l.Say(); !strings.HasSuffix(got, `"task":3,"tasks":3,"skipped":[2]}`) {
		t.Errorf("Say = %q", got)
	}

	// Right on the last after a skip: the lesson is closed as skipped, and the node takes nothing.
	l = project(t, journalSaying(t, built, lesson,
		answered{VerdictName, verdict(true, "run-a"), onTaskSaying(true, "executed", 1, "")},
		skipOf(seq, 2),
		answered{VerdictName, verdict(true), onTaskSaying(true, "judged", 3, ClosedSkipped)},
	))
	if _, ok := l.Open(); ok {
		t.Error("the lesson is open")
	}
	all := l.All()
	if all[0].Closed != ClosedSkipped || len(all[0].Verdicts) != 2 || all[0].Verdicts[1].Task != 3 {
		t.Errorf("the history is %+v", all[0])
	}
	if _, known := l.Verdicts()["memory"]; known {
		t.Errorf("the node took a verdict: %+v", l.Verdicts())
	}

	// Wrong on the first, then right on each: closed right, the node proven by the run of the first.
	l = project(t, journalSaying(t, built, lesson,
		answered{VerdictName, verdict(false, "run-a"), onTaskSaying(false, "executed", 1, "")},
		answered{VerdictName, verdict(true, "run-a"), onTaskSaying(true, "executed", 1, "")},
		answered{VerdictName, verdict(true), onTaskSaying(true, "judged", 2, "")},
		answered{VerdictName, verdict(true), onTaskSaying(true, "judged", 3, ClosedRight)},
	))
	if got := l.Verdicts()["memory"]; !got.Passed || got.Mark != "executed" || got.At != at {
		t.Errorf("the node's verdict is %+v", got)
	}
	if all := l.All(); all[0].Closed != ClosedRight || !reflect.DeepEqual(all[0].Done, []bool{true, true, true}) {
		t.Errorf("the history is %+v", all[0])
	}

	// A skip of the last task left closes the lesson as skipped; a skip of a task past the lesson's
	// count, which no gradus writes, changes nothing.
	l = project(t, journalSaying(t, built, lesson, skipOf(seq, 9), skipOf(seq, 1), skipOf(seq, 2), skipOf(seq, 3)))
	if _, ok := l.Open(); ok || l.All()[0].Closed != ClosedSkipped {
		t.Errorf("the lesson after its tasks skipped: %+v", l.All()[0])
	}
}

func TestReadKeepsAnEarlierGradusVerdictOnTheLessonWhole(t *testing.T) {
	steps := []string{"один", "два", "три"}
	// An earlier gradus marked the steps, the verdict on the lesson whole: its marks are kept, and the
	// lesson goes on from the first task not done, which a verdict of this gradus is on.
	l := project(t, journalOf(t,
		buildRoute,
		call{Name, startWithSteps("memory", "a", steps...), false},
		call{VerdictName, marking(false, []bool{true, false, false}, "run-a"), false},
	))
	open, ok := l.Open()
	if !ok || !reflect.DeepEqual(open.Steps, steps) {
		t.Fatalf("the open lesson is %+v, %v", open, ok)
	}
	if got := l.ProgressOf(open.Seq); !reflect.DeepEqual(got.Done, []bool{true, false, false}) {
		t.Errorf("the marks are %v", got.Done)
	}
	if got := l.Verdicts()["memory"]; got.Passed || got.Mark != route.Executed {
		t.Errorf("the node's verdict is %+v: an earlier verdict on the lesson whole is the node's", got)
	}
	text, failed := l.VerdictTool(ran).Run(context.Background(), verdict(true))
	if failed || !strings.Contains(text, "on its task 2 of 3") {
		t.Errorf("the next verdict = %q, %v", text, failed)
	}

	// A verdict on the lesson whole that the solution is right closed it, whatever it marked.
	l = project(t, journalOf(t,
		buildRoute,
		call{Name, startWithSteps("memory", "a", steps...), false},
		call{VerdictName, marking(true, []bool{true, true, false}, "run-a"), false},
	))
	if _, ok := l.Open(); ok || l.All()[0].Closed != ClosedRight || !l.Verdicts()["memory"].Passed {
		t.Errorf("the lesson: %+v", l.All()[0])
	}

	// An earlier verdict that marked every step done while it said the solution wrong leaves no task:
	// the lesson is one task again, named with none, and judged whole.
	l = project(t, journalOf(t,
		buildRoute,
		call{Name, startWithSteps("memory", "a", steps...), false},
		call{VerdictName, marking(false, []bool{true, true, true}, "run-a"), false},
	))
	open, ok = l.Open()
	if p := l.ProgressOf(open.Seq); !ok || p.Task() != 0 {
		t.Fatalf("the lesson with every step marked: %v, task %d", ok, p.Task())
	}
	if _, err := l.Named(open.Seq, 0); err != nil {
		t.Errorf("Named with no task = %v", err)
	}
	if got := l.Say(); strings.Contains(got, `"task"`) {
		t.Errorf("Say = %q", got)
	}
	text, failed = l.VerdictTool(ran).Run(context.Background(), verdict(true))
	if failed || strings.Contains(text, "on its task") || !strings.HasSuffix(text, "The lesson is closed.") {
		t.Errorf("the verdict on it = %q, %v", text, failed)
	}
	if _, ok := l.Open(); ok || !l.Verdicts()["memory"].Passed {
		t.Error("the verdict did not close the lesson whole")
	}

	// An earlier gradus's skip names no task: it skipped the lesson whole.
	l = project(t, skipped(t, journalOf(t, buildRoute, call{Name, startWithSteps("memory", "a", steps...), false}), 4))
	if _, ok := l.Open(); ok || l.All()[0].Closed != ClosedSkipped {
		t.Errorf("the lesson after an earlier skip: %+v", l.All()[0])
	}

	// A lesson of no steps has no progress, and is read as before; so is a lesson the journal does not hold.
	l = project(t, journalOf(t, buildRoute, call{Name, start("memory", "a"), false}, call{VerdictName, verdict(false, "run-a"), false}))
	open, ok = l.Open()
	if p := l.ProgressOf(open.Seq); !ok || open.Steps != nil || p.Done != nil || p.Current() != 0 || l.ProgressOf(99).Done != nil {
		t.Errorf("a lesson of no steps: %+v, %v, %+v", open, ok, p)
	}
}

func TestVerdictTaskReadsTheTaskOfAResult(t *testing.T) {
	for result, want := range map[string][3]int{
		`The verdict is kept on the lesson in the folder "a", on its task 2 of 3: the solution is right, executed.`:   {2, 3, 1},
		`The verdict is kept on the lesson in the folder "a": the solution is right, executed. The lesson is closed.`: {0, 0, 0},
		`The verdict is kept on the lesson in the folder "a", on its task 4 of 3: the solution is right.`:             {0, 0, 0},
		`The verdict is kept on the lesson in the folder "a`:                                                          {0, 0, 0},
		`No verdict is given: no lesson is open.`:                                                                     {0, 0, 0},
	} {
		task, of, ok := VerdictTask(result)
		if got := [3]int{task, of, map[bool]int{true: 1}[ok]}; got != want {
			t.Errorf("VerdictTask(%q) = %v, want %v", result, got, want)
		}
	}
	// The folder of a verdict on a task reads as that of one on the lesson whole.
	if dir, ok := VerdictFolder(onTaskSaying(true, "executed", 1, "")); !ok || dir != "a" {
		t.Errorf("VerdictFolder = %q, %v", dir, ok)
	}
}

func TestTheVerdictOnATaskSaysHowItEnds(t *testing.T) {
	for want, j := range map[string]judged{
		"The task stays current.":                                                     {task: 1, of: 2},
		"The task is done; the task 2 is current.":                                    {Verdict: route.Verdict{Passed: true}, task: 1, of: 2, next: 2},
		"The task is done, and so is every task of the lesson: the lesson is closed.": {Verdict: route.Verdict{Passed: true}, task: 2, of: 2, closed: ClosedRight},
		"The task is done; every task is done or skipped, and the lesson is closed.":  {Verdict: route.Verdict{Passed: true}, task: 2, of: 2, closed: ClosedSkipped},
		"the solution is wrong, judged. The lesson stays open.":                       {Verdict: route.Verdict{Mark: route.Judged}},
		"the solution is right, executed. The lesson is closed.":                      {Verdict: route.Verdict{Passed: true, Mark: route.Executed}, closed: ClosedRight},
	} {
		if got := j.say(); !strings.HasSuffix(got, want) {
			t.Errorf("say = %q, want it to end with %q", got, want)
		}
	}
}

// The tool's description says, as facts, what the learner sees when (DECISIONS.md, entry 40): on a
// lesson of steps, task above every task under its own label, a step's text from when its task is
// current, and a file of the folder in the IDE from when it is written.
func TestTheDescriptionSaysWhatTheLearnerSeesWhen(t *testing.T) {
	said := strings.Join(strings.Fields(description), " ")
	for _, want := range []string{
		"task stands under «Об уроке» above every task",
		"a step's text is seen from when its task is current",
		"the learner sees a file in the IDE from when it is written",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the description does not say %q", want)
		}
	}
}
