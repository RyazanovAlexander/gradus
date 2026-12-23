package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// newCourse is a course with a draft of the goal, confirmed if asked, and the start of a call after
// it: the folder and the call gradus gives the server.
func newCourse(t *testing.T, confirmed bool) (string, int64) {
	t.Helper()
	saved := builtin
	t.Cleanup(func() { builtin = saved })
	builtin = kittest.Kits(t)
	store := course.NewStore(t.TempDir())
	defer store.Close()
	if _, err := token.Load(store.Dir(), t.Errorf); err != nil {
		t.Fatal(err)
	}
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	add := func(by journal.Author, typ string, data any) int64 {
		t.Helper()
		entry, err := store.Append(created.ID, by, typ, data)
		if err != nil {
			t.Fatal(err)
		}
		return entry.Seq
	}
	call := add(journal.Gradus, tutor.TypeCallStarted, tutor.CallStarted{Cause: 1, Provider: "fake"})
	goal := `{"subject":"Устный счёт","why":"Считать в уме","term":"Месяц","finish":["Складываю на счётах"],"kit":"` + kittest.ID + `"}`
	tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: widget.Goal, Input: json.RawMessage(goal)})
	add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool, Text: "shown"})
	add(journal.Gradus, tutor.TypeCallEnded, tutor.CallEnded{Call: call, Outcome: tutor.OutcomeAnswered})
	cause := int64(1)
	if confirmed {
		cause = add(journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: tool})
	}
	return store.Folder(created.ID), add(journal.Gradus, tutor.TypeCallStarted, tutor.CallStarted{Cause: cause, Provider: "fake"})
}

// session is gradus mcp spoken to as Claude Code speaks to it, a line of JSON-RPC at a time.
type session struct {
	t       *testing.T
	stdin   *io.PipeWriter
	replies *bufio.Scanner
	stderr  *bytes.Buffer
	code    chan int
	id      int
}

