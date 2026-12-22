package tutor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// failure is what gradus knows of a failure n minutes on, whose output is said.
func failure(n int, said string) func(kits.Kit, draft.Stage) (draft.Failed, error) {
	return func(_ kits.Kit, stage draft.Stage) (draft.Failed, error) {
		one := 1
		data := draft.Failed{Code: &one, At: time.Date(2026, 12, 22, 12, n, 0, 7, time.UTC), Output: said}
		if stage == draft.Example {
			data.Outcome = kits.ExampleFailed
		} else {
			data.Step = draft.StepNamed(2, 5, "RUN zebra")
		}
		return data, nil
	}
}

// confirmed shows a draft with the prompt and confirms it, and gives the hash of the kit once the call ends.
func (s showing) confirmed(prompt string) string {
	s.t.Helper()
	tool, card := s.show(prompt)
	entry, kit, err := s.tu.ConfirmKit(s.id, tool, card.Hash)
	if err != nil {
		s.t.Fatal(err)
	}
	waitEnded(s.t, s.tu, s.id, entry.Seq+1)
	return kit.Confirmed
}

// gives gives the failure and waits for the end of its call.
func (s showing) gives(hash string, stage draft.Stage, failed func(kits.Kit, draft.Stage) (draft.Failed, error)) journal.Entry {
	s.t.Helper()
	entry, err := s.tu.GiveFailure(s.id, "own-haskell", hash, stage, failed)
	if err != nil {
		s.t.Fatal(err)
	}
	waitEnded(s.t, s.tu, s.id, entry.Seq+1)
	return entry
}

// givenIn is the learner's turn of the last failure told in the turns, and gradus's after it.
func givenIn(t *testing.T, turns []provider.Turn) [2]provider.Turn {
	t.Helper()
	for i := len(turns) - 2; i >= 0; i-- {
		if turns[i].By == provider.Learner && strings.HasPrefix(turns[i].Text, "Gave the failure of ") {
			return [2]provider.Turn{turns[i], turns[i+1]}
		}
	}
	t.Fatal("no failure is told")
	return [2]provider.Turn{}
}

// mending is a call of the model that changes the prompt of the kit, naming no kit to begin from, and
// shows the draft.
func mending(prompt string) *fake.Provider {
	return &fake.Provider{Events: []provider.Event{
		use(draft.WriteName, `{"kit":"own-haskell","files":[{"path":"prompt.md","content":"`+prompt+`"}]}`),
		use(draft.ShowName, `{"kit":"own-haskell"}`),
	}}
}

