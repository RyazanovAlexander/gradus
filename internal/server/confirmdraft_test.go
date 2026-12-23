package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
)

// draftChat is a course whose tutor shows drafts of the kit haskell, over a folder of the learner's own
// kits with the kit haskell put there by hand, not confirmed.
type draftChat struct {
	*ownKit
	model  *fake.Provider
	id     string
	drafts string
}

func withDrafts(t *testing.T, model *fake.Provider) *draftChat {
	t.Helper()
	o := withOwnKit(t)
	o.tu = newTutorOf(t, context.Background(), o.store, model, o.tu.Registry())
	o.handler = signedIn(o.tu, o.env, o.ide, testSettings())
	created, err := o.store.Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	return &draftChat{o, model, created.ID, filepath.Join(o.store.Folder(created.ID), "kits")}
}

// show writes a draft with the prompt and the call that showed it, and gives its number and the card.
func (d *draftChat) show(prompt string) (int64, kits.Card) {
	d.t.Helper()
	drafts := kits.NewDrafts(d.store.Folder(d.id), d.tu.Registry().Now())
	written, err := drafts.Write("own-haskell", kits.Change{From: kittest.ID, Files: []kits.File{{Path: "prompt.md", Content: []byte(prompt)}}})
	if err != nil {
		d.t.Fatal(err)
	}
	card, err := drafts.Card(written.Draft)
	if err != nil {
		d.t.Fatal(err)
	}
	tool, err := d.store.Append(d.id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: draft.ShowName, Input: json.RawMessage(`{"kit":"own-haskell"}`)})
	if err != nil {
		d.t.Fatal(err)
	}
	if _, err := d.store.Append(d.id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: tool.Seq, Text: "shown", Card: &card}); err != nil {
		d.t.Fatal(err)
	}
	return tool.Seq, card
}

func (d *draftChat) path() string { return "/api/courses/" + d.id + "/kit" }

func (d *draftChat) post(tool int64, hash string) *http.Response {
	d.t.Helper()
	return postTo(d.t, d.handler, d.path(), `{"tool":`+itoa(tool)+`,"hash":"`+hash+`"}`, nil)
}

func (d *draftChat) get(tool int64) *http.Response {
	d.t.Helper()
	return getFrom(d.t, d.handler, http.MethodGet, testHost, d.path()+"/"+itoa(tool))
}

// written is how many entries the journal of the course holds.
func (d *draftChat) written() int {
	d.t.Helper()
	entries, err := d.store.Entries(d.id)
	if err != nil {
		d.t.Fatal(err)
	}
	return len(entries)
}

// The learner opens the files of the card the tutor showed, as text, which changes nothing, and confirms
// it: the answer is the entry, the model is called, the kit is built and the pages of the courses told.
func TestTheLearnerConfirmsADraft(t *testing.T) {
	d := withDrafts(t, &fake.Provider{})
	tool, card := d.show("Zebra.")
	before := d.written()
	response := d.get(tool)
	if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("the files are given with X-Content-Type-Options %q", got)
	}
	var files draftFiles
	answer(t, response, http.StatusOK, &files)
	if files.Hash != card.Hash || files.Texts["prompt.md"] != "Zebra." || !strings.Contains(files.Texts["image/Dockerfile"], "FROM ") || files.MarksFault != "" {
		t.Errorf("the files are %+v", files)
	}
	if _, err := os.Stat(d.marks); !errors.Is(err, fs.ErrNotExist) || d.written() != before || d.env.builds != 0 || d.ide.woken != 0 {
		t.Errorf("the files asked for changed something: %v, %d entries, %d builds, %d woken", err, d.written()-before, d.env.builds, d.ide.woken)
	}

	var entry journal.Entry
	answer(t, d.post(tool, card.Hash), http.StatusCreated, &entry)
	if entry.Type != draft.TypeConfirmed || entry.By != journal.Learner {
		t.Errorf("the answer is %+v", entry)
	}
	if d.env.builds != 1 || d.env.built.ID != "own-haskell" || d.env.built.Confirmed != card.Hash || d.ide.woken != 1 {
		t.Errorf("%d built, the kit %s of %q, %d woken", d.env.builds, d.env.built.ID, d.env.built.Confirmed, d.ide.woken)
	}
	if tile := d.tile(); tile.Standing != kits.Ready || tile.Hash != card.Hash {
		t.Errorf("the tile is %+v", tile)
	}
	ended(t, d.tu, d.id, entry.Seq+1)
	var refused map[string]string
	answer(t, d.post(tool, card.Hash), http.StatusConflict, &refused)
	if refused["why"] != "confirmed" || len(d.model.Requests()) != 1 || d.env.builds != 1 {
		t.Errorf("confirmed twice, it is %v, with %d calls and %d builds", refused, len(d.model.Requests()), d.env.builds)
	}
}

// The build and the call of the model wait for each other in nothing, and what either ends with leaves
// the kit confirmed.
func TestADraftIsConfirmedWhateverTheBuildAndTheCallEndWith(t *testing.T) {
	hold := make(chan struct{})
	d := withDrafts(t, &fake.Provider{Hold: hold, Err: errors.New("it fell")})
	d.env.onBuild = image.State{State: image.NoDocker}
	tool, card := d.show("Zebra.")
	calls := 0
	d.env.building = func() { calls = len(d.model.Requests()) + d.written() }
	var entry journal.Entry
	// The answer comes while the call is held.
	answer(t, d.post(tool, card.Hash), http.StatusCreated, &entry)
	if calls < int(entry.Seq)+1 {
		t.Error("the build was asked for before the call of the model was started")
	}
	close(hold)
	ended(t, d.tu, d.id, entry.Seq+1)
	if standing := d.tile().Standing; standing != kits.Ready || d.env.builds != 1 {
		t.Errorf("the kit is %s, after %d builds", standing, d.env.builds)
	}
}

