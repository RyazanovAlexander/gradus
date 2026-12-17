package engine

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

func TestThePromptNamesEachToolAsTheEngineDoes(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	req := provider.Request{
		System: "s",
		Now:    at,
		Turns: []provider.Turn{
			{By: provider.Learner, At: at, Text: "hi"},
			{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t2", Name: "ask_text", Input: []byte(`{"title":"T"}`)}},
			{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t2", Text: "shown"}},
		},
	}
	got := Prompt(req, func(name string) string { return "ns." + name })
	for _, want := range []string{
		`{"by":"learner","at":"2026-12-08 15:30 +00:00","text":"hi"}` + "\n",
		`{"by":"tutor","at":"2026-12-08 15:30 +00:00","tool":{"id":"t2","name":"ns.ask_text","input":{"title":"T"}}}` + "\n",
		`{"by":"gradus","at":"2026-12-08 15:30 +00:00","result":{"id":"t2","text":"shown","failed":false}}` + "\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt\n%s\nlacks\n%s", got, want)
		}
	}
	// The date is the prompt's last line, so that all before it is the same from one call to the next.
	if want := "\nToday is Tuesday, 2026-12-08. Write the tutor's next turn.\n"; !strings.HasSuffix(got, want) || strings.Count(got, "Today is") != 1 {
		t.Errorf("prompt\n%s\ndoes not end with\n%s", got, want)
	}
	if System(req, nil) != "s" {
		t.Errorf("the system prompt of a request with no settled turns is %q, not the request's", System(req, nil))
	}
}

func TestTheSettledTurnsGoToTheSystemPromptAndTheRestToThePrompt(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	turns := []provider.Turn{
		{By: provider.Learner, At: at, Text: "hi"},
		{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t2", Name: "start_lesson", Input: []byte(`{"node":"a"}`)}},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t2", Text: "open"}},
		{By: provider.Gradus, At: at.Add(time.Hour), Text: "The route"},
	}
	name := func(name string) string { return "ns." + name }
	req := provider.Request{System: "You are the tutor.", Now: at, Turns: turns, Settled: 1}
	system, prompt := System(req, name), Prompt(req, name)
	learner := `{"by":"learner","at":"2026-12-08 15:30 +00:00","text":"hi"}` + "\n"
	if !strings.HasPrefix(system, "You are the tutor.\n\n") || !strings.HasSuffix(system, "\n\n"+learner) {
		t.Errorf("system prompt\n%s\nis not the request's, then the settled turn", system)
	}
	if strings.Contains(prompt, learner) || !strings.Contains(prompt, `"name":"ns.start_lesson"`) || !strings.Contains(prompt, `"text":"The route"`) {
		t.Errorf("prompt\n%s\ngives a settled turn, or not the rest", prompt)
	}
	if strings.Contains(system, "Today is") || strings.Contains(system, "2026-12-08 16:30") {
		t.Errorf("system prompt\n%s\nholds what changes from one call to the next", system)
	}
	// The next call of the same lesson: a turn more, another time; the system prompt is the same,
	// byte for byte, which is what the engine's cache holds.
	later := req
	later.Now = at.Add(24 * time.Hour)
	later.Turns = append(append(slices.Clone(turns[:3]), provider.Turn{By: provider.Learner, At: at.Add(2 * time.Hour), Text: "again"}), provider.Turn{By: provider.Gradus, At: at.Add(24 * time.Hour), Text: "The route, later"})
	if got := System(later, name); got != system {
		t.Errorf("the system prompt of the next call\n%s\nis not the same as\n%s", got, system)
	}
}

func TestTheEnvironmentIsWhatIsPassedThenTheSwitches(t *testing.T) {
	environ := []string{"PATH=/usr/bin", "LC_ALL=C", "SECRET=x", "EMPTY=", "BROKEN", "HOME=/h"}
	passed := map[string]bool{"PATH": true, "HOME": true, "EMPTY": true}
	got := Env(environ, passed, "LC_", []string{"OFF=1"})
	if want := []string{"PATH=/usr/bin", "LC_ALL=C", "HOME=/h", "OFF=1"}; !slices.Equal(got, want) {
		t.Errorf("environment %q, want %q", got, want)
	}
	// No prefix passes nothing by its name's beginning.
	got = Env(environ, passed, "", nil)
	if want := []string{"PATH=/usr/bin", "HOME=/h"}; !slices.Equal(got, want) {
		t.Errorf("environment %q, want %q", got, want)
	}
}

func TestTailKeepsTheEnd(t *testing.T) {
	tl := &Tail{Limit: 4}
	for _, s := range []string{"ab", "cdef", " g\n"} {
		if n, err := tl.Write([]byte(s)); n != len(s) || err != nil {
			t.Fatal(n, err)
		}
	}
	if got := tl.String(); got != "f g" {
		t.Errorf("tail %q", got)
	}
}

func TestAVersionIsReadAndCompared(t *testing.T) {
	got, ok := ParseVersion(" 0.174.0\n")
	if !ok || !slices.Equal(got, []int{0, 174, 0}) {
		t.Fatalf("%v, %v", got, ok)
	}
	for _, in := range []string{"", "codex-cli 0.174.0", "1.2", "99999999999999999999.0.0"} {
		if got, ok := ParseVersion(in); ok {
			t.Errorf("%q read as %v", in, got)
		}
	}
	if !Older([]int{0, 173, 9}, []int{0, 174, 0}) || Older([]int{0, 174, 0}, []int{0, 174, 0}) || Older([]int{1, 0, 0}, []int{0, 174, 0}) {
		t.Error("versions compared wrong")
	}
}

func TestServerIsTheCommandWithTheCallsArguments(t *testing.T) {
	got, err := Server([]string{"/opt/gradus", "mcp"}, []string{"-course", "/c", "-call", "7"}, "X")
	if err != nil || !slices.Equal(got, []string{"/opt/gradus", "mcp", "-course", "/c", "-call", "7"}) {
		t.Errorf("Server = %q, %v", got, err)
	}
	for _, c := range []struct {
		command, call []string
		says          string
	}{
		{nil, []string{"-call", "7"}, "X is given no command of gradus's MCP server"},
		{[]string{"", "mcp"}, []string{"-call", "7"}, "X is given no command of gradus's MCP server"},
		{[]string{"/opt/gradus", "mcp"}, nil, "given no course and call"},
		{[]string{"/opt/gr\xffdus", "mcp"}, []string{"-call", "7"}, "is not UTF-8, and X's configuration"},
		{[]string{"/opt/gradus", "mcp"}, []string{"-course", "/gr\xffdus"}, "is not UTF-8"},
	} {
		var failed *provider.FailedError
		if _, err := Server(c.command, c.call, "X"); !errors.As(err, &failed) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("Server(%q, %q) = %v, want %q", c.command, c.call, err, c.says)
		}
	}
}