// The tutor mends a kit whose build failed, before the goal, and one whose example failed, in an open
// lesson: each failure given is one call, told as the learner's action and gradus's word of what failed,
// with the tools that write a kit; the draft begins from the kit confirmed, and its card may be confirmed.
func TestTheTutorMendsAKitThatFailed(t *testing.T) {
	goal := `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`
	calls := []*fake.Provider{
		{},                    // the kit confirmed
		mending("Zebra two."), // its build failed
		{},                    // the kit confirmed again
		{Events: []provider.Event{use(widget.Goal, goal)}},
		{Events: []provider.Event{use(route.Name, `{"reason":"r","add":[{"node":"a","title":"A"}]}`)}},
		{Events: []provider.Event{use(lesson.Name, `{"node":"a","title":"a","dir":"01-a","theory":"t","task":"t"}`)}},
		mending("Zebra three."), // its example failed
	}
	p := &staged{calls: calls}
	s := newShowing(t, p)
	first := s.confirmed("Zebra one.")

	entry := s.gives(first, draft.Build, failure(1, "no such zebra"))
	want := `{"kit":"own-haskell","hash":"` + first + `","stage":"build","step":{"n":2,"of":5,"name":"RUN zebra"},"code":1,"at":"2026-12-22T12:01:00.000000007Z","output":"no such zebra"}`
	if entry.Type != "kit.failed" || entry.By != journal.Learner || string(entry.Data) != want {
		t.Errorf("the entry is %s %s %s, want %s", entry.By, entry.Type, entry.Data, want)
	}
	told := givenIn(t, p.request(t, 1).Turns)
	if told[0].Text != "Gave the failure of the build of the image of the kit own-haskell: «Отдать тьютору»." || told[1].By != provider.Gradus ||
		!strings.Contains(told[1].Text, `at the step 2 of 5, "RUN zebra", exit code 1.`) || !strings.HasSuffix(told[1].Text, "\n\"no such zebra\"") {
		t.Errorf("the tutor is told %+v", told)
	}
	mended := func(what, prompt string) (int64, kits.Card) {
		t.Helper()
		all, err := s.tu.Store().Entries(s.id)
		if err != nil {
			t.Fatal(err)
		}
		cards, err := draft.Read(all)
		if err != nil {
			t.Fatal(err)
		}
		for i := len(all) - 1; i >= 0; i-- {
			if card, err := cards.Confirmable(all[i].Seq); err == nil {
				shown, err := s.tu.ShownKit(s.id, all[i].Seq)
				if err != nil || shown.Texts()["prompt.md"] != prompt || shown.Texts()["image/Dockerfile"] == "" || card.Replaces == nil {
					t.Errorf("%s, the kit mended is %q over %+v, %v", what, shown.Texts()["prompt.md"], card.Replaces, err)
				}
				return all[i].Seq, card
			}
		}
		t.Fatalf("%s, no card waits:\n%s", what, entries(t, s.tu, s.id))
		return 0, kits.Card{}
	}
	tool, card := mended("after the build", "Zebra two.")
	again, _, err := s.tu.ConfirmKit(s.id, tool, card.Hash)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, s.tu, s.id, again.Seq+1)
	// Confirmed again, the failure is no more at hand, and nothing keeps it from being given.
	if told := givenIn(t, p.request(t, 2).Turns); !strings.HasSuffix(told[1].Text, "[gradus: 13 bytes of output are left out of this context]") {
		t.Errorf("once the kit is confirmed again the failure is %s", told[1].Text)
	}

	sent, err := s.tu.Send(s.id, "Дальше")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, s.tu, s.id, sent.Seq+1)
	confirmed, err := s.tu.Confirm(s.id, sent.Seq+2)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, s.tu, s.id, confirmed.Seq+1)
	asked, err := s.tu.Ask(s.id)
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, s.tu, s.id, asked.Seq+1)
	if _, open := lessonsOf(t, s.tu, s.id).Open(); !open {
		t.Fatalf("no lesson is open:\n%s", entries(t, s.tu, s.id))
	}
	one := 1
	if err := s.tu.Registry().Checked(s.tu.Registry().Now().Named("own-haskell").Kit, kits.Checked{Outcome: kits.ExampleFailed, Code: &one, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	s.gives(card.Hash, draft.Example, failure(9, "wrong answer"))
	req := p.request(t, 6)
	told = givenIn(t, req.Turns)
	if !strings.Contains(told[0].Text, "of the example of the kit own-haskell") || !strings.Contains(told[1].Text, "its command failed, exit code 1. ") || !strings.HasSuffix(told[1].Text, "\n\"wrong answer\"") {
		t.Errorf("in a lesson the tutor is told %+v", told)
	}
	// The fact of the kit in the same call says the same end.
	if last := req.Turns[len(req.Turns)-1]; !strings.Contains(last.Text, "it did not pass: its command failed, exit code 1.") {
		t.Errorf("the course's kit is told as %s", last.Text)
	}
	if names := toolNames(req.Tools); !slices.Contains(names, draft.WriteName) || !slices.Contains(names, draft.ShowName) {
		t.Errorf("the tools are %v", names)
	}
	mended("after the example", "Zebra three.")
	// The tutor has it whole, so it is not given again; once another lesson opened, it is.
	if _, err := s.tu.GiveFailure(s.id, "own-haskell", card.Hash, draft.Example, failure(9, "wrong answer")); !errors.Is(err, draft.ErrGiven) {
		t.Errorf("given twice in a lesson: %v", err)
	}
	p.calls = append(p.calls, &fake.Provider{Events: []provider.Event{use(lesson.Name, `{"node":"a","title":"b","dir":"02-b","theory":"t","task":"t"}`)}}, &fake.Provider{})
	sent, err = s.tu.Send(s.id, "Другой урок")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, s.tu, s.id, sent.Seq+1)
	s.gives(card.Hash, draft.Example, failure(9, "wrong answer"))
	if told := givenIn(t, p.request(t, 8).Turns); !strings.HasSuffix(told[1].Text, "\n\"wrong answer\"") {
		t.Errorf("given again in the next lesson, the tutor is told %s", told[1].Text)
	}
}

// Of two requests at once, and of one after a call that ended at once, one is taken.
func TestAFailureIsGivenOnce(t *testing.T) {
	p := &fake.Provider{}
	s := newShowing(t, p)
	hash := s.confirmed("Zebra.")
	var wait sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wait.Go(func() {
			_, errs[i] = s.tu.GiveFailure(s.id, "own-haskell", hash, draft.Build, failure(1, "a"))
		})
	}
	wait.Wait()
	taken := 0
	for _, err := range errs {
		if err == nil {
			taken++
		} else if !errors.Is(err, ErrBusy) && !errors.Is(err, draft.ErrGiven) {
			t.Errorf("refused with %v", err)
		}
	}
	if taken != 1 {
		t.Errorf("%d of 8 are taken", taken)
	}
	if err := s.tu.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(entries(t, s.tu, s.id), " kit.failed "); n != 1 || len(p.Requests()) != 2 {
		t.Errorf("%d entries are written and %d calls made", n, len(p.Requests()))
	}
}

