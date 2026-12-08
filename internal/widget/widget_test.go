package widget

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
)

// The inputs the tests call the tools with, as a model would.
const (
	scaleIn   = `{"title":"Насколько уверенно вы владеете темами","steps":["не знаком","слышал","пользуюсь"],"topics":["Каналы и select","context и отмена"]}`
	choiceIn  = `{"title":"Где пишете на Go","options":["Сервисы","CLI","Библиотеки"]}`
	multiIn   = `{"title":"Что уже пробовали","options":["race","pprof","trace"],"multiple":true}`
	textIn    = `{"title":"Когда собеседование?"}`
	repliesIn = `{"replies":["Хватит вопросов, давайте задачу"]}`
	goalIn    = `{"subject":"Конкурентность в Go","why":"Собеседование на Staff","term":"Не указаны","finish":["Нахожу гонку в чужом коде"]}`
)

func TestToolsAreGivenWithTheirSchemas(t *testing.T) {
	got := Tools()
	names := []string{Scale, Choice, Text, Replies, Goal}
	if len(got) != len(names) {
		t.Fatalf("Tools() = %d tools, want %d", len(got), len(names))
	}
	for i, tool := range got {
		if tool.Name != names[i] {
			t.Errorf("tool %d is %q, want %q", i, tool.Name, names[i])
		}
		if tool.Description == "" || tool.Run == nil {
			t.Errorf("%s has no description or no result", tool.Name)
		}
		var s map[string]any
		if err := json.Unmarshal(tool.Schema, &s); err != nil {
			t.Fatalf("the schema of %s is not JSON: %v", tool.Name, err)
		}
		if s["type"] != "object" || s["additionalProperties"] != false {
			t.Errorf("the schema of %s is not a closed object: %s", tool.Name, tool.Schema)
		}
	}
}

func TestRunShowsAWidgetWhoseInputMeetsItsSchema(t *testing.T) {
	inputs := map[string]string{Scale: scaleIn, Choice: multiIn, Text: textIn, Replies: repliesIn, Goal: goalIn}
	for _, tool := range Tools() {
		text, failed := tool.Run(json.RawMessage(inputs[tool.Name]))
		if failed || !strings.Contains(text, "shown") {
			t.Errorf("%s: Run = %q, %v, want it shown", tool.Name, text, failed)
		}
	}
}

func TestRunRefusesAnInputThatDoesNotMeetItsSchema(t *testing.T) {
	cases := []struct {
		tool, input, says string
	}{
		{Scale, `{"title":"T","steps":["a"],"topics":["x"]}`, "steps has 1 items, fewer than 2"},
		{Scale, `{"title":"T","steps":["a","b","c","d","e","f","g","h"],"topics":["x"]}`, "more than 7"},
		{Scale, `{"title":"T","steps":["a","a"],"topics":["x"]}`, "steps[1] repeats"},
		{Scale, `{"title":"T","steps":["a","b"]}`, `has no "topics"`},
		{Scale, `{"title":"T","steps":["a","b"],"topics":["x"],"colour":"red"}`, `"colour", which the tool does not take`},
		{Scale, `{"title":"  ","steps":["a","b"],"topics":["x"]}`, "title is blank"},
		// Blank to ECMAScript, which the model reads the schema by, though not to Go's \S.
		{Text, `{"title":"\u00a0\u3000\ufeff"}`, "title is blank"},
		{Scale, `{"title":"T","steps":["a",2],"topics":["x"]}`, "steps[1] is not a string"},
		{Scale, `{"title":"T","steps":"a, b","topics":["x"]}`, "steps is not an array"},
		{Scale, `[1]`, "the input is not an object"},
		{Scale, `{"title":"T"`, "the input is not JSON"},
		{Scale, `{"title":"T"} {}`, "more follows"},
		{Choice, `{"title":"T","options":["a","b"],"multiple":"yes"}`, "multiple is not true or false"},
		{Text, `{"title":"` + strings.Repeat("ж", 201) + `"}`, "longer than 200 characters"},
		{Replies, `{"replies":[]}`, "fewer than 1"},
		{Goal, `{"subject":"S","why":"W","term":"T","finish":[]}`, "finish has 0 items"},
	}
	run := map[string]func(json.RawMessage) (string, bool){}
	for _, tool := range Tools() {
		run[tool.Name] = tool.Run
	}
	for _, c := range cases {
		text, failed := run[c.tool](json.RawMessage(c.input))
		if !failed || !strings.HasPrefix(text, "Nothing is shown: ") || !strings.Contains(text, c.says) {
			t.Errorf("%s %s: Run = %q, %v, want it refused with %q", c.tool, c.input, text, failed, c.says)
		}
	}
	if err := CheckInput("ask_colour", json.RawMessage(`{}`)); err == nil {
		t.Error("CheckInput takes a tool that is not one")
	}
}

