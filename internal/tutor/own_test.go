package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// ownKit is a kit of the learner's own, haskell, the kit of the tests with a word of its own, Zebra, in
// its name, in what the tutor is told of it and in its prompt; and the registry of it.
type ownKit struct {
	t        *testing.T
	folder   string
	registry *kits.Registry
}

const word = "Zebra"

func putOwnKit(t *testing.T, courses string) ownKit {
	t.Helper()
	dir := kits.OwnFolder(courses)
	kittest.PutOwn(t, dir, "haskell")
	o := ownKit{t, filepath.Join(dir, "haskell"), kits.NewRegistry(kittest.Kits(t), dir)}
	description := o.read("kit.yaml")
	o.write("kit.yaml", strings.NewReplacer("name: Abacus\n", "name: "+word+"\n", "Courses on mental arithmetic", word+" on mental arithmetic").Replace(description))
	o.write("prompt.md", word+" of the prompt.\n")
	return o
}

func (o ownKit) read(path string) string {
	o.t.Helper()
	content, err := os.ReadFile(filepath.Join(o.folder, path))
	if err != nil {
		o.t.Fatal(err)
	}
	return string(content)
}

func (o ownKit) write(path, content string) {
	o.t.Helper()
	if err := os.WriteFile(filepath.Join(o.folder, path), []byte(content), 0o600); err != nil {
		o.t.Fatal(err)
	}
}

func (o ownKit) confirm() {
	o.t.Helper()
	own, found := o.registry.Now().OwnKit("own-haskell")
	if !found {
		o.t.Fatal("the kit is not there")
	}
	if _, err := o.registry.Confirm(own.ID, own.Hash); err != nil {
		o.t.Fatal(err)
	}
}

// ownGoal is the goal of a course on the kit.
const ownGoal = `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`

// The tutor is told no word of a kit of the learner's own that is not confirmed as it is (DECISIONS.md,
// entry 45), before the goal or once a goal names it: its id alone, and which it is — not confirmed,
// not read, gone — as a fact; and why it cannot be read, which may quote its files, not at all. Once it
// is confirmed the tutor has it as any other.
func TestTheTutorIsToldNothingOfAKitNotConfirmed(t *testing.T) {
	courses := t.TempDir()
	o := putOwnKit(t, courses)
	c := &longCourse{t: t, at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	c.add(journal.Learner, course.TypeCreated, map[string]string{"request": "Счёт"})
	before := slices.Clone(c.entries)
	c.call = c.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
	draft := c.tool(widget.Goal, map[string]any{"subject": "S", "why": "W", "term": "T", "finish": []string{"F"}, "kit": "own-haskell"}, "shown")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})

	of := func(entries []journal.Entry) (provider.Request, string) {
		t.Helper()
		req, err := request("/course", toolset.Execution{}, o.registry.Now(), entries, teacher.Prompt, c.at)
		if err != nil {
			t.Fatal(err)
		}
		// The whole of it: the prompt, the turns, and the tools with their schemas.
		whole := req.System
		for _, turn := range req.Turns {
			whole += "\n" + turn.Text
		}
		for _, tool := range req.Tools {
			whole += "\n" + tool.Name + "\n" + tool.Description + "\n" + string(tool.Schema)
		}
		return req, whole
	}
	const until = " Until that changes, or the learner confirms a draft of the goal that names one of the kits, the course has no " +
		"subject's part of the prompt and no run."
	told := func(standing, why string) {
		t.Helper()
		if _, whole := of(before); strings.Contains(whole, word) || strings.Contains(whole, "own-haskell") {
			t.Errorf("%s, before the goal the tutor is told of the kit", standing)
		}
		req, whole := of(c.entries)
		if strings.Contains(whole, word) {
			t.Errorf("%s, the tutor is told a word of the kit", standing)
		}
		said := req.Turns[len(req.Turns)-1].Text
		if want := `The goal confirmed last names the learner's own kit "own-haskell", ` + why + "." + until; !strings.HasSuffix(said, want) {
			t.Errorf("%s, the tutor is told %q, want %q", standing, said, want)
		}
		if slices.Contains(toolNames(req.Tools), workspace.RunName) || !strings.Contains(req.System, kits.Say(o.registry.Now().Kits)) {
			t.Errorf("%s, the tools are %v and the prompt %q", standing, toolNames(req.Tools), req.System)
		}
	}
	told("not confirmed", "whose files, as they are now, the learner has not confirmed")

	o.confirm()
	if _, whole := of(before); !strings.Contains(whole, word+" on mental arithmetic") || !strings.Contains(whole, `"own-haskell"`) {
		t.Error("confirmed, the tutor is not offered the kit")
	}
	req, _ := of(c.entries)
	if !strings.HasSuffix(req.System, word+" of the prompt.\n\n\n"+teacher.Kit) || !slices.Contains(toolNames(req.Tools), workspace.RunName) {
		t.Errorf("confirmed, the tools are %v and the prompt %q", toolNames(req.Tools), req.System)
	}

	o.write("prompt.md", word+" of another prompt.\n")
	told("changed", "whose files, as they are now, the learner has not confirmed")
	o.write(word+".md", word)
	if own, _ := o.registry.Now().OwnKit("own-haskell"); own.Err == nil || !strings.Contains(own.Err.Error(), word) {
		t.Fatalf("the reason quotes no word of the kit: %v", own.Err)
	}
	told("not read", "which gradus cannot read")
	if err := os.RemoveAll(o.folder); err != nil {
		t.Fatal(err)
	}
	told("gone", "whose folder is no longer there")
}

