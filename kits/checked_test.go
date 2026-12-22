package kits_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

func ended(outcome kits.CheckOutcome, code int) kits.Checked {
	return kits.Checked{Outcome: outcome, Code: &code, At: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)}
}

// checkedOf is how the marks say the example of the kit ended, "" for one that has not run.
func checkedOf(r *kits.Registry, id string) kits.CheckOutcome {
	if how := r.Now().Named(id).Kit.Checked; how != nil {
		return how.Outcome
	}
	return ""
}

// How the example of a kit ended is told of the very version it ran of, by any gradus over the folder,
// until another is confirmed; a kit confirmed again as it is keeps it.
func TestHowTheExampleEndedIsOfTheVersionItRanOf(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	const id = "own-haskell"
	first := confirmed(t, r, id)
	if first.Checked != nil || checkedOf(r, id) != "" {
		t.Fatalf("before it ran the example is %+v", first.Checked)
	}
	if err := r.Checked(first, ended(kits.ExampleFailed, 3)); err != nil {
		t.Fatal(err)
	}
	got := kits.NewRegistry(kits.Builtin, s.dir).Now().Named(id).Kit.Checked
	if got == nil || got.Outcome != kits.ExampleFailed || got.Code == nil || *got.Code != 3 || !got.At.Equal(ended("", 0).At) {
		t.Fatalf("another registry says %+v", got)
	}
	if again := confirmed(t, r, id); again.Checked == nil {
		t.Error("confirmed again as it is, the kit has lost how its example ended")
	}
	if own := only(t, r); own.Kit.Checked != nil {
		t.Error("the kit as its files say it holds what the marks do")
	}

	s.write("haskell/prompt.md", "Another.\n")
	if checkedOf(r, id) != "" {
		t.Error("a kit changed has the outcome of the version before")
	}
	second := confirmed(t, r, id)
	if second.Checked != nil || checkedOf(r, id) != "" {
		t.Error("another version confirmed has the outcome of the one before")
	}
	if err := r.Checked(first, ended(kits.Passed, 0)); !errors.Is(err, kits.ErrAnotherHash) || checkedOf(r, id) != "" {
		t.Errorf("the outcome of the version before is written with %v", err)
	}
	for _, stranger := range []string{"go", "own-none"} {
		if err := r.Checked(kits.Kit{ID: stranger, Confirmed: "1"}, ended(kits.Passed, 0)); err == nil {
			t.Errorf("the example of %s is marked", stranger)
		}
	}
}

// The version put back brings how its example ended with it.
func TestTheVersionPutBackKeepsHowItsExampleEnded(t *testing.T) {
	d := newDesk(t)
	r := d.registry()
	d.put("haskell")
	const id = "own-haskell"
	first := confirmed(t, r, id)
	if err := r.Checked(first, ended(kits.Passed, 0)); err != nil {
		t.Fatal(err)
	}
	hash := d.draft(r, "# two")
	second, err := r.ConfirmDraft(d.course, id, hash, first.Confirmed)
	if err != nil || checkedOf(r, id) != "" {
		t.Fatalf("the draft confirmed has the outcome %q, %v", checkedOf(r, id), err)
	}
	if err := r.Checked(second, ended(kits.ExampleFailed, 1)); err != nil || checkedOf(r, id) != kits.ExampleFailed {
		t.Fatalf("the outcome is %q, %v", checkedOf(r, id), err)
	}
	if named, err := r.PutBack(id, first.Confirmed, second.Confirmed); err != nil || named.Kit.Checked == nil || named.Kit.Checked.Outcome != kits.Passed {
		t.Errorf("put back, the kit is %+v, %v", named.Kit.Checked, err)
	}
	if checkedOf(r, id) != kits.Passed {
		t.Errorf("put back, the outcome is %q", checkedOf(r, id))
	}
}

// Marks gradus did not write so confirm nothing, and no outcome is written over marks not read.
func TestAnOutcomeGradusDoesNotWrite(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	kit := confirmed(t, r, "own-haskell")
	if err := r.Checked(kit, ended(kits.TimedOut, 1)); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(s.marksOf())
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range []string{
		strings.Replace(string(content), `"timeout"`, `"exploded"`, 1),
		strings.Replace(string(content), `"2026-12-22T12:00:00Z"`, `"0001-01-01T00:00:00Z"`, 1),
	} {
		if other == string(content) || !json.Valid([]byte(other)) {
			t.Fatalf("the marks are %s", other)
		}
		if err := os.WriteFile(s.marksOf(), []byte(other), 0o600); err != nil {
			t.Fatal(err)
		}
		if r.Now().MarksFault == nil || standing(r, "own-haskell") != kits.Unconfirmed {
			t.Errorf("the marks confirm: %s", other)
		}
		if err := r.Checked(kit, ended(kits.Passed, 0)); err == nil {
			t.Error("an outcome is written over marks not read")
		}
		if now, err := os.ReadFile(s.marksOf()); err != nil || string(now) != other {
			t.Errorf("the marks are %s, %v", now, err)
		}
	}
}

// The tutor is told of an example that did not pass how it ended, and of any other nothing.
func TestWhatTheTutorIsToldOfAnExample(t *testing.T) {
	const ran = "gradus ran the kit's example on the learner's machine, and it did not pass: "
	const goOn = " The mistake may be in the kit or in the example alone, and courses on the kit go on."
	timedOut := kits.Checked{Outcome: kits.TimedOut, At: time.Now()}
	failed, notStarted, passed := ended(kits.ExampleFailed, 2), ended(kits.NotStarted, 1), ended(kits.Passed, 0)
	for _, c := range []struct {
		how  *kits.Checked
		want string
	}{
		{nil, ""},
		{&passed, ""},
		{&failed, ran + "its command failed, exit code 2." + goOn},
		{&timedOut, ran + "its command was stopped at the kit's limit of time." + goOn},
		{&notStarted, ran + "the kit's container did not start or did not last, exit code 1. Until it does, a lesson on the kit has no IDE and no command runs."},
	} {
		if got := c.how.Say(); got != c.want {
			t.Errorf("Say = %q, want %q", got, c.want)
		}
		kit := kits.Builtin[0]
		before := kits.Say([]kits.Kit{kit})
		kit.Checked = c.how
		if got := kits.Say([]kits.Kit{kit}); (got == before) != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("the list says %q", got)
		}
	}
}