func TestParseSchemaRefusesWhatItDoesNotCheck(t *testing.T) {
	cases := map[string]string{
		`{"type":"object","additionalProperties":false,"minProperties":1}`: "unknown field",
		`{"type":"object"}`:                                               "allows no property",
		`{"type":"object","additionalProperties":true}`:                   "allows no property",
		`{"type":"object","additionalProperties":false,"required":["a"]}`: `"a" is required`,
		`{"type":"array"}`:                                                "describes its items",
		`{"type":"array","items":{"type":"boolean"},"uniqueItems":true}`:  "only items that are strings",
		`{"type":"string","pattern":"^a"}`:                                "is not checked",
		`{"type":"integer"}`:                                              `the type "integer"`,
		`{"type":"object","additionalProperties":false,"properties":{"n":{"type":"number"}}}`:     `n: the type "number"`,
		`{"type":"array","items":{"type":"object","additionalProperties":false,"properties":{}}}`: "",
	}
	for raw, says := range cases {
		_, err := parseSchema([]byte(raw))
		switch {
		case says == "" && err != nil:
			t.Errorf("parseSchema(%s) = %v, want it read", raw, err)
		case says != "" && (err == nil || !strings.Contains(err.Error(), says)):
			t.Errorf("parseSchema(%s) = %v, want %q", raw, err, says)
		}
	}
}

func TestCheckAnswerKeepsAnAnswerThatFits(t *testing.T) {
	cases := []struct {
		tool, input, answer, kept, said string
	}{
		{Scale, scaleIn, `{"steps":[1,2]}`, `{"steps":[1,2]}`,
			"Answer to the widget t7, ask_scale «Насколько уверенно вы владеете темами»:\nКаналы и select: слышал\ncontext и отмена: пользуюсь"},
		{Choice, choiceIn, `{"chosen":[1]}`, `{"chosen":[1]}`, "Answer to the widget t7, ask_choice «Где пишете на Go»:\nCLI"},
		{Choice, multiIn, `{"chosen":[2,0]}`, `{"chosen":[2,0]}`, "Answer to the widget t7, ask_choice «Что уже пробовали»:\ntrace\nrace"},
		{Text, textIn, `{"text":"  через месяц \n"}`, `{"text":"через месяц"}`, "Answer to the widget t7, ask_text «Когда собеседование?»:\nчерез месяц"},
	}
	for _, c := range cases {
		kept, err := CheckAnswer(c.tool, json.RawMessage(c.input), json.RawMessage(c.answer))
		if err != nil || string(kept) != c.kept {
			t.Errorf("CheckAnswer(%s, %s) = %s, %v, want %s", c.tool, c.answer, kept, err, c.kept)
		}
		if said := Say(7, c.tool, json.RawMessage(c.input), kept); said != c.said {
			t.Errorf("Say(%s, %s) = %q, want %q", c.tool, kept, said, c.said)
		}
	}
}

