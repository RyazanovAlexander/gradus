package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/web"
)

const jsonType = "application/json; charset=utf-8"

// withTheKitOfTheTests is the kit of the tests, which the tutor of the tests gives the server beside
// the kits of the binary: what the server gives of a kit it takes from the tutor's kits, and knows
// no kit by its name (DECISIONS.md, entry 41).
func withTheKitOfTheTests(t *testing.T) kits.Kit {
	t.Helper()
	kit, ok := kits.Find(kittest.Kits(t), kittest.ID)
	if !ok {
		t.Fatal("no kit of the tests")
	}
	return kit
}

func TestTheKitsAreTheirTiles(t *testing.T) {
	withTheKitOfTheTests(t)
	for lang, handler := range map[string]http.Handler{language.English: nil, language.Russian: settingsHandler(t, inRussian())} {
		var tiles []kitTile
		for _, kit := range kittest.Kits(t) {
			tiles = append(tiles, kitTile{ID: kit.ID, Name: kit.Name, Purpose: kit.Purpose.In(lang)})
		}
		want, err := json.Marshal(tiles)
		if err != nil {
			t.Fatal(err)
		}
		response := get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits")
		if handler != nil {
			response = getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/kits")
		}
		if body := served(t, response, jsonType); string(body) != string(want)+"\n" {
			t.Errorf("the tiles in %s are %s, want %s", lang, body, want)
		}
	}
	if len(kittest.Kits(t)) < 2 {
		t.Errorf("the tiles are of %d kits, want those of the binary and the test's", len(kittest.Kits(t)))
	}
}

func TestAKitIsInTheLanguageOfTheInterface(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	body := served(t, getFrom(t, settingsHandler(t, inRussian()), http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType)
	var page struct {
		Purpose, Description string
		Environment          struct{ Form, Text string }
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.Purpose != kit.Purpose.Ru || page.Description != kit.Description.Ru ||
		page.Environment.Form != string(kits.Markdown) || page.Environment.Text != kit.Environment.Text.Ru {
		t.Errorf("the kit is %+v, want %+v, %+v and %+v", page, kit.Purpose, kit.Description, kit.Environment)
	}
}

// Each kit's page is its own description and its own commands, from its folder.
func TestAKitIsItsDescriptionItsEnvironmentAndItsCommands(t *testing.T) {
	withTheKitOfTheTests(t)
	for _, kit := range kittest.Kits(t) {
		testAKitsPage(t, kit)
	}
}

func testAKitsPage(t *testing.T, kit kits.Kit) {
	t.Helper()
	body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType)
	var page struct {
		ID, Name, Purpose, Description string
		Environment                    *struct{ Form, Text string }
		Commands                       []struct {
			Run, Flags []string
			Paths      bool
		}
		LimitSeconds int
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.ID != kit.ID || page.Name != kit.Name || page.Purpose != kit.Purpose.En || page.Description != kit.Description.En {
		t.Errorf("the kit is %+v, want %+v", page, kit)
	}
	// The description of the environment is the kit's own: none, its text in Markdown, or, in HTML,
	// its form alone, the page framing the document.
	switch environment := page.Environment; kit.Environment.Form {
	case "":
		if environment != nil {
			t.Errorf("the environment of %s, which has none, is %+v", kit.ID, environment)
		}
	case kits.Markdown:
		if environment == nil || environment.Form != "markdown" || environment.Text != kit.Environment.Text.En {
			t.Errorf("the environment of %s is %+v, want its Markdown", kit.ID, environment)
		}
	case kits.HTML:
		if environment == nil || environment.Form != "html" || environment.Text != "" ||
			!strings.Contains(string(body), `"environment":{"form":"html"}`) {
			t.Errorf("the environment of %s is %+v, want its form alone", kit.ID, environment)
		}
	}
	if page.LimitSeconds != wholeSeconds(kit.Commands.Limit) {
		t.Errorf("the limit of %s is %d seconds, want its teacher.yaml's, %v", kit.ID, page.LimitSeconds, kit.Commands.Limit)
	}
	if len(page.Commands) != len(kit.Commands.Commands) {
		t.Fatalf("the commands of %s are %+v, want its teacher.yaml's", kit.ID, page.Commands)
	}
	for i, command := range kit.Commands.Commands {
		got := page.Commands[i]
		if !slices.Equal(got.Run, command.Run) || !slices.Equal(got.Flags, command.Flags) || got.Paths != command.Paths {
			t.Errorf("the command %d of %s is %+v, want %+v", i, kit.ID, got, command)
		}
	}
	// A command with no flag gives an empty list of them, not null; the page holds no state of the
	// image, which it asks /api/environment for.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw["commands"]), `"flags":null`) {
		t.Errorf("a command of %s is given with null for no flag: %s", kit.ID, raw["commands"])
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	if want := []string{"commands", "description", "environment", "id", "limitSeconds", "name", "purpose"}; !slices.Equal(keys, want) {
		t.Errorf("the kit has the fields %q, want %q", keys, want)
	}
}

// The kit of the tests, whose commands are none of another kit's, is given with its own.
func TestTheKitOfTheTestsIsGivenWithItsOwnCommands(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	body := string(served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType))
	want := `"commands":[{"run":["abacus","count"],"flags":[],"paths":true},{"run":["abacus","check"],"flags":["-strict"],"paths":true}],"limitSeconds":30}`
	if !strings.HasSuffix(body, want+"\n") {
		t.Errorf("the kit of the tests is %s, want it to end %s", body, want)
	}
}

func TestTheKitsPictureIsItsFile(t *testing.T) {
	withTheKitOfTheTests(t)
	for _, kit := range kittest.Kits(t) {
		body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID+"/picture"), "image/svg+xml")
		if !bytes.Equal(body, kit.Picture) || !bytes.HasPrefix(body, []byte("<svg ")) {
			t.Errorf("the picture of %s is %s, want the kit's", kit.ID, body)
		}
		if response := get(t, http.MethodPost, "127.0.0.1:8158", "/api/kits/"+kit.ID+"/picture"); response.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("POST the picture of %s: %d, want 405", kit.ID, response.StatusCode)
		}
	}
}