func serve(t *testing.T, args []string) *session {
	t.Helper()
	stdinReader, stdinWriter := io.Pipe()
	stdoutReader, stdoutWriter := io.Pipe()
	s := &session{t: t, stdin: stdinWriter, replies: bufio.NewScanner(stdoutReader), stderr: &bytes.Buffer{}, code: make(chan int, 1)}
	s.replies.Buffer(nil, 1<<20)
	go func() {
		s.code <- serveTools(context.Background(), args, stdinReader, stdoutWriter, s.stderr)
		_ = stdoutWriter.Close()
	}()
	var initialized struct {
		ServerInfo struct{ Name string } `json:"serverInfo"`
	}
	s.ask("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"claude-code","version":"2.1.331"}}`, &initialized)
	if initialized.ServerInfo.Name != "gradus" {
		t.Fatalf("the server is %+v", initialized)
	}
	s.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return s
}

func (s *session) send(line string) {
	s.t.Helper()
	if _, err := io.WriteString(s.stdin, line+"\n"); err != nil {
		s.t.Fatal(err)
	}
}

// ask sends a request and reads its result into result.
func (s *session) ask(method, params string, result any) {
	s.t.Helper()
	s.id++
	line := `{"jsonrpc":"2.0","id":` + strconv.Itoa(s.id) + `,"method":"` + method + `"`
	if params != "" {
		line += `,"params":` + params
	}
	s.send(line + "}")
	if !s.replies.Scan() {
		s.t.Fatalf("no reply; stderr: %s", s.stderr.String())
	}
	var r map[string]json.RawMessage
	if err := json.Unmarshal(s.replies.Bytes(), &r); err != nil {
		s.t.Fatal(err)
	}
	if r["error"] != nil {
		s.t.Fatalf("an error: %s", r["error"])
	}
	if err := json.Unmarshal(r["result"], result); err != nil {
		s.t.Fatal(err)
	}
}

func (s *session) tools() []string {
	s.t.Helper()
	var listed struct {
		Tools []struct{ Name string } `json:"tools"`
	}
	s.ask("tools/list", "", &listed)
	var names []string
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	return names
}

// call calls the tool and gives its text and whether it failed.
func (s *session) call(name, arguments string) (string, bool) {
	s.t.Helper()
	var called struct {
		IsError bool `json:"isError"`
		Content []struct{ Text string }
	}
	s.ask("tools/call", `{"name":"`+name+`","arguments":`+arguments+`}`, &called)
	if len(called.Content) != 1 {
		s.t.Fatalf("the call gave %+v", called)
	}
	return called.Content[0].Text, called.IsError
}

// end closes the server's stdin, as the engine does, and waits for its end.
func (s *session) end() {
	s.t.Helper()
	_ = s.stdin.Close()
	select {
	case c := <-s.code:
		if c != exitOK {
			s.t.Errorf("the exit code is %d, want 0; stderr: %s", c, s.stderr.String())
		}
	case <-time.After(5 * time.Second):
		s.t.Fatal("gradus mcp did not end when its stdin closed")
	}
}

func chat() []string {
	var names []string
	for _, tool := range widget.Tools([]string{kittest.ID}) {
		names = append(names, tool.Name)
	}
	names = append(names, memory.Name, tutor.SearchName)
	slices.Sort(names)
	return names
}

func TestTheSubcommandServesTheToolsOfTheChat(t *testing.T) {
	folder, call := newCourse(t, false)
	// The gradus that calls the model has the course, and its server, another process, reads it all the same.
	store := course.NewStore(filepath.Dir(folder))
	defer store.Close()
	if _, err := store.Take(filepath.Base(folder)); err != nil {
		t.Fatal(err)
	}
	s := serve(t, serverArgs(folder, call))
	want := append(chat(), draft.ReadName, draft.WriteName, draft.ShowName)
	slices.Sort(want)
	if names := s.tools(); !slices.Equal(names, want) {
		t.Errorf("the tools are %q, want %q", names, want)
	}
	if text, failed := s.call("ask_text", `{"title":"Что вы писали на Go?"}`); failed || !strings.HasPrefix(text, "The field is shown") {
		t.Errorf("the call gave %q, %v", text, failed)
	}
	// The memory and the search of the journal from the opening on.
	if text, failed := s.call(memory.Name, `{"key":"ученик","text":"Пишет на Go"}`); failed || !strings.HasPrefix(text, `The note "ученик" is set.`) {
		t.Errorf("remember gave %q, %v", text, failed)
	}
	if text, failed := s.call(tutor.SearchName, `{"node":"a"}`); failed || text != `No lesson was opened on the node "a".` {
		t.Errorf("search_journal gave %q, %v", text, failed)
	}
	s.end()
}

// TestTheToolsOfACallShareItsRoute: once the goal is confirmed the server serves change_route,
// start_lesson, give_verdict, propose_finish and the tools of execution too; a change builds on the call's earlier
// one, a lesson opens on the route so changed, a file is written into its folder, and a verdict
// closes it: the server keeps what the call did in its memory.
func TestTheToolsOfACallShareItsRoute(t *testing.T) {
	folder, call := newCourse(t, true)
	s := serve(t, serverArgs(folder, call))
	want := append(chat(), route.Name, lesson.Name, lesson.VerdictName, pages.Name, finish.Name, workspace.WriteName, workspace.ReadName, workspace.RunName)
	slices.Sort(want)
	if names := s.tools(); !slices.Equal(names, want) {
		t.Errorf("the tools are %q, want %q", names, want)
	}
	if text, failed := s.call(route.Name, `{"reason":"r","add":[{"node":"a","title":"A"}]}`); failed {
		t.Fatalf("the first change gave %q", text)
	}
	if text, failed := s.call(route.Name, `{"reason":"r","add":[{"node":"b","title":"B","after":["a"]}]}`); failed || text != "The route is changed: it has 2 nodes." {
		t.Errorf("a change on the earlier one gave %q, %v", text, failed)
	}
	if text, failed := s.call(route.Name, `{"reason":"r","remove":["nope"]}`); !failed || !strings.HasPrefix(text, "Nothing is changed") {
		t.Errorf("a change refused gave %q, %v", text, failed)
	}
	// A lesson opened on the call's route, and the file of its task written into its folder.
	if text, failed := s.call(lesson.Name, `{"node":"b","title":"T","dir":"one","theory":"Т","task":"З"}`); failed {
		t.Fatalf("start_lesson gave %q", text)
	}
	if text, failed := s.call(workspace.WriteName, `{"path":"one/main.go","content":"package one"}`); failed {
		t.Errorf("write_file in the lesson gave %q", text)
	}
	// What the learner wrote over it since stays until the call has read it.
	if err := os.WriteFile(filepath.Join(course.WorkspacePath(folder), "one", "main.go"), []byte("package learner"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, failed := s.call(workspace.WriteName, `{"path":"one/main.go","content":"package two"}`); !failed || !strings.Contains(text, "has changed since") {
		t.Errorf("write_file over the learner's edit gave %q, %v", text, failed)
	}
	if text, failed := s.call(workspace.ReadName, `{"path":"one/main.go"}`); failed || !strings.HasSuffix(text, "\npackage learner") {
		t.Errorf("read_file gave %q, %v", text, failed)
	}
	if text, failed := s.call(workspace.WriteName, `{"path":"one/main.go","content":"package two"}`); failed {
		t.Errorf("write_file once the file is read gave %q", text)
	}
	// A verdict on a run the call never ran is refused; one on none is kept, judged, and closes the
	// lesson for the call's later writes.
	if text, failed := s.call(lesson.VerdictName, `{"passed":true,"runs":["run-0123456789abcdef"]}`); !failed || !strings.Contains(text, "no run of this call") {
		t.Errorf("a verdict on no run gave %q, %v", text, failed)
	}
	if text, failed := s.call(lesson.VerdictName, `{"passed":true,"runs":[]}`); failed || !strings.Contains(text, "right, judged") {
		t.Errorf("a verdict judged gave %q, %v", text, failed)
	}
	if text, failed := s.call(workspace.WriteName, `{"path":"one/main.go","content":""}`); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("write_file after the verdict gave %q, %v", text, failed)
	}
	s.end()
}

// turn sends the calls of one turn at once, as an engine may, and gives the result of each, in the order
// of the calls.
func (s *session) turn(calls []widget.ToolCall) []widget.Result {
	s.t.Helper()
	var lines strings.Builder
	first := s.id + 1
	for _, call := range calls {
		s.id++
		lines.WriteString(`{"jsonrpc":"2.0","id":` + strconv.Itoa(s.id) + `,"method":"tools/call","params":{"name":"` + call.Name + `","arguments":` + string(call.Input) + "}}\n")
	}
	sent := make(chan error, 1)
	go func() {
		_, err := io.WriteString(s.stdin, lines.String())
		sent <- err
	}()
	results := make([]widget.Result, len(calls))
	for range calls {
		if !s.replies.Scan() {
			s.t.Fatalf("no reply; stderr: %s", s.stderr.String())
		}
		var reply struct {
			ID     int
			Result struct {
				IsError bool `json:"isError"`
				Content []struct{ Text string }
			}
		}
		if err := json.Unmarshal(s.replies.Bytes(), &reply); err != nil || len(reply.Result.Content) != 1 {
			s.t.Fatalf("the reply is %s: %v", s.replies.Text(), err)
		}
		results[reply.ID-first] = widget.Result{Text: reply.Result.Content[0].Text, Failed: reply.Result.IsError}
	}
	if err := <-sent; err != nil {
		s.t.Fatal(err)
	}
	return results
}

// TestTheToolsOfOneTurnActInTheOrderOfTheirCalls: of two lessons opened in one turn the later is the open
// one, for the files and the verdicts of that turn as for the journal read after it.
func TestTheToolsOfOneTurnActInTheOrderOfTheirCalls(t *testing.T) {
	calls := []widget.ToolCall{
		{Name: route.Name, Input: json.RawMessage(`{"reason":"r","add":[{"node":"a","title":"A"},{"node":"b","title":"B"}]}`)},
		{Name: lesson.Name, Input: json.RawMessage(`{"node":"a","title":"T","dir":"one","theory":"Т","task":"З"}`)},
		{Name: lesson.Name, Input: json.RawMessage(`{"node":"b","title":"T","dir":"two","theory":"Т","task":"З","steps":["1","2","3"]}`)},
		{Name: workspace.WriteName, Input: json.RawMessage(`{"path":"two/main.go","content":"package two"}`)},
		{Name: lesson.VerdictName, Input: json.RawMessage(`{"passed":true,"runs":[]}`)},
		{Name: lesson.VerdictName, Input: json.RawMessage(`{"passed":false,"runs":[]}`)},
	}
	// Were the calls run at once, a round might still go well.
	for round := range 15 {
		folder, call := newCourse(t, true)
		s := serve(t, serverArgs(folder, call))
		results := s.turn(calls)
		s.end()
		for i, result := range results {
			if result.Failed {
				t.Fatalf("round %d: the call %d, %s, gave %q", round, i, calls[i].Name, result.Text)
			}
		}
		for i, want := range map[int]string{4: "The task is done; the task 2 is current.", 5: "The task stays current."} {
			if text := results[i].Text; !strings.Contains(text, `in the folder "two"`) || !strings.HasSuffix(text, want) {
				t.Fatalf("round %d: the verdict %d gave %q, want one on the second lesson that ends %q", round, i, text, want)
			}
		}
		// The journal as gradus writes it: the calls of the turn, then their results.
		store := course.NewStore(filepath.Dir(folder))
		id := filepath.Base(folder)
		seqs := make([]int64, len(calls))
		for i, c := range calls {
			c.Call = call
			entry, err := store.Append(id, journal.Model, widget.TypeTool, c)
			if err != nil {
				t.Fatal(err)
			}
			seqs[i] = entry.Seq
		}
		for i, result := range results {
			result.Call, result.Tool = call, seqs[i]
			if _, err := store.Append(id, journal.Gradus, widget.TypeResult, result); err != nil {
				t.Fatal(err)
			}
		}
		entries, err := store.Entries(id)
		if err != nil {
			t.Fatal(err)
		}
		store.Close()
		graph, err := route.Read(entries)
		if err != nil {
			t.Fatal(err)
		}
		lessons, err := lesson.Read(entries, graph)
		if err != nil {
			t.Fatal(err)
		}
		if open, ok := lessons.Named(seqs[2], 2); ok != nil || open.Dir != "two" {
			t.Fatalf("round %d: the journal has %+v open, %v, want the second lesson on its second task", round, open, ok)
		}
	}
}

// TestTheSubcommandOffersNoKitOfTheLearnersOwn: gradus mcp finds the learner's own kits beside the
// course's folder, starts whatever their state, and offers none of them in the draft of the goal.
func TestTheSubcommandOffersNoKitOfTheLearnersOwn(t *testing.T) {
	folder, call := newCourse(t, false)
	own := kits.OwnFolder(filepath.Dir(folder))
	kittest.PutOwn(t, own, "haskell")
	kittest.PutOwn(t, own, "broken")
	if err := os.Remove(filepath.Join(own, "broken", "kit.yaml")); err != nil {
		t.Fatal(err)
	}
	s := serve(t, serverArgs(folder, call))
	goal := func(kit string) string {
		return `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"` + kit + `"}`
	}
	for _, kit := range []string{"own-haskell", "haskell", "own-broken"} {
		if text, failed := s.call(widget.Goal, goal(kit)); !failed {
			t.Errorf("a goal of the kit %s gave %q", kit, text)
		}
	}
	if text, failed := s.call(widget.Goal, goal(kittest.ID)); failed {
		t.Errorf("a goal of a kit a course may take gave %q", text)
	}
	s.end()
}

// TestTheSubcommandHasAKitOfTheLearnersOwnOnceConfirmed: a kit of the learner's own the learner
// confirmed is offered in the draft of the goal, and its course has run, which gradus's own API runs;
// one that is not, as its files are when the call begins, has no run, and nothing of it is said.
func TestTheSubcommandHasAKitOfTheLearnersOwnOnceConfirmed(t *testing.T) {
	folder, call := newCourse(t, false)
	own := kits.OwnFolder(filepath.Dir(folder))
	kittest.PutOwn(t, own, "haskell")
	registry := kits.NewRegistry(builtin, own)
	confirm := func() {
		t.Helper()
		kit, _ := registry.Now().OwnKit("own-haskell")
		if _, err := registry.Confirm(kit.ID, kit.Hash); err != nil {
			t.Fatal(err)
		}
	}
	confirm()
	const goal = `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`
	s := serve(t, serverArgs(folder, call))
	if text, failed := s.call(widget.Goal, goal); failed {
		t.Errorf("a goal of a kit confirmed gave %q", text)
	}
	s.end()

	// The course's goal names it, and gradus answers for its containers.
	store := course.NewStore(filepath.Dir(folder))
	id := filepath.Base(folder)
	add := func(by journal.Author, typ string, data any) int64 {
		t.Helper()
		entry, err := store.Append(id, by, typ, data)
		if err != nil {
			t.Fatal(err)
		}
		return entry.Seq
	}
	tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: widget.Goal, Input: json.RawMessage(goal)})
	add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool, Text: "shown"})
	add(journal.Gradus, tutor.TypeCallEnded, tutor.CallEnded{Call: call, Outcome: tutor.OutcomeAnswered})
	next := add(journal.Gradus, tutor.TypeCallStarted, tutor.CallStarted{Cause: add(journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: tool}), Provider: "fake"})
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	tu := tutor.New(t.Context(), store, &fake.Provider{}, registry)
	containers := &ranContainers{}
	tu.Execute(containers, "")
	gradus := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in workspace.RunInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || r.URL.Path != "/api/courses/"+id+"/run" {
			t.Errorf("gradus is asked %s: %v", r.URL.Path, err)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		result, err := tu.Run(r.Context(), id, in)
		if err != nil {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(result)
	}))
	defer gradus.Close()
	s = serve(t, toolset.Server{Folder: folder, Call: next, Gradus: gradus.URL}.Args())
	const count = `{"command":["abacus","count","."],"dir":"lesson"}`
	if text, failed := s.call(workspace.RunName, count); failed || !slices.Equal(containers.ran, []string{"own-haskell abacus count ."}) {
		t.Errorf("a command gave %q; ran %q", text, containers.ran)
	}
	// A file changes under the server: the command that follows is refused, and says which kit it is.
	list := filepath.Join(own, "haskell", "teacher.yaml")
	content, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(list, append(content, "# more\n"...), 0o600); err != nil {
		t.Fatal(err)
	}
	text, failed := s.call(workspace.RunName, count)
	if !failed || len(containers.ran) != 1 || strings.Contains(text, "Abacus") ||
		!strings.Contains(text, `the learner's own kit "own-haskell", whose files, as they are now, the learner has not confirmed`) {
		t.Errorf("of a kit changed the command gave %q; ran %q", text, containers.ran)
	}
	s.end()

	// The server of the call after it has no run at all.
	s = serve(t, toolset.Server{Folder: folder, Call: next, Gradus: gradus.URL}.Args())
	if tools := s.tools(); slices.Contains(tools, workspace.RunName) {
		t.Errorf("of a kit not confirmed the tools are %v", tools)
	}
	if text, failed := s.call(widget.Goal, goal); !failed {
		t.Errorf("a goal of a kit not confirmed gave %q", text)
	}
	s.end()
}

