package tutor

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The bound of the context of a long course (DECISIONS.md, entry 43): all of a call's context but the
// current lesson and the route — the system prompt, the tools and the turns before the current
// lesson, the learner's words among them — is contextBound characters at most, whatever the course's
// length, and a course of 1000 lessons is given in growthBound characters more than one of 12 at most.
const (
	contextBound = 100_000
	growthBound  = 2_000
)

// filler is n characters of text that names what it is, so that a test can find it.
func filler(name string, n int) string {
	const words = " — горутина ждёт канал, мьютекс держит счётчик, select выбирает готовый случай;"
	var b strings.Builder
	b.WriteString(name)
	for count := utf8.RuneCountInString(name); count < n; count += utf8.RuneCountInString(words) {
		b.WriteString(words)
	}
	return string([]rune(b.String())[:n])
}

// longCourse writes the journal of a course of synthetic lessons, as a probe on a real model left
// one, the lessons a day apart: the opening — the request, a widget answered, a draft of the goal
// confirmed and the route built —, then each lesson — asked for, opened with its theory, its task
// and three files, a question of the learner, an answer to a widget, a solution checked wrong by a
// run, then right by runs of a test of the tutor's, and a change of the route. Some lessons end
// otherwise: every seventh is skipped after its first check, one in eleven is replaced by the next,
// and one in thirteen is closed by a change of the route that removes its node. With open, the last
// lesson is left open, its solution not handed in.
type longCourse struct {
	t       *testing.T
	entries []journal.Entry
	at      time.Time
	call    int64
	// drafted is the draft of the goal shape.draft made, 0 if none.
	drafted int64
}

// shape is what a synthetic course holds beside its lessons: the size of the tutor's summary of each
// lesson, given in the start_lesson after it, none at 0; whether its first lesson fills the memory to
// its bound; and the lesson in which the tutor drafts a new goal, none at 0, which the learner
// confirms in it when confirm is true.
type shape struct {
	summary int
	memory  bool
	draft   int
	confirm bool
}

func (c *longCourse) add(by journal.Author, typ string, data any) int64 {
	c.t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		c.t.Fatal(err)
	}
	seq := int64(len(c.entries) + 1)
	c.at = c.at.Add(time.Minute)
	c.entries = append(c.entries, journal.Entry{Seq: seq, At: c.at, By: by, Type: typ, Data: raw})
	return seq
}

// learner writes the learner's entry and starts the call of the model it causes.
func (c *longCourse) learner(typ string, data any) {
	cause := c.add(journal.Learner, typ, data)
	c.call = c.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: cause, Provider: "fake"})
}

func (c *longCourse) say(text string) {
	c.add(journal.Model, TypeCallMessage, CallMessage{Call: c.call, Text: text})
}

func (c *longCourse) tool(name string, input any, result string) int64 {
	c.t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		c.t.Fatal(err)
	}
	seq := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: name, Input: raw})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: c.call, Tool: seq, Text: result})
	return seq
}

func (c *longCourse) end() {
	c.add(journal.Gradus, TypeCallEnded, CallEnded{Call: c.call, Outcome: OutcomeAnswered})
}

func (c *longCourse) run(name string, output string) string {
	id := "run-" + name
	c.tool(workspace.RunName, map[string]any{"command": []string{"go", "test", "-race", "./..."}, "dir": "lessons/" + name},
		"Run "+id+": go test -race ./... exited with code 1. Its output:\n"+output)
	return id
}

func (c *longCourse) draft(subject string) int64 {
	return c.tool(widget.Goal, map[string]any{"subject": subject, "why": "Писать конкурентный код", "term": "Три месяца",
		"finish": []string{"Нахожу гонку", "Проектирую конвейер"}, "kit": kittest.ID}, "The draft is shown.")
}

func (c *longCourse) change(reason string, add []string, remove []string) {
	nodes := []map[string]any{}
	for _, key := range add {
		nodes = append(nodes, map[string]any{"node": key, "title": "Тема " + key})
	}
	input := map[string]any{"reason": reason}
	if len(add) > 0 {
		input["add"] = nodes
	}
	if len(remove) > 0 {
		input["remove"] = remove
	}
	c.tool(route.Name, input, "The route is changed.")
}

func writeLongCourse(t *testing.T, lessons int, open bool) []journal.Entry {
	t.Helper()
	return writeLongCourseIn(t, lessons, open, func(name string) string { return "lessons/" + name })
}

// deepDir is a lesson's folder that makes the paths of its files about 90 characters long.
func deepDir(name string) string {
	return "lessons/" + name + "-" + strings.Repeat("deep/", 15)[:69]
}

// writeLongCourseIn is writeLongCourse with the folder of each lesson named by dir.
func writeLongCourseIn(t *testing.T, lessons int, open bool, dir func(name string) string) []journal.Entry {
	t.Helper()
	return writeShapedCourse(t, lessons, open, dir, shape{}).entries
}