func TestAKitThatIsNotThereIsNotFound(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	for _, path := range []string{"/api/kits/nope", "/api/kits/Abacus", "/api/kits/" + kit.ID + "%2Fx", "/api/kits/nope/picture", "/api/kits/" + kit.ID + "%2Fx/picture"} {
		response := get(t, http.MethodGet, "127.0.0.1:8158", path)
		body, _ := io.ReadAll(response.Body)
		if response.StatusCode != http.StatusNotFound || !strings.Contains(string(body), `"error":"there is no kit `) {
			t.Errorf("%s: %d %s, want 404", path, response.StatusCode, body)
		}
	}
	if response := get(t, http.MethodPost, "127.0.0.1:8158", "/api/kits"); response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/kits: %d, want 405", response.StatusCode)
	}
}

// withKit is gradus's handler whose tutor has the one kit, kit, with the settings set.
func withKit(t *testing.T, kit kits.Kit, set *fakeSettings) http.Handler {
	t.Helper()
	tu := tutor.New(context.Background(), course.NewStore(filepath.Join(t.TempDir(), "courses")), &fake.Provider{}, []kits.Kit{kit})
	return Handler(tu, testEnv(), testIDE(), set)
}

// A kit with no description of its environment is given with null for it.
func TestAKitWithNoEnvironmentIsGivenWithNone(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	kit.Environment = kits.Environment{}
	body := served(t, getFrom(t, withKit(t, kit, testSettings()), http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType)
	if !strings.Contains(string(body), `"environment":null`) {
		t.Errorf("the kit is %s, want its environment null", body)
	}
}

// The description of a kit's environment in HTML is the kit's document, in the language of the
// interface, under a policy of its own: no script runs in it, nothing outside it loads, and only
// gradus's own pages frame it (DECISIONS.md, entry 41).
func TestTheDescriptionOfAnEnvironmentInHTMLIsSandboxed(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	kit.Environment = kits.Environment{Form: kits.HTML, Text: language.Words{En: "<!doctype html><p>beads", Ru: "<!doctype html><p>костяшки"}}
	for set, want := range map[*fakeSettings]string{testSettings(): "<!doctype html><p>beads", inRussian(): "<!doctype html><p>костяшки"} {
		handler := withKit(t, kit, set)
		response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/kits/"+kit.ID+"/environment")
		body, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != http.StatusOK || string(body) != want {
			t.Errorf("the description is %d %s, %v; want %s", response.StatusCode, body, err, want)
		}
		for header, value := range map[string]string{
			"Content-Type":            "text/html; charset=utf-8",
			"Content-Security-Policy": environmentPolicy,
			"X-Frame-Options":         "SAMEORIGIN",
			"X-Content-Type-Options":  "nosniff",
			"Referrer-Policy":         "no-referrer",
			"Cache-Control":           "no-store",
		} {
			if got := response.Header.Get(header); got != value {
				t.Errorf("%s is %q, want %q", header, got, value)
			}
		}
		page := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType)
		if !strings.Contains(string(page), `"environment":{"form":"html"}`) {
			t.Errorf("the kit is %s, want its environment's form alone", page)
		}
	}
	for _, policy := range []string{"sandbox allow-same-origin;", "default-src 'none'", "frame-ancestors 'self'"} {
		if !strings.Contains(environmentPolicy, policy) {
			t.Errorf("the policy %q does not hold %q", environmentPolicy, policy)
		}
	}
	if strings.Contains(environmentPolicy, "script") {
		t.Errorf("the policy %q allows a script", environmentPolicy)
	}
}

