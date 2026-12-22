package toolserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// connect serves the tools in memory and gives a client's session of them.
func connect(t *testing.T, tools []provider.Tool) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	serverSide, clientSide := mcp.NewInMemoryTransports()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, tools, serverSide) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil)
	session, err := client.Connect(ctx, clientSide, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		cancel()
		if err := <-served; err != nil && !errors.Is(err, context.Canceled) {
			t.Errorf("the server ended with %v", err)
		}
	})
	return session
}

func TestTheClientSeesTheToolsWithTheirSchemas(t *testing.T) {
	tools := widget.Tools([]string{kittest.ID})
	session := connect(t, tools)
	if got := session.InitializeResult().ServerInfo.Name; got != Name {
		t.Errorf("the server is %q, want %q", got, Name)
	}
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Tools) != len(tools) {
		t.Fatalf("listed %d tools, want %d", len(listed.Tools), len(tools))
	}
	byName := map[string]*mcp.Tool{}
	for _, tool := range listed.Tools {
		byName[tool.Name] = tool
	}
	for _, want := range tools {
		got, ok := byName[want.Name]
		if !ok {
			t.Errorf("%s is not listed", want.Name)
			continue
		}
		if got.Description != want.Description {
			t.Errorf("%s is described as %q, want %q", want.Name, got.Description, want.Description)
		}
		schema, err := json.Marshal(got.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		if !sameJSON(t, schema, want.Schema) {
			t.Errorf("the schema of %s is %s, want %s", want.Name, schema, want.Schema)
		}
	}
}

func TestACallIsGivenTheToolsResult(t *testing.T) {
	session := connect(t, widget.Tools([]string{kittest.ID}))
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      widget.Text,
		Arguments: map[string]any{"title": "Что вы уже писали на Go?"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError || text(t, result) != "The field is shown to the learner. Their answer comes as a later turn of theirs." {
		t.Errorf("the result is %+v, %q", result.IsError, text(t, result))
	}
}

func TestAnInputTheSchemaRefusesIsAnErrorOfTheTool(t *testing.T) {
	session := connect(t, widget.Tools([]string{kittest.ID}))
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      widget.Text,
		Arguments: map[string]any{"title": " ", "extra": 1},
	})
	if err != nil {
		t.Fatalf("a refused input is no fault of the protocol: %v", err)
	}
	if !result.IsError || !strings.HasPrefix(text(t, result), "Nothing is shown: ") {
		t.Errorf("the result is %+v, %q", result.IsError, text(t, result))
	}
}

func TestTheToolsRunIsGivenTheInputAsItCame(t *testing.T) {
	var got json.RawMessage
	tool := provider.Tool{
		Name:   "echo",
		Schema: json.RawMessage(`{"type":"object"}`),
		Run: func(_ context.Context, input json.RawMessage) (string, bool) {
			got = input
			return "seen", false
		},
	}
	session := connect(t, []provider.Tool{tool})
	if _, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "echo", Arguments: map[string]any{"a": []int{1, 2}}}); err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, got, json.RawMessage(`{"a":[1,2]}`)) {
		t.Errorf("Run was given %s", got)
	}
}

// TestTheToolsRunEndsWithItsRequest: a tool runs in the context of its request, which ends when the
// engine cancels the call of the tool or is gone, so that a command it runs does not outlive it.
func TestTheToolsRunEndsWithItsRequest(t *testing.T) {
	started, ended := make(chan struct{}), make(chan error, 1)
	tool := provider.Tool{
		Name:   "wait",
		Schema: json.RawMessage(`{"type":"object"}`),
		Run: func(ctx context.Context, _ json.RawMessage) (string, bool) {
			close(started)
			select {
			case <-ctx.Done():
				ended <- ctx.Err()
			case <-time.After(10 * time.Second):
				ended <- nil
			}
			return "ended", true
		},
	}
	session := connect(t, []provider.Tool{tool})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _, _ = session.CallTool(ctx, &mcp.CallToolParams{Name: "wait", Arguments: map[string]any{}}) }()
	<-started
	cancel()
	if err := <-ended; err == nil {
		t.Error("the tool ran on after its call was cancelled")
	}
}

func text(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) != 1 {
		t.Fatalf("the result has %d parts, want 1", len(result.Content))
	}
	content, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("the result is %T, not a text", result.Content[0])
	}
	return content.Text
}

func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	ja, _ := json.Marshal(x)
	jb, _ := json.Marshal(y)
	return string(ja) == string(jb)
}
