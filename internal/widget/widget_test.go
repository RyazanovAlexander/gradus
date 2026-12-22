package widget

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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
	textIn    = `{"title":"Когда начнём?"}`
	repliesIn = `{"replies":["Хватит вопросов, давайте задачу"]}`
	goalIn    = `{"subject":"Конкурентность в Go","why":"Писать конкурентный код","term":"Не указаны","finish":["Нахожу гонку в чужом коде"],"kit":"abacus"}`
)

// kitIDs are the ids of the kits the tests give the draft of the goal.
var kitIDs = []string{"abacus", "beads"}

func TestToolsAreGivenWithTheirSchemas(t *testing.T) {
	got := Tools(kitIDs)
	names := []string{Scale, Choice, Text, Replies, Goal}
	if len(got) != len(names) {
		t.Fatalf("Tools(kitIDs) = %d tools, want %d", len(got), len(names))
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
	for _, tool := range Tools(kitIDs) {
		text, failed := tool.Run(context.Background(), json.RawMessage(inputs[tool.Name]))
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
		{Goal, `{"subject":"S","why":"W","term":"T","finish":[],"kit":"abacus"}`, "finish has 0 items"},
		{Goal, `{"subject":"S","why":"W","term":"T","finish":["F"]}`, `the input has no "kit"`},
		{Goal, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"slide-rule"}`, `kit is "slide-rule", not one of abacus, beads`},
	}
	run := map[string]func(context.Context, json.RawMessage) (string, bool){}
	for _, tool := range Tools(kitIDs) {
		run[tool.Name] = tool.Run
	}
	for _, c := range cases {
		text, failed := run[c.tool](context.Background(), json.RawMessage(c.input))
		if !failed || !strings.HasPrefix(text, "Nothing is shown: ") || !strings.Contains(text, c.says) {
			t.Errorf("%s %s: Run = %q, %v, want it refused with %q", c.tool, c.input, text, failed, c.says)
		}
	}
	if err := CheckInput("ask_colour", json.RawMessage(`{}`)); err == nil {
		t.Error("CheckInput takes a tool that is not one")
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
		{Text, textIn, `{"text":"  через месяц \n"}`, `{"text":"через месяц"}`, "Answer to the widget t7, ask_text «Когда начнём?»:\nчерез месяц"},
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
	if got := SayConfirmed(15, nil); got != "Confirmed the draft of the goal t15." {
		t.Errorf("SayConfirmed(15) = %q", got)
	}
	if got := SayConfirmed(15, json.RawMessage(`{"subject":"Go"}`)); got != "Confirmed the draft of the goal t15. The draft, whose call is not given here, was:\n{\"subject\":\"Go\"}" {
		t.Errorf("SayConfirmed of a draft not given = %q", got)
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
	if !w.IsConfirmed(1) || w.IsConfirmed(2) {
		t.Error("IsConfirmed says another draft is confirmed")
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

func TestGoalIsTheDraftConfirmedLast(t *testing.T) {
	w, err := Read(entries(t,
		TypeTool, called(Goal, goalIn), // 1
		TypeResult, Result{Tool: 1, Text: "shown"}, // 2
	))
	if err != nil {
		t.Fatal(err)
	}
	if goal, ok := w.Goal(); ok {
		t.Errorf("Goal() with no draft confirmed = %+v", goal)
	}
	second := `{"subject":"Второй","why":"Зачем","term":"T","finish":["Первое","Второе"]}`
	w, err = Read(entries(t,
		TypeTool, called(Goal, goalIn), // 1
		TypeResult, Result{Tool: 1, Text: "shown"}, // 2
		TypeConfirmed, Confirmed{Tool: 1}, // 3
		TypeTool, called(Goal, second), // 4
		TypeResult, Result{Tool: 4, Text: "shown"}, // 5
		TypeConfirmed, Confirmed{Tool: 4}, // 6
		TypeTool, called(Goal, `{"subject":"Третий","why":"W","term":"T","finish":["F"]}`), // 7
		TypeResult, Result{Tool: 7, Text: "shown"}, // 8
	))
	if err != nil {
		t.Fatal(err)
	}
	goal, ok := w.Goal()
	if !ok || goal.Subject != "Второй" || goal.Why != "Зачем" || strings.Join(goal.Finish, "|") != "Первое|Второе" {
		t.Errorf("Goal() = %+v, %v, want the second draft, confirmed last", goal, ok)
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
	draft := `{"subject":"S","why":"W","term":"T","finish":["F"],"level":"go"}`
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

// The draft of the goal is given to the model with its kit required and bound to the ids of the
// kits, while the journal reads a draft by the schema of schemas/, whose kit is optional.
func TestTheDraftOfTheGoalNamesOneOfTheKits(t *testing.T) {
	var goal map[string]any
	for _, tool := range Tools(kitIDs) {
		if tool.Name == Goal {
			if err := json.Unmarshal(tool.Schema, &goal); err != nil {
				t.Fatal(err)
			}
		}
	}
	kit, _ := goal["properties"].(map[string]any)["kit"].(map[string]any)
	enum, _ := json.Marshal(kit["enum"])
	required, _ := json.Marshal(goal["required"])
	if string(enum) != `["abacus","beads"]` || string(required) != `["subject","why","term","finish","kit"]` {
		t.Errorf("the schema given is %v", goal)
	}
	if err := CheckInput(Goal, json.RawMessage(`{"subject":"S","why":"W","term":"T","finish":["F"]}`)); err != nil {
		t.Errorf("a draft of the journal with no kit is refused: %v", err)
	}
	if err := CheckInput(Goal, json.RawMessage(`{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"slide-rule"}`)); err != nil {
		t.Errorf("a draft of the journal with a kit of no gradus is refused: %v", err)
	}
}

// The course's kit is the one the goal confirmed last names: none before a goal, none for a goal
// drafted before the kits, and a later goal's in place of an earlier one's.
func TestTheKitIsThatOfTheGoalConfirmedLast(t *testing.T) {
	old := `{"subject":"S","why":"W","term":"T","finish":["F"]}`
	journal := entries(t,
		TypeTool, called(Goal, old), // 1
		TypeResult, Result{Tool: 1, Text: "shown"}, // 2
		TypeConfirmed, Confirmed{Tool: 1}, // 3
		TypeTool, called(Goal, goalIn), // 4
		TypeResult, Result{Tool: 4, Text: "shown"}, // 5
		TypeConfirmed, Confirmed{Tool: 4}, // 6
	)
	for upto, want := range map[int]string{2: "", 3: "", 5: "", 6: "abacus"} {
		w, err := Read(journal[:upto])
		if err != nil {
			t.Fatal(err)
		}
		kit, ok := w.Kit()
		if kit != want || ok != (want != "") {
			t.Errorf("up to %d, Kit() = %q, %v, want %q", upto, kit, ok, want)
		}
	}
	w, err := Read(journal[:3])
	if err != nil {
		t.Fatal(err)
	}
	if goal, ok := w.Goal(); !ok || goal.Subject != "S" || goal.Kit != "" {
		t.Errorf("a goal drafted before the kits is %+v, %v", goal, ok)
	}
}

// The model is given the draft's properties in the order of the file, the kit last; a binary with
// no kit is a fault of gradus, found at once.
func TestTheDraftOfTheGoalKeepsTheOrderOfItsFile(t *testing.T) {
	var schema json.RawMessage
	for _, tool := range Tools(kitIDs) {
		if tool.Name == Goal {
			schema = tool.Schema
		}
	}
	at := func(name string) int { return strings.Index(string(schema), `"`+name+`":{`) }
	if order := []int{at("subject"), at("why"), at("term"), at("finish"), at("kit")}; !slices.IsSorted(order) || order[0] < 0 {
		t.Errorf("the schema given is %s", schema)
	}
	defer func() {
		if r, _ := recover().(string); !strings.Contains(r, "there is no kit to name") {
			t.Errorf("Tools of no kit gave %v", r)
		}
	}()
	Tools(nil)
}