// writeShapedCourse is writeLongCourseIn of the shape.
func writeShapedCourse(t *testing.T, lessons int, open bool, dir func(name string) string, s shape) *longCourse {
	t.Helper()
	c := &longCourse{t: t, at: time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)}
	start := c.at
	c.learner(course.TypeCreated, course.Created{Request: filler("Запрос ученика", 300)})
	c.say(filler("Тьютор знакомится", 250))
	scale := c.tool(widget.Scale, json.RawMessage(scaleInput), "The widget is shown.")
	c.end()
	c.learner(widget.TypeAnswered, widget.Answered{Tool: scale, Answer: json.RawMessage(`{"steps":[1,2]}`)})
	c.say(filler("Тьютор предлагает цель", 400))
	draft := c.draft("Конкурентность в Go")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	c.change(filler("Маршрут к цели", 300), []string{"L1", "L2"}, nil)
	c.say(filler("Тьютор описывает маршрут", 850))
	c.end()
	removed := map[int]bool{}
	for k := 1; k <= lessons; k++ {
		c.at = start.Add(time.Duration(k) * 24 * time.Hour)
		name := fmt.Sprintf("%02d", k)
		last := k == lessons
		replaced := k%11 == 5 && !last
		byRoute := k%13 == 8 && !last
		skipped := k%7 == 3 && !last && !byRoute

		c.learner(lesson.TypeAsked, lesson.Asked{})
		c.say(filler("Тьютор открывает урок "+name, 850))
		input := map[string]string{"node": fmt.Sprintf("L%d", k), "title": "Урок " + name, "dir": dir(name),
			"theory": filler("Теория урока "+name, 2500), "task": filler("Задача урока "+name, 600)}
		if s.summary > 0 && k > 1 {
			input["previous"] = filler(fmt.Sprintf("Изложение урока %02d", k-1), s.summary)
		}
		opened := c.tool(lesson.Name, input, "The lesson is open.")
		for i, size := range []int{300, 600, 2800} {
			path := fmt.Sprintf("%s/file%d.go", dir(name), i)
			c.tool(workspace.WriteName, map[string]string{"path": path, "content": filler("Файл "+name, size)},
				fmt.Sprintf("%s is written: %d bytes.", path, size))
		}
		if s.memory && k == 1 {
			// Eight notes of a thousand characters each, their keys counted: the memory at its bound.
			for i := range 8 {
				key := fmt.Sprintf("заметка-%d", i)
				c.tool(memory.Name, map[string]string{"key": key, "text": filler("Заметка", 1000-utf8.RuneCountInString(key))}, "The note is set.")
			}
		}
		c.say(filler("Тьютор объясняет задачу "+name, 550))
		c.end()
		if open && last {
			break
		}

		c.learner(course.TypeMessage, course.Message{Text: filler("Вопрос ученика "+name, 300)})
		c.say(filler("Тьютор отвечает на вопрос "+name, 900))
		ask := c.tool(widget.Text, map[string]string{"title": "Как вы поняли гонку?"}, "The widget is shown.")
		c.end()
		c.learner(widget.TypeAnswered, widget.Answered{Tool: ask, Answer: json.RawMessage(`{"text":"` + filler("Ответ ученика "+name, 200) + `"}`)})
		c.say(filler("Тьютор принимает ответ "+name, 300))
		c.end()
		if k == s.draft {
			c.learner(course.TypeMessage, course.Message{Text: "Хочу сменить цель " + name})
			c.drafted = c.draft("Новая цель " + name)
			c.end()
			if s.confirm {
				c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: c.drafted})
				c.say("Новая цель подтверждена " + name)
				c.end()
			}
		}

		snapshot := workspace.Snapshot{}
		for i, size := range []int{300, 600, 2800} {
			snapshot.Files = append(snapshot.Files, workspace.Text{Path: fmt.Sprintf("%s/file%d.go", dir(name), i), Text: filler("Решение "+name, size)})
		}
		c.learner(lesson.TypeChecked, lesson.Checked{Lesson: opened, Snapshot: snapshot})
		c.tool(workspace.ReadName, map[string]string{"path": dir(name) + "/file2.go"}, filler("Прочитано "+name, 2800))
		wrong := c.run(name+"a", filler("Вывод "+name, 9000))
		c.tool(lesson.VerdictName, map[string]any{"passed": false, "runs": []string{wrong}}, "The verdict is kept: the solution is wrong, executed. The lesson stays open.")
		c.say(filler("Тьютор разбирает ошибку "+name, 1200))
		c.end()

		switch {
		case replaced:
			continue
		case skipped:
			c.learner(lesson.TypeSkipped, lesson.Skipped{Lesson: opened})
			c.say(filler("Тьютор принимает пропуск "+name, 300))
			c.end()
			continue
		case byRoute:
			c.learner(course.TypeMessage, course.Message{Text: filler("Ученик просит убрать тему "+name, 200)})
			c.change(filler("Ученик знает тему", 200), []string{fmt.Sprintf("L%d", k+1), fmt.Sprintf("L%d", k+2)}, []string{fmt.Sprintf("L%d", k)})
			removed[k] = true
			c.say(filler("Тьютор убрал тему "+name, 300))
			c.end()
			continue
		}
		c.learner(lesson.TypeChecked, lesson.Checked{Lesson: opened, Snapshot: snapshot})
		c.tool(workspace.WriteName, map[string]string{"path": dir(name) + "/tutor_test.go", "content": filler("Тест тьютора "+name, 600)}, "written")
		right := c.run(name+"b", filler("Вывод "+name, 1500))
		c.tool(lesson.VerdictName, map[string]any{"passed": true, "runs": []string{right}}, "The verdict is kept: the solution is right, executed. The lesson is closed.")
		var remove []string
		if old := k - 28; old > 0 && !removed[old] {
			remove = []string{fmt.Sprintf("L%d", old)}
		}
		if !removed[k-1] {
			c.change(filler("Следующая тема "+name, 200), []string{fmt.Sprintf("L%d", k+2)}, remove)
		}
		c.say(filler("Тьютор подводит итог "+name, 1200))
		c.end()
	}
	return c
}

// settledSize is the size in characters of all of the request but the current lesson and the route
// after it: the system prompt, the tools and the settled turns, the learner's words among them.
func settledSize(req provider.Request) int {
	size := utf8.RuneCountInString(req.System)
	for _, tool := range req.Tools {
		size += utf8.RuneCountInString(tool.Name) + utf8.RuneCountInString(tool.Description) + utf8.RuneCount(tool.Schema)
	}
	for _, turn := range req.Turns[:req.Settled] {
		size += utf8.RuneCountInString(turn.Text)
		if turn.Tool != nil {
			size += utf8.RuneCountInString(turn.Tool.Name) + utf8.RuneCount(turn.Tool.Input)
		}
		if turn.Result != nil {
			size += utf8.RuneCountInString(turn.Result.Text)
		}
	}
	return size
}

func longRequest(t *testing.T, entries []journal.Entry) provider.Request {
	t.Helper()
	req, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), entries, teacher.Prompt, time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// TestTheContextOfALongCourseKeepsItsBound, on lessons whose files have paths of about 90 characters,
