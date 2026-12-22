package claudecode

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
)

// LeastVersion is the oldest Claude Code gradus accepts: the one its lock was probed on. There is
// no upper bound: the check of the init event is what holds a later one (entry 27).
const LeastVersion = "2.1.331"

// builtinPlugins are the plugins Claude Code loads by itself, which the check of init was written
// against, each named: a plugin may bring hooks, which run commands without a call of a tool, so
// any other one stops the call (entry 27).
var builtinPlugins = []string{
	"cc-plugin-agents-md",
	"cc-plugin-flag",
	"cc-plugin-flag-gate",
	"cc-plugin-plugin-authoring",
	"cc-plugin-privacy",
	"cc-plugin-verbs",
}

// A message Claude Code writes itself, about an error, rather than the model: it names the error
// (notSignedIn when it has no sign-in), is marked an error of the API, or names no model but
// synthetic.
const (
	notSignedIn = "authentication_failed"
	synthetic   = "<synthetic>"
)

// serverName is the name gradus's MCP server is given in the configuration Claude Code reads, by
// which it lists the server and names its tools, toolPrefix's; connected is the status of a
// server it reached.
const (
	serverName = "gradus"
	toolPrefix = "mcp__" + serverName + "__"
	connected  = "connected"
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

	// assistant, and user, whose message gives the results of the calls of tools
	Message *struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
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

	// result: the tokens of the whole call, by the model — Claude Code may call another than the
	// one it names, for a task of its own —, or, from a version that gives no such list, in all.
	IsError    bool                  `json:"is_error"`
	Result     string                `json:"result"`
	ModelUsage map[string]modelUsage `json:"modelUsage"`
	Usage      *struct {
		Input      int64 `json:"input_tokens"`
		Output     int64 `json:"output_tokens"`
		CacheRead  int64 `json:"cache_read_input_tokens"`
		CacheWrite int64 `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

// modelUsage is the tokens a model took in a call, as the result gives them.
type modelUsage struct {
	Input      int64 `json:"inputTokens"`
	Output     int64 `json:"outputTokens"`
	CacheRead  int64 `json:"cacheReadInputTokens"`
	CacheWrite int64 `json:"cacheCreationInputTokens"`
}

type named struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// block is a block of a message: a text, a call of a tool the model made — its id, its name and its
// input —, or the result of one — the id of its call, the content, a text or a list of blocks, and
// whether it is an error.
type block struct {
	Type string `json:"type"`
	Text string `json:"text"`

	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`

	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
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
	// tools are the names of gradus's tools the model is given, as the request names them.
	tools []string
	// checked is an init event seen and found to hold nothing but gradus's.
	checked bool
	// ended is a result seen, and err what it, or a message before it, said of the call.
	ended bool
	err   error
	// said is a message or a call of a tool the model gave: a call with neither is no answer.
	said bool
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
		if err := checkInit(l, s.tools); err != nil {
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
	case "user":
		if !s.checked {
			return early()
		}
		s.results(l)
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

// message gives a message of the model in the order of its blocks: its text up to each call of a
// tool, as Message, then the call, as ToolUse, by the name gradus gave the tool. A text of spaces
// alone is no text. A message Claude Code wrote itself, about an error, is not the model's, and
// says how the call went instead.
func (s *stream) message(l line) {
	own := l.Error != "" || l.APIMessage
	var content []block
	if l.Message != nil {
		own = own || l.Message.Model == synthetic
		content = blocks(l.Message.Content)
	}
	var text strings.Builder
	switch {
	case l.Error == notSignedIn:
		s.fail(provider.ErrNotSignedIn)
		return
	case own:
		for _, b := range content {
			if b.Type == "text" {
				text.WriteString(b.Text)
			}
		}
		detail := strings.TrimPrefix(l.Error+": "+text.String(), ": ")
		s.fail(&provider.FailedError{Detail: detail})
		return
	}
	say := func() {
		if strings.TrimSpace(text.String()) != "" {
			s.said = true
			s.emit(provider.Message{Text: text.String()})
		}
		text.Reset()
	}
	for _, b := range content {
		switch b.Type {
		case "text":
			text.WriteString(b.Text)
		case "tool_use":
			say()
			s.said = true
			s.emit(provider.ToolUse{ID: b.ID, Name: strings.TrimPrefix(b.Name, toolPrefix), Input: b.Input})
		}
	}
	say()
}

// results gives the results of the calls of tools that a message of the user's side holds, each
// under the id of its call: what gradus's server answered, or what Claude Code said instead of
// calling it.
func (s *stream) results(l line) {
	if l.Message == nil {
		return
	}
	for _, b := range blocks(l.Message.Content) {
		if b.Type == "tool_result" {
			s.emit(provider.ToolResult{ID: b.ToolUseID, Text: resultText(b.Content), Failed: b.IsError})
		}
	}
}

// blocks are the blocks of a message's content; a content that is a text alone, as a prompt's may
// be, has none.
func blocks(content json.RawMessage) []block {
	var out []block
	if json.Unmarshal(content, &out) != nil {
		return nil
	}
	return out
}

// resultText is the text of a result's content: a text, or the texts of its blocks, a line each.
func resultText(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var parts []string
	for _, b := range blocks(content) {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// result is the end of the call, as Claude Code says it went, and the tokens it took, if it says them.
func (s *stream) result(l line) {
	s.ended = true
	if usage, ok := usageOf(l); ok {
		s.emit(usage)
	}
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
	case !s.said:
		s.fail(&provider.FailedError{Detail: "the model answered with no text"})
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

// checkInit holds the lock of entry 27: the version gradus accepts; the tools of the model exactly
// gradus's tools, named, by its MCP server, mcp__gradus__<tool>; that server alone, and connected
// — or no tool and no server at all, for a request with no tool —; and no plugin but the built-in
// ones named.
func checkInit(l line, tools []string) error {
	if err := checkVersion(l.Version); err != nil {
		return err
	}
	want := make([]string, len(tools))
	for i, name := range tools {
		want[i] = toolPrefix + name
	}
	if l.Tools == nil {
		return &provider.LockError{Reason: "Claude Code did not list the model's tools"}
	}
	if extra := missing(*l.Tools, want); len(extra) > 0 {
		return &provider.LockError{Reason: "Claude Code offers the model tools that are not gradus's: " + strings.Join(extra, ", ")}
	}
	if err := checkServers(l.MCPServers, len(want) > 0); err != nil {
		return err
	}
	if lacking := missing(want, *l.Tools); len(lacking) > 0 {
		return &provider.LockError{Reason: "Claude Code does not offer the model gradus's tools: " + strings.Join(lacking, ", ")}
	}
	if l.Plugins == nil {
		return &provider.LockError{Reason: "Claude Code did not list its plugins"}
	}
	for _, p := range *l.Plugins {
		if !slices.Contains(builtinPlugins, p.Name) || p.Source != p.Name+"@builtin" {
			return &provider.LockError{Reason: fmt.Sprintf("Claude Code loaded a plugin gradus does not know: %s (%s)", p.Name, p.Source)}
		}
	}
	return nil
}

// checkServers holds the MCP servers: gradus's alone, connected, when the model is given its
// tools, and none otherwise.
func checkServers(servers *[]named, gradus bool) error {
	if servers == nil {
		return &provider.LockError{Reason: "Claude Code did not list its MCP servers"}
	}
	var others []string
	ours := 0
	for _, server := range *servers {
		if gradus && server.Name == serverName {
			ours++
			if server.Status != connected {
				return &provider.LockError{Reason: fmt.Sprintf("gradus's MCP server is %q in Claude Code, not %s", server.Status, connected)}
			}
			continue
		}
		others = append(others, server.Name)
	}
	switch {
	case len(others) > 0 && !gradus:
		return &provider.LockError{Reason: "Claude Code started MCP servers for a call with no tools: " + strings.Join(others, ", ")}
	case len(others) > 0:
		return &provider.LockError{Reason: "Claude Code started MCP servers that are not gradus's: " + strings.Join(others, ", ")}
	case gradus && ours == 0:
		return &provider.LockError{Reason: "Claude Code did not start gradus's MCP server"}
	case gradus && ours > 1:
		return &provider.LockError{Reason: fmt.Sprintf("Claude Code lists gradus's MCP server %d times, not once", ours)}
	}
	return nil
}

// missing are the names of have that want lacks, in the order of have.
func missing(have, want []string) []string {
	var out []string
	for _, name := range have {
		if !slices.Contains(want, name) {
			out = append(out, name)
		}
	}
	return out
}

// checkVersion refuses a version older than LeastVersion, or one that cannot be read.
func checkVersion(version string) error {
	got, ok := parseVersion(version)
	if !ok {
		return &provider.LockError{Reason: fmt.Sprintf("Claude Code did not say its version: %q", version)}
	}
	least, _ := parseVersion(LeastVersion)
	if engine.Older(got, least) {
		return &provider.TooOldError{Version: version, Least: LeastVersion}
	}
	return nil
}

// parseVersion reads the three numbers that begin a version, such as 2.1.331 of
// "2.1.331 (Claude Code)".
func parseVersion(version string) ([]int, bool) {
	return engine.ParseVersion(version)
}

// usageOf is the tokens of the call a result gives: those of each model it lists, added, or else
// its usage in all; none if it gives neither.
func usageOf(l line) (provider.Usage, bool) {
	if len(l.ModelUsage) > 0 {
		var all provider.Usage
		for _, m := range l.ModelUsage {
			all = all.Add(provider.Usage{Input: m.Input, Output: m.Output, CacheRead: m.CacheRead, CacheWrite: m.CacheWrite})
		}
		return all, true
	}
	if l.Usage != nil {
		u := l.Usage
		return provider.Usage{Input: u.Input, Output: u.Output, CacheRead: u.CacheRead, CacheWrite: u.CacheWrite}, true
	}
	return provider.Usage{}, false
}