// What is refused writes nothing and calls nobody: a failure given already, a call under way, another
// version, a kit that waits, cannot be read or is gone, a kit that is not this tutor's to write, no
// failure, and one whose output is lost.
func TestAFailureRefused(t *testing.T) {
	hold := make(chan struct{})
	p := &fake.Provider{}
	s := newShowing(t, p)
	refuse := func(what, kit, hash string, failed func(kits.Kit, draft.Stage) (draft.Failed, error), want error) {
		t.Helper()
		before, calls := entries(t, s.tu, s.id), len(p.Requests())
		entry, err := s.tu.GiveFailure(s.id, kit, hash, draft.Build, failed)
		standing := new(StandingError)
		if !errors.Is(err, want) && (!errors.As(err, &standing) || standing.Error() != want.Error()) || entry.Seq != 0 {
			t.Errorf("%s gives the entry %d, %v, want %v", what, entry.Seq, err, want)
		}
		if entries(t, s.tu, s.id) != before || len(p.Requests()) != calls {
			t.Errorf("%s wrote into the journal, or called the model", what)
		}
	}
	never := func(kits.Kit, draft.Stage) (draft.Failed, error) {
		t.Error("what failed is asked of a kit refused")
		return draft.Failed{}, nil
	}
	byHand := s.byHand("By hand.")
	confirmByHand(s, byHand)
	refuse("a kit of no card and no goal", "own-haskell", byHand, never, draft.ErrAnotherKit)
	hash := s.confirmed("Zebra.")
	refuse("a kit of the binary", kittest.ID, "", never, draft.ErrAnotherKit)
	refuse("the version before", "own-haskell", byHand, never, kits.ErrAnotherHash)
	for _, want := range []error{draft.ErrNoFailure, draft.ErrLostOutput} {
		refuse("what gradus does not know", "own-haskell", hash, func(kits.Kit, draft.Stage) (draft.Failed, error) { return draft.Failed{}, want }, want)
	}
	s.gives(hash, draft.Build, failure(1, "a"))
	refuse("a failure given", "own-haskell", hash, failure(1, "a"), draft.ErrGiven)
	// Another build of the same files that failed is another failure.
	s.gives(hash, draft.Build, failure(2, "a"))
	if _, err := s.tu.GiveFailure("2026-12-08-153012-aaaa", "own-haskell", hash, draft.Build, never); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("in no course: %v", err)
	}

	s.tu.Choose(&fake.Provider{Hold: hold})
	sent, err := s.tu.Send(s.id, "Ещё")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.tu.GiveFailure(s.id, "own-haskell", hash, draft.Build, never); !errors.Is(err, ErrBusy) {
		t.Errorf("while the tutor answers: %v", err)
	}
	close(hold)
	waitEnded(t, s.tu, s.id, sent.Seq+1)
	s.tu.Choose(p)

	s.byHand("Edited.")
	refuse("a kit that waits", "own-haskell", hash, never, &StandingError{Standing: kits.Unconfirmed})
	if err := os.WriteFile(filepath.Join(s.dir, "haskell", "kit.yaml"), []byte("id: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	refuse("a kit not read", "own-haskell", hash, never, &StandingError{Standing: kits.Unreadable})
	if err := os.RemoveAll(filepath.Join(s.dir, "haskell")); err != nil {
		t.Fatal(err)
	}
	refuse("a kit gone", "own-haskell", hash, never, &StandingError{Standing: kits.Gone})

	// On a kit of the binary the tutor writes none, whatever cards the chat holds.
	hash = s.confirmed("Zebra again.")
	goalOf(t, s.tu.Store(), s.id, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"`+kittest.ID+`"}`)
	refuse("on a kit of the binary", "own-haskell", hash, never, draft.ErrAnotherKit)
	// The course's own kit is the tutor's to write with no card.
	other, err := s.tu.Store().Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	goalOf(t, s.tu.Store(), other.ID, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`)
	entry, err := s.tu.GiveFailure(other.ID, "own-haskell", hash, draft.Example, failure(3, "a"))
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, s.tu, other.ID, entry.Seq+1)
}