// Whatever a confirmation is refused for, nothing is written, built or told, and the files are refused in
// the same words.
func TestAConfirmationOfADraftRefused(t *testing.T) {
	d := withDrafts(t, &fake.Provider{})
	first, _ := d.show("Zebra one.")
	tool, card := d.show("Zebra two.")
	before := d.written()
	var refused map[string]string
	for body, status := range map[string]int{
		`{}`: http.StatusBadRequest, `{"tool":` + itoa(tool) + `}`: http.StatusBadRequest, `{"hash":"` + card.Hash + `"}`: http.StatusBadRequest,
		`{"tool":1,"hash":"` + card.Hash + `"}`: http.StatusBadRequest, `[]`: http.StatusBadRequest,
	} {
		answer(t, postTo(t, d.handler, d.path(), body, nil), status, &refused)
	}
	body := `{"tool":` + itoa(tool) + `,"hash":"` + card.Hash + `"}`
	answer(t, postTo(t, d.handler, d.path(), body, map[string]string{"Content-Type": "text/plain"}), http.StatusUnsupportedMediaType, &refused)
	for _, site := range []string{"https://example.com", "http://" + d.id + ".localhost:8158"} {
		if response := postTo(t, d.handler, d.path(), body, map[string]string{"Origin": site, "Sec-Fetch-Site": "cross-site"}); response.StatusCode != http.StatusForbidden {
			t.Errorf("the confirmation of %s is %d, want 403", site, response.StatusCode)
		}
	}
	for _, path := range []string{"/api/courses/2026-12-08-153012-aaaa/kit", "/api/courses/x/kit"} {
		answer(t, postTo(t, d.handler, path, body, nil), http.StatusNotFound, &refused)
		answer(t, getFrom(t, d.handler, http.MethodGet, testHost, path+"/"+itoa(tool)), http.StatusNotFound, &refused)
	}
	for _, none := range []string{"/1", "/x", "/-1"} {
		answer(t, getFrom(t, d.handler, http.MethodGet, testHost, d.path()+none), http.StatusNotFound, &refused)
	}

	check := func(what string, tool int64, why string) {
		t.Helper()
		for asked, response := range map[string]*http.Response{"confirmation": d.post(tool, card.Hash), "files": d.get(tool)} {
			var refused map[string]string
			answer(t, response, http.StatusConflict, &refused)
			if refused["why"] != why || refused["error"] == "" {
				t.Errorf("%s, the %s is refused with %v, want %s", what, asked, refused, why)
			}
		}
	}
	check("a card replaced", first, "replaced")
	d.change()
	check("the kit it replaces changed", tool, "changed")
	tool, card = d.show("Zebra three.")
	before += 2
	at := filepath.Join(d.drafts, "haskell")
	if err := os.WriteFile(filepath.Join(at, "prompt.md"), []byte("Another."), 0o600); err != nil {
		t.Fatal(err)
	}
	check("the draft changed", tool, "changed")
	if err := os.WriteFile(filepath.Join(at, "notes.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	check("the draft not to be read", tool, "unreadable")
	if err := os.RemoveAll(d.drafts); err != nil {
		t.Fatal(err)
	}
	check("no draft", tool, "none")
	if d.written() != before || d.env.builds != 0 || d.ide.woken != 0 || len(d.model.Requests()) != 0 || d.tile().Standing != kits.Unconfirmed {
		t.Errorf("refused, %d entries are written, %d built, %d woken, %d calls made, the kit %s",
			d.written()-before, d.env.builds, d.ide.woken, len(d.model.Requests()), d.tile().Standing)
	}
}

// While the tutor answers the refusal names no reason of the card's; and a mark that could not be written
// leaves the card to be confirmed.
func TestADraftIsNotConfirmedNow(t *testing.T) {
	hold := make(chan struct{})
	d := withDrafts(t, &fake.Provider{Hold: hold})
	tool, card := d.show("Zebra.")
	sent, err := d.tu.Send(d.id, "Ещё")
	if err != nil {
		t.Fatal(err)
	}
	var refused map[string]string
	answer(t, d.post(tool, card.Hash), http.StatusConflict, &refused)
	if refused["why"] != "" || refused["error"] == "" {
		t.Errorf("while the tutor answers it is refused with %v", refused)
	}
	close(hold)
	ended(t, d.tu, d.id, sent.Seq+1)

	// A folder in the place of the file of the marks.
	if err := os.MkdirAll(filepath.Join(d.marks, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	var files draftFiles
	answer(t, d.get(tool), http.StatusOK, &files)
	if files.MarksFault == "" {
		t.Error("nothing is said of the confirmations that cannot be read")
	}
	answer(t, d.post(tool, card.Hash), http.StatusInternalServerError, &refused)
	if d.env.builds != 0 || d.ide.woken != 0 {
		t.Errorf("not written, %d were built and %d woken", d.env.builds, d.ide.woken)
	}
	if err := os.RemoveAll(d.marks); err != nil {
		t.Fatal(err)
	}
	var entry journal.Entry
	answer(t, d.post(tool, card.Hash), http.StatusCreated, &entry)
	ended(t, d.tu, d.id, entry.Seq+1)
}
