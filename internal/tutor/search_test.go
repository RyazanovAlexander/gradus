package tutor

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// search runs search_journal of a call on the journal's entries with the input.
func search(t *testing.T, entries []journal.Entry, input string) (string, bool) {
	t.Helper()
	tools := longRequest(t, entries).Tools
	i := slices.IndexFunc(tools, func(tool provider.Tool) bool { return tool.Name == SearchName })
	if i < 0 {
		t.Fatal("the call has no search of the journal")
	}
	return tools[i].Run(context.Background(), json.RawMessage(input))
}

// lessonID is the id of the lesson titled title, as its line names it.
func lessonID(t *testing.T, entries []journal.Entry, title string) string {
	t.Helper()
	widgets, err := widget.Read(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if call, ok := widgets.Call(entry.Seq); ok && call.Name == lesson.Name && strings.Contains(string(call.Input), `"title":"`+title+`"`) {
			return widget.ID(entry.Seq)
		}
	}
	t.Fatalf("no lesson is titled %q", title)
	return ""
}

func TestTheSearchTakesOneWayToSearch(t *testing.T) {
	entries := writeLongCourse(t, 2, false)
	for input, says := range map[string]string{
		`{}`:                       "one of text, node and lesson, not 0",
		`{"text":"a","node":"L1"}`: "not 2",
		`{"text":"a","page":2}`:    "page names a page of a lesson",
		`{"lesson":"t1","page":0}`: "page is less than 1",
		`{"text":" "}`:             "text is blank",
		`{"lesson":"t1"}`:          `no lesson was opened by the call "t1"`,
		`{"lesson":"1"}`:           `no lesson was opened by the call "1"`,
		`{"lesson":"tx"}`:          `no lesson was opened by the call "tx"`,
		`{"lesson":"` + lessonID(t, entries, "Урок 01") + `","page":9}`: "has 1 pages, not 9",
	} {
		if text, failed := search(t, entries, input); !failed || !strings.Contains(text, says) {
			t.Errorf("%s gives %q, %v, want %q", input, text, failed, says)
		}
	}
}