// A call that ended with no answer leaves the output to the next message, whole; a later failure of the kit
// takes its place, and a kit removed since, or told of by the search, fails no call.
func TestAFailureWithNoAnswerIsTheNextCalls(t *testing.T) {
	p := &fake.Provider{Err: provider.ErrTimeout}
	s := newShowing(t, p)
	hash := s.confirmed("Zebra.")
	s.gives(hash, draft.Build, failure(1, "zebra stripes"))
	next := func() provider.Request {
		t.Helper()
		sent, err := s.tu.Send(s.id, "Что там?")
		if err != nil {
			t.Fatal(err)
		}
		waitEnded(t, s.tu, s.id, sent.Seq+1)
		requests := p.Requests()
		return requests[len(requests)-1]
	}
	if told := givenIn(t, next().Turns); !strings.HasSuffix(told[1].Text, "\n\"zebra stripes\"") {
		t.Errorf("after a call with no answer the tutor is told %s", told[1].Text)
	}
	s.gives(hash, draft.Example, failure(2, "zebra spots"))
	if err := os.RemoveAll(filepath.Join(s.dir, "haskell")); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(next().Turns)
	if err != nil {
		t.Fatal(err)
	}
	if said := string(raw); strings.Contains(said, "zebra stripes") || !strings.Contains(said, "zebra spots") {
		t.Errorf("after a later failure the tutor is told %s", said)
	}
}

// The output of a failure is whole in the current lesson, or in the opening before the first, alone: the
// lesson before has the failure in short, an older one, given as a line, has none, the opening has it in
// short once a lesson opened; and the search of a lesson gives it in short. While a lesson goes on the
// turns before it stay as they were, whatever is given in it.
func TestWhereAFailureIsTold(t *testing.T) {
	all := writeLongCourse(t, 14, true)
	starts := lessonStarts(t, all)
	data := draft.Failed{Kit: "own-haskell", Hash: "9f86", Stage: draft.Build, At: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), Output: "zebra stripes"}
	put := func(entries []journal.Entry, at int64, data draft.Failed) []journal.Entry {
		t.Helper()
		entries = slices.Clone(entries)
		// In place of the end of a call, which is no turn.
		i := slices.IndexFunc(entries, func(entry journal.Entry) bool { return entry.Seq >= at && entry.Type == TypeCallEnded })
		raw, err := json.Marshal(data)
		if err != nil || i < 0 {
			t.Fatal(i, err)
		}
		entries[i] = journal.Entry{Seq: entries[i].Seq, At: entries[i].At, By: journal.Learner, Type: draft.TypeFailed, Data: raw}
		return entries
	}
	requestOf := func(entries []journal.Entry) provider.Request {
		t.Helper()
		req, err := request(filepath.Join(t.TempDir(), "course"), toolset.Execution{}, kittest.Registry(t).Now(), entries, teacher.Prompt, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	how := func(turns []provider.Turn) string {
		i := slices.IndexFunc(turns, func(turn provider.Turn) bool { return turn.Text == draft.SayGiven(data) })
		switch {
		case i < 0:
			return "none"
		case turns[i+1].Text == draft.SayFailed(data) && turns[i+1].By == provider.Gradus:
			return "whole"
		case turns[i+1].Text == draft.SayFailedShort(data):
			return "short"
		}
		return turns[i+1].Text
	}
	for at, want := range map[int64]string{1: "short", starts[13]: "whole", starts[12]: "short", starts[7]: "none", starts[0]: "none"} {
		entries := put(all, at, data)
		req := requestOf(entries)
		if got := how(req.Turns); got != want {
			t.Errorf("given after the entry %d it is told %s, want %s", at, got, want)
		}
		search := req.Tools[slices.Index(toolNames(req.Tools), SearchName)]
		if text, _ := search.Run(t.Context(), json.RawMessage(`{"text":"zebra stripes"}`)); !strings.HasPrefix(text, "No entry") {
			t.Errorf("the search by a text gave %s", text)
		}
		if at == 1 {
			continue
		}
		text, failed := search.Run(t.Context(), json.RawMessage(fmt.Sprintf(`{"lesson":"t%d"}`, at)))
		if failed || strings.Contains(text, "zebra stripes") || !strings.Contains(text, "13 bytes of output are left out") {
			t.Errorf("the search of the lesson gave %s", text)
		}
	}
	// Before the first lesson the opening has it whole.
	if got := how(requestOf(put(all, 1, data)[:firstLesson(t, all)]).Turns); got != "whole" {
		t.Errorf("before the first lesson it is told %s", got)
	}

	// One given in the lesson before: what is given of the same kit in this one leaves its turns as they are.
	earlier := put(all, starts[12], data)
	later := data
	later.At, later.Output = later.At.Add(time.Hour), "zebra spots"
	before, after := requestOf(earlier), requestOf(put(earlier, starts[13], later))
	if before.Settled == 0 || before.Settled != after.Settled || !reflect.DeepEqual(before.Turns[:before.Settled], after.Turns[:after.Settled]) {
		t.Error("a failure given in the lesson changed the turns before it")
	}
}
