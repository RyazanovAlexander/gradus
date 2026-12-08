package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// TestTheSubcommandServesTheToolsOfTheChat speaks MCP to gradus mcp as Claude Code does, a line of
// JSON-RPC at a time, and closes its stdin at the end.
func TestTheSubcommandServesTheToolsOfTheChat(t *testing.T) {
	stdinReader, stdinWriter := io.Pipe()
	stdoutReader, stdoutWriter := io.Pipe()
	var stderr bytes.Buffer
	code := make(chan int, 1)
	go func() {
		code <- serveTools(context.Background(), nil, stdinReader, stdoutWriter, &stderr)
		_ = stdoutWriter.Close()
	}()
	replies := bufio.NewScanner(stdoutReader)
	replies.Buffer(nil, 1<<20)
	send := func(line string) {
		t.Helper()
		if _, err := io.WriteString(stdinWriter, line+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	reply := func() map[string]json.RawMessage {
		t.Helper()
		if !replies.Scan() {
			t.Fatalf("no reply; stderr: %s", stderr.String())
		}
		var r map[string]json.RawMessage
		if err := json.Unmarshal(replies.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r["error"] != nil {
			t.Fatalf("an error: %s", r["error"])
		}
		return r
	}

	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"claude-code","version":"2.1.331"}}}`)
	var initialized struct {
		ServerInfo struct{ Name string } `json:"serverInfo"`
	}
	if err := json.Unmarshal(reply()["result"], &initialized); err != nil || initialized.ServerInfo.Name != "gradus" {
		t.Fatalf("the server is %+v, %v", initialized, err)
	}
	send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	send(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	var listed struct {
		Tools []struct{ Name string } `json:"tools"`
	}
	if err := json.Unmarshal(reply()["result"], &listed); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
	}
	var want []string
	for _, tool := range widget.Tools() {
		want = append(want, tool.Name)
	}
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("the tools are %q, want %q", names, want)
	}
	send(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ask_text","arguments":{"title":"Что вы писали на Go?"}}}`)
	var called struct {
		IsError bool `json:"isError"`
		Content []struct{ Text string }
	}
	if err := json.Unmarshal(reply()["result"], &called); err != nil || called.IsError || len(called.Content) != 1 ||
		!strings.HasPrefix(called.Content[0].Text, "The field is shown") {
		t.Errorf("the call gave %+v, %v", called, err)
	}

	_ = stdinWriter.Close()
	select {
	case c := <-code:
		if c != exitOK {
			t.Errorf("the exit code is %d, want 0; stderr: %s", c, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("gradus mcp did not end when its stdin closed")
	}
}

func TestTheSubcommandTakesNoArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := serveTools(context.Background(), []string{"-port", "1"}, strings.NewReader(""), &stdout, &stderr); code != exitUsage {
		t.Errorf("the exit code is %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr.String(), "takes no arguments") || stdout.Len() > 0 {
		t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}
