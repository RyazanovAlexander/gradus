// Package api is what gradus's adapters of a model's HTTP API share (DECISIONS.md, entry 27): the
// request sent, the server-sent events of its stream read, a refusal or a failed connection told
// as an error of package provider, and the conversation put into the messages of a format.
//
// Nothing here reads the environment: the key and the base URL are given by whoever makes the
// adapter, and gradus names the one variable the key comes from, KeyEnv.
package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// KeyEnv is the environment variable gradus takes the key of an API from: one for whichever
// provider a run of gradus calls, so that the key goes only to the base URL of that run.
const KeyEnv = "GRADUS_API_KEY"

// DefaultTimeout is how long a call may take, as long as an engine's (entry 27).
const DefaultTimeout = 5 * time.Minute

const (
	// maxLine is the longest line of a stream gradus reads: one event, a piece of the text.
	maxLine = 1 << 20
	// maxBody is how much of a refusal's body gradus reads for what the server said.
	maxBody = 64 << 10
	// maxDetail is how much of what the server said a failure keeps.
	maxDetail = 1 << 10
)

// Client is the client an adapter sends its requests with: one that follows no redirect, so that
// no key is sent anywhere but to the base URL the learner named — Go's own client would send it
// on to plain http on the same host, and a refused redirect says where it led.
func Client() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

// Post is a request of a call: where it goes, the format's headers, the key among them, the key
// itself — so that what a server says is never written with it —, and the body, sent as JSON.
type Post struct {
	URL    string
	Header http.Header
	Key    string
	Body   any
}

// Send posts the request and returns the response whose status is a success, with its stream to
// read. Otherwise it returns an error of package provider: ErrUnreachable for a server that could
// not be connected to, ErrUnauthorized and ErrRateLimited for those refusals, a FailedError for
// any other and for a success that is no stream of events. ctx's own error is not told apart from
// them: the caller checks ctx.
func Send(ctx context.Context, client *http.Client, p Post) (*http.Response, error) {
	body, err := json.Marshal(p.Body)
	if err != nil {
		return nil, fmt.Errorf("encode the request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.URL, bytes.NewReader(body))
	if err != nil {
		return nil, &provider.FailedError{Detail: "make the request: " + err.Error()}
	}
	req.Header = p.Header.Clone()
	if req.Header == nil {
		req.Header = http.Header{}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("User-Agent", "gradus")
	resp, err := client.Do(req)
	if err != nil {
		return nil, transportError(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer func() { _ = resp.Body.Close() }()
		return nil, statusError(resp, p.Key)
	}
	if media, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); media != "text/event-stream" {
		defer func() { _ = resp.Body.Close() }()
		return nil, notAStream(resp, p.Key)
	}
	return resp, nil
}

// transportError is a request that got no response: a server not connected to, through a proxy
// too, is ErrUnreachable, anything else a failure.
func transportError(err error) error {
	var (
		dns *net.DNSError
		op  *net.OpError
	)
	if errors.As(err, &dns) || errors.As(err, &op) && (op.Op == "dial" || op.Op == "proxyconnect") {
		return fmt.Errorf("%w: %w", provider.ErrUnreachable, err)
	}
	return &provider.FailedError{Detail: err.Error()}
}

// statusError is a response whose status is not a success, with what the server said in its
// body. A refusal of the key says whether one was given; a redirect, where it led.
func statusError(resp *http.Response, key string) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	detail := resp.Status
	if said := Detail(body, key); said != "" {
		detail += ": " + said
	}
	switch code := resp.StatusCode; {
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		if key == "" {
			detail += " (no key was given: " + KeyEnv + " is not set)"
		}
		return fmt.Errorf("%w: %s", provider.ErrUnauthorized, detail)
	case code == http.StatusTooManyRequests:
		return fmt.Errorf("%w: %s", provider.ErrRateLimited, detail)
	case code >= 300 && code <= 399:
		detail += " (gradus follows no redirect: name the address it leads to in -base-url"
		if to := resp.Header.Get("Location"); to != "" {
			detail += ", " + Redact(to, key)
		}
		detail += ")"
	}
	return &provider.FailedError{Detail: detail}
}

// notAStream is a success whose body is not a stream of events: a server that does not stream,
// or one that answers an error with a success.
func notAStream(resp *http.Response, key string) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	detail := fmt.Sprintf("the provider answered %s with %q, not a stream of events", resp.Status, resp.Header.Get("Content-Type"))
	if said := Detail(body, key); said != "" {
		detail += ": " + said
	}
	return &provider.FailedError{Detail: detail}
}

// Detail is what a server said in a body of an error: the message of its "error", an object as
// OpenAI, llama.cpp and Anthropic write it or a string as Ollama does, or a text that is no JSON.
// It is "" for anything else. The key, if the server echoed it, is redacted, and the text cut to
// maxDetail.
func Detail(body []byte, key string) string {
	var said string
	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		said = string(body)
	} else {
		var object struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(envelope.Error, &said) != nil && json.Unmarshal(envelope.Error, &object) == nil {
			said = object.Message
		}
	}
	return Said(said, key)
}

// Said is a text a server said as a failure keeps it: the key, if the server echoed it, redacted,
// the text made valid UTF-8 and cut to maxDetail.
func Said(text, key string) string {
	text = strings.ToValidUTF8(strings.TrimSpace(Redact(text, key)), "�")
	if len(text) > maxDetail {
		cut := maxDetail
		for !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut] + "…"
	}
	return text
}

// Redact is the text with the key, wherever it stands, replaced: what a server says goes into
// the journal, which is never rewritten, and onto the terminal.
func Redact(text, key string) string {
	if key == "" {
		return text
	}
	return strings.ReplaceAll(text, key, "[the key]")
}

// ReadEvents reads a stream of server-sent events and gives take the name and the data of each,
// as the HTML standard sets them out: lines ended by CR, LF or both, a byte order mark before the
// first ignored, the lines of "data" joined by line breaks, "event" its name, "" when unnamed, a
// line opening with a colon a comment, an event without data none. It ends at the end of the
// stream, an event cut off by it is not given, or with the first error take returns.
func ReadEvents(r io.Reader, take func(event, data string) error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64<<10), maxLine)
	scanner.Split(scanLines)
	var (
		name  string
		data  []string
		first = true
	)
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			line, first = strings.TrimPrefix(line, "\ufeff"), false
		}
		if line == "" {
			if data != nil {
				if err := take(name, strings.Join(data, "\n")); err != nil {
					return err
				}
			}
			name, data = "", nil
			continue
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "event":
			name = value
		case "data":
			data = append(data, value)
		}
	}
	return scanner.Err()
}

// scanLines splits a stream into the lines of server-sent events, each ended by CR LF, LF or CR
// alone. A CR at the end of what was read waits for the next byte, which may be its LF.
func scanLines(data []byte, atEOF bool) (int, []byte, error) {
	i := bytes.IndexAny(data, "\r\n")
	switch {
	case i < 0 && atEOF && len(data) > 0:
		return len(data), data, nil
	case i < 0:
		return 0, nil, nil
	case data[i] == '\n':
		return i + 1, data[:i], nil
	case i+1 < len(data) && data[i+1] == '\n':
		return i + 2, data[:i], nil
	case i+1 < len(data) || atEOF:
		return i + 1, data[:i], nil
	}
	return 0, nil, nil
}
