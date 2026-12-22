package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

const examplePath = "/api/environment/own-haskell/example"

// The environment of a kit of the learner's own says how its example is, once its image is there: when
// asked, on the stream, and in the answers that leave it so; nothing says it while there is no image.
func TestTheEnvironmentSaysHowTheExampleIs(t *testing.T) {
	o := withOwnKit(t)
	three := 3
	at := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	o.env.example = &example.State{State: "failed", Code: &three, At: &at, Output: []string{"wrong"}}
	const said = `"example":{"state":"failed","code":3,"at":"2026-12-22T12:00:00Z","output":["wrong"]}`
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, new(json.RawMessage))
	state := func() string {
		t.Helper()
		return string(served(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/environment/own-haskell"), "application/json; charset=utf-8"))
	}
	if got := state(); strings.Contains(got, "example") {
		t.Errorf("while the image is built the state is %s", got)
	}
	o.env.set(image.State{State: image.Built, Image: testImage})
	if got := state(); !strings.Contains(got, said) {
		t.Errorf("the state is %s, want %s", got, said)
	}
	o.env.onBuild = image.State{State: image.Built, Image: testImage}
	for path, body := range map[string]string{"/api/environment/own-haskell/build": "{}", confirmPath: `{"hash":"` + o.shown().Card.Hash + `"}`} {
		var got json.RawMessage
		if answer(t, postTo(t, o.handler, path, body, nil), http.StatusOK, &got); !strings.Contains(string(got), said) {
			t.Errorf("%s answers %s", path, got)
		}
	}
	o.env.example = nil
	if got := state(); strings.Contains(got, "example") {
		t.Errorf("of an example that has not run the state is %s", got)
	}
}

// The learner's action runs the example of a kit of their own, and is refused as a build is, and with
// no image; a kit of the binary has none.
func TestTheLearnerRunsTheExample(t *testing.T) {
	o := withOwnKit(t)
	var refused map[string]string
	if answer(t, postTo(t, o.handler, examplePath, "{}", nil), http.StatusConflict, &refused); refused["why"] != string(kits.Unconfirmed) {
		t.Errorf("of a kit not confirmed: %v", refused)
	}
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, new(json.RawMessage))
	for _, id := range []string{"abacus", "none", "own-none", "2026-12-10-120000-abcd"} {
		answer(t, postTo(t, o.handler, "/api/environment/"+id+"/example", "{}", nil), http.StatusNotFound, new(json.RawMessage))
	}
	for _, c := range []struct {
		body   string
		header map[string]string
		status int
	}{
		{`{}`, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, http.StatusForbidden},
		{`{}`, map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "http://2026-12-10-120000-abcd.localhost:8158"}, http.StatusForbidden},
		{``, map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{`{"force": true}`, nil, http.StatusBadRequest},
	} {
		if response := postTo(t, o.handler, examplePath, c.body, c.header); response.StatusCode != c.status {
			t.Errorf("%q %v: the answer is %d, want %d", c.body, c.header, response.StatusCode, c.status)
		}
	}
	if o.env.examples != 0 {
		t.Errorf("a refused request ran the example %d times", o.env.examples)
	}
	var got environmentState
	if answer(t, postTo(t, o.handler, examplePath, "{}", nil), http.StatusConflict, &got); got.State.State != image.Building || got.Example != nil {
		t.Errorf("with no image the answer is %+v", got)
	}
	o.env.set(image.State{State: image.Built, Image: testImage})
	o.env.runs = true
	if answer(t, postTo(t, o.handler, examplePath, "{}", nil), http.StatusAccepted, &got); got.State.State != image.Built || got.Example == nil || got.Example.State != example.Running ||
		got.Version != o.shown().Card.Hash {
		t.Errorf("the answer is %+v", got)
	}
}

// The tile of a kit of the learner's own says how its example ended, of the version confirmed alone.
func TestTheTileSaysHowTheExampleEnded(t *testing.T) {
	o := withOwnKit(t)
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, new(json.RawMessage))
	if tile := o.tile(); tile.Example != "" {
		t.Errorf("before it ran the tile is %+v", tile)
	}
	if err := o.tu.Registry().Checked(o.env.built, kits.Checked{Outcome: kits.ExampleFailed, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if tile := o.tile(); tile.Example != kits.ExampleFailed {
		t.Errorf("the tile is %+v", tile)
	}
	if slices.ContainsFunc(listed(t, o.handler).Kits, func(tile listedKit) bool { return tile.ID != "own-haskell" && tile.Example != "" }) {
		t.Error("the tile of another kit says how an example ended")
	}
	o.change()
	if tile := o.tile(); tile.Example != "" || tile.Standing != kits.Unconfirmed {
		t.Errorf("of a kit changed the tile is %+v", tile)
	}
}

// The container of an example is no course's: no page reaches it by its id.
func TestTheContainerOfAnExampleIsNoCourse(t *testing.T) {
	o := withOwnKit(t)
	const id = "kit-example-own-haskell-0123abcd"
	for _, path := range []string{"/courses/" + id, "/api/courses/" + id, "/api/courses/" + id + "/ide", "/ide/" + id + "/"} {
		if response := getFrom(t, o.handler, http.MethodGet, testHost, path); response.StatusCode < http.StatusBadRequest {
			t.Errorf("%s is %d", path, response.StatusCode)
		}
	}
	if response := getFrom(t, o.handler, http.MethodGet, id+".localhost:8158", "/ide/"+id+"/"); response.StatusCode < http.StatusBadRequest {
		t.Errorf("the IDE of the container is %d", response.StatusCode)
	}
}
