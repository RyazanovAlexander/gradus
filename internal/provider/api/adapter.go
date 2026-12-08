package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Config is what a call of an adapter is made with; a zero field takes its default.
type Config struct {
	// BaseURL is where the API is, the address before the format's path: by default the
	// adapter's own.
	BaseURL string
	// Model is the model asked for, by the provider's name of it.
	Model string
	// Key is the key sent in the format's header; "" sends none, as a local model needs.
	Key string
	// Client sends the requests: by default Client, which follows no redirect.
	Client *http.Client
	// Timeout is how long a call may take: by default DefaultTimeout.
	Timeout time.Duration
}

// Adapter is what an adapter of an API calls with: where its requests go, the model, the key, the
// client and the time a call may take.
type Adapter struct {
	URL     string
	Model   string
	Key     string
	Client  *http.Client
	Timeout time.Duration
}

// NewAdapter is the adapter as config reaches it: the base URL, or base if it names none, with the
// format's path after it, and the defaults of a zero field.
func NewAdapter(config Config, base, path string) Adapter {
	a := Adapter{URL: config.BaseURL, Model: config.Model, Key: config.Key, Client: config.Client, Timeout: config.Timeout}
	if a.URL == "" {
		a.URL = base
	}
	a.URL = strings.TrimSuffix(a.URL, "/") + path
	if a.Client == nil {
		a.Client = Client()
	}
	if a.Timeout <= 0 {
		a.Timeout = DefaultTimeout
	}
	return a
}

// Run is a call of the adapter: the request checked, then gradus's own loop, Loop, over the
// conversation the format puts together from it, within the adapter's time. A call that outlived
// it ends with provider.ErrTimeout; one whose ctx ended, with ctx's error.
func (a Adapter) Run(ctx context.Context, req provider.Request, conversation func(provider.Request) Format, emit func(provider.Event)) error {
	if err := req.Check(); err != nil {
		return err
	}
	limited, cancel := context.WithTimeoutCause(ctx, a.Timeout, provider.ErrTimeout)
	defer cancel()
	err := Loop(limited, req, conversation(req), emit)
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(context.Cause(limited), provider.ErrTimeout):
		return provider.ErrTimeout
	}
	return err
}
