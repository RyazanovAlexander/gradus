package pages

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// course is a journal written as gradus writes it: each call of a tool and its result, the result of
// a lesson's tools that of the tool run on the journal as it stands.
type course struct {
	t       *testing.T
	dir     string
	entries []journal.Entry
}

func newCourse(t *testing.T) *course {
	t.Helper()
	c := &course{t: t, dir: t.TempDir()}
	c.add(journal.Learner, "course.created", map[string]string{"request": "Go"})
	c.call(route.Name, `{"reason":"r","add":[{"node":"sync","title":"sync"},{"node":"memory","title":"M"}]}`)
	return c
}

func (c *course) add(by journal.Author, typ string, data any) int64 {
	c.t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		c.t.Fatal(err)
	}
	seq := int64(len(c.entries) + 1)
	c.entries = append(c.entries, journal.Entry{Seq: seq, At: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC), By: by, Type: typ, Data: raw})
	return seq
}

// lessons are the lessons of the journal as it stands.
func (c *course) lessons() *lesson.Lessons {
	c.t.Helper()
	g, err := route.Read(c.entries)
	if err != nil {
		c.t.Fatal(err)
	}
	l, err := lesson.Read(c.entries, g)
	if err != nil {
		c.t.Fatal(err)
	}
	return l
}

// call writes a call of the tool named name with the input and its result: start_lesson's and
// show_page's those of the tools, any other's a text of its own. It gives the seq of the call.
func (c *course) call(name, input string) (int64, string, bool) {
	c.t.Helper()
	text, failed := "…", false
	switch name {
	case lesson.Name:
		text, failed = c.lessons().Tool(c.dir).Run(context.Background(), json.RawMessage(input))
	case Name:
		text, failed = Tool(c.lessons()).Run(context.Background(), json.RawMessage(input))
	}
	seq := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: seq, Text: text, Failed: failed})
	return seq, text, failed
}

// open opens a lesson on the node in the folder dir, and gives the seq of its call.
func (c *course) open(node, dir string) int64 {
	c.t.Helper()
	raw, _ := json.Marshal(map[string]string{"node": node, "title": "T", "dir": dir, "theory": "Теория", "task": "Задача"})
	seq, text, failed := c.call(lesson.Name, string(raw))
	if failed {
		c.t.Fatalf("the lesson in %s is refused: %s", dir, text)
	}
	return seq
}

// page is the input of show_page.
func page(title, html string) string {
	raw, _ := json.Marshal(map[string]string{"title": title, "html": html})
	return string(raw)
}

func TestTheSchemaIsReadAndGiven(t *testing.T) {
	if !json.Valid(compactSchema) || pageSchema == nil {
		t.Fatal("the schema is not read")
	}
	tool := Tool(newCourse(t).lessons())
	if tool.Name != Name || tool.Description == "" || string(tool.Schema) != string(compactSchema) {
		t.Errorf("the tool is %+v", tool)
	}
}

func TestAPageIsShownInTheOpenLesson(t *testing.T) {
	c := newCourse(t)
	c.open("memory", "01-race")
	_, text, failed := c.call(Name, page("Две горутины и счётчик", "<!doctype html><p>шаг</p>"))
	if failed || !strings.Contains(text, "«Две горутины и счётчик»") {
		t.Fatalf("show_page = %q, %v", text, failed)
	}
	if dir, ok := Folder(text); !ok || dir != "01-race" {
		t.Errorf("the result names the folder %q, %v", dir, ok)
	}
}

func TestAPageIsRefused(t *testing.T) {
	c := newCourse(t)
	if _, text, failed := c.call(Name, page("T", "<p>x</p>")); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("a page with no lesson = %q, %v", text, failed)
	}
	c.open("memory", "01-race")
	for _, c2 := range []struct {
		input string
		why   string
	}{
		{`{"html":"<p>x</p>"}`, `has no "title"`},
		{page("T", " "), "html"},
		{page(strings.Repeat("я", 121), "<p>x</p>"), "title"},
		{page("T", strings.Repeat("я", MaxHTML/2+1)), "more than 65536"},
		{page("T", strings.Repeat("x", MaxHTML+1)), "html"},
	} {
		if _, text, failed := c.call(Name, c2.input); !failed || !strings.HasPrefix(text, "No page is shown: ") || !strings.Contains(text, c2.why) {
			t.Errorf("show_page %.60s… = %q, %v; want it refused with %q", c2.input, text, failed, c2.why)
		}
	}
	// A page of exactly the bound is shown.
	if _, text, failed := c.call(Name, page("T", strings.Repeat("я", MaxHTML/2))); failed {
		t.Errorf("a page of %d bytes = %q", MaxHTML, text)
	}
	// Once the lesson is skipped, none.
	closed := newCourse(t)
	skipped := closed.open("memory", "01-race")
	closed.add(journal.Learner, lesson.TypeSkipped, lesson.Skipped{Lesson: skipped})
	if _, text, failed := closed.call(Name, page("T", "<p>x</p>")); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("a page of a lesson skipped = %q, %v", text, failed)
	}
}

func TestTheFolderOfAResult(t *testing.T) {
	for _, c := range []struct {
		text string
		dir  string
		ok   bool
	}{
		{shownIn + `"a/b": the learner opens…`, "a/b", true},
		{"No page is shown: no lesson is open.", "", false},
		{shownIn + "a/b", "", false},
	} {
		if dir, ok := Folder(c.text); dir != c.dir || ok != c.ok {
			t.Errorf("Folder(%q) = %q, %v; want %q, %v", c.text, dir, ok, c.dir, c.ok)
		}
	}
}