// Only a kit there, with a description in HTML, has a document of it: a kit in Markdown has none.
func TestTheDescriptionOfAnEnvironmentThatIsNotThereIsNotFound(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	for _, path := range []string{"/kits/" + kit.ID + "/environment", "/kits/nope/environment"} {
		if response := get(t, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
		}
	}
	if response := get(t, http.MethodPost, "127.0.0.1:8158", "/kits/"+kit.ID+"/environment"); response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST the environment: %d, want 405", response.StatusCode)
	}
}

func TestTheLimitIsInWholeSecondsRoundedUp(t *testing.T) {
	for d, want := range map[time.Duration]int{
		2 * time.Minute:         120,
		1500 * time.Millisecond: 2,
		500 * time.Millisecond:  1,
	} {
		if got := wholeSeconds(d); got != want {
			t.Errorf("%v is %d seconds, want %d", d, got, want)
		}
	}
}

func TestThePagesOfTheKitsAreThePageOfTheBuild(t *testing.T) {
	withTheKitOfTheTests(t)
	want, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{"/kits"}
	for _, kit := range kittest.Kits(t) {
		paths = append(paths, "/kits/"+kit.ID)
	}
	for _, path := range paths {
		if body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", path), "text/html; charset=utf-8"); !bytes.Equal(body, want) {
			t.Errorf("%s is not the page of the build:\n%s", path, body)
		}
	}
}

func TestThePageOfAKitThatIsNotThereIsNotFound(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	for _, path := range []string{"/kits/nope", "/kits/Abacus", "/kits/" + kit.ID + "%2Fx", "/kits/" + kit.ID + "/x", "/kits/"} {
		if response := get(t, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
		}
	}
	if response := get(t, http.MethodPost, "127.0.0.1:8158", "/kits/"+kit.ID); response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /kits/%s: %d, want 405", kit.ID, response.StatusCode)
	}
}

// The description of a kit's environment is written by hand, and the image of every kit is still
// the one Dockerfile embedded in internal/image: until it leaves for its kit's folder, a
// description that names the image's steps names each, in each language, as the build's card does,
// so that a version raised in the Dockerfile and not in the description fails here (DECISIONS.md,
// entry 41).
func TestTheDescriptionsOfTheKitsNameTheStepsOfTheImage(t *testing.T) {
	steps, err := image.StepNames()
	if err != nil {
		t.Fatal(err)
	}
	described := 0
	for _, kit := range kits.Builtin {
		if kit.Environment.Form == "" {
			continue
		}
		described++
		for _, step := range steps {
			for lang, text := range map[string]string{language.Russian: kit.Environment.Text.Ru, language.English: kit.Environment.Text.En} {
				if name := image.StepIn(step, lang); !strings.Contains(text, name) {
					t.Errorf("the description of %s in %s does not name the step %q", kit.ID, lang, name)
				}
			}
		}
	}
	if described == 0 {
		t.Skip("no kit of the binary has a description")
	}
}
