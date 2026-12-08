package claudecode

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// LeastVersion is the oldest Claude Code gradus accepts: the one its lock was probed on. There is
// no upper bound: the check of the init event is what holds a later one (entry 27).
const LeastVersion = "2.1.331"

// builtinPlugins are the plugins Claude Code loads by itself, which the check of init was written
// against, each named: a plugin may bring hooks, which run commands without a call of a tool, so
// any other one stops the call (entry 27).
var builtinPlugins = []string{
	"cc-plugin-agents-md",
	"cc-plugin-plugin-authoring",
	"cc-plugin-privacy",
}

// A message Claude Code writes itself, about an error, rather than the model: it names the error
// (notSignedIn when it has no sign-in), is marked an error of the API, or names no model but
// synthetic.
const (
	notSignedIn = "authentication_failed"
	synthetic   = "<synthetic>"
)

// line is what gradus takes of a line of Claude Code's stream-json: the fields of the events it
// reads, each event filling its own. What else a line holds is not read.
type line struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`

	// system/init. A list that is not there is nil, and not empty: the check cannot be made.
	Version    string       `json:"claude_code_version"`
	Model      string       `json:"model"`
	Tools      *[]string    `json:"tools"`
	MCPServers *[]named     `json:"mcp_servers"`
	Plugins    *[]plugin    `json:"plugins"`
	Event      *streamEvent `json:"event"`

	// assistant
	Message *struct {
		Model   string `json:"model"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"message"`
	Error      string `json:"error"`
	APIMessage bool   `json:"is_api_error_message"`

	// rate_limit_event
	RateLimit *struct {
		Status  string `json:"status"`
		Windows map[string]struct {
			Utilization float64 `json:"utilization"`
			ResetsAt    int64   `json:"resetsAt"`
		} `json:"unifiedWindows"`
	} `json:"rate_limit_info"`

	// result
	IsError bool   `json:"is_error"`
	Result  string `json:"result"`
}

type named struct {
	Name string `json:"name"`
}

type plugin struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

// streamEvent is an event of the model's own stream, which Claude Code passes on as it comes.
type streamEvent struct {
	Type  string `json:"type"`
	Delta *struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta"`
}

// stream reads the lines of a call in order and keeps how the call is going.
type stream struct {
	emit func(provider.Event)
	// checked is an init event seen and found to hold nothing but gradus's.
	checked bool
	// ended is a result seen, and err what it, or a message before it, said of the call.
	ended bool
	err   error
}

// take reads one line. A non-nil return stops the call at once: the engine showed the model
// something that is not gradus's, or wrote what gradus cannot read.
func (s *stream) take(raw []byte) error {
	var l line
	if err := json.Unmarshal(raw, &l); err != nil {
		return &provider.FailedError{Detail: fmt.Sprintf("Claude Code wrote a line that is not an event: %v", err)}
	}
	switch l.Type {
	case "system":
		if l.Subtype != "init" {
			return nil
		}
		if err := checkInit(l); err != nil {
			return err
		}
		s.checked = true
		s.emit(provider.Started{Model: l.Model, Version: l.Version})
	case "stream_event":
		if !s.checked {
			return early()
		}
		if l.Event != nil && l.Event.Type == "content_block_delta" && l.Event.Delta != nil &&
			l.Event.Delta.Type == "text_delta" && l.Event.Delta.Text != "" {
			s.emit(provider.Delta{Text: l.Event.Delta.Text})
		}
	case "assistant":
		if !s.checked {
			return early()
		}
		s.message(l)
	case "rate_limit_event":
		if l.RateLimit != nil {
			s.emit(quota(l))
		}
	case "result":
		s.result(l)
	}
	return nil
}

// early is the model's answer before an init event was checked: what it could see is not known.
func early() error {
	return &provider.LockError{Reason: "Claude Code gave the model's answer before it said what the model holds"}
}