func TestCheckAnswerRefusesAnAnswerThatDoesNotFit(t *testing.T) {
	cases := []struct {
		tool, input, answer, says string
	}{
		{Scale, scaleIn, `{"steps":[1]}`, "1 steps for 2 topics"},
		{Scale, scaleIn, `{"steps":[1,3]}`, "the step of the topic 1 is 3"},
		{Scale, scaleIn, `{"steps":[-1,0]}`, "the step of the topic 0 is -1"},
		{Scale, scaleIn, `{}`, `no "steps"`},
		{Scale, scaleIn, `{"steps":[0,0],"note":"x"}`, "unknown field"},
		{Scale, scaleIn, `{"steps":[0,0]} 1`, "more follows"},
		{Choice, choiceIn, `{"chosen":[0,1]}`, "2 options are chosen of a choice of one"},
		{Choice, choiceIn, `{"chosen":[]}`, "no option is chosen"},
		{Choice, choiceIn, `{"chosen":[3]}`, "the option 3 is not one of the 3"},
		{Choice, multiIn, `{"chosen":[1,1]}`, "the option 1 is chosen twice"},
		{Choice, multiIn, `{"steps":[1]}`, "unknown field"},
		{Choice, multiIn, `null`, `no "chosen"`},
		{Text, textIn, `{"text":" "}`, "the text is empty"},
		{Text, textIn, `{"text":"` + strings.Repeat("a", MaxText+1) + `"}`, "longer than"},
		{Text, textIn, `{"answer":"a"}`, "unknown field"},
		{Text, textIn, `{}`, `no "text"`},
		{Replies, repliesIn, `{}`, "answered by no widget"},
		{Goal, goalIn, `{}`, "answered by no widget"},
	}
	for _, c := range cases {
		_, err := CheckAnswer(c.tool, json.RawMessage(c.input), json.RawMessage(c.answer))
		if !errors.Is(err, ErrBadAnswer) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("CheckAnswer(%s, %s) = %v, want ErrBadAnswer with %q", c.tool, c.answer, err, c.says)
		}
		want := "Answer to the widget t1, " + c.tool + ":\n" + c.answer
		if said := Say(1, c.tool, json.RawMessage(c.input), json.RawMessage(c.answer)); said != want {
			t.Errorf("Say of an answer that does not fit = %q, want it as it is kept", said)
		}
	}
	if _, err := CheckAnswer(Scale, json.RawMessage(`{"title":"T"}`), json.RawMessage(`{"steps":[]}`)); !errors.Is(err, ErrNoWidget) ||
		!strings.Contains(err.Error(), "the widget's input") {
		t.Errorf("CheckAnswer of a widget whose input is refused = %v", err)
	}
}

func TestSayConfirmedNamesTheDraft(t *testing.T) {
	if got := SayConfirmed(15); got != "Confirmed the draft of the goal t15." {
		t.Errorf("SayConfirmed(15) = %q", got)
	}
}

// entries is a journal of a course for the tests of Read: each entry made of its type and data,
// numbered from 1.
func entries(t *testing.T, typed ...any) []journal.Entry {
	t.Helper()
	var out []journal.Entry
	for i := 0; i < len(typed); i += 2 {
		data, err := json.Marshal(typed[i+1])
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, journal.Entry{Seq: int64(len(out) + 1), At: time.Now(), By: journal.Model, Type: typed[i].(string), Data: data})
	}
	return out
}

func called(name, input string) ToolCall {
	return ToolCall{Call: 2, Name: name, Input: json.RawMessage(input)}
}

func TestReadSaysWhatMayBeAnsweredAndConfirmed(t *testing.T) {
	other := `{"subject":"Каналы","why":"W","term":"T","finish":["F"]}`
	w, err := Read(entries(t,
		"course.created", map[string]string{"request": "R"}, // 1
		TypeTool, called(Scale, scaleIn), // 2
		TypeResult, Result{Call: 1, Tool: 2, Text: "shown"}, // 3
		TypeTool, called(Choice, `{"title":"T"}`), // 4
		TypeResult, Result{Call: 1, Tool: 4, Text: "Nothing is shown", Failed: true}, // 5
		TypeTool, called(Replies, repliesIn), // 6
		TypeResult, Result{Call: 1, Tool: 6, Text: "shown"}, // 7
		TypeTool, called(Goal, goalIn), // 8
		TypeResult, Result{Call: 1, Tool: 8, Text: "shown"}, // 9
		TypeConfirmed, Confirmed{Tool: 8}, // 10
		TypeTool, called(Goal, other), // 11
		TypeResult, Result{Call: 1, Tool: 11, Text: "shown"}, // 12
		TypeTool, called(Text, textIn), // 13
	))
	if err != nil {
		t.Fatal(err)
	}
	if call, err := w.Answerable(2); err != nil || call.Name != Scale {
		t.Errorf("Answerable(2) = %v, %v, want the scale", call, err)
	}
	for _, seq := range []int64{1, 4, 6, 8, 13, 99} {
		if _, err := w.Answerable(seq); !errors.Is(err, ErrNoWidget) {
			t.Errorf("Answerable(%d) = %v, want ErrNoWidget", seq, err)
		}
	}
	if err := w.Confirmable(11); err != nil {
		t.Errorf("Confirmable(11) = %v, want the latest draft", err)
	}
	if err := w.Confirmable(8); !errors.Is(err, ErrNotLatest) {
		t.Errorf("Confirmable(8) = %v, want ErrNotLatest", err)
	}
	for _, seq := range []int64{2, 4, 13, 99} {
		if err := w.Confirmable(seq); !errors.Is(err, ErrNoDraft) {
			t.Errorf("Confirmable(%d) = %v, want ErrNoDraft", seq, err)
		}
	}
	// The confirmed draft names the course while the later one is not confirmed.
	if name, ok := w.Name(); !ok || name != "Конкурентность в Go" {
		t.Errorf("Name() = %q, %v, want the confirmed subject", name, ok)
	}
	if call, ok := w.Call(13); !ok || call.Name != Text {
		t.Errorf("Call(13) = %v, %v", call, ok)
	}
}