// TestTheDraftOfAKitIsWrittenAlikeByTheSubcommandAndInGradus: an engine writes a kit through the
// server, an API in gradus: the same calls give the same words and the same files, in the course that
// writes them alone, and gradus makes the same card of them (DECISIONS.md, entry 45).
func TestTheDraftOfAKitIsWrittenAlikeByTheSubcommandAndInGradus(t *testing.T) {
	calls := []struct{ name, input string }{
		{draft.ReadName, `{"kit":"abacus"}`},
		{draft.WriteName, `{"kit":"haskell","from":"abacus","files":[{"path":"example/one.txt","content":"1"}]}`},
		{draft.WriteName, `{"kit":"own-haskell","edits":[{"path":"kit.yaml","old":"name: Abacus\n","new":"name: \n"}]}`},
		{draft.ReadName, `{"kit":"own-haskell","paths":["kit.yaml","none"]}`},
		{draft.WriteName, `{"kit":"own-haskell","files":[{"path":"Dockerfile","content":"FROM scratch"}]}`},
		{draft.ShowName, `{"kit":"own-haskell"}`},
		{draft.WriteName, `{"kit":"own-haskell","edits":[{"path":"kit.yaml","old":"name: \n","new":"name: Haskell\n"}]}`},
		{draft.ShowName, `{"kit":"own-haskell"}`},
	}
	type told struct {
		text   string
		failed bool
	}
	engine, call := newCourse(t, false)
	s := serve(t, serverArgs(engine, call))
	var served []told
	for _, c := range calls {
		text, failed := s.call(c.name, c.input)
		served = append(served, told{text, failed})
	}
	s.end()

	api, call := newCourse(t, false)
	entries, err := journal.ReadThrough(course.JournalPath(api), call)
	if err != nil {
		t.Fatal(err)
	}
	set, err := toolset.For(api, toolset.Execution{}, kits.NewRegistry(builtin, "").Now(), entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range calls {
		at := slices.IndexFunc(set.Tools, func(tool provider.Tool) bool { return tool.Name == c.name })
		if text, failed := set.Tools[at].Run(t.Context(), json.RawMessage(c.input)); (told{text, failed}) != served[i] {
			t.Errorf("%s %s gave\n%q, %v\nin gradus and\n%q, %v\nby the server", c.name, c.input, text, failed, served[i].text, served[i].failed)
		}
	}
	if served[0].failed || served[1].failed || served[2].failed || served[3].failed || !served[4].failed ||
		!served[5].failed || !strings.Contains(served[5].text, "kit.yaml: ") || served[6].failed || served[7].failed {
		t.Errorf("the calls gave %+v", served)
	}
	var hashes []string
	for _, folder := range []string{engine, api} {
		own, err := kits.NewDrafts(folder, kits.Snapshot{}).Draft("own-haskell")
		if err != nil || own.Hash == "" {
			t.Fatalf("the draft: %v, %+v", err, own)
		}
		hashes = append(hashes, own.Hash)
		if card := draft.Card(kits.NewDrafts(folder, kits.Snapshot{}), served[7].text); card == nil || card.Hash != own.Hash || card.Name != "Haskell" {
			t.Errorf("the card is %+v", card)
		}
		if _, err := os.Stat(filepath.Join(kits.OwnFolder(filepath.Dir(folder)))); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a draft made the folder of the learner's kits: %v", err)
		}
	}
	if hashes[0] != hashes[1] {
		t.Error("the drafts are not of the same files")
	}
}

