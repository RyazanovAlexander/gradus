package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// courseContainers are the courses' containers as gradus's tools reach them in the test: a command
// of go test runs as the container would answer it, a race in counter.go found, the safe counter
// passing.
type courseContainers struct {
	mu  sync.Mutex
	ran []string
}

func (c *courseContainers) Exec(_ context.Context, id string, _ kits.Kit, work, dir string, argv []string, _ time.Duration) (container.Result, error) {
	c.mu.Lock()
	c.ran = append(c.ran, id+" "+dir+": "+strings.Join(argv, " "))
	c.mu.Unlock()
	code, err := os.ReadFile(filepath.Join(work, dir, "counter.go"))
	if err != nil {
		return container.Result{}, err
	}
	if string(code) == racyCode {
		return container.Result{Code: 1, Output: "==================\nWARNING: DATA RACE\n--- FAIL: TestCounterConcurrent\nFAIL\n"}, nil
	}
	return container.Result{Output: "ok  \tcounter\t1.011s\n"}, nil
}

// staged is a provider whose n-th call is the n-th fake, the request's tools run on each call of a
// tool, as an API's loop runs them: a fake's After may name what a result of the call said.
type staged struct {
	calls []*fake.Provider

	mu sync.Mutex
	n  int
}

func (*staged) Name() string { return fake.Name }

func (s *staged) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	s.mu.Lock()
	p := s.calls[s.n]
	s.n++
	s.mu.Unlock()
	p.RunTools = true
	return p.Call(ctx, req, emit)
}

// request is the request of the n-th call, from 0.
func (s *staged) request(t *testing.T, n int) provider.Request {
	t.Helper()
	requests := s.calls[n].Requests()
	if len(requests) != 1 {
		t.Fatalf("the call %d was made %d times", n, len(requests))
	}
	return requests[0]
}

// use is a call of a tool with the input.
func use(name, input string) provider.ToolUse {
	return provider.ToolUse{ID: name, Name: name, Input: json.RawMessage(input)}
}

// lessonFiles are the files of the lesson's task: a counter with a race, and its test.
const (
	goMod      = "module counter\n\ngo 1.27\n"
	racyCode   = "package counter\n\ntype Counter struct{ n int }\n\nfunc (c *Counter) Inc() { c.n++ }\n\nfunc (c *Counter) Value() int { return c.n }\n"
	safeCode   = "package counter\n\nimport \"sync\"\n\ntype Counter struct {\n\tmu sync.Mutex\n\tn  int\n}\n\nfunc (c *Counter) Inc() {\n\tc.mu.Lock()\n\tc.n++\n\tc.mu.Unlock()\n}\n\nfunc (c *Counter) Value() int {\n\tc.mu.Lock()\n\tdefer c.mu.Unlock()\n\treturn c.n\n}\n"
	racingTest = "package counter\n\nimport (\n\t\"sync\"\n\t\"testing\"\n)\n\nfunc TestCounterConcurrent(t *testing.T) {\n\tvar c Counter\n\tvar wg sync.WaitGroup\n\tfor range 50 {\n\t\twg.Go(c.Inc)\n\t}\n\twg.Wait()\n\tif c.Value() != 50 {\n\t\tt.Fatal(c.Value())\n\t}\n}\n"
)

// writeInput is the input of write_file.
func writeInput(path, content string) string {
	raw, _ := json.Marshal(map[string]string{"path": path, "content": content})
	return string(raw)
}

// lessonCalls are the calls of a course to its first lesson open: the goal drafted, the route
// built on it — memory and sync —, and the lesson on memory opened in 01-race with the files of
// its task, the counter with a race.
func lessonCalls() []*fake.Provider {
	start := `{"node":"memory","title":"тест падает под детектором гонок","dir":"01-race","theory":"Гонка данных — …","task":"Исправьте counter.go."}`
	return []*fake.Provider{
		{Events: []provider.Event{use(widget.Goal, goalInput)}},
		{Events: []provider.Event{use(route.Name, `{"reason":"r","add":[{"node":"memory","title":"Модель памяти"},{"node":"sync","title":"sync"}],"said":["memory"]}`)}},
		{Events: []provider.Event{
			use(lesson.Name, start),
			use(workspace.WriteName, writeInput("01-race/go.mod", goMod)),
			use(workspace.WriteName, writeInput("01-race/counter.go", racyCode)),
			use(workspace.WriteName, writeInput("01-race/counter_test.go", racingTest)),
		}},
	}
}