// each summarised to the full by the next, the memory full and the route of about 30 nodes: the
// context but the current lesson and the route keeps its bound whatever the course's length, and
// grows by little more than the length of the ids.
func TestTheContextOfALongCourseKeepsItsBound(t *testing.T) {
	sizes := map[int]int{}
	for _, n := range []int{12, 100, 1000} {
		entries := writeShapedCourse(t, n, false, deepDir, shape{summary: 2000, memory: true}).entries
		req := longRequest(t, entries)
		sizes[n] = settledSize(req)
		t.Logf("%d lessons: the journal %d bytes, the context but the current lesson and the route %d characters, "+
			"the current lesson and the route %d turns more", n, journalSize(entries), sizes[n], len(req.Turns)-req.Settled)
		if sizes[n] > contextBound {
			t.Errorf("a course of %d lessons is given in %d characters but its current lesson and route, more than %d", n, sizes[n], contextBound)
		}
	}
	if growth := sizes[1000] - sizes[12]; growth > growthBound {
		t.Errorf("a course of 1000 lessons is given in %d characters more than one of 12, more than %d", growth, growthBound)
	}
}

// firstLesson is the index of the first entry of the first lesson asked for.
func firstLesson(t *testing.T, entries []journal.Entry) int {
	t.Helper()
	i := slices.IndexFunc(entries, func(e journal.Entry) bool { return e.Type == lesson.TypeAsked })
	if i < 0 {
		t.Fatal("no lesson is asked for")
	}
	return i
}

func journalSize(entries []journal.Entry) int {
	n := 0
	for _, entry := range entries {
		raw, _ := json.Marshal(entry)
		n += len(raw) + 1
	}
	return n
}

// turnLines are the turns of the request, one a line: who, then the text, the call or the result.
func turnLines(req provider.Request) []string {
	var lines []string
	for _, turn := range req.Turns {
		switch {
		case turn.Tool != nil:
			lines = append(lines, "tool "+turn.Tool.ID+" "+turn.Tool.Name+" "+string(turn.Tool.Input))
		case turn.Result != nil:
			lines = append(lines, "result "+turn.Result.ID+" "+turn.Result.Text)
		default:
			lines = append(lines, string(turn.By)+" "+turn.Text)
		}
	}
	return lines
}

func TestTheContextOfALongCourseGivesItsLessonsByTiers(t *testing.T) {
	// Six lessons: the current, the sixth, closed; the fifth, replaced, shortened; four as lines, the
	// third skipped.
	entries := writeLongCourse(t, 6, false)
	kept := slices.Clone(entries)
	for i := range kept {
		kept[i].Data = slices.Clone(kept[i].Data)
	}
	req := longRequest(t, entries)
	if !reflect.DeepEqual(entries, kept) {
		t.Fatal("putting the context together changed the journal's entries")
	}
	if near != 1 || window != 10 {
		t.Fatal("the legend of the lessons given as lines counts ten before the previous one")
	}
	lines := turnLines(req)
	all := strings.Join(lines, "\n")
	has := func(what string) bool { return strings.Contains(all, what) }

	// The opening whole: the draft confirmed, the route built, the tutor's words.
	for _, want := range []string{"Тьютор знакомится", "Тьютор описывает маршрут", `"subject":"Конкурентность в Go"`, "Маршрут к цели", "Запрос ученика"} {
		if !has(want) {
			t.Errorf("the opening has no %q", want)
		}
	}
	// The current lesson whole, though closed: none is open.
	for _, want := range []string{"Теория урока 06", "Задача урока 06", "Файл 06", "Решение 06", "Вывод 06", "Прочитано 06", "Тест тьютора 06", "Тьютор подводит итог 06"} {
		if !has(want) {
			t.Errorf("the current lesson has no %q", want)
		}
	}
	if last := req.Turns[len(req.Turns)-1]; !strings.HasSuffix(last.Text, "No lesson is open.\n\nThe goal confirmed last, t10, has no finish confirmed yet."+kitSaid) {
		t.Errorf("the route's turn is %q", last.Text)
	}
	// The one before it shortened: its raw evidence left out, a mark in its place; the tutor's words,
	// the learner's and the changes of the route whole.
	for _, gone := range []string{"Теория урока 05", "Задача урока 05", "Файл 05", "Решение 05", "Вывод 05", "Прочитано 05"} {
		if has(gone) {
			t.Errorf("the shortened lesson gives %q", gone)
		}
	}
	for _, want := range []string{
		"Тьютор разбирает ошибку 05", "Вопрос ученика 05", "Ответ ученика 05", `"title":"Урок 05"`, `"dir":"lessons/05"`,
		"Run run-05a: go test -race ./... exited with code 1. Its output:\n[gradus: ",
		`"content":"[gradus: `, " bytes are left out of this context; read_file reads a file of the workspace as it is now]",
		// A lesson runs from the call that opened it: the words before it are the lesson before.
		"Тьютор открывает урок 06",
		"lesson t", "Their text [gradus: ", `{"path":"lessons/05/file2.go","size":`,
	} {
		if !has(want) {
			t.Errorf("the shortened lesson has no %q", want)
		}
	}
	// The older four as lines, the legend before the first alone, then the learner's words alone.
	var told []string
	for _, line := range lines {
		if strings.Contains(line, ", in short:\n") {
			told = append(told, line)
		}
	}
	if len(told) != 4 || !strings.Contains(told[0], "Up to 10 lessons before the previous one") || strings.Contains(told[0], "lessons before these are not given") || strings.Contains(told[1], "Up to 10 lessons") {
		t.Fatalf("the older lessons are told as %q", told)
	}
	if !strings.HasSuffix(told[0], `"node":"L1","title":"Урок 01","dir":"lessons/01","files":["lessons/01/file0.go","lessons/01/file1.go","lessons/01/file2.go"],"verdicts":[{"passed":false,"mark":"executed","at":"2026-09-02 10:31 +00:00"},{"passed":true,"mark":"executed","at":"2026-09-02 10:41 +00:00"}],"closed":"right","changes":[{"add":["L3"],"reason":"`+filler("Следующая тема 01", 200)+`"}]}`) {
		t.Errorf("the first lesson is told as %q", told[0])
	}
	for _, name := range []string{"01", "02", "03", "04"} {
		for _, gone := range []string{"Тьютор разбирает ошибку " + name, "Теория урока " + name, "Вывод " + name, "Решение " + name, "Файл " + name, "lessons/" + name + "/tutor_test.go", "Тьютор принимает ответ " + name} {
			if has(gone) {
				t.Errorf("the older lesson %s gives %q", name, gone)
			}
		}
		for _, want := range []string{"Вопрос ученика " + name, "Ответ ученика " + name} {
			if !has(want) {
				t.Errorf("the older lesson %s has no %q", name, want)
			}
		}
	}
	// The lessons asked for in the opening and in the shortened lesson; those asked for in the older
	// ones are not given, nor the skip of one.
	if n := strings.Count(all, lesson.SayAsked()); n != 2 {
		t.Errorf("%d lessons asked for are given, not 2", n)
	}
	for _, gone := range []string{"Тьютор открывает урок 02", "Тьютор открывает урок 05", "Тьютор принимает пропуск 03", "Skipped the lesson"} {
		if has(gone) {
			t.Errorf("an older lesson gives %q", gone)
		}
	}
	// The memory after the opening, before the first line, and settled: the course has none.
	memoryAt := slices.IndexFunc(req.Turns, func(turn provider.Turn) bool { return strings.HasPrefix(turn.Text, "The course's memory") })
	firstLine := slices.IndexFunc(req.Turns, func(turn provider.Turn) bool { return strings.Contains(turn.Text, ", in short:\n") })
	if memoryAt < 0 || memoryAt+1 != firstLine || memoryAt >= req.Settled || !strings.Contains(req.Turns[memoryAt].Text, "held no note") {
		t.Errorf("the memory is the turn %d, the first line %d, %d settled", memoryAt, firstLine, req.Settled)
	}
	checkPairs(t, req)
	checkRoles(t, req)
}

