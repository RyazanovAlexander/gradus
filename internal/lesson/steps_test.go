package lesson

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// startWithSteps is the input of start_lesson on the node, in the folder, with the steps of its task.
func startWithSteps(node, dir string, steps ...string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{
		"node": node, "title": "тест падает под детектором гонок", "dir": dir,
		"theory": "Гонка данных — …", "task": "Исправьте **counter.go**.", "steps": steps,
	})
	return raw
}

// marking is the input of give_verdict with the marks of the steps.
func marking(passed bool, steps []bool, runs ...string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"passed": passed, "runs": append([]string{}, runs...), "steps": steps})
	return raw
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
		"long step":  startWithSteps("memory", "d", strings.Repeat("ы", 2001)),
		"13 steps":   startWithSteps("memory", "e", strings.Split(strings.Repeat("шаг,", 12)+"шаг", ",")...),
	} {
		if _, err := read(raw); err == nil {
			t.Errorf("%s: the input is read", name)
		}
	}
	if _, err := read(start("memory", "f")); err != nil {
		t.Errorf("a lesson with no steps is refused: %v", err)
	}
}

func TestAVerdictMarksTheStepsOfTheLesson(t *testing.T) {
	l := &Lessons{graph: graph(t)}
	if _, failed := l.Tool(t.TempDir()).Run(context.Background(), startWithSteps("memory", "a", "один", "два", "три")); failed {
		t.Fatal("the lesson is refused")
	}
	tool := l.VerdictTool(ran)
	for name, c := range map[string]struct {
		raw  json.RawMessage
		says string
	}{
		"too few marks":  {marking(false, []bool{true}, "run-a"), "the open lesson's task has 3 steps, and steps marks 1"},
		"too many marks": {marking(false, []bool{true, true, true, true}, "run-a"), "has 3 steps, and steps marks 4"},
	} {
		if text, failed := tool.Run(context.Background(), c.raw); !failed || !strings.Contains(text, c.says) {
			t.Errorf("%s: %q, %v", name, text, failed)
		}
	}
	if text, failed := tool.Run(context.Background(), marking(false, []bool{true, false, false}, "run-a")); failed {
		t.Errorf("a verdict with a mark for each step is refused: %s", text)
	}
	if text, failed := tool.Run(context.Background(), verdict(false, "run-a")); failed {
		t.Errorf("a verdict with no marks is refused: %s", text)
	}

	// A lesson opened with no steps takes no marks.
	plain := opened(t)
	text, failed := plain.VerdictTool(ran).Run(context.Background(), marking(false, []bool{true}, "run-a"))
	if !failed || !strings.Contains(text, "the open lesson was opened with no steps, so a verdict marks none") {
		t.Errorf("marks on a lesson of no steps: %q, %v", text, failed)
	}
}

func TestReadKeepsTheMarksOfTheLastVerdictThatGaveThem(t *testing.T) {
	steps := []string{"один", "два", "три"}
	l := project(t, journalOf(t,
		buildRoute,
		call{Name, startWithSteps("memory", "a", steps...), false},
		call{VerdictName, marking(false, []bool{true, false, false}, "run-a"), false},
		call{VerdictName, verdict(false, "run-a"), false},
	))
	open, ok := l.Open()
	if !ok || !reflect.DeepEqual(open.Steps, steps) {
		t.Fatalf("the open lesson is %+v, %v", open, ok)
	}
	if got := l.Done(open.Seq); !reflect.DeepEqual(got, []bool{true, false, false}) {
		t.Errorf("the marks are %v, want those of the last verdict that gave them", got)
	}
	if all := l.All(); len(all) != 1 || !reflect.DeepEqual(all[0].Done, []bool{true, false, false}) {
		t.Errorf("the history is %+v", all)
	}

	// A later verdict that marks them anew takes the place of the earlier marks.
	l = project(t, journalOf(t,
		buildRoute,
		call{Name, startWithSteps("memory", "a", steps...), false},
		call{VerdictName, marking(false, []bool{true, false, false}, "run-a"), false},
		call{VerdictName, marking(true, []bool{true, true, true}, "run-a"), false},
	))
	if got := l.Done(l.All()[0].Seq); !reflect.DeepEqual(got, []bool{true, true, true}) {
		t.Errorf("the marks are %v", got)
	}

	// A lesson of no steps, as an earlier gradus wrote it, has none, and is read as before; so is a
	// lesson the journal does not hold.
	l = project(t, journalOf(t, buildRoute, call{Name, start("memory", "a"), false}, call{VerdictName, verdict(false, "run-a"), false}))
	open, ok = l.Open()
	if !ok || open.Steps != nil || l.Done(open.Seq) != nil || l.Done(99) != nil {
		t.Errorf("a lesson of no steps: %+v, %v, %v", open, ok, l.Done(open.Seq))
	}
}