// ranContainers keep the commands run in them, each with its kit.
type ranContainers struct{ ran []string }

func (c *ranContainers) Rekit(string, string) {}

func (c *ranContainers) Exec(_ context.Context, _ string, kit kits.Kit, _, _ string, argv []string, _ time.Duration) (container.Result, error) {
	c.ran = append(c.ran, kit.ID+" "+strings.Join(argv, " "))
	return container.Result{Output: "ok\n"}, nil
}

func TestTheSubcommandTakesTheCourseAndTheCall(t *testing.T) {
	cases := map[string][]string{
		"no arguments":     nil,
		"a flag of its":    {"-port", "1"},
		"no call":          {"-course", "/c"},
		"a relative cache": {"-course", "/c", "-call", "1", "-cache", "c"},
	}
	for name, args := range cases {
		var stdout, stderr bytes.Buffer
		if code := serveTools(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != exitUsage {
			t.Errorf("%s: the exit code is %d, want %d", name, code, exitUsage)
		}
		if !strings.HasPrefix(stderr.String(), "gradus mcp: ") || stdout.Len() > 0 {
			t.Errorf("%s: stdout %q, stderr %q", name, stdout.String(), stderr.String())
		}
	}
}

func TestTheSubcommandFailsOnAJournalItCannotRead(t *testing.T) {
	folder, call := newCourse(t, false)
	for _, args := range [][]string{
		serverArgs(filepath.Join(t.TempDir(), "none"), 1),
		serverArgs(folder, call+1),
	} {
		var stdout, stderr bytes.Buffer
		if code := serveTools(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != exitError {
			t.Errorf("%q: the exit code is %d, want %d", args, code, exitError)
		}
		if !strings.Contains(stderr.String(), "read the journal") || stdout.Len() > 0 {
			t.Errorf("%q: stdout %q, stderr %q", args, stdout.String(), stderr.String())
		}
	}
}

// serverArgs are the server's arguments for a call on the course, with no address of gradus.
func serverArgs(folder string, call int64) []string {
	return toolset.Server{Folder: folder, Call: call}.Args()
}