// TestTheContextGivesTenLessonsAsLinesAndNoneBefore: past the ten lessons given as lines before the
// previous one, a lesson is not given, nor the learner's words in it; the legend counts them. A
// lesson's line holds the tutor's summary of it, which the previous lesson's start_lesson leaves out
// and the current lesson's gives whole.
func TestTheContextGivesTenLessonsAsLinesAndNoneBefore(t *testing.T) {
	entries := writeShapedCourse(t, 14, false, func(name string) string { return "lessons/" + name }, shape{summary: 300}).entries
	req := longRequest(t, entries)
	all := strings.Join(turnLines(req), "\n")
	var told []string
	for _, line := range turnLines(req) {
		if strings.Contains(line, ", in short:\n") {
			told = append(told, line)
		}
	}
	if len(told) != 10 || !strings.Contains(told[0], "The 2 lessons before these are not given: search_journal finds them") ||
		!strings.Contains(told[0], `"title":"Урок 03"`) || !strings.Contains(told[9], `"title":"Урок 12"`) {
		t.Fatalf("the lessons given as lines are %q", told)
	}
	for _, gone := range []string{"Вопрос ученика 01", "Ответ ученика 02", `"title":"Урок 01"`, "Изложение урока 01", "Изложение урока 02"} {
		if strings.Contains(all, gone) {
			t.Errorf("a lesson not given gives %q", gone)
		}
	}
	// Each line holds its summary; the previous lesson's start_lesson leaves out its own, of the
	// twelfth, which the twelfth's line holds; the current one's gives that of the previous whole.
	if !strings.HasSuffix(told[0], `,"summary":"`+filler("Изложение урока 03", 300)+`"}`) {
		t.Errorf("the line of the third lesson is %q", told[0])
	}
	if !strings.Contains(all, `"previous":"[gradus: `) || !strings.Contains(all, "the line of the lesson they summarise holds them]") ||
		strings.Count(all, "Изложение урока 12") != 1 || !strings.Contains(all, `"previous":"`+filler("Изложение урока 13", 300)+`"`) {
		t.Error("the summaries of the previous and the current lesson are not given as they should be")
	}
	checkPairs(t, req)
	checkRoles(t, req)
}

// TestACourseBegunBeforeTheMemoryHasItsLayers: a course with no note and no summary, as one begun
// before them, gets the layers all the same: the lines with no summary, and in the place of the memory
// that it holds no note and that the search finds the learner's words not given.
func TestACourseBegunBeforeTheMemoryHasItsLayers(t *testing.T) {
	req := longRequest(t, writeLongCourse(t, 14, false))
	all := strings.Join(turnLines(req), "\n")
	if strings.Contains(all, `"summary"`) || !strings.Contains(all, "The 2 lessons before these are not given") {
		t.Error("the lines of a course begun before the summaries are not as entry 43 gives them")
	}
	memoryAt := slices.IndexFunc(req.Turns, func(turn provider.Turn) bool { return strings.HasPrefix(turn.Text, "The course's memory") })
	if memoryAt < 0 || req.Turns[memoryAt].By != provider.Gradus || req.Turns[memoryAt].Text != (&memory.Memory{}).Say() {
		t.Errorf("the memory of a course begun before it is given as %d", memoryAt)
	}
	// The memory stands after the opening: the turn before it is the opening's last.
	if before := req.Turns[memoryAt-1]; !strings.HasPrefix(before.Text, "Тьютор открывает урок 01") {
		t.Errorf("the memory follows %+v", before)
	}
}