func TestTheSearchByATextFindsTheWordsTheContextNoLongerGives(t *testing.T) {
	entries := writeLongCourse(t, 14, false)
	// The learner's words of a lesson not given, its case ignored.
	text, failed := search(t, entries, `{"text":"ВОПРОС УЧЕНИКА 01"}`)
	if failed || !strings.HasPrefix(text, `1 entries of the journal hold "ВОПРОС УЧЕНИКА 01"; 1 of them follow`) ||
		!strings.Contains(text, `{"lesson":"`+lessonID(t, entries, "Урок 01")+`","entry":`) || !strings.Contains(text, `"by":"learner","text":"Вопрос ученика 01 — горутина`) ||
		!strings.Contains(text, "…\"}") {
		t.Errorf("the learner's words of the first lesson are found as %q", text)
	}
	// The inputs of the calls of tools, the theory among them; not the content of write_file, nor the
	// snapshot of a check or the output of a run.
	if text, _ := search(t, entries, `{"text":"Теория урока 02"}`); !strings.Contains(text, `"by":"tutor","tool":"start_lesson"`) {
		t.Errorf("the theory is found as %q", text)
	}
	for _, query := range []string{"Файл 01", "Решение 01", "Вывод 01", "Прочитано 01"} {
		if text, _ := search(t, entries, `{"text":"`+query+`"}`); !strings.HasPrefix(text, "No entry of the journal holds") {
			t.Errorf("%q is found as %q", query, text)
		}
	}
	// The learner's answers, in the words of their widget.
	if text, _ := search(t, entries, `{"text":"Ответ ученика 01"}`); !strings.Contains(text, `"by":"learner","text":"Answer to the widget t`) {
		t.Errorf("the answer is found as %q", text)
	}
	// The opening has no lesson.
	if text, _ := search(t, entries, `{"text":"Запрос ученика"}`); !strings.Contains(text, `{"entry":1,`) {
		t.Errorf("the request is found as %q", text)
	}
	// Many matches: the newest first, as many as fit, and how many more.
	text, _ = search(t, entries, `{"text":"горутина ждёт канал"}`)
	lines := strings.Split(text, "\n")
	var seqs []int64
	size := 0
	for _, line := range lines[1 : len(lines)-1] {
		var match struct {
			Entry int64 `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &match); err != nil {
			t.Fatalf("a match is %q: %v", line, err)
		}
		seqs = append(seqs, match.Entry)
		size += utf8.RuneCountInString(line) + 1
	}
	if len(seqs) == 0 || len(seqs) > searchMatches || size > searchBudget || !slices.IsSortedFunc(seqs, func(a, b int64) int { return int(b - a) }) ||
		!strings.HasSuffix(text, "entries more hold it and are not given here.") {
		t.Errorf("many matches give the entries %v in %d characters: %q", seqs, size, lines[len(lines)-1])
	}
}

func TestTheSearchFindsNotItsOwnCalls(t *testing.T) {
	c := &longCourse{t: t, entries: writeLongCourse(t, 2, true)}
	c.at = c.entries[len(c.entries)-1].At
	c.learner(course.TypeMessage, course.Message{Text: "Что было?"})
	c.tool(SearchName, map[string]string{"text": "небывалое слово"}, "No entry of the journal holds it.")
	c.end()
	if text, _ := search(t, c.entries, `{"text":"небывалое"}`); !strings.HasPrefix(text, "No entry of the journal holds") {
		t.Errorf("the search finds its own call: %q", text)
	}
}

func TestTheSearchByANodeGivesItsLessonsAsLines(t *testing.T) {
	c := writeShapedCourse(t, 14, false, func(name string) string { return "lessons/" + name }, shape{summary: 100})
	text, failed := search(t, c.entries, `{"node":"L1"}`)
	if failed || !strings.HasPrefix(text, `1 lessons were opened on the node "L1"; 1 of them follow`) ||
		!strings.Contains(text, "Lesson "+lessonID(t, c.entries, "Урок 01")+", in short:\n") || !strings.Contains(text, `"summary":"`+filler("Изложение урока 01", 100)+`"}`) {
		t.Errorf("the node L1 gives %q", text)
	}
	if text, failed := search(t, c.entries, `{"node":"нет"}`); failed || text != `No lesson was opened on the node "нет".` {
		t.Errorf("a node of no lesson gives %q, %v", text, failed)
	}
}

func TestTheSearchGivesALessonAsTheShortenedOne(t *testing.T) {
	entries := writeLongCourse(t, 14, false)
	id := lessonID(t, entries, "Урок 01")
	text, failed := search(t, entries, `{"lesson":"`+id+`"}`)
	if failed || !strings.HasPrefix(text, "The lesson "+id+`, on the node "L1", "Урок 01": page 1 of 1`) {
		t.Fatalf("the first lesson gives %q, %v", text, failed)
	}
	for _, want := range []string{"Тьютор разбирает ошибку 01", "Вопрос ученика 01", `"theory":"[gradus: `, `Run run-01a: go test -race ./... exited with code 1. Its output:\n[gradus: `, "Тьютор открывает урок 02"} {
		if !strings.Contains(text, want) {
			t.Errorf("the lesson has no %q", want)
		}
	}
	for _, gone := range []string{"Теория урока 01", "Вывод 01", "Файл 01", "Решение 01", "Прочитано 01", "Тьютор разбирает ошибку 02"} {
		if strings.Contains(text, gone) {
			t.Errorf("the lesson gives %q", gone)
		}
	}
	for _, line := range strings.Split(text, "\n")[1:] {
		if !json.Valid([]byte(line)) {
			t.Errorf("a turn is %q", line)
		}
	}
}

func TestALessonIsGivenInPages(t *testing.T) {
	long := strings.Repeat("я", 300)
	lines := []string{"a", "bb", long, "c"}
	paged := pagesOf(lines, 100)
	var got []string
	for _, page := range paged {
		got = append(got, fmt.Sprint(len(page)))
		for _, line := range page {
			if utf8.RuneCountInString(line) > 100 {
				t.Errorf("a line of a page has %d characters", utf8.RuneCountInString(line))
			}
		}
	}
	if strings.Join(got, ",") != "2,1,1" || !strings.HasSuffix(paged[1][0], "page]") {
		t.Errorf("the pages are %q", paged)
	}
}

// TestAPageIsAWholeNumberHoweverWritten: a page the schema takes, 1.0 among them, is read.
func TestAPageIsAWholeNumberHoweverWritten(t *testing.T) {
	entries := writeLongCourse(t, 2, false)
	if text, failed := search(t, entries, `{"lesson":"`+lessonID(t, entries, "Урок 01")+`","page":1.0}`); failed || !strings.Contains(text, "page 1 of 1") {
		t.Errorf("the page 1.0 gives %q, %v", text, failed)
	}
}
