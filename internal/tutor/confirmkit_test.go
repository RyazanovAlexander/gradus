package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// showing is a course whose tutor shows the learner drafts of the kit haskell, over a folder of the
// learner's own kits.
type showing struct {
	t   *testing.T
	tu  *Tutor
	id  string
	dir string // the folder of the learner's own kits
}

func newShowing(t *testing.T, p provider.Provider) showing {
	t.Helper()
	courses := filepath.Join(t.TempDir(), "courses")
	dir := kits.OwnFolder(courses)
	ctx, cancel := context.WithCancel(context.Background())
	tu := New(ctx, course.NewStore(courses), p, kits.NewRegistry(kittest.Kits(t), dir))
	tu.logf = (&logs{}).printf
	t.Cleanup(func() {
		cancel()
		if err := tu.Wait(context.Background()); err != nil {
			t.Error(err)
		}
	})
	created, err := tu.Store().Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	return showing{t, tu, created.ID, dir}
}

// show writes a draft whose part of the prompt is the prompt, and the call that showed it, and gives the
// number of that call and the card.
func (s showing) show(prompt string) (int64, kits.Card) {
	s.t.Helper()
	drafts := kits.NewDrafts(s.tu.Store().Folder(s.id), s.tu.Registry().Now())
	written, err := drafts.Write("own-haskell", kits.Change{From: kittest.ID, Files: []kits.File{{Path: "prompt.md", Content: []byte(prompt)}}})
	if err != nil {
		s.t.Fatal(err)
	}
	card, err := drafts.Card(written.Draft)
	if err != nil {
		s.t.Fatal(err)
	}
	add := func(by journal.Author, typ string, data any) int64 {
		s.t.Helper()
		entry, err := s.tu.Store().Append(s.id, by, typ, data)
		if err != nil {
			s.t.Fatal(err)
		}
		return entry.Seq
	}
	call := add(journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"})
	tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: draft.ShowName, Input: json.RawMessage(`{"kit":"own-haskell"}`)})
	add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool, Text: "shown", Card: &card})
	add(journal.Gradus, TypeCallEnded, CallEnded{Call: call, Outcome: OutcomeAnswered})
	return tool, card
}

// byHand puts the kit into the learner's folder with the prompt, and gives its hash.
func (s showing) byHand(prompt string) string {
	s.t.Helper()
	if err := os.RemoveAll(filepath.Join(s.dir, "haskell")); err != nil {
		s.t.Fatal(err)
	}
	kittest.PutOwn(s.t, s.dir, "haskell")
	if err := os.WriteFile(filepath.Join(s.dir, "haskell", "prompt.md"), []byte(prompt), 0o600); err != nil {
		s.t.Fatal(err)
	}
	return s.standing(kits.Unconfirmed).Hash
}

func (s showing) standing(want kits.Standing) kits.Own {
	s.t.Helper()
	now := s.tu.Registry().Now()
	if got := now.Named("own-haskell").Standing; got != want {
		s.t.Errorf("the kit is %s, want %s", got, want)
	}
	own, _ := now.OwnKit("own-haskell")
	return own
}

func (s showing) refused(what string, tool int64, hash string, want error) {
	s.t.Helper()
	before := entries(s.t, s.tu, s.id)
	if entry, kit, err := s.tu.ConfirmKit(s.id, tool, hash); !errors.Is(err, want) || entry.Seq != 0 || kit.ID != "" {
		s.t.Errorf("%s gives the entry %d, the kit %q, %v, want %v", what, entry.Seq, kit.ID, err, want)
	}
	if after := entries(s.t, s.tu, s.id); after != before {
		s.t.Errorf("%s wrote into the journal:\n%s", what, after)
	}
}