// TestTheMemoryAtTheHeadIsTheOneTheLessonOpenedWith: a note set in the middle of a lesson changes no
// settled turn; it is seen as its call among the lesson's turns, and at the head once the next lesson
// opens.
func TestTheMemoryAtTheHeadIsTheOneTheLessonOpenedWith(t *testing.T) {
	c := writeShapedCourse(t, 8, true, func(name string) string { return "lessons/" + name }, shape{memory: true})
	name := func(name string) string { return name }
	before := longRequest(t, c.entries)
	c.learner(course.TypeMessage, course.Message{Text: "Я больше не пишу на Python"})
	c.tool(memory.Name, map[string]string{"key": "ученик", "text": "Перешёл с Python на Go"}, "The note is set.")
	c.end()
	after := longRequest(t, c.entries)
	if after.Settled != before.Settled || engine.System(after, name) != engine.System(before, name) {
		t.Fatal("a note set in the middle of a lesson changes the settled turns")
	}
	if head := strings.Join(turnLines(provider.Request{Turns: after.Turns[:after.Settled]}), "\n"); !strings.Contains(head, `{"key":"заметка-0"`) || strings.Contains(head, "Перешёл с Python") {
		t.Error("the memory at the head is not the one the lesson opened with")
	}
	if tail := strings.Join(turnLines(provider.Request{Turns: after.Turns[after.Settled:]}), "\n"); !strings.Contains(tail, `tool t`) || !strings.Contains(tail, "Перешёл с Python на Go") {
		t.Error("the note set is not among the current lesson's turns")
	}
	// The next lesson opens: the note is at the head.
	c.learner(lesson.TypeAsked, lesson.Asked{})
	c.tool(lesson.Name, map[string]string{"node": "L9", "title": "Урок 09", "dir": "lessons/09", "theory": "Т", "task": "З"}, "The lesson is open.")
	c.end()
	next := longRequest(t, c.entries)
	if head := strings.Join(turnLines(provider.Request{Turns: next.Turns[:next.Settled]}), "\n"); !strings.Contains(head, `{"key":"ученик","text":"Перешёл с Python на Go"`) {
		t.Error("the note is not at the head once the next lesson opens")
	}
}

// TestADraftConfirmedLaterChangesNoSettledTurn: a draft of the goal made in a lesson given as a line,
// confirmed in the current lesson, is given by its confirmation, and the settled turns stay as they
// were; once another lesson opens, it is given in its place.
func TestADraftConfirmedLaterChangesNoSettledTurn(t *testing.T) {
	c := writeShapedCourse(t, 6, true, func(name string) string { return "lessons/" + name }, shape{draft: 2})
	name := func(name string) string { return name }
	before := longRequest(t, c.entries)
	if strings.Contains(strings.Join(turnLines(before), "\n"), "Новая цель 02") {
		t.Fatal("a draft not confirmed is given in a lesson given as a line")
	}
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: c.drafted})
	c.end()
	after := longRequest(t, c.entries)
	if after.Settled != before.Settled || engine.System(after, name) != engine.System(before, name) {
		t.Fatal("a draft of an older lesson confirmed in the current one changes the settled turns")
	}
	confirming := after.Turns[len(after.Turns)-2]
	if confirming.By != provider.Learner || !strings.HasPrefix(confirming.Text, widget.SayConfirmed(c.drafted, nil)+" The draft, whose call is not given here, was:\n") ||
		!strings.Contains(confirming.Text, `"subject":"Новая цель 02"`) {
		t.Errorf("the confirmation is given as %+v", confirming)
	}
	if strings.Count(strings.Join(turnLines(after), "\n"), "Новая цель 02") != 1 {
		t.Error("the draft is given more than once")
	}
	// Another lesson opens: the draft, confirmed now, is given in its place, and the confirmation is
	// the previous lesson's, its draft given.
	c.learner(lesson.TypeAsked, lesson.Asked{})
	c.tool(lesson.Name, map[string]string{"node": "L7", "title": "Урок 07", "dir": "lessons/07", "theory": "Т", "task": "З"}, "The lesson is open.")
	c.end()
	next := strings.Join(turnLines(longRequest(t, c.entries)), "\n")
	if !strings.Contains(next, `draft_goal {"finish"`) || strings.Contains(next, "The draft, whose call is not given here") {
		t.Error("the draft confirmed is not given in its place once another lesson opens")
	}
}

// TestTheGoalConfirmedInALessonNotGivenFollowsTheOpening: the goal confirmed last before the current
// lesson, in a lesson the context does not give, is given after the opening with its draft, before
// the memory; a draft of the opening confirmed there is given once.
func TestTheGoalConfirmedInALessonNotGivenFollowsTheOpening(t *testing.T) {
	c := writeShapedCourse(t, 14, false, func(name string) string { return "lessons/" + name }, shape{draft: 1, confirm: true})
	req := longRequest(t, c.entries)
	at := func(what string) int {
		return slices.IndexFunc(turnLines(req), func(line string) bool { return strings.Contains(line, what) })
	}
	draft, confirmed, memoryAt, firstLine := at("Новая цель 01"), at(widget.SayConfirmed(c.drafted, nil)), at("The course's memory"), at(", in short:\n")
	if draft < 0 || draft > confirmed || confirmed > memoryAt || memoryAt > firstLine || memoryAt >= req.Settled {
		t.Errorf("the draft is the turn %d, its confirmation %d, the memory %d, the first line %d", draft, confirmed, memoryAt, firstLine)
	}
	if req.Turns[draft+1].Result == nil || strings.Contains(req.Turns[confirmed].Text, "is not given here") || strings.Contains(strings.Join(turnLines(req), "\n"), "Новая цель подтверждена") {
		t.Error("the goal after the opening is not its draft, its result and its confirmation alone")
	}
	checkPairs(t, req)
	checkRoles(t, req)
}

