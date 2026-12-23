package toolserver

import (
	"context"
	"slices"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// callMethod is the method of a request that calls a tool.
const callMethod = "tools/call"

// queue is the calls of tools the engine sent and was not answered yet, in the order they came: one
// is run at a time, the first (DECISIONS.md, entry 27). The SDK hands each request to a goroutine of
// its own, which keeps no order of them, so a lock around the tools alone would let a later call by.
//
// A call leaves the queue with its answer, not with the end of its tool: one the SDK refuses, of a
// tool that is not there say, runs none, and is answered all the same.
type queue struct {
	mu    sync.Mutex
	calls []*place
}

// place is the place of a call in the queue; first is closed once it is the first.
type place struct {
	id    jsonrpc.ID
	first chan struct{}
}

// at is the index of the call in the queue, -1 if it is not in it; q's lock is held.
func (q *queue) at(id jsonrpc.ID) int {
	return slices.IndexFunc(q.calls, func(p *place) bool { return p.id == id })
}

// came puts the call at the end of the queue. An id of a call not answered yet, which the SDK
// refuses, takes no second place.
func (q *queue) came(id jsonrpc.ID) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.at(id) >= 0 {
		return
	}
	p := &place{id: id, first: make(chan struct{})}
	q.calls = append(q.calls, p)
	if len(q.calls) == 1 {
		close(p.first)
	}
}

// wait waits until the call is the first of the queue, or gives why ctx ended: a call cancelled
// before its turn is not run.
func (q *queue) wait(ctx context.Context, id jsonrpc.ID) error {
	q.mu.Lock()
	i := q.at(id)
	if i < 0 {
		q.mu.Unlock()
		return ctx.Err()
	}
	first := q.calls[i].first
	q.mu.Unlock()
	select {
	case <-first:
	case <-ctx.Done():
	}
	return ctx.Err()
}

// answered takes the call out of the queue, wherever it stands, and lets the next one go if it was
// the first.
func (q *queue) answered(id jsonrpc.ID) {
	q.mu.Lock()
	defer q.mu.Unlock()
	i := q.at(id)
	if i < 0 {
		return
	}
	q.calls = slices.Delete(q.calls, i, i+1)
	if i == 0 && len(q.calls) > 0 {
		close(q.calls[0].first)
	}
}

// ordered is a transport whose connection keeps the queue: the one place where the calls are seen in
// the order they came, before the SDK parts them.
type ordered struct {
	mcp.Transport
	queue *queue
}

func (t ordered) Connect(ctx context.Context) (mcp.Connection, error) {
	conn, err := t.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return orderedConn{conn, t.queue}, nil
}

type orderedConn struct {
	mcp.Connection
	queue *queue
}

func (c orderedConn) Read(ctx context.Context) (jsonrpc.Message, error) {
	message, err := c.Connection.Read(ctx)
	if err != nil {
		return message, err
	}
	if request, ok := message.(*jsonrpc.Request); ok && request.IsCall() && request.Method == callMethod {
		c.queue.came(request.ID)
	}
	return message, nil
}

func (c orderedConn) Write(ctx context.Context, message jsonrpc.Message) error {
	err := c.Connection.Write(ctx, message)
	// An answer that could not be written ends the session; its call holds no other either way.
	if response, ok := message.(*jsonrpc.Response); ok {
		c.queue.answered(response.ID)
	}
	return err
}
