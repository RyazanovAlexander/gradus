// Package engine holds what gradus's engines share (DECISIONS.md, entry 27): an engine is an agent
// CLI the learner installed and signed in to themself, started one process per call. Each adapter
// — Claude Code, Codex — starts its own with its own flags; what is the same for both is here: the
// conversation as one prompt on stdin, the environment the engine is given, its process group,
// the end of what it says on stderr and how its version is read.
package engine

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// promptTurn is a turn as the prompt gives it: one line of JSON, so that no text of a turn can
// pass for another turn. A turn is a text; or, the tutor's, a call of a tool; or, gradus's, the
// result of one.
type promptTurn struct {
	By     provider.Role `json:"by"`
	At     string        `json:"at"`
	Text   string        `json:"text,omitempty"`
	Tool   *promptTool   `json:"tool,omitempty"`
	Result *promptResult `json:"result,omitempty"`
}

// promptTool is a call of a tool in the prompt: gradus's id of it, the tool by the name the model
// knows it by, and its input.
type promptTool struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// promptResult is the result of the call of a tool with the id: the text the model was given, and
// whether the input was refused.
type promptResult struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Failed bool   `json:"failed"`
}

// conversationFormat says how the conversation is given to an engine, before its first turn.
const conversationFormat = "The conversation so far, oldest first: one turn on each line, as JSON, with who said it and when: " +
	"a text; a call of a tool the tutor made, with its id; or gradus's result of the call with that id. " +
	"A text of gradus, the program that runs you, is not the learner's: it says what the course is as it stands."

// System is the system prompt an engine is given in its file: the request's, then, when the
// request has turns that stay the same until another lesson opens, those turns, oldest first. An
// engine's cache holds its system prompt from one call to the next, and nothing after it: Claude
// Code marks for its cache the system prompt and the end of the last message, and only a mark
// writes the cache (entries 27 and 33). The rest of the conversation is Prompt's. toolName is the
// name the engine gives the model a tool of gradus by.
func System(req provider.Request, toolName func(string) string) string {
	if req.Settled == 0 {
		return req.System
	}
	var b strings.Builder
	b.WriteString(req.System)
	b.WriteString("\n\n" + conversationFormat + " Its turns before the current lesson are here; the rest follow in the message.\n\n")
	writeTurns(&b, req.Turns[:req.Settled], toolName)
	return b.String()
}

// Prompt is the conversation as an engine takes it, one text on its stdin, since it keeps no
// session: each turn System did not give, oldest first, with who said it and when — the texts, the
// calls of tools and their results, under gradus's ids —, then today's date, last, so that all
// before it is the same from one call to the next. toolName is the name the engine gives the model
// a tool of gradus by.
func Prompt(req provider.Request, toolName func(string) string) string {
	var b strings.Builder
	if req.Settled == 0 {
		b.WriteString(conversationFormat + "\n\n")
	} else {
		b.WriteString("The conversation goes on from the system prompt, one turn on each line, as there.\n\n")
	}
	writeTurns(&b, req.Turns[req.Settled:], toolName)
	fmt.Fprintf(&b, "\nToday is %s. Write the tutor's next turn.\n", req.Now.Format("Monday, 2006-01-02"))
	return b.String()
}

// writeTurns writes each turn as a line of JSON: who said it and when, and its text, its call of a
// tool or its result.
func writeTurns(b *strings.Builder, turns []provider.Turn, toolName func(string) string) {
	for _, turn := range turns {
		line := promptTurn{By: turn.By, At: turn.At.Format(provider.TimeLayout), Text: turn.Text}
		switch {
		case turn.Tool != nil:
			line.Tool = &promptTool{ID: turn.Tool.ID, Name: toolName(turn.Tool.Name), Input: provider.Object(turn.Tool.Input)}
		case turn.Result != nil:
			line.Result = &promptResult{ID: turn.Result.ID, Text: turn.Result.Text, Failed: turn.Result.Failed}
		}
		out, _ := json.Marshal(line)
		b.Write(out)
		b.WriteByte('\n')
	}
}

// Env is an engine's environment: the variables of environ that are set and that passed names, or
// whose name begins with prefix, as they are and never read, then the switches the engine is
// given. Nothing else of the learner's environment reaches it.
func Env(environ []string, passed map[string]bool, prefix string, switches []string) []string {
	env := make([]string, 0, len(passed)+len(switches))
	for _, kv := range environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || value == "" {
			continue
		}
		if passed[name] || (prefix != "" && strings.HasPrefix(name, prefix)) {
			env = append(env, kv)
		}
	}
	return append(env, switches...)
}

// Server is the command of gradus's MCP server for a call with tools (entries 27 and 32): the
// engine's command of it, then the call's arguments, which name the course and the call the server
// builds its tools for. It fails, and the engine is to start nothing, when either is missing, or
// when a part is not UTF-8, which the engine's configuration, JSON or TOML, cannot name as it is.
// name is the engine's, as an error says it.
func Server(command, call []string, name string) ([]string, error) {
	switch {
	case len(command) == 0 || command[0] == "":
		return nil, &provider.FailedError{Detail: "the call has tools, and " + name + " is given no command of gradus's MCP server to reach them"}
	case len(call) == 0:
		return nil, &provider.FailedError{Detail: "the call has tools, and gradus's MCP server is given no course and call to build them for"}
	}
	full := append(slices.Clone(command), call...)
	for _, part := range full {
		if !utf8.ValidString(part) {
			return nil, &provider.FailedError{Detail: fmt.Sprintf("the path %q is not UTF-8, and %s's configuration cannot name it", part, name)}
		}
	}
	return full, nil
}

// Tail keeps the last Limit bytes written to it: the end of what an engine says on stderr, which
// says why a call failed.
type Tail struct {
	Limit int
	buf   []byte
}

func (t *Tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.Limit; over > 0 {
		t.buf = t.buf[over:]
	}
	return len(p), nil
}

// String is what is kept, without the spaces around it.
func (t *Tail) String() string {
	return strings.TrimSpace(string(t.buf))
}

// Older says whether the version is older than least, both as ParseVersion reads them.
func Older(version, least []int) bool {
	return slices.Compare(version, least) < 0
}

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

// ParseVersion reads the three numbers that begin a version, such as 2.1.331 of
// "2.1.331 (Claude Code)".
func ParseVersion(version string) ([]int, bool) {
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