// TestAnOlderLessonNamesItsFolderAndFiles: the line of an older lesson names its folder and the paths
// of its files, so that read_file can read them — those of its last check whose text it held,
// or with none those written in it, each once as a snapshot writes it, a failed write left out — as
// many as fit pathsBudget characters, and counts the rest: past the budget, named by the snapshot
// without their text, or not named by it at all.
func TestAnOlderLessonNamesItsFolderAndFiles(t *testing.T) {
	c := &longCourse{t: t, at: time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)}
	c.learner(course.TypeCreated, course.Created{Request: "Курс по Go"})
	draft := c.draft("Конкурентность в Go")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	c.change("Маршрут", []string{"L1", "L2", "L3", "L4", "L5", "L6"}, nil)
	c.end()
	open := func(k int) int64 {
		c.learner(lesson.TypeAsked, lesson.Asked{})
		return c.tool(lesson.Name, map[string]string{"node": fmt.Sprintf("L%d", k), "title": fmt.Sprintf("Урок %02d", k),
			"dir": fmt.Sprintf("lessons/%02d", k), "theory": "Теория", "task": "Задача"}, "The lesson is open.")
	}
	write := func(path string) {
		c.tool(workspace.WriteName, map[string]string{"path": path, "content": "package x"}, path+" is written.")
	}

	// The first lesson is not handed in: the files written in it, each once, the failed one left out,
	// as many as the budget holds — paths of 90 characters, three of five.
	open(1)
	long := func(i int) string { return fmt.Sprintf("lessons/01/%s%02d.go", strings.Repeat("d", 74), i) }
	for i := range 5 {
		write(long(i))
	}
	write("./" + long(0))
	write("lessons/01/sub/../" + strings.TrimPrefix(long(1), "lessons/01/"))
	failed := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: workspace.WriteName, Input: json.RawMessage(`{"path":"../x.go","content":"x"}`)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: c.call, Tool: failed, Text: "Nothing is written: outside the workspace.", Failed: true})
	c.end()

	// The second is handed in twice: the files of its last snapshot whose text it held, written or
	// not; those it named without their text and those past its limit are counted.
	second := open(2)
	write("lessons/02/b.go")
	c.end()
	c.learner(lesson.TypeChecked, lesson.Checked{Lesson: second, Snapshot: workspace.Snapshot{Files: []workspace.Text{{Path: "lessons/02/a.go", Text: "a"}}}})
	c.end()
	c.learner(lesson.TypeChecked, lesson.Checked{Lesson: second, Snapshot: workspace.Snapshot{
		Files: []workspace.Text{{Path: "lessons/02/c.go", Text: "c"}}, Omitted: []workspace.File{{Path: "lessons/02/link", Size: 9}}, More: 4}})
	c.end()
	for k := 3; k <= 6; k++ {
		open(k)
		c.end()
	}

	req := longRequest(t, c.entries)
	var told []string
	for _, line := range turnLines(req) {
		if strings.Contains(line, ", in short:\n") {
			told = append(told, line)
		}
	}
	if len(told) != 4 {
		t.Fatalf("the older lessons are told as %q", told)
	}
	files, _ := json.Marshal([]string{long(0), long(1), long(2)})
	if want := `"title":"Урок 01","dir":"lessons/01","files":` + string(files) + `,"more":2,"closed":"replaced"}`; !strings.HasSuffix(told[0], want) {
		t.Errorf("the first lesson is told as %q, not ending in %q", told[0], want)
	}
	if want := `"title":"Урок 02","dir":"lessons/02","files":["lessons/02/c.go"],"more":5,"closed":"replaced"}`; !strings.HasSuffix(told[1], want) {
		t.Errorf("the second lesson is told as %q, not ending in %q", told[1], want)
	}
	if legend := "as many as fit in " + strconv.Itoa(pathsBudget) + " characters"; !strings.Contains(told[0], legend) || strings.Contains(told[1], legend) {
		t.Errorf("the legend before the first line alone does not say %q: %q", legend, told)
	}
}

// TestAnOlderLessonKeepsItsPathsInTheBudget: however long its paths, the line names no more of them
// than pathsBudget characters; a path longer than the budget is counted, not named.
func TestAnOlderLessonKeepsItsPathsInTheBudget(t *testing.T) {
	for _, size := range []int{1, 90, pathsBudget, pathsBudget + 1, 400} {
		p := lessonPaths{checked: map[int]checkedFiles{}, written: map[int][]int64{}, paths: map[int64]string{}}
		results := map[int64]provider.Turn{}
		for seq := int64(1); seq <= 20; seq++ {
			path := strings.Repeat("п", max(size-2, 0)) + fmt.Sprintf("%02d", seq)
			raw, _ := json.Marshal(map[string]string{"path": path})
			p.write(0, seq, raw)
			results[seq] = provider.Turn{Result: &provider.ToolResult{}}
		}
		named, more := p.of(0, results)
		total := 0
		for _, path := range named {
			total += utf8.RuneCountInString(path)
		}
		if total > pathsBudget || len(named)+more != 20 {
			t.Errorf("paths of %d characters: %d named in %d characters, %d more", size, len(named), total, more)
		}
		if size > pathsBudget && len(named) != 0 {
			t.Errorf("a path of %d characters is named past the budget", size)
		}
	}
}

// checkPairs: each call of a tool is followed at once by its result, and no result comes elsewhere
// (entry 27).
func checkPairs(t *testing.T, req provider.Request) {
	t.Helper()
	for i, turn := range req.Turns {
		switch {
		case turn.Tool != nil:
			if i+1 == len(req.Turns) || req.Turns[i+1].Result == nil || req.Turns[i+1].Result.ID != turn.Tool.ID {
				t.Errorf("the call %s is not followed by its result", turn.Tool.ID)
			}
		case turn.Result != nil:
			if i == 0 || req.Turns[i-1].Tool == nil || req.Turns[i-1].Tool.ID != turn.Result.ID {
				t.Errorf("the result %s does not follow its call", turn.Result.ID)
			}
		}
	}
}

// checkRoles: an API is given messages whose roles alternate, the user's first.
func checkRoles(t *testing.T, req provider.Request) {
	t.Helper()
	messages := api.Conversation(req.Turns)
	for i, m := range messages {
		if (i%2 == 0) != (m.Role == api.User) {
			t.Fatalf("the message %d is the %s's", i, m.Role)
		}
	}
}

func TestTheContextOfALongCourseKeepsTheOpenLessonWholeAndTheGoalConfirmed(t *testing.T) {
	entries := writeLongCourse(t, 8, true)
	// The goal drafted anew and confirmed in the second lesson, an older one by the eighth.
	c := &longCourse{t: t, entries: entries, at: entries[len(entries)-1].At}
	second := slices.IndexFunc(entries, func(e journal.Entry) bool {
		var call widget.ToolCall
		return e.Type == widget.TypeTool && json.Unmarshal(e.Data, &call) == nil && call.Name == lesson.Name && strings.Contains(string(call.Input), `"Урок 03"`)
	})
	c.entries = slices.Clone(entries[:second])
	c.at = c.entries[len(c.entries)-1].At
	c.learner(course.TypeMessage, course.Message{Text: "Хочу сменить цель"})
	draft := c.draft("Конкурентность в Go, глубже")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	c.say("Цель подтверждена")
	c.end()
	shift := int64(len(c.entries) - second)
	for _, e := range entries[second:] {
		e.Seq += shift
		e.Data = remapSeqs(t, e.Data, shift, entries[second].Seq)
		c.entries = append(c.entries, e)
	}
	req := longRequest(t, c.entries)
	all := strings.Join(turnLines(req), "\n")
	for _, want := range []string{"Конкурентность в Go, глубже", widget.SayConfirmed(draft, nil), "Хочу сменить цель", "Теория урока 08", "Файл 08"} {
		if !strings.Contains(all, want) {
			t.Errorf("the context has no %q", want)
		}
	}
	if strings.Contains(all, "Цель подтверждена") {
		t.Error("the tutor's words of an older lesson are given")
	}
	if last := req.Turns[len(req.Turns)-1]; !strings.Contains(last.Text, `"node":"L8"`) || !strings.Contains(last.Text, `"current":true`) {
		t.Errorf("the route's turn is %q", last.Text)
	}
	checkPairs(t, req)
	checkRoles(t, req)
}