func TestThePagesOfTheLessons(t *testing.T) {
	c := newCourse(t)
	first := c.open("sync", "01-sync")
	one, _, _ := c.call(Name, page("Мьютекс", "<p>1</p>"))
	two, _, _ := c.call(Name, page("Ожидание", "<p>2</p>"))
	// Refused: none.
	c.call(Name, page("Мьютекс", strings.Repeat("x", MaxHTML+1)))
	// The same title again takes the first one's place, in its order.
	again, _, _ := c.call(Name, page("Мьютекс", "<p>1 снова</p>"))
	second := c.open("memory", "02-race")
	three, _, _ := c.call(Name, page("Мьютекс", "<p>3</p>"))
	// A result that names a folder of no lesson, as no gradus writes it, and one that names none.
	other := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(page("Чужая", "<p>4</p>"))})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: other, Text: shownIn + `"03-none": …`})
	none := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(page("Без папки", "<p>5</p>"))})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: none, Text: "shown"})
	// A call whose input this gradus does not read, as a widget's that no longer meets its schema.
	odd := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(`{"title":"T"}`)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: odd, Text: shownIn + `"02-race": …`})

	got, err := Read(c.entries, c.lessons())
	want := []Page{
		{Seq: again, Lesson: first, Title: "Мьютекс"},
		{Seq: two, Lesson: first, Title: "Ожидание"},
		{Seq: three, Lesson: second, Title: "Мьютекс"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Read = %+v, %v; want %+v", got, err, want)
	}
	for seq, want := range map[int64]string{one: "<p>1</p>", again: "<p>1 снова</p>", three: "<p>3</p>"} {
		if _, html, err := HTML(c.entries, seq); err != nil || html != want {
			t.Errorf("HTML(%d) = %q, %v; want %q", seq, html, err, want)
		}
	}
	if title, _, err := HTML(c.entries, two); err != nil || title != "Ожидание" {
		t.Errorf("the title of the page %d is %q, %v", two, title, err)
	}
	// No page: a seq of no call, of another tool's call, of a call refused or not read.
	refused := two + 2
	for _, seq := range []int64{0, 999, first, refused, odd} {
		if _, _, err := HTML(c.entries, seq); !errors.Is(err, ErrNoPage) {
			t.Errorf("HTML(%d) = %v, want ErrNoPage", seq, err)
		}
	}
	// A page whose result is not written yet is none either.
	pending := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(page("Ещё", "<p>6</p>"))})
	if _, _, err := HTML(c.entries, pending); !errors.Is(err, ErrNoPage) {
		t.Errorf("HTML of a call with no result = %v", err)
	}
}

func TestThePagesAreInTheOrderOfTheirCallsWhateverTheOrderOfTheirResults(t *testing.T) {
	c := newCourse(t)
	opened := c.open("sync", "01-sync")
	// One call of the model calls show_page twice; the second's result is written first.
	text := shownIn + `"01-sync": …`
	first := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(page("А", "<p>а</p>"))})
	second := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(page("Б", "<p>б</p>"))})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: second, Text: text})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: first, Text: text})
	got, err := Read(c.entries, c.lessons())
	want := []Page{{Seq: first, Lesson: opened, Title: "А"}, {Seq: second, Lesson: opened, Title: "Б"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Read = %+v, %v; want %+v", got, err, want)
	}
}

func TestAnEntryThatCannotBeReadFailsTheReading(t *testing.T) {
	for _, typ := range []string{widget.TypeTool, widget.TypeResult} {
		c := newCourse(t)
		lessons := c.lessons()
		c.entries = append(c.entries, journal.Entry{Seq: 99, Type: typ, Data: json.RawMessage(`[]`)})
		if _, err := Read(c.entries, lessons); err == nil || !strings.Contains(err.Error(), "entry 99") {
			t.Errorf("Read with a bad %s = %v", typ, err)
		}
		if _, _, err := HTML(c.entries, 1); err == nil || errors.Is(err, ErrNoPage) {
			t.Errorf("HTML with a bad %s = %v", typ, err)
		}
	}
}

func TestTheDocumentHasTheGuardAtItsHead(t *testing.T) {
	for _, c := range []struct {
		html, want string
	}{
		{"<!doctype html><p>x</p>", "<!doctype html>" + guard + "<p>x</p>"},
		{"\n  <!DOCTYPE HTML>\n<html>", "\n  <!DOCTYPE HTML>" + guard + "\n<html>"},
		{"<html><body>x", guard + "<html><body>x"},
		{"<p>a <!doctype html> later</p>", guard + "<p>a <!doctype html> later</p>"},
		// A mark of the order of bytes, or a comment, before the doctype: the doctype stays first.
		{"\uFEFF<!doctype html><p>x</p>", "\uFEFF<!doctype html>" + guard + "<p>x</p>"},
		{"<!-- шаги -->\n<!DOCTYPE html><p>x</p>", "<!-- шаги -->\n<!DOCTYPE html>" + guard + "<p>x</p>"},
		{"<!-- <!doctype html> --><p>x</p>", guard + "<!-- <!doctype html> --><p>x</p>"},
	} {
		if got := Document(c.html); got != c.want {
			t.Errorf("Document(%q) = %q, want %q", c.html, got, c.want)
		}
	}
	if !strings.Contains(guard, `"RTCPeerConnection"`) || !strings.Contains(guard, `"RTCDataChannel"`) {
		t.Errorf("the guard takes out no WebRTC: %s", guard)
	}
}