// The learner confirms the card of a draft: the kit is in the list, the entry names the card, the kit and
// the hash, and the model is called once, told so as the learner's turn, with the kit in its list and no
// draft in the course.
func TestAKitConfirmedByItsCardCallsTheModel(t *testing.T) {
	p := &fake.Provider{}
	s := newShowing(t, p)
	first, _ := s.show("Zebra one.")
	tool, card := s.show("Zebra two.")
	s.refused("a card replaced", first, card.Hash, draft.ErrNotLatest)
	s.refused("another hash", tool, strings.Repeat("a", 64), kits.ErrAnotherHash)
	s.refused("no card", 1, card.Hash, draft.ErrNoCard)
	shown, err := s.tu.ShownKit(s.id, tool)
	if err != nil || shown.Hash != card.Hash || shown.Texts()["prompt.md"] != "Zebra two." {
		t.Errorf("the files shown are %q, %v", shown.Texts()["prompt.md"], err)
	}

	entry, kit, err := s.tu.ConfirmKit(s.id, tool, card.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"tool":` + widget.ID(tool)[1:] + `,"kit":"own-haskell","hash":"` + card.Hash + `"}`; entry.Type != "kit.confirmed" || entry.By != journal.Learner || string(entry.Data) != want {
		t.Errorf("the entry is %s %s %s, want %s", entry.By, entry.Type, entry.Data, want)
	}
	if kit.ID != "own-haskell" || kit.Confirmed != card.Hash {
		t.Errorf("the kit is %s of %s", kit.ID, kit.Confirmed)
	}
	s.standing(kits.Ready)
	if end := waitEnded(t, s.tu, s.id, entry.Seq+1); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	s.refused("a card confirmed", tool, card.Hash, draft.ErrConfirmed)
	if _, err := s.tu.ShownKit(s.id, tool); !errors.Is(err, draft.ErrConfirmed) {
		t.Errorf("of a card confirmed the files are refused with %v", err)
	}

	requests := p.Requests()
	if len(requests) != 1 {
		t.Fatalf("the model was called %d times", len(requests))
	}
	last := requests[0].Turns[len(requests[0].Turns)-1]
	if last.By != provider.Learner || last.Text != draft.SayConfirmed(draft.Confirmed{Tool: tool, Kit: "own-haskell", Hash: card.Hash}) || !strings.Contains(last.Text, "own-haskell") {
		t.Errorf("the conversation ends with %+v", last)
	}
	if !strings.Contains(requests[0].System, "own-haskell") {
		t.Error("the kit is not in the list the model is given")
	}
}

// While a call runs, which may change the draft, nothing is confirmed.
func TestNoKitIsConfirmedWhileTheTutorAnswers(t *testing.T) {
	hold := make(chan struct{})
	s := newShowing(t, &fake.Provider{Hold: hold})
	tool, card := s.show("Zebra.")
	sent, err := s.tu.Send(s.id, "Ещё")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.tu.ConfirmKit(s.id, tool, card.Hash); !errors.Is(err, ErrBusy) {
		t.Errorf("confirmed while the tutor answers: %v", err)
	}
	s.standing(kits.Gone)
	// The files are given all the same.
	if _, err := s.tu.ShownKit(s.id, tool); err != nil {
		t.Errorf("the files are refused: %v", err)
	}
	close(hold)
	waitEnded(t, s.tu, s.id, sent.Seq+1)
	if _, _, err := s.tu.ConfirmKit(s.id, tool, card.Hash); err != nil {
		t.Errorf("after the answer: %v", err)
	}
	if _, _, err := s.tu.ConfirmKit("2026-12-08-153012-aaaa", tool, card.Hash); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("in no course: %v", err)
	}
	if _, err := s.tu.ShownKit("2026-12-08-153012-aaaa", tool); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("the files in no course: %v", err)
	}
}

// What the card said is replaced is what is replaced: a folder that changed since, never confirmed too, is
// left as it is; and one never confirmed that was shown is kept, not erased.
func TestACardReplacesWhatItSaid(t *testing.T) {
	s := newShowing(t, &fake.Provider{})
	s.byHand("By hand, first.")
	tool, card := s.show("Zebra.")
	if card.Replaces == nil || card.Replaces.WasConfirmed {
		t.Fatalf("the card replaces %+v", card.Replaces)
	}
	edited := s.byHand("By hand, edited.")
	s.refused("over a folder changed", tool, card.Hash, kits.ErrAnotherHash)
	if _, err := s.tu.ShownKit(s.id, tool); !errors.Is(err, kits.ErrAnotherHash) {
		t.Errorf("over a folder changed the files are refused with %v", err)
	}
	if now := s.standing(kits.Unconfirmed).Hash; now != edited {
		t.Errorf("the folder has the hash %s, want %s", now, edited)
	}

	// Shown again, over the folder as it is: its files are kept once the new image is built.
	tool, card = s.show("Zebra.")
	_, kit, err := s.tu.ConfirmKit(s.id, tool, card.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if !s.tu.Registry().Built(kit) {
		t.Error("the images of earlier versions stay")
	}
	kept, err := os.ReadFile(filepath.Join(s.dir, ".kept", "haskell", edited[:12], "prompt.md"))
	if err != nil || string(kept) != "By hand, edited." {
		t.Errorf("of the files never confirmed %q is kept, %v", kept, err)
	}
}

// A draft changed since the card, and one that is gone, are not confirmed by it.
func TestACardOfADraftChangedOrGone(t *testing.T) {
	s := newShowing(t, &fake.Provider{})
	tool, card := s.show("Zebra.")
	drafts := filepath.Join(s.tu.Store().Folder(s.id), "kits")
	if err := os.WriteFile(filepath.Join(drafts, "haskell", "prompt.md"), []byte("Another."), 0o600); err != nil {
		t.Fatal(err)
	}
	s.refused("a draft changed", tool, card.Hash, kits.ErrAnotherHash)
	if err := os.WriteFile(filepath.Join(drafts, "haskell", "notes.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.refused("a draft that cannot be read", tool, card.Hash, kits.ErrUnreadable)
	if err := os.RemoveAll(drafts); err != nil {
		t.Fatal(err)
	}
	s.refused("a draft gone", tool, card.Hash, kits.ErrNoDraft)
	s.standing(kits.Gone)
}

// A confirmation cut short once the kit is in its place, before its entry: the card waits still, its files
// are shown, and the same confirmation goes through — after one by hand of the very files too — and writes
// the one entry and makes the one call. Of a kit that is another by then it says so.
func TestAConfirmationCutShortIsSentAgain(t *testing.T) {
	for what, meanwhile := range map[string]func(s showing, card kits.Card){
		"at once":                      func(showing, kits.Card) {},
		"confirmed on the kit's page":  func(s showing, card kits.Card) { confirmByHand(s, card.Hash) },
		"its marks lost and confirmed": func(s showing, card kits.Card) { s.loseMarks(); confirmByHand(s, card.Hash) },
		"its marks lost":               func(s showing, _ kits.Card) { s.loseMarks() },
	} {
		t.Run(what, func(t *testing.T) {
			p := &fake.Provider{}
			s := newShowing(t, p)
			s.byHand("By hand.")
			tool, card := s.show("Zebra.")
			// What ConfirmKit does before its entry.
			if _, err := s.tu.Registry().ConfirmDraft(s.tu.Store().Folder(s.id), card.ID, card.Hash, card.Replaces.Hash); err != nil {
				t.Fatal(err)
			}
			meanwhile(s, card)
			if shown, err := s.tu.ShownKit(s.id, tool); err != nil || shown.Hash != card.Hash {
				t.Errorf("the files shown are %s, %v", shown.Hash, err)
			}
			entry, kit, err := s.tu.ConfirmKit(s.id, tool, card.Hash)
			if err != nil || kit.Confirmed != card.Hash {
				t.Fatalf("sent again, the kit is %q, %v", kit.Confirmed, err)
			}
			s.standing(kits.Ready)
			waitEnded(t, s.tu, s.id, entry.Seq+1)
			s.refused("a third time", tool, card.Hash, draft.ErrConfirmed)
			if n := strings.Count(entries(t, s.tu, s.id), " kit.confirmed "); n != 1 || len(p.Requests()) != 1 {
				t.Errorf("%d entries are written and %d calls made", n, len(p.Requests()))
			}
		})
	}

	s := newShowing(t, &fake.Provider{})
	tool, card := s.show("Zebra.")
	if _, err := s.tu.Registry().ConfirmDraft(s.tu.Store().Folder(s.id), card.ID, card.Hash, ""); err != nil {
		t.Fatal(err)
	}
	confirmByHand(s, s.byHand("Another."))
	s.refused("over another kit", tool, card.Hash, kits.ErrNoDraft)
	s.standing(kits.Ready)
}

func confirmByHand(s showing, hash string) {
	s.t.Helper()
	if _, err := s.tu.Registry().Confirm("own-haskell", hash); err != nil {
		s.t.Fatal(err)
	}
}

func (s showing) loseMarks() {
	s.t.Helper()
	if err := os.Remove(filepath.Join(filepath.Dir(s.dir), kits.MarksFile)); err != nil {
		s.t.Fatal(err)
	}
}

// A kit confirmed whose entry could not be written is given with the error; once the journal can be
// written, the same confirmation goes through.
func TestAConfirmationWhoseEntryIsNotWritten(t *testing.T) {
	s := newShowing(t, &fake.Provider{})
	tool, card := s.show("Zebra.")
	at := filepath.Join(s.tu.Store().Folder(s.id), "state", "journal.jsonl")
	raw, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	// The journal is opened anew by a store of its own, and cannot be written.
	s.tu.store.Close()
	s.tu.store = course.NewStore(s.tu.store.Dir())
	if os.Geteuid() == 0 {
		t.Skip("root writes a file no one may write")
	}
	if err := os.Chmod(at, 0o400); err != nil {
		t.Fatal(err)
	}
	if entry, kit, err := s.tu.ConfirmKit(s.id, tool, card.Hash); err == nil || kit.Confirmed != card.Hash || entry.Seq != 0 {
		t.Fatalf("not written, it gives the entry %d, the kit %q, %v", entry.Seq, kit.Confirmed, err)
	}
	if err := os.Chmod(at, 0o600); err != nil {
		t.Fatal(err)
	}
	if now, err := os.ReadFile(at); err != nil || string(now) != string(raw) {
		t.Errorf("the journal is another, %v", err)
	}
	if _, _, err := s.tu.ConfirmKit(s.id, tool, card.Hash); err != nil {
		t.Errorf("sent again: %v", err)
	}
}

// A tutor whose learner put the version before back, which calls nobody, is told on the next call that the
// kit is not as its last card had it: the journal and the tutor's own words say the other. So it is of a kit
// the learner changed by hand and confirmed.
func TestTheTutorIsToldThatTheKitIsNotAsItsCardHadIt(t *testing.T) {
	s := newShowing(t, &fake.Provider{})
	first := s.confirmed("Zebra one.")
	goalOf(t, s.tu.Store(), s.id, ownGoal)
	const said = " Its files are not those of the card of it the learner confirmed last in this course: since then they put the version " +
		"before it back, or confirmed other files elsewhere. `read_kit` gives them as they are, or a draft of it while this course holds one."
	told := func(what string, want bool) {
		t.Helper()
		all, err := s.tu.Store().Entries(s.id)
		if err != nil {
			t.Fatal(err)
		}
		req, err := request(s.tu.Store().Folder(s.id), toolset.Execution{}, s.tu.Registry().Now(), all, teacher.Prompt, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if last := req.Turns[len(req.Turns)-1].Text; strings.Contains(last, said) != want {
			t.Errorf("%s, the tutor is told %q", what, last)
		}
	}
	told("the kit is as its card had it", false)
	second := s.confirmed("Zebra two.")
	told("the kit is as its second card had it", false)
	if put, err := s.tu.Registry().PutBack("own-haskell", first, second); err != nil || put.Standing != kits.Ready {
		t.Fatalf("the version before is put back as %s, %v", put.Standing, err)
	}
	told("the version before is back", true)
	confirmByHand(s, s.byHand("Zebra three."))
	told("the kit is changed by hand", true)
	s.confirmed("Zebra four.")
	told("a card is confirmed again", false)
}

// The confirmation is told in the opening and in a lesson near, not in one given as a line; the search
// tells it with its lesson, and by no text.
func TestWhereAKitConfirmedIsTold(t *testing.T) {
	entries := writeLongCourse(t, 14, true)
	card := kits.Card{ID: "own-haskell", Hash: "9f86"}
	var data draft.Confirmed
	var opened int64
	// The confirmation is put at the end of a call of the lesson, in place of an entry that is no turn.
	in := func(lesson int) []journal.Entry {
		all := slices.Clone(entries)
		starts := 0
		for i, entry := range all {
			if entry.Type == widget.TypeTool && strings.Contains(string(entry.Data), `"name":"start_lesson"`) {
				starts, opened = starts+1, entry.Seq
			}
			if starts == lesson && entry.Type == TypeCallEnded {
				data = draft.Confirmed{Tool: entry.Seq, Kit: card.ID, Hash: card.Hash}
				raw, err := json.Marshal(data)
				if err != nil {
					t.Fatal(err)
				}
				all[i] = journal.Entry{Seq: entry.Seq, At: entry.At, By: journal.Learner, Type: draft.TypeConfirmed, Data: raw}
				return all
			}
		}
		t.Fatalf("there is no lesson %d", lesson)
		return nil
	}
	for lesson, want := range map[int]bool{0: true, 14: true, 13: true, 8: false, 1: false} {
		req, err := request(filepath.Join(t.TempDir(), "course"), toolset.Execution{}, kittest.Registry(t).Now(), in(lesson), teacher.Prompt, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		told := slices.ContainsFunc(req.Turns, func(turn provider.Turn) bool {
			return turn.By == provider.Learner && turn.Text == draft.SayConfirmed(data)
		})
		if told != want {
			t.Errorf("in the lesson %d it is told %v, want %v", lesson, told, want)
		}
		search := req.Tools[slices.Index(toolNames(req.Tools), SearchName)]
		if text, _ := search.Run(t.Context(), json.RawMessage(`{"text":"own-haskell"}`)); !strings.HasPrefix(text, "No entry") {
			t.Errorf("the search by a text gave %s", text)
		}
		if lesson == 0 {
			continue
		}
		if text, failed := search.Run(t.Context(), json.RawMessage(`{"lesson":"`+widget.ID(opened)+`"}`)); failed || !strings.Contains(text, "Confirmed the draft of the kit own-haskell") {
			t.Errorf("the search of the lesson %d gave %s", lesson, text)
		}
	}
}

// A call cut short once it wrote a draft of a kit is not for the length of what the learner wrote.
func TestTheAdviceOfACallThatWroteADraft(t *testing.T) {
	write := provider.ToolUse{ID: "a", Name: draft.WriteName, Input: json.RawMessage(`{"kit":"own-haskell","from":"abacus"}`)}
	refused := provider.ToolUse{ID: "a", Name: draft.WriteName, Input: json.RawMessage(`{"kit":"own-haskell","from":"nothing"}`)}
	for _, c := range []struct {
		use  provider.ToolUse
		want string
	}{{write, "the draft of the kit stays"}, {refused, "what the call did is in the course"}} {
		tu, _, l := newTutor(t, &fake.Provider{RunTools: true, Events: []provider.Event{c.use}, Err: provider.ErrTimeout})
		created, err := tu.Create("Haskell")
		if err != nil {
			t.Fatal(err)
		}
		waitEnded(t, tu, created.ID, 2)
		if log := l.String(); !strings.Contains(log, c.want) {
			t.Errorf("the log is %q, want %q", log, c.want)
		}
	}
	if OutcomeTurns.advice(true) != OutcomeTimeout.advice(true) || OutcomeStopped.advice(true) != OutcomeStopped.advice(false) {
		t.Error("another outcome says another thing for a draft")
	}
}
