package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/kits"
)

// confirmed is a course whose learner confirmed a card of the kit, and the hash of its files.
func (d *draftChat) confirmed() string {
	d.t.Helper()
	tool, card := d.show("Zebra.")
	var entry journal.Entry
	answer(d.t, d.post(tool, card.Hash), http.StatusCreated, &entry)
	ended(d.t, d.tu, d.id, entry.Seq+1)
	return card.Hash
}

func (d *draftChat) give(kit, hash, stage string) *http.Response {
	d.t.Helper()
	return postTo(d.t, d.handler, d.path()+"/failure", `{"kit":"`+kit+`","hash":"`+hash+`","stage":"`+stage+`"}`, nil)
}

// refused checks that the request is refused with the word, and writes nothing.
func (d *draftChat) refused(what, hash, stage, why string) {
	d.t.Helper()
	before, calls := d.written(), len(d.model.Requests())
	var got map[string]string
	if answer(d.t, d.give("own-haskell", hash, stage), http.StatusConflict, &got); got["why"] != why || got["error"] == "" {
		d.t.Errorf("%s: %v, want %q", what, got, why)
	}
	if d.written() != before || len(d.model.Requests()) != calls {
		d.t.Errorf("%s wrote into the journal, or called the model", what)
	}
}

func dataOf(t *testing.T, entry journal.Entry) draft.Failed {
	t.Helper()
	var data draft.Failed
	if err := json.Unmarshal(entry.Data, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

// The learner gives the tutor a failed build: what failed is gradus's own word, the page naming the kit,
// its version and the stage alone; the time of the entry is that of the state, in the environment of the
// kit and in the course's IDE, so that a page knows what the tutor has.
func TestTheLearnerGivesTheTutorAFailedBuild(t *testing.T) {
	d := withDrafts(t, &fake.Provider{})
	hash := d.confirmed()
	seven := 7
	at := time.Date(2026, 12, 22, 12, 0, 0, 123456789, time.UTC)
	failed := image.State{State: image.Failed, Image: testImage, StartedAt: at, Step: &image.Step{N: 2, Of: 5, Name: "Костяшки"}, Output: []string{"#5 one", "#5 two \x1b[0m"}, ExitCode: &seven, Error: "ERROR: two"}
	d.env.set(failed)
	builds := d.env.builds
	var entry journal.Entry
	answer(t, d.give("own-haskell", hash, "build"), http.StatusCreated, &entry)
	want := draft.Failed{Kit: "own-haskell", Hash: hash, Stage: draft.Build, At: at, Output: "#5 one\n#5 two \x1b[0m"}
	got := dataOf(t, entry)
	if got.Step == nil || *got.Step != (draft.Step{N: 2, Of: 5, Name: "Костяшки"}) || got.Code == nil || *got.Code != 7 {
		t.Errorf("the entry is %s", entry.Data)
	}
	if got.Step, got.Code = nil, nil; got != want || entry.Type != draft.TypeFailed || entry.By != journal.Learner {
		t.Errorf("the entry is %s %+v, want %+v", entry.Type, got, want)
	}
	ended(t, d.tu, d.id, entry.Seq+1)
	if d.env.builds != builds {
		t.Error("the failure given built something")
	}
	d.refused("given twice", hash, "build", "given")

	written := func(raw []byte, path ...string) string {
		t.Helper()
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		for _, key := range path {
			object, _ := value.(map[string]any)
			value = object[key]
		}
		text, _ := value.(string)
		return text
	}
	get := func(path string) []byte {
		t.Helper()
		return served(t, getFrom(t, d.handler, http.MethodGet, testHost, path), "application/json; charset=utf-8")
	}
	id := (&ownKit{t: t, store: d.store}).course()
	const said = "2026-12-22T12:00:00.123456789Z"
	d.ide.set(id, failed, 0)
	for what, got := range map[string]string{
		"entry":       written(entry.Data, "at"),
		"environment": written(get("/api/environment/own-haskell"), "startedAt"),
		"IDE":         written(get("/api/courses/"+id+"/ide"), "startedAt"),
	} {
		if got != said {
			t.Errorf("the time of the failure in the %s is %q, want %q", what, got, said)
		}
	}

	// The example of the container that did not start, beside the container of the course that crashed.
	d.env.example = &example.State{State: "no-start", Code: &seven, At: &at, Error: "exec: no such file", Output: []string{"log"}}
	d.ide.set(id, image.State{State: container.Crashed, Image: testImage}, 0)
	answer(t, d.give("own-haskell", hash, "example"), http.StatusCreated, &entry)
	if got := dataOf(t, entry); got.Outcome != kits.NotStarted || got.Output != "exec: no such file\nlog" || got.Step != nil || *got.Code != 7 {
		t.Errorf("the entry of the example is %s", entry.Data)
	}
	d.env.set(image.State{State: image.Built, Image: testImage})
	for what, got := range map[string]string{
		"entry":       written(entry.Data, "at"),
		"environment": written(get("/api/environment/own-haskell"), "example", "at"),
		"IDE":         written(get("/api/courses/"+id+"/ide"), "example", "at"),
	} {
		if got != said {
			t.Errorf("the time of the example in the %s is %q, want %q", what, got, said)
		}
	}
	d.ide.set(id, image.State{State: container.Running, Image: testImage}, 0)
	if raw := get("/api/courses/" + id + "/ide"); strings.Contains(string(raw), `"example"`) {
		t.Errorf("beside a container that runs the state is %s", raw)
	}
}

// The failures that are not given: none there, one whose output went with an earlier gradus, of another
// version, of a kit another tutor writes or that waits; and the requests of another shape or of another site.
func TestAFailureNotGiven(t *testing.T) {
	d := withDrafts(t, &fake.Provider{})
	hash := d.confirmed()
	at, one := time.Now().UTC(), 1
	d.refused("a build under way", hash, "build", "none")
	d.env.set(image.State{State: image.Failed, Image: testImage, Error: "gradus is stopping"})
	d.refused("a build that did not run", hash, "build", "none")
	d.env.set(image.State{State: image.Failed, Image: testImage, ExitCode: &one, StartedAt: at})
	d.refused("another version", strings.Repeat("a", 64), "build", "changed")
	d.refused("no example", hash, "example", "none")
	for state, why := range map[string]string{"running": "none", "passed": "none", "unknown": "none", "failed": "lost", "timeout": "lost", "no-start": "lost"} {
		d.env.example = &example.State{State: state, At: &at}
		if state == "running" {
			d.env.example.At = nil
		}
		d.refused("an example "+state, hash, "example", why)
	}
	var got map[string]string
	if answer(t, d.give("abacus", "a", "build"), http.StatusConflict, &got); got["why"] != "another" {
		t.Errorf("of a kit of the binary: %v", got)
	}
	d.change()
	d.refused("a kit that waits", hash, "build", "unconfirmed")

	before := d.written()
	for _, c := range []struct {
		body   string
		header map[string]string
		status int
	}{
		{`{"kit":"own-haskell","hash":"a","stage":"build"}`, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, http.StatusForbidden},
		{`{"kit":"own-haskell","hash":"a","stage":"build"}`, map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{`{"kit":"own-haskell","hash":"a","stage":"later"}`, nil, http.StatusBadRequest},
		{`{"kit":"own-haskell","hash":"a"}`, nil, http.StatusBadRequest},
		{`{"kit":"","hash":"a","stage":"build"}`, nil, http.StatusBadRequest},
		{`{"kit":"own-haskell","stage":"build"}`, nil, http.StatusBadRequest},
		{`{"kit":"own-haskell","hash":"a","stage":"build","output":"mine"}`, nil, http.StatusBadRequest},
	} {
		if response := postTo(t, d.handler, d.path()+"/failure", c.body, c.header); response.StatusCode != c.status {
			t.Errorf("%s %v: the answer is %d, want %d", c.body, c.header, response.StatusCode, c.status)
		}
	}
	answer(t, postTo(t, d.handler, "/api/courses/2026-12-10-120000-zzzz/kit/failure", `{"kit":"own-haskell","hash":"a","stage":"build"}`, nil), http.StatusNotFound, new(json.RawMessage))
	if d.written() != before {
		t.Error("a request refused wrote into the journal")
	}
}

// While the tutor answers a failure is refused with no word why.
func TestNoFailureIsGivenWhileTheTutorAnswers(t *testing.T) {
	d := withDrafts(t, &fake.Provider{})
	hash := d.confirmed()
	hold := make(chan struct{})
	d.tu.Choose(&fake.Provider{Hold: hold, Events: []provider.Event{provider.Message{Text: "…"}}})
	sent, err := d.tu.Send(d.id, "Ещё")
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if answer(t, d.give("own-haskell", hash, "build"), http.StatusConflict, &got); got["error"] == "" || got["why"] != "" {
		t.Errorf("while the tutor answers: %v", got)
	}
	close(hold)
	ended(t, d.tu, d.id, sent.Seq+1)
}

// timed is an answer that keeps the deadline its handler set last.
type timed struct {
	*httptest.ResponseRecorder
	set      bool
	deadline time.Time
}

func (w *timed) SetWriteDeadline(deadline time.Time) error {
	w.set, w.deadline = true, deadline
	return nil
}

// What asks Docker, beside a failed build more than once, is answered however long Docker takes.
func TestAnAnswerWaitsForDocker(t *testing.T) {
	o := withOwnKit(t)
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, new(json.RawMessage))
	id := o.course()
	o.env.set(image.State{State: image.Failed, Image: testImage})
	o.ide.set(id, image.State{State: image.Failed, Image: testImage}, 0)
	o.ide.onStart = image.State{State: image.Failed, Image: testImage}
	for path, method := range map[string]string{"/api/environment/own-haskell": http.MethodGet, "/api/courses/" + id + "/ide": http.MethodGet, "/api/courses/" + id + "/ide ": http.MethodPost} {
		path = strings.TrimSpace(path)
		r := httptest.NewRequest(method, "http://"+testHost+path, strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		w := &timed{ResponseRecorder: httptest.NewRecorder()}
		o.handler.ServeHTTP(w, r)
		if !w.set || !w.deadline.IsZero() || !strings.Contains(w.Body.String(), image.Failed) {
			t.Errorf("%s %s has the deadline %v, set %v: %s", method, path, w.deadline, w.set, w.Body)
		}
	}
}

// The version that can be put back stands beside a failed build alone, of a kit of the learner's own, in
// the environment of the kit and in the course's IDE.
func TestTheEarlierVersionStandsBesideAFailedBuild(t *testing.T) {
	o := withOwnKit(t)
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, new(json.RawMessage))
	id := o.course()
	o.env.previous = &kits.Previous{Hash: "2c26", Standing: kits.Ready}
	const said = `"previous":{"hash":"2c26","standing":"ready"}`
	paths := []string{"/api/environment/own-haskell", "/api/courses/" + id + "/ide"}
	for _, state := range []string{image.Failed, image.NotBuilt, image.Building, image.Built, image.NoDocker} {
		o.env.set(image.State{State: state, Image: testImage})
		o.ide.set(id, image.State{State: state, Image: testImage}, 0)
		for _, path := range paths {
			raw := string(served(t, getFrom(t, o.handler, http.MethodGet, testHost, path), "application/json; charset=utf-8"))
			if strings.Contains(raw, said) != (state == image.Failed) {
				t.Errorf("%s: %s is %s", state, path, raw)
			}
		}
	}
	o.env.set(image.State{State: image.Failed, Image: testImage})
	if raw := string(served(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/environment/abacus"), "application/json; charset=utf-8")); strings.Contains(raw, "previous") {
		t.Errorf("of a kit of the binary the state is %s", raw)
	}
}