// remapSeqs moves the seqs an entry's data names, from on, by shift.
func remapSeqs(t *testing.T, data json.RawMessage, shift, from int64) json.RawMessage {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cause", "call", "tool", "lesson"} {
		var n int64
		if raw, ok := fields[key]; ok && json.Unmarshal(raw, &n) == nil && n >= from {
			fields[key], _ = json.Marshal(n + shift)
		}
	}
	out, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestTheContextOfAShortCourseIsWhole(t *testing.T) {
	entries := writeLongCourse(t, 1, false)
	all := strings.Join(turnLines(longRequest(t, entries)), "\n")
	if strings.Contains(all, "[gradus: ") || strings.Contains(all, ", in short:") || !strings.Contains(all, "Теория урока 01") {
		t.Error("a course of one lesson is shortened")
	}
	// With two, the first is shortened, and none is a line.
	all = strings.Join(turnLines(longRequest(t, writeLongCourse(t, 2, false))), "\n")
	if !strings.Contains(all, "[gradus: ") || strings.Contains(all, ", in short:") || strings.Contains(all, "Теория урока 01") || !strings.Contains(all, "Теория урока 02") {
		t.Error("a course of two lessons is not shortened as it should be")
	}
}

func TestShortResultKeepsWhatFailed(t *testing.T) {
	refused := &provider.ToolResult{ID: "t1", Text: "No run: go vet\nis not allowed", Failed: true}
	if got := shortResult(workspace.RunName, nil, refused); got != refused {
		t.Errorf("a refusal is %+v", got)
	}
	silent := &provider.ToolResult{ID: "t1", Text: "Run r: go test exited with code 0, with no output."}
	if got := shortResult(workspace.RunName, json.RawMessage(`{"command":["go","test"],"dir":"d"}`), silent); got != silent {
		t.Errorf("a run with no output is %+v", got)
	}
	other := &provider.ToolResult{ID: "t1", Text: "a\nb"}
	if got := shortResult(widget.Text, nil, other); got != other {
		t.Errorf("the result of another tool is %+v", got)
	}
	// The search's result is found again by it.
	if got := shortResult(SearchName, nil, &provider.ToolResult{ID: "t1", Text: "найдено"}); got.Text != leftOutText(14) {
		t.Errorf("the result of the search is %+v", got)
	}
	for input, want := range map[string]string{`"no object"`: `"no object"`, `{"path":"a","content":7}`: `"content":7`} {
		if got := string(shortInput(workspace.WriteName, json.RawMessage(input))); !strings.Contains(got, want) {
			t.Errorf("shortInput(%s) = %s", input, got)
		}
	}
	if got := string(shortInput(widget.Text, json.RawMessage(`{"title":"<-ch"}`))); got != `{"title":"<-ch"}` {
		t.Errorf("the input of another tool is %s", got)
	}
	if got := string(shortInput(workspace.WriteName, json.RawMessage(`{"path":"a<-b","content":"привет"}`))); got != `{"content":"`+leftOut(12)+`","path":"a<-b"}` {
		t.Errorf("shortInput of write_file = %s", got)
	}
}

// TestTheContextCutsTheLessonsInTheOrderOfTheirCalls: two lessons opened in one call, whose results
// the provider gave in the other order, still cut the journal where their calls are.
func TestTheContextCutsTheLessonsInTheOrderOfTheirCalls(t *testing.T) {
	entries := writeLongCourse(t, 5, false)
	c := &longCourse{t: t, entries: entries, at: entries[len(entries)-1].At}
	c.learner(lesson.TypeAsked, lesson.Asked{})
	input := func(node, name string) json.RawMessage {
		raw, _ := json.Marshal(map[string]string{"node": node, "title": "Урок " + name, "dir": "lessons/" + name,
			"theory": "Теория урока " + name, "task": "Задача урока " + name})
		return raw
	}
	first := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: lesson.Name, Input: input("L6", "06")})
	second := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: lesson.Name, Input: input("L7", "07")})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: c.call, Tool: second, Text: "The lesson is open."})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: c.call, Tool: first, Text: "The lesson is open."})
	c.end()
	req := longRequest(t, c.entries)
	all := strings.Join(turnLines(req), "\n")
	// The lessons are 1 to 5, 06 and 07, in the order of their calls: 07 the last and the open one,
	// whole, 06 replaced by it; 06 the one before 07, shortened; 1 to 5 lines.
	if n := strings.Count(all, ", in short:\n"); n != 5 {
		t.Errorf("%d older lessons are told as lines, not 5", n)
	}
	for _, want := range []string{"Теория урока 07", `"title":"Урок 06"`} {
		if !strings.Contains(all, want) {
			t.Errorf("the context has no %q", want)
		}
	}
	for _, gone := range []string{"Теория урока 06", "Теория урока 04", "Тьютор разбирает ошибку 05"} {
		if strings.Contains(all, gone) {
			t.Errorf("the context gives %q", gone)
		}
	}
	checkPairs(t, req)
}

