package toolserver

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// wire is the engine's end of a session, on which a test sends messages in an order of its own: the
// client of the SDK gives none to calls made at once.
type wire struct {
	conn mcp.Connection
}

// dial serves the tools in memory and gives the engine's end of a session that has begun.
func dial(t *testing.T, tools []provider.Tool) wire {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	serverSide, clientSide := mcp.NewInMemoryTransports()
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = Serve(ctx, tools, serverSide)
	}()
	conn, err := clientSide.Connect(ctx)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
		cancel()
		<-served
	})
	w := wire{conn}
	if err := w.send(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.answered(); err != nil {
		t.Fatal(err)
	}
	if err := w.send(0, "notifications/initialized", `{}`); err != nil {
		t.Fatal(err)
	}
	return w
}

// send sends a request with the id, or a notification for 0.
func (w wire) send(id int, method, params string) error {
	message := map[string]any{"jsonrpc": "2.0", "method": method, "params": json.RawMessage(params)}
	if id != 0 {
		message["id"] = id
	}
	raw, err := json.Marshal(message)
	if err != nil {
		return err
	}
	decoded, err := jsonrpc.DecodeMessage(raw)
	if err != nil {
		return err
	}
	return w.conn.Write(context.Background(), decoded)
}

// call sends a call of the tool, whose input is {"n": n}.
func (w wire) call(id int, tool string, n int) error {
	return w.send(id, "tools/call", fmt.Sprintf(`{"name":%q,"arguments":{"n":%d}}`, tool, n))
}

// answered is the id of the next answer.
func (w wire) answered() (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	message, err := w.conn.Read(ctx)
	if err != nil {
		return nil, err
	}
	response, ok := message.(*jsonrpc.Response)
	if !ok {
		return nil, fmt.Errorf("the server sent %T, not an answer", message)
	}
	return response.ID.Raw(), nil
}

// tool is a tool of the name whose Run is given the n of its input.
func tool(name string, run func(ctx context.Context, n int)) provider.Tool {
	return provider.Tool{
		Name:   name,
		Schema: json.RawMessage(`{"type":"object"}`),
		Run: func(ctx context.Context, raw json.RawMessage) (string, bool) {
			var in struct{ N int }
			if err := json.Unmarshal(raw, &in); err != nil {
				return err.Error(), true
			}
			run(ctx, in.N)
			return "done", false
		},
	}
}

// TestACallWaitsForTheOneBeforeIt: two calls of one turn sent at once, as an engine may, are run one
// after the other, so that the second acts on what the first left.
func TestACallWaitsForTheOneBeforeIt(t *testing.T) {
	second := make(chan struct{})
	at := make(chan string, 2)
	w := dial(t, []provider.Tool{
		tool("first", func(context.Context, int) {
			select {
			case <-second:
				at <- "the second began while the first ran"
			case <-time.After(200 * time.Millisecond):
				at <- "the first ran alone"
			}
		}),
		tool("second", func(context.Context, int) { close(second) }),
	})
	for i, name := range []string{"first", "second"} {
		if err := w.call(i+2, name, 0); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, err := w.answered(); err != nil {
			t.Fatal(err)
		}
	}
	if got := <-at; got != "the first ran alone" {
		t.Error(got)
	}
}

// TestCallsRunInTheOrderTheyCame: calls sent one right after another are run and answered in that
// order, those of a tool that is not there among them, which are refused and hold nothing.
func TestCallsRunInTheOrderTheyCame(t *testing.T) {
	const calls = 50
	for round := range 20 {
		var mu sync.Mutex
		var ran []int
		w := dial(t, []provider.Tool{tool("count", func(_ context.Context, n int) {
			mu.Lock()
			defer mu.Unlock()
			ran = append(ran, n)
		})})
		sent := make(chan error, 1)
		var want []int
		for n := range calls {
			if n%7 != 3 {
				want = append(want, n)
			}
		}
		go func() {
			for n := range calls {
				name := "count"
				if n%7 == 3 {
					name = "nothing"
				}
				if err := w.call(n+2, name, n); err != nil {
					sent <- err
					return
				}
			}
			sent <- nil
		}()
		for range calls {
			if _, err := w.answered(); err != nil {
				t.Fatal(err)
			}
		}
		if err := <-sent; err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		got := slices.Clone(ran)
		mu.Unlock()
		if !slices.Equal(got, want) {
			t.Fatalf("round %d: the calls ran as %v, want %v", round, got, want)
		}
	}
}

// TestACallCancelledWhileItWaitsIsNotRun: the engine cancels a call that waits for the one before it:
// it is not run, the one before it goes on, and the one after it still waits for that one.
func TestACallCancelledWhileItWaitsIsNotRun(t *testing.T) {
	began, release := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	var ran []string
	note := func(what string) {
		mu.Lock()
		defer mu.Unlock()
		ran = append(ran, what)
	}
	w := dial(t, []provider.Tool{
		tool("long", func(ctx context.Context, _ int) {
			close(began)
			select {
			case <-release:
				note("long")
			case <-ctx.Done():
				note("long, cancelled")
			}
		}),
		tool("short", func(_ context.Context, n int) { note(fmt.Sprintf("short %d", n)) }),
	})
	if err := w.call(2, "long", 0); err != nil {
		t.Fatal(err)
	}
	<-began
	for _, n := range []int{1, 2} {
		if err := w.call(n+2, "short", n); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.send(0, "notifications/cancelled", `{"requestId":3}`); err != nil {
		t.Fatal(err)
	}
	// The cancelled call is answered first, while the long one runs still.
	if id, err := w.answered(); err != nil || fmt.Sprint(id) != "3" {
		t.Fatalf("the first answer is that of %v, %v, want the cancelled call's", id, err)
	}
	// Were the last call let go by the cancelled one, it would have run by now.
	time.Sleep(50 * time.Millisecond)
	close(release)
	for _, want := range []string{"2", "4"} {
		if id, err := w.answered(); err != nil || fmt.Sprint(id) != want {
			t.Fatalf("the next answer is that of %v, %v, want %s", id, err, want)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(ran, ", "); got != "long, short 2" {
		t.Errorf("what ran is %q", got)
	}
}
