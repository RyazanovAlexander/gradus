package codex

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
)

// The items of Codex's stream the lock allows (entry 27): a message of the model, its reasoning, a
// call of a tool of gradus's server, and a warning of Codex's own. Any other item — a command, a
// change of files, a search, a plan, an agent — is a tool that is not gradus's, and stops the call.
const (
	itemMessage   = "agent_message"
	itemReasoning = "reasoning"
	itemToolCall  = "mcp_tool_call"
	itemWarning   = "error"
)

// failedStatus is the status of a call of a tool that failed: its input refused, or the call not
// made.
const failedStatus = "failed"

// resourceTools are Codex's own tools of the resources of MCP servers, which Codex gives the model
// whenever a server is configured, and which nothing switches off: they reach only gradus's, which
// serves none (entry 27). A call of one is allowed, and counts toward the calls of the call, but is
// not gradus's: it is neither written nor given back in a later call.
var resourceTools = []string{"list_mcp_resources", "list_mcp_resource_templates", "read_mcp_resource"}

// event is what gradus takes of a line of `codex exec --json`: the fields of the events it reads,
// each event filling its own. What else a line holds is not read.
type event struct {
	Type string `json:"type"`
	// error: a fault of the stream, which Codex may retry.
	Message string `json:"message"`
	// turn.failed
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
	// item.started, item.updated, item.completed
	Item *item `json:"item"`
	// turn.completed: the tokens of the turn. As OpenAI counts them, the input holds those read from
	// the cache, and those written to it.
	Usage *struct {
		Input      int64 `json:"input_tokens"`
		Cached     int64 `json:"cached_input_tokens"`
		CacheWrite int64 `json:"cache_write_input_tokens"`
		Output     int64 `json:"output_tokens"`
	} `json:"usage"`
}

// item is an item of the turn: a message of the model, its text; a call of a tool, its server, its
// tool, its input, its result's content or its error, and its status.
type item struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Text string `json:"text"`

	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	Result    *struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
	Status string `json:"status"`
}

// stream reads the lines of a call in order and keeps how the call is going.
type stream struct {
	emit func(provider.Event)
	// tools are the names of gradus's tools the model is given, as the request names them.
	tools []string
	// maxCalls is how many calls of tools the call may make.
	maxCalls int
	// started is what Started gives, once Codex has begun the call.
	started provider.Started
	// calls are the ids of the calls of tools given as ToolUse, in order.
	calls []string
	// ended is the end of the turn seen, and err what it said of the call; turnFailed is a turn
	// Codex said failed.
	ended      bool
	turnFailed bool
	err        error
	// lastError is the last fault of the stream Codex reported, which says why a call that ended
	// without the end of its turn failed.
	lastError string
	// said is a message or a call of a tool the model gave: a call with neither is no answer.
	said bool
}

// take reads one line. A non-nil return stops the call at once: the model did something that is
// not gradus's, ran out of its calls, or Codex wrote what gradus cannot read.
func (s *stream) take(raw []byte) error {
	var e event
	if err := json.Unmarshal(raw, &e); err != nil {
		return &provider.FailedError{Detail: fmt.Sprintf("Codex wrote a line that is not an event: %v", err)}
	}
	switch e.Type {
	case "thread.started":
		s.emit(s.started)
	case "item.started", "item.updated", "item.completed":
		if e.Item == nil {
			return nil
		}
		return s.item(*e.Item, e.Type == "item.completed")
	case "error":
		s.lastError = e.Message
	case "turn.completed":
		s.ended = true
		if u := e.Usage; u != nil {
			s.emit(provider.Usage{Input: max(0, u.Input-u.Cached-u.CacheWrite), Output: u.Output, CacheRead: u.Cached, CacheWrite: u.CacheWrite})
		}
		if !s.said {
			s.fail(&provider.FailedError{Detail: "the model answered with no text"})
		}
	case "turn.failed":
		s.ended = true
		s.turnFailed = true
		detail := s.lastError
		if e.Error != nil && e.Error.Message != "" {
			detail = e.Error.Message
		}
		if detail == "" {
			detail = "Codex says the turn failed"
		}
		s.fail(&provider.FailedError{Detail: detail})
	}
	return nil
}

// item holds an item to the lock, and gives what the model said and called: a message, whole, once
// it is written; a call of a tool once it starts, and its result once it is done.
func (s *stream) item(it item, done bool) error {
	switch it.Type {
	case itemMessage:
		if done && strings.TrimSpace(it.Text) != "" {
			s.said = true
			s.emit(provider.Message{Text: it.Text})
		}
	case itemReasoning, itemWarning:
	case itemToolCall:
		if slices.Contains(resourceTools, it.Tool) {
			_, err := s.count(it.ID)
			return err
		}
		if it.Server != serverName || !slices.Contains(s.tools, it.Tool) {
			return &provider.LockError{Reason: fmt.Sprintf("Codex gave the model a tool that is not gradus's: %s of the server %q", it.Tool, it.Server)}
		}
		first, err := s.count(it.ID)
		if err != nil {
			return err
		}
		if first {
			s.said = true
			s.emit(provider.ToolUse{ID: it.ID, Name: it.Tool, Input: it.Arguments})
		}
		if done {
			s.emit(provider.ToolResult{ID: it.ID, Text: resultText(it), Failed: it.Status == failedStatus})
		}
	default:
		return &provider.LockError{Reason: "Codex gave the model a tool that is not gradus's: " + it.Type}
	}
	return nil
}

// count counts a call of a tool the first time its item is seen, and says whether it was the
// first; it stops the call once the model has made more calls than it may.
func (s *stream) count(id string) (bool, error) {
	if slices.Contains(s.calls, id) {
		return false, nil
	}
	if len(s.calls) >= s.maxCalls {
		return false, provider.ErrTurns
	}
	s.calls = append(s.calls, id)
	return true, nil
}

// resultText is the text of a call's result: the texts of its content, a line each, or, for a call
// that gave none, what Codex said of its error.
func resultText(it item) string {
	var parts []string
	if it.Result != nil {
		for _, c := range it.Result.Content {
			if c.Type == "text" {
				parts = append(parts, c.Text)
			}
		}
	}
	if len(parts) == 0 && it.Error != nil {
		return it.Error.Message
	}
	return strings.Join(parts, "\n")
}

// fail keeps the first thing that went wrong.
func (s *stream) fail(err error) {
	if s.err == nil {
		s.err = err
	}
}

// checkVersion refuses a version older than LeastVersion, a release made before it among them —
// 0.174.0-alpha.1 —, or one that cannot be read.
func checkVersion(version string) error {
	got, ok := engine.ParseVersion(version)
	if !ok {
		return &provider.LockError{Reason: fmt.Sprintf("Codex did not say its version: %q", version)}
	}
	least, _ := engine.ParseVersion(LeastVersion)
	if engine.Older(got, least) || (slices.Equal(got, least) && strings.HasPrefix(version, LeastVersion+"-")) {
		return &provider.TooOldError{Version: version, Least: LeastVersion}
	}
	return nil
}
