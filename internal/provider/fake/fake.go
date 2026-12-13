// Package fake is a provider for the tests: it gives the events and the end it is told to, and
// keeps the requests it was called with, so that what calls the model is tested with no network
// and no model.
package fake

import (
	"context"
	"sync"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Name is the fake provider's name.
const Name = "fake"

// Provider gives every call Events, in order, and ends it with Err. If Hold is set, a call waits
// after its events: it ends with Err once Hold is closed, or with ctx's error once ctx is done.
//
// With RunTools, each ToolUse of Events is followed by its result as the request's tool of its
// name gives it, as an API's loop runs the tools, so that the tools' own Run is what a test sees;
// a tool the request does not have gives a result that fails. After, if set, is given the results
// of the tools so far once Events are given, and its events follow, their tools run too: a call of
// a tool may name what an earlier result said, as a run's id.
type Provider struct {
	Events   []provider.Event
	After    func([]provider.ToolResult) []provider.Event
	Err      error
	Hold     <-chan struct{}
	RunTools bool

	mu       sync.Mutex
	requests []provider.Request
}

var _ provider.Provider = (*Provider)(nil)

// Name is "fake".
func (p *Provider) Name() string {
	return Name
}

// Call keeps the request, gives its events and ends as the provider is told.
func (p *Provider) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	p.mu.Lock()
	p.requests = append(p.requests, req)
	p.mu.Unlock()
	if err := req.Check(); err != nil {
		return err
	}
	var results []provider.ToolResult
	give := func(events []provider.Event) error {
		for _, event := range events {
			if err := ctx.Err(); err != nil {
				return err
			}
			emit(event)
			if use, ok := event.(provider.ToolUse); ok && p.RunTools {
				result := run(ctx, req.Tools, use)
				results = append(results, result)
				emit(result)
			}
		}
		return nil
	}
	if err := give(p.Events); err != nil {
		return err
	}
	if p.After != nil {
		if err := give(p.After(results)); err != nil {
			return err
		}
	}
	if p.Hold != nil {
		select {
		case <-p.Hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return p.Err
}

// Requests are the requests of the calls so far, in the order they came.
func (p *Provider) Requests() []provider.Request {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]provider.Request(nil), p.requests...)
}

// run is the result of the call of a tool: the request's tool's, or one that fails.
func run(ctx context.Context, tools []provider.Tool, use provider.ToolUse) provider.ToolResult {
	for _, tool := range tools {
		if tool.Name == use.Name {
			text, failed := tool.Run(ctx, use.Input)
			return provider.ToolResult{ID: use.ID, Text: text, Failed: failed}
		}
	}
	return provider.ToolResult{ID: use.ID, Text: "there is no tool " + use.Name, Failed: true}
}