// The tutor is told once that the example of the kit did not pass, in the prompt of a course on it as in
// the list before the goal, and no more once the kit is another version.
func TestTheTutorIsToldThatTheExampleDidNotPass(t *testing.T) {
	courses := t.TempDir()
	o := putOwnKit(t, courses)
	o.confirm()
	c := &longCourse{t: t, at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	c.add(journal.Learner, course.TypeCreated, map[string]string{"request": "Счёт"})
	before := slices.Clone(c.entries)
	c.call = c.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
	draft := c.tool(widget.Goal, map[string]any{"subject": "S", "why": "W", "term": "T", "finish": []string{"F"}, "kit": "own-haskell"}, "shown")
	c.end()
	c.learner(widget.TypeConfirmed, widget.Confirmed{Tool: draft})
	const said = "gradus ran the kit's example on the learner's machine, and it did not pass: its command failed, exit code 3."
	told := func(what string, want int) {
		t.Helper()
		for _, entries := range [][]journal.Entry{before, c.entries} {
			req, err := request("/course", toolset.Execution{}, o.registry.Now(), entries, teacher.Prompt, c.at)
			if err != nil {
				t.Fatal(err)
			}
			whole := req.System
			for _, turn := range req.Turns {
				whole += "\n" + turn.Text
			}
			if got := strings.Count(whole, said); got != want {
				t.Errorf("%s, of %d entries the tutor is told %d times, want %d", what, len(entries), got, want)
			}
		}
	}
	told("before it ran", 0)
	three := 3
	if err := o.registry.Checked(o.registry.Now().Named("own-haskell").Kit, kits.Checked{Outcome: kits.ExampleFailed, Code: &three, At: c.at}); err != nil {
		t.Fatal(err)
	}
	told("failed", 1)
	o.write("prompt.md", word+" of another prompt.\n")
	told("changed", 0)
	o.confirm()
	told("another version", 0)
}

// ran is a run of the course's containers: the kit by the hash confirmed, the limit and the command.
type ran struct {
	id, confirmed, dir, argv string
	limit                    time.Duration
}

// kitContainers keep what was run in them.
type kitContainers struct {
	ran []ran
	// before is called at each command; its error is the command's.
	before func() error
}

func (k *kitContainers) Rekit(string, string) {}

func (k *kitContainers) Exec(_ context.Context, id string, kit kits.Kit, _, dir string, argv []string, limit time.Duration) (container.Result, error) {
	if k.before != nil {
		if err := k.before(); err != nil {
			return container.Result{}, err
		}
	}
	k.ran = append(k.ran, ran{id, kit.Confirmed, dir, strings.Join(argv, " "), limit})
	return container.Result{Output: "ok\n"}, nil
}

// goalOf writes into the course's journal the goal, shown and confirmed.
func goalOf(t *testing.T, store *course.Store, id, goal string) {
	t.Helper()
	add := func(by journal.Author, typ string, data any) int64 {
		entry, err := store.Append(id, by, typ, data)
		if err != nil {
			t.Fatal(err)
		}
		return entry.Seq
	}
	draft := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: widget.Goal, Input: json.RawMessage(goal)})
	add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: draft, Text: "shown"})
	add(journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft})
}