// toLesson creates a course and takes it to its first lesson open, as lessonCalls give it, its
// commands run by the courses' containers of the test; it returns the course and the open lesson.
func toLesson(t *testing.T, s *staged) (*Tutor, string, lesson.Lesson) {
	t.Helper()
	tu, _, _ := newTutor(t, s)
	tu.Execute(toolset.Execution{Containers: &courseContainers{}})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	waitEnded(t, tu, id, 2)
	confirmed, err := tu.Confirm(id, 3)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, confirmed.Seq+1)
	asked, err := tu.Ask(id)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, asked.Seq+1)
	open, ok := lessonsOf(t, tu, id).Open()
	if !ok {
		t.Fatalf("no lesson is open:\n%s", entries(t, tu, id))
	}
	return tu, id, open
}

// lessonsOf are the lessons of the course's journal.
func lessonsOf(t *testing.T, tu *Tutor, id string) *lesson.Lessons {
	t.Helper()
	all, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	graph, err := route.Read(all)
	if err != nil {
		t.Fatal(err)
	}
	l, err := lesson.Read(all, graph)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

var runID = regexp.MustCompile(`^Run (run-[0-9a-f]{16}): `)

// verdictOnTheRun is a call of the model on the learner's check that runs the lesson's tests with
// the race detector and gives the verdict passed on that run, by its id.
func verdictOnTheRun(t *testing.T, passed bool) *fake.Provider {
	return &fake.Provider{
		Events: []provider.Event{use(workspace.RunName, `{"command":["abacus","check","-strict","."],"dir":"01-race"}`)},
		After: func(results []provider.ToolResult) []provider.Event {
			m := runID.FindStringSubmatch(results[0].Text)
			if m == nil {
				t.Errorf("the run has no id: %+v", results[0])
				return nil
			}
			input, _ := json.Marshal(map[string]any{"passed": passed, "runs": []string{m[1]}})
			return []provider.Event{use(lesson.VerdictName, string(input)), provider.Message{Text: "Вердикт"}}
		},
	}
}

// lastResult is the result of the last call of the tool of the name in the course's journal.
func lastResult(t *testing.T, tu *Tutor, id, name string) widget.Result {
	t.Helper()
	result, _ := lastResultAt(t, tu, id, name)
	return result
}

// lastResultAt is the result of the last call of the tool of the name in the course's journal, and
// the time of its entry.
func lastResultAt(t *testing.T, tu *Tutor, id, name string) (widget.Result, time.Time) {
	t.Helper()
	all, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	var tool int64
	var result widget.Result
	var at time.Time
	for _, entry := range all {
		switch entry.Type {
		case widget.TypeTool:
			var call widget.ToolCall
			if err := json.Unmarshal(entry.Data, &call); err != nil {
				t.Fatal(err)
			}
			if call.Name == name {
				tool = entry.Seq
			}
		case widget.TypeResult:
			var r widget.Result
			if err := json.Unmarshal(entry.Data, &r); err != nil {
				t.Fatal(err)
			}
			if r.Tool == tool {
				result, at = r, entry.At
			}
		}
	}
	return result, at
}

// TestASolutionCheckedByRunning: the learner's check writes lesson.checked with the snapshot of the
// lesson's folder and calls the model, which runs the tests and gives its verdict on the run: a
// solution with a race is wrong, executed, and the lesson stays open; the solution fixed is right,
// executed, the lesson closed and its node proven.
func TestASolutionCheckedByRunning(t *testing.T) {
	s := &staged{calls: append(lessonCalls(), verdictOnTheRun(t, false), verdictOnTheRun(t, true))}
	tu, id, open := toLesson(t, s)

	checked, err := tu.Check(id, open.Seq, 0)
	if err != nil {
		t.Fatal(err)
	}
	var data lesson.Checked
	if err := json.Unmarshal(checked.Data, &data); err != nil {
		t.Fatal(err)
	}
	if checked.Type != lesson.TypeChecked || checked.By != "learner" || data.Lesson != open.Seq || len(data.Files) != 3 ||
		data.Files[0] != (workspace.Text{Path: "01-race/counter.go", Text: racyCode}) || len(data.Omitted) != 0 {
		t.Fatalf("Check wrote %+v: %+v", checked, data)
	}
	waitRun(t, tu, id, checked.Seq+1)
	result, raceAt := lastResultAt(t, tu, id, lesson.VerdictName)
	if result.Failed || !strings.Contains(result.Text, "wrong, executed. The lesson stays open.") {
		t.Fatalf("the verdict on the race: %+v\n%s", result, entries(t, tu, id))
	}
	if !strings.Contains(lastResult(t, tu, id, workspace.RunName).Text, "DATA RACE") {
		t.Errorf("the run found no race: %+v", lastResult(t, tu, id, workspace.RunName))
	}
	l := lessonsOf(t, tu, id)
	if _, ok := l.Open(); !ok || !reflect.DeepEqual(l.Verdicts()["memory"], route.Verdict{Passed: false, Mark: route.Executed, At: raceAt}) {
		t.Errorf("after the race: open %v, verdicts %+v", ok, l.Verdicts())
	}
	// The model was given the snapshot as the learner's turn.
	turns := s.request(t, 3).Turns
	if handed := turns[len(turns)-2]; handed.By != provider.Learner || handed.Text != lesson.SayChecked(data) {
		t.Errorf("the learner's turn is %+v", handed)
	}

	// The learner fixes the race, and hands the solution in again.
	if err := os.WriteFile(filepath.Join(course.WorkspacePath(tu.Store().Folder(id)), "01-race", "counter.go"), []byte(safeCode), 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err = tu.Check(id, open.Seq, 0)
	if err != nil {
		t.Fatal(err)
	}
	waitRun(t, tu, id, checked.Seq+1)
	result, fixAt := lastResultAt(t, tu, id, lesson.VerdictName)
	if result.Failed || !strings.Contains(result.Text, "right, executed. The lesson is closed.") {
		t.Fatalf("the verdict on the fix: %+v\n%s", result, entries(t, tu, id))
	}
	l = lessonsOf(t, tu, id)
	if _, ok := l.Open(); ok || !reflect.DeepEqual(l.Verdicts()["memory"], route.Verdict{Passed: true, Mark: route.Executed, At: fixAt}) {
		t.Errorf("after the fix: open %v, verdicts %+v", ok, l.Verdicts())
	}
	// The verdict on the race was told the model with the route, dated by its result's entry, and the
	// snapshot holds the fix.
	turns = s.request(t, 4).Turns
	if said := turns[len(turns)-1].Text; !strings.Contains(said, `{"node":"memory","title":"Модель памяти","said":true,"verdict":{"passed":false,"mark":"executed","at":"`+
		raceAt.Format(provider.TimeLayout)+`"},"current":true}`) {
		t.Errorf("the route is said as %q", said)
	}
	if handed := turns[len(turns)-2].Text; !strings.Contains(handed, `"text":"package counter\n\nimport \"sync\"`) {
		t.Errorf("the second snapshot is %q", handed)
	}
	if _, err := tu.Check(id, open.Seq, 0); !errors.Is(err, lesson.ErrClosed) {
		t.Errorf("Check of a lesson closed = %v, want ErrClosed", err)
	}
}

// TestASolutionJudgedAndALessonSkipped: a verdict that names no run is judged; the learner's skip
// closes the lesson and calls the model, and marks nothing.
func TestASolutionJudgedAndALessonSkipped(t *testing.T) {
	judged := &fake.Provider{Events: []provider.Event{use(lesson.VerdictName, `{"passed":true,"runs":[]}`)}}
	next := &fake.Provider{Events: []provider.Event{
		use(lesson.Name, `{"node":"sync","title":"WaitGroup","dir":"02-sync","theory":"Т","task":"З"}`),
	}}
	skipped := &fake.Provider{Events: []provider.Event{provider.Message{Text: "Хорошо, дальше."}}}
	s := &staged{calls: append(lessonCalls(), judged, next, skipped)}
	tu, id, open := toLesson(t, s)

	if _, err := tu.Check(id, open.Seq+1, 0); !errors.Is(err, lesson.ErrAnother) {
		t.Errorf("Check of another lesson = %v, want ErrAnother", err)
	}
	if _, err := tu.Skip(id, 2, 0); !errors.Is(err, lesson.ErrAnother) {
		t.Errorf("Skip of another lesson = %v, want ErrAnother", err)
	}
	checked, err := tu.Check(id, open.Seq, 0)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, checked.Seq+1)
	result, judgedAt := lastResultAt(t, tu, id, lesson.VerdictName)
	if result.Failed || !strings.Contains(result.Text, "right, judged. The lesson is closed.") {
		t.Fatalf("the verdict judged: %+v", result)
	}
	if got := lessonsOf(t, tu, id).Verdicts()["memory"]; !reflect.DeepEqual(got, route.Verdict{Passed: true, Mark: route.Judged, At: judgedAt}) {
		t.Errorf("the verdict judged is kept as %+v", got)
	}

	asked, err := tu.Ask(id)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, asked.Seq+1)
	second, ok := lessonsOf(t, tu, id).Open()
	if !ok || second.Node != "sync" {
		t.Fatalf("the next lesson is %+v, %v", second, ok)
	}
	if _, err := tu.Skip(id, open.Seq, 0); !errors.Is(err, lesson.ErrAnother) {
		t.Errorf("Skip of the lesson replaced = %v, want ErrAnother", err)
	}
	skip, err := tu.Skip(id, second.Seq, 0)
	if err != nil {
		t.Fatal(err)
	}
	if skip.Type != lesson.TypeSkipped || skip.By != "learner" || string(skip.Data) != `{"lesson":`+strings.TrimPrefix(widget.ID(second.Seq), "t")+`}` {
		t.Fatalf("Skip wrote %+v", skip)
	}
	waitEnded(t, tu, id, skip.Seq+1)
	l := lessonsOf(t, tu, id)
	if _, ok := l.Open(); ok {
		t.Error("the lesson skipped is open")
	}
	if _, ok := l.Verdicts()["sync"]; ok {
		t.Errorf("the skip marked the node: %+v", l.Verdicts())
	}
	turns := s.request(t, 5).Turns
	if skipping := turns[len(turns)-2]; skipping.By != provider.Learner || skipping.Text != lesson.SaySkipped(lesson.Skipped{Lesson: second.Seq}) {
		t.Errorf("the learner's turn is %+v", skipping)
	}
	if said := turns[len(turns)-1].Text; !strings.HasSuffix(said, "No lesson is open."+noFinish) ||
		!strings.Contains(said, `{"node":"memory","title":"Модель памяти","said":true,"verdict":{"passed":true,"mark":"judged","at":"`+
			judgedAt.Format(provider.TimeLayout)+`"}}`) {
		t.Errorf("the route is said as %q", said)
	}
	if _, err := tu.Skip(id, second.Seq, 0); !errors.Is(err, lesson.ErrClosed) {
		t.Errorf("Skip of a lesson closed = %v, want ErrClosed", err)
	}
}

