package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/route"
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
	s := serve(t, serverArgs(newCourse(t, false)))
	if names := s.tools(); !slices.Equal(names, chat()) {
		t.Errorf("the tools are %q, want %q", names, chat())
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
	s := serve(t, serverArgs(newCourse(t, true)))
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
	return toolset.ServerArgs(folder, call, "")
}