// A command runs in the kit as it is when it comes, by its list and its limit of then, and is refused
// where the course has no kit it may use, and where that list has no such command.
func TestACommandTakesTheKitAsItIs(t *testing.T) {
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	o := putOwnKit(t, store.Dir())
	tu := New(t.Context(), store, &fake.Provider{}, o.registry)
	created, err := store.Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(store.Folder(created.ID)), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	count := workspace.RunInput{Command: []string{"abacus", "count", "."}, Dir: "lesson/."}
	run := func(in workspace.RunInput) error {
		_, err := tu.Run(t.Context(), created.ID, in)
		return err
	}
	noKit := new(NoKitError)
	if err := run(count); !errors.As(err, &noKit) || noKit.Kit.Standing != kits.NoKit {
		t.Errorf("with no goal: %v", err)
	}
	goalOf(t, store, created.ID, ownGoal)
	if err := run(count); !errors.As(err, &noKit) || noKit.Kit.Standing != kits.Unconfirmed {
		t.Errorf("of a kit not confirmed: %v", err)
	}
	o.confirm()
	if err := run(count); err == nil {
		t.Error("a command ran with no containers")
	}
	containers := &kitContainers{}
	tu.Execute(containers, "")
	if err := run(count); err != nil {
		t.Fatal(err)
	}
	refused := new(CommandError)
	if err := run(workspace.RunInput{Command: []string{"sh"}, Dir: "lesson"}); !errors.As(err, &refused) {
		t.Errorf("a command off the list: %v", err)
	}

	// Another version, of another limit and with no command count, is the one of the next command.
	was := o.registry.Now().Named("own-haskell").Kit
	list := strings.Replace(o.read("teacher.yaml"), "limit: 30s", "limit: 10s", 1)
	o.write("teacher.yaml", list)
	if err := run(count); !errors.As(err, &noKit) {
		t.Errorf("of a kit changed: %v", err)
	}
	o.confirm()
	if err := run(count); err != nil {
		t.Fatal(err)
	}
	now := o.registry.Now().Named("own-haskell").Kit
	want := []ran{
		{created.ID, was.Confirmed, "lesson", "abacus count .", 30 * time.Second},
		{created.ID, now.Confirmed, "lesson", "abacus count .", 10 * time.Second},
	}
	if was.Is(now) || !slices.Equal(containers.ran, want) {
		t.Errorf("the containers ran %+v, want %+v", containers.ran, want)
	}

	// A version confirmed while the container was waited for is taken by the same command; one that is
	// replaced each time is given up.
	tries := 0
	containers.before = func() error {
		if tries++; tries > 1 {
			return nil
		}
		o.write("prompt.md", "Another.\n")
		o.confirm()
		return container.ErrAnotherVersion
	}
	if err := run(count); err != nil || len(containers.ran) != 3 || containers.ran[2].confirmed != o.registry.Now().Named("own-haskell").Kit.Confirmed {
		t.Errorf("a version replaced meanwhile gave %v; ran %+v", err, containers.ran)
	}
	containers.before = func() error { tries++; return container.ErrAnotherVersion }
	tries = 0
	if err := run(count); !errors.Is(err, container.ErrAnotherVersion) || tries != container.VersionTries {
		t.Errorf("a version replaced each time gave %v after %d tries", err, tries)
	}

	// A command the deletion of the kit cut short says that the kit is gone.
	containers.before = func() error {
		if _, err := o.registry.Remove("own-haskell"); err != nil {
			t.Fatal(err)
		}
		return container.ErrAnotherVersion
	}
	if err := run(count); !errors.As(err, &noKit) || noKit.Kit.Standing != kits.Gone {
		t.Errorf("of a kit deleted meanwhile: %v", err)
	}
}

// commanding is a provider whose model runs the same command three times in one call, between acting
// on what lies outside it.
type commanding struct {
	between [2]func()
	results []provider.ToolResult
}

func (*commanding) Name() string { return fake.Name }

func (c *commanding) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	at := slices.IndexFunc(req.Tools, func(tool provider.Tool) bool { return tool.Name == workspace.RunName })
	if at < 0 {
		return errors.New("the call has no run")
	}
	for i := range 3 {
		if i > 0 {
			c.between[i-1]()
		}
		call := use(workspace.RunName, `{"command":["abacus","count","."],"dir":"."}`)
		call.ID = fmt.Sprint(i)
		emit(call)
		text, failed := req.Tools[at].Run(ctx, call.Input)
		result := provider.ToolResult{ID: call.ID, Text: text, Failed: failed}
		c.results = append(c.results, result)
		emit(result)
	}
	return nil
}

// A kit whose file changes while the model answers runs no more of that call's commands, and runs again,
// in the same call, once the learner has confirmed what it has become (DECISIONS.md, entry 45).
func TestAKitChangedDuringACall(t *testing.T) {
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	o := putOwnKit(t, store.Dir())
	o.confirm()
	first := o.registry.Now().Named("own-haskell").Kit.Confirmed
	p := &commanding{between: [2]func(){func() { o.write("prompt.md", "Another.\n") }, o.confirm}}
	tu := New(t.Context(), store, p, o.registry)
	tu.logf = t.Logf
	containers := &kitContainers{}
	tu.Execute(containers, "")
	created, err := store.Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(created.ID, journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"}); err != nil {
		t.Fatal(err)
	}
	goalOf(t, store, created.ID, ownGoal)
	if err := os.MkdirAll(course.WorkspacePath(store.Folder(created.ID)), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Send(created.ID, "Проверь"); err != nil {
		t.Fatal(err)
	}
	if err := tu.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(p.results) != 3 || p.results[0].Failed || !p.results[1].Failed || p.results[2].Failed ||
		!strings.Contains(p.results[1].Text, "whose files, as they are now, the learner has not confirmed") {
		t.Fatalf("the results are %+v", p.results)
	}
	second := o.registry.Now().Named("own-haskell").Kit.Confirmed
	if len(containers.ran) != 2 || containers.ran[0].confirmed != first || containers.ran[1].confirmed != second || first == second {
		t.Errorf("the containers ran %+v", containers.ran)
	}
}