func TestTheTheoryAndTheTaskLeftOutAreNoFiles(t *testing.T) {
	got := string(shortInput(lesson.Name, json.RawMessage(`{"node":"L1","title":"T","dir":"d","theory":"Теория","task":"Задача"}`)))
	want := `{"dir":"d","node":"L1","task":"[gradus: 12 bytes are left out of this context]","theory":"[gradus: 12 bytes are left out of this context]","title":"T"}`
	if got != want {
		t.Errorf("shortInput of start_lesson = %s", got)
	}

	// The steps of the task are left out too, one mark of all of them.
	got = string(shortInput(lesson.Name, json.RawMessage(`{"node":"L1","title":"T","dir":"d","theory":"Т","task":"З","steps":["Шаг","Ещё"]}`)))
	want = `{"dir":"d","node":"L1","steps":"[gradus: 12 bytes are left out of this context]","task":"[gradus: 2 bytes are left out of this context]","theory":"[gradus: 2 bytes are left out of this context]","title":"T"}`
	if got != want {
		t.Errorf("shortInput of start_lesson with steps = %s", got)
	}
}

func TestShortResultKeepsTheRunsHeadWhateverItsCommand(t *testing.T) {
	input := json.RawMessage(`{"command":["go","test","-run","A\nB"],"dir":"lessons/01"}`)
	run := &provider.ToolResult{ID: "t1", Text: "Run run-1: go test -run A\nB exited with code 1. Its output:\nFAIL A"}
	if got := shortResult(workspace.RunName, input, run).Text; got != "Run run-1: go test -run A\nB exited with code 1. Its output:\n"+leftOut(6) {
		t.Errorf("a run whose command holds a line break is %q", got)
	}
	cut := &provider.ToolResult{ID: "t1", Text: "Run run-1: go test was killed at its limit of 1m0s. The last 65536 bytes of its output:\nok"}
	if got := shortResult(workspace.RunName, json.RawMessage(`{"command":["go","test"],"dir":"d"}`), cut).Text; got != "Run run-1: go test was killed at its limit of 1m0s. The last 65536 bytes of its output:\n"+leftOut(2) {
		t.Errorf("a run killed is %q", got)
	}
	// A result gradus cannot read so is given whole.
	other := &provider.ToolResult{ID: "t1", Text: "Run run-1: go vet\nsomething"}
	if got := shortResult(workspace.RunName, input, other); got != other {
		t.Errorf("a result of another shape is %+v", got)
	}
}

func TestThePageOfALessonIsLeftOutOfEveryCall(t *testing.T) {
	entries := writeLongCourse(t, 1, true)
	c := &longCourse{t: t, entries: entries, at: entries[len(entries)-1].At}
	c.learner(course.TypeMessage, course.Message{Text: "Покажите, как горутины теряют инкремент"})
	html := "<!doctype html><p>" + filler("Страница", 3000) + "</p>"
	c.tool(pages.Name, map[string]string{"title": "Две горутины и счётчик", "html": html}, `The page is shown in the lesson in the folder "lessons/01": …`)
	c.end()
	req := longRequest(t, c.entries)
	var input string
	for _, turn := range req.Turns {
		if turn.Tool != nil && turn.Tool.Name == pages.Name {
			input = string(turn.Tool.Input)
		}
	}
	want := `{"html":"` + leftOutText(len(html)) + `","title":"Две горутины и счётчик"}`
	if input != want {
		t.Errorf("show_page in the open lesson is given as %s, want %s", input, want)
	}
	if all := strings.Join(turnLines(req), "\n"); strings.Contains(all, "Страница —") || !strings.Contains(all, "Теория урока 01") {
		t.Error("the page is given whole, or the lesson is not")
	}
	checkPairs(t, req)
}

func TestAnOlderVerdictOnATaskNamesIt(t *testing.T) {
	at := time.Date(2026, 9, 2, 10, 31, 0, 0, time.UTC)
	on := lesson.Given{Verdict: route.Verdict{Passed: true, Mark: route.Judged, At: at}, Task: 2}
	if got := string(toldOn(on)); got != `{"passed":true,"mark":"judged","at":"2026-09-02 10:31 +00:00","task":2}` {
		t.Errorf("a verdict on a task is told as %s", got)
	}
	// One on the lesson whole is told as the route tells it.
	on.Task = 0
	if got, want := string(toldOn(on)), string(on.Told()); got != want {
		t.Errorf("a verdict on the lesson whole is told as %s, want %s", got, want)
	}
}

// TestAnEntryOfALessonNotGivenIsReadAllTheSame: an entry gradus cannot read fails the call, in a
// lesson the context does not give too.
func TestAnEntryOfALessonNotGivenIsReadAllTheSame(t *testing.T) {
	entries := writeLongCourse(t, 14, false)
	i := slices.IndexFunc(entries, func(e journal.Entry) bool { return e.Type == lesson.TypeChecked })
	entries[i].Type = "lesson.unknown"
	if _, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), entries, teacher.Prompt, time.Now()); err == nil || !strings.Contains(err.Error(), "which gradus does not know") {
		t.Errorf("an entry of an unknown type in the first lesson gives %v", err)
	}
}

// TestANoteSetWithTheLessonsOpeningIsInItsMemory: a note set in the call that opens a lesson, before
// start_lesson, is in that lesson's memory, though its result comes after start_lesson's call.
func TestANoteSetWithTheLessonsOpeningIsInItsMemory(t *testing.T) {
	c := writeShapedCourse(t, 3, false, func(name string) string { return "lessons/" + name }, shape{})
	c.learner(lesson.TypeAsked, lesson.Asked{})
	note := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: memory.Name, Input: json.RawMessage(`{"key":"ученик","text":"Любит тесты"}`)})
	opened := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: c.call, Name: lesson.Name, Input: json.RawMessage(`{"node":"L4","title":"Урок 04","dir":"lessons/04","theory":"Т","task":"З"}`)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: c.call, Tool: note, Text: "The note is set."})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: c.call, Tool: opened, Text: "The lesson is open."})
	c.end()
	req := longRequest(t, c.entries)
	if head := strings.Join(turnLines(provider.Request{Turns: req.Turns[:req.Settled]}), "\n"); !strings.Contains(head, `{"key":"ученик","text":"Любит тесты"`) {
		t.Error("a note set with the lesson's opening is not in its memory")
	}
}
