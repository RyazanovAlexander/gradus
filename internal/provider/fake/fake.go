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
type Provider struct {
	Events []provider.Event
	Err    error
	Hold   <-chan struct{}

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
	for _, event := range p.Events {
		if err := ctx.Err(); err != nil {
			return err
		}
		emit(event)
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
