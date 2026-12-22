package tutor

import (
	"encoding/json"
	"fmt"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// Part is the calls of a kind that a lesson took whose provider reported their tokens, and the
// tokens the learner is shown of them, provider.Usage.Counted, added up.
type Part struct {
	Calls  int   `json:"calls"`
	Tokens int64 `json:"tokens"`
}

// LessonTokens are the tokens the open lesson took, a projection of the journal (DECISIONS.md,
// entry 42): those of the call that opened it, and of each call after it, by what called it — the
// learner's check of the lesson, the learner's skip of its task, or else the chat: a message, an
// answer to a widget. CacheRead is the tokens those calls read from the provider's cache, shown
// apart; Last, the tokens of the latest call counted; Unknown, how many of the calls ended with no
// tokens reported. A call under way is not counted until it ends.
type LessonTokens struct {
	Opening   Part  `json:"opening"`
	Chat      Part  `json:"chat"`
	Checks    Part  `json:"checks"`
	Skips     Part  `json:"skips"`
	CacheRead int64 `json:"cache_read"`
	Last      int64 `json:"last"`
	Unknown   int   `json:"unknown"`
}

// Tokens are the tokens of the open lesson of the journal, opened by the call of the tool numbered
// open. The lesson is open as the journal ends, so it has been since it opened: every call that
// started after the one that opened it is the lesson's, and none before it is.
func Tokens(entries []journal.Entry, open int64) (LessonTokens, error) {
	var tokens LessonTokens
	at := func(seq int64) (journal.Entry, bool) {
		if seq < 1 || seq > int64(len(entries)) {
			return journal.Entry{}, false
		}
		return entries[seq-1], true
	}
	opened, ok := at(open)
	if !ok || opened.Type != widget.TypeTool {
		return tokens, fmt.Errorf("the journal holds no call of a tool numbered %d that opened a lesson", open)
	}
	var tool widget.ToolCall
	if err := json.Unmarshal(opened.Data, &tool); err != nil {
		return tokens, fmt.Errorf("read the call of a tool numbered %d: %w", open, err)
	}
	parts := map[int64]*Part{}
	for _, entry := range entries[min(int64(len(entries)), max(tool.Call, 1)-1):] {
		switch entry.Type {
		case TypeCallStarted:
			var started CallStarted
			if err := json.Unmarshal(entry.Data, &started); err != nil {
				return tokens, fmt.Errorf("read the call started numbered %d: %w", entry.Seq, err)
			}
			parts[entry.Seq] = tokens.part(entry.Seq == tool.Call, at, started.Cause)
		case TypeCallEnded:
			var ended CallEnded
			if err := json.Unmarshal(entry.Data, &ended); err != nil {
				return tokens, fmt.Errorf("read the end of the call numbered %d: %w", entry.Seq, err)
			}
			part, ok := parts[ended.Call]
			switch {
			case !ok:
			case ended.Usage == nil:
				tokens.Unknown++
			default:
				part.Calls++
				part.Tokens += ended.Usage.Counted()
				tokens.CacheRead += ended.Usage.CacheRead
				tokens.Last = ended.Usage.Counted()
			}
		}
	}
	return tokens, nil
}

// part is the part of the tokens a call of the lesson counts in: the opening, if it opened the
// lesson, or else by the type of the entry that caused it.
func (t *LessonTokens) part(opening bool, at func(int64) (journal.Entry, bool), cause int64) *Part {
	if opening {
		return &t.Opening
	}
	entry, _ := at(cause)
	switch entry.Type {
	case lesson.TypeChecked:
		return &t.Checks
	case lesson.TypeSkipped:
		return &t.Skips
	}
	return &t.Chat
}
