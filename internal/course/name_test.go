package course

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

func TestACourseIsNamedByTheSubjectOfItsGoal(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Хочу понять каналы")
	if err != nil {
		t.Fatal(err)
	}
	name := func() string {
		t.Helper()
		got, err := s.Get(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got.Name
	}
	draft := func(subject string) int64 {
		t.Helper()
		input, _ := json.Marshal(map[string]any{"subject": subject, "why": "W", "term": "T", "finish": []string{"F"}})
		call, err := s.Append(created.ID, journal.Model, widget.TypeTool, widget.ToolCall{Call: 2, Name: widget.Goal, Input: input})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Append(created.ID, journal.Gradus, widget.TypeResult, widget.Result{Call: 2, Tool: call.Seq, Text: "shown"}); err != nil {
			t.Fatal(err)
		}
		return call.Seq
	}

	if got := name(); got != "Хочу понять каналы" {
		t.Errorf("before a draft the name is %q, want the request", got)
	}
	first := draft("Каналы в Go")
	if got := name(); got != "Каналы в Go" {
		t.Errorf("with a draft the name is %q, want its subject", got)
	}
	if _, err := s.Append(created.ID, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: first}); err != nil {
		t.Fatal(err)
	}
	draft("Конкурентность в Go")
	if got := name(); got != "Каналы в Go" {
		t.Errorf("with a later draft not confirmed the name is %q, want the confirmed subject", got)
	}
}

func TestACourseWhoseWidgetsCannotBeReadIsNotRead(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(created.ID, journal.Gradus, widget.TypeResult, widget.Result{Tool: 9}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(created.ID); err == nil || !strings.Contains(err.Error(), "entry 2") {
		t.Errorf("Get = %v, want the entry that cannot be read", err)
	}
}

func TestAnAnswerInTextIsAsLongAsAMessage(t *testing.T) {
	if widget.MaxText != MaxMessage {
		t.Errorf("a free text is bounded by %d bytes, a message by %d", widget.MaxText, MaxMessage)
	}
}