// message gives the text of a message of the model. A message Claude Code wrote itself, about an
// error, is not the model's, and says how the call went instead.
func (s *stream) message(l line) {
	var text strings.Builder
	own := l.Error != "" || l.APIMessage
	if l.Message != nil {
		own = own || l.Message.Model == synthetic
		for _, block := range l.Message.Content {
			if block.Type == "text" {
				text.WriteString(block.Text)
			}
		}
	}
	switch {
	case l.Error == notSignedIn:
		s.fail(provider.ErrNotSignedIn)
	case own:
		detail := strings.TrimPrefix(l.Error+": "+text.String(), ": ")
		s.fail(&provider.FailedError{Detail: detail})
	case text.Len() > 0:
		s.emit(provider.Message{Text: text.String()})
	}
}

// result is the end of the call, as Claude Code says it went.
func (s *stream) result(l line) {
	s.ended = true
	switch {
	case l.Subtype == "error_max_turns":
		s.fail(provider.ErrTurns)
	case l.IsError || strings.HasPrefix(l.Subtype, "error"):
		detail := l.Result
		if detail == "" {
			detail = l.Subtype
		}
		s.fail(&provider.FailedError{Detail: detail})
	case !s.checked:
		s.fail(early())
	}
}

// fail keeps the first thing that went wrong: an error a message gave is more exact than the
// result's that follows it.
func (s *stream) fail(err error) {
	if s.err == nil {
		s.err = err
	}
}

// quota is the share of the subscription a rate_limit_event gives, its windows in order of name. A
// window that says no time of its reset has none, not the start of 1970.
func quota(l line) provider.Quota {
	q := provider.Quota{Status: l.RateLimit.Status}
	for name, w := range l.RateLimit.Windows {
		window := provider.Window{Name: name, Used: w.Utilization}
		if w.ResetsAt != 0 {
			window.ResetsAt = time.Unix(w.ResetsAt, 0)
		}
		q.Windows = append(q.Windows, window)
	}
	slices.SortFunc(q.Windows, func(a, b provider.Window) int { return strings.Compare(a.Name, b.Name) })
	return q
}

// checkInit holds the lock of entry 27: the version gradus accepts, no tool, no MCP server, and no
// plugin but the built-in ones named.
func checkInit(l line) error {
	if err := checkVersion(l.Version); err != nil {
		return err
	}
	switch {
	case l.Tools == nil:
		return &provider.LockError{Reason: "Claude Code did not list the model's tools"}
	case len(*l.Tools) > 0:
		return &provider.LockError{Reason: "Claude Code offers the model tools that are not gradus's: " + strings.Join(*l.Tools, ", ")}
	case l.MCPServers == nil:
		return &provider.LockError{Reason: "Claude Code did not list its MCP servers"}
	case len(*l.MCPServers) > 0:
		names := make([]string, 0, len(*l.MCPServers))
		for _, server := range *l.MCPServers {
			names = append(names, server.Name)
		}
		return &provider.LockError{Reason: "Claude Code started MCP servers that are not gradus's: " + strings.Join(names, ", ")}
	case l.Plugins == nil:
		return &provider.LockError{Reason: "Claude Code did not list its plugins"}
	}
	for _, p := range *l.Plugins {
		if !slices.Contains(builtinPlugins, p.Name) || p.Source != p.Name+"@builtin" {
			return &provider.LockError{Reason: fmt.Sprintf("Claude Code loaded a plugin gradus does not know: %s (%s)", p.Name, p.Source)}
		}
	}
	return nil
}

// checkVersion refuses a version older than LeastVersion, or one that cannot be read.
func checkVersion(version string) error {
	got, ok := parseVersion(version)
	if !ok {
		return &provider.LockError{Reason: fmt.Sprintf("Claude Code did not say its version: %q", version)}
	}
	least, _ := parseVersion(LeastVersion)
	if slices.Compare(got, least) < 0 {
		return &provider.TooOldError{Version: version, Least: LeastVersion}
	}
	return nil
}

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

// parseVersion reads the three numbers that begin a version, such as 2.1.331 of
// "2.1.331 (Claude Code)".
func parseVersion(version string) ([]int, bool) {
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(version))
	if match == nil {
		return nil, false
	}
	numbers := make([]int, 3)
	for i, digits := range match[1:] {
		n, err := strconv.Atoi(digits)
		if err != nil {
			return nil, false
		}
		numbers[i] = n
	}
	return numbers, true
}