func TestNoCheckBeforeALessonNorWhileTheTutorAnswers(t *testing.T) {
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Check(created.ID, 1, 0); !errors.Is(err, ErrBusy) {
		t.Errorf("Check during a call = %v, want ErrBusy", err)
	}
	if _, err := tu.Skip(created.ID, 1, 0); !errors.Is(err, ErrBusy) {
		t.Errorf("Skip during a call = %v, want ErrBusy", err)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 2)
	if _, err := tu.Check(created.ID, 1, 0); !errors.Is(err, lesson.ErrClosed) {
		t.Errorf("Check before the goal = %v, want ErrClosed", err)
	}
	if _, err := tu.Skip(created.ID, 1, 0); !errors.Is(err, lesson.ErrClosed) {
		t.Errorf("Skip before the goal = %v, want ErrClosed", err)
	}
	if _, err := tu.Check("2026-12-08-153012-zzzz", 1, 0); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Check of no course = %v", err)
	}
}

// TestACheckWhoseFolderCannotBeReadIsRefused: a link on the way to the lesson's folder refuses the
// snapshot, and nothing is written.
func TestACheckWhoseFolderCannotBeReadIsRefused(t *testing.T) {
	s := &staged{calls: lessonCalls()}
	tu, id, open := toLesson(t, s)
	ws := course.WorkspacePath(tu.Store().Folder(id))
	if err := os.Rename(filepath.Join(ws, "01-race"), filepath.Join(ws, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(ws, "moved"), filepath.Join(ws, "01-race")); err != nil {
		t.Fatal(err)
	}
	before := entries(t, tu, id)
	if _, err := tu.Check(id, open.Seq, 0); !errors.Is(err, lesson.ErrFolder) || !strings.Contains(err.Error(), "is a link") {
		t.Errorf("Check through a link = %v", err)
	}
	if after := entries(t, tu, id); after != before {
		t.Errorf("a refused check wrote\n%s", strings.TrimPrefix(after, before))
	}
}

// waitRun waits for the end of the call numbered call in the course, by reading the journal.
func waitRun(t *testing.T, tu *Tutor, id string, call int64) {
	t.Helper()
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		all, err := tu.Store().Entries(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range all {
			var data CallEnded
			if entry.Type == TypeCallEnded && json.Unmarshal(entry.Data, &data) == nil && data.Call == call {
				return
			}
		}
	}
	t.Fatalf("the call %d did not end in a minute", call)
}