func TestReadNamesTheCourse(t *testing.T) {
	w, err := Read(entries(t, "course.created", map[string]string{"request": "R"}))
	if err != nil {
		t.Fatal(err)
	}
	if name, ok := w.Name(); ok {
		t.Errorf("Name() of a course with no draft = %q", name)
	}
	w, err = Read(entries(t,
		TypeTool, called(Goal, goalIn),
		TypeResult, Result{Tool: 1, Text: "shown"},
		TypeConfirmed, Confirmed{Tool: 1},
	))
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Confirmable(1); !errors.Is(err, ErrConfirmed) {
		t.Errorf("Confirmable of a draft confirmed = %v, want ErrConfirmed", err)
	}
	w, err = Read(entries(t,
		TypeTool, called(Goal, goalIn),
		TypeResult, Result{Tool: 1, Text: "shown"},
		TypeTool, called(Goal, `{"subject":"Второй","why":"W","term":"T","finish":["F"]}`),
		TypeResult, Result{Tool: 3, Text: "shown"},
	))
	if err != nil {
		t.Fatal(err)
	}
	if name, _ := w.Name(); name != "Второй" {
		t.Errorf("Name() with no draft confirmed = %q, want the latest draft's subject", name)
	}
}

func TestReadFailsOnAnEntryItCannotTrust(t *testing.T) {
	cases := map[string][]journal.Entry{
		"no call":            entries(t, TypeResult, Result{Tool: 9}),
		"confirms no draft":  entries(t, TypeTool, called(Scale, scaleIn), TypeResult, Result{Tool: 1}, TypeConfirmed, Confirmed{Tool: 1}),
		"confirms no result": entries(t, TypeTool, called(Goal, goalIn), TypeConfirmed, Confirmed{Tool: 1}),
		"a second result":    entries(t, TypeTool, called(Goal, goalIn), TypeResult, Result{Tool: 1}, TypeResult, Result{Tool: 1}),
		"tool":               entries(t, TypeTool, "x"),
		"result":             entries(t, TypeResult, "x"),
		"confirmed":          entries(t, TypeConfirmed, "x"),
	}
	for name, journal := range cases {
		if _, err := Read(journal); err == nil {
			t.Errorf("%s: Read takes it", name)
		}
	}
}

func TestIDIsGradusOwn(t *testing.T) {
	if got := ID(12); got != "t12" {
		t.Errorf("ID(12) = %q", got)
	}
}

func TestAWidgetWhoseInputDoesNotMeetItsSchemaIsNotShown(t *testing.T) {
	// The provider said the scale was shown, and a draft was confirmed under a schema that has
	// changed since: the scale is not answered, and the journal is still read.
	draft := `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"go"}`
	w, err := Read(entries(t,
		TypeTool, called(Scale, `{"title":"T","steps":["a"],"topics":["x"]}`),
		TypeResult, Result{Tool: 1, Text: "shown"},
		TypeTool, called(Goal, draft),
		TypeResult, Result{Tool: 3, Text: "shown"},
		TypeConfirmed, Confirmed{Tool: 3},
	))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Answerable(1); !errors.Is(err, ErrNoWidget) {
		t.Errorf("Answerable of a scale whose input is refused = %v, want ErrNoWidget", err)
	}
	if err := w.Confirmable(3); !errors.Is(err, ErrNoDraft) {
		t.Errorf("Confirmable of a draft whose input is refused = %v, want ErrNoDraft", err)
	}
	if name, ok := w.Name(); !ok || name != "S" {
		t.Errorf("Name() = %q, %v, want the subject of the draft confirmed", name, ok)
	}
}
