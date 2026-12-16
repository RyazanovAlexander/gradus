package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/web"
)

const jsonType = "application/json; charset=utf-8"

// withTheKitOfTheTests gives the server the kits of the binary and the kit of the tests, and the
// kit of the tests: what the server gives of a kit it takes from the registry, and knows no kit by
// its name (DECISIONS.md, entry 41).
func withTheKitOfTheTests(t *testing.T) kits.Kit {
	t.Helper()
	saved := registry
	t.Cleanup(func() { registry = saved })
	registry = kittest.Kits(t)
	i := slices.IndexFunc(registry, func(kit kits.Kit) bool { return kit.ID == kittest.ID })
	return registry[i]
}

func TestTheKitsAreTheirTiles(t *testing.T) {
	withTheKitOfTheTests(t)
	for lang, handler := range map[string]http.Handler{language.English: nil, language.Russian: settingsHandler(t, inRussian())} {
		var tiles []kitTile
		for _, kit := range registry {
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
	if len(registry) < 2 {
		t.Errorf("the tiles are of %d kits, want those of the binary and the test's", len(registry))
	}
}

func TestAKitIsInTheLanguageOfTheInterface(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	body := served(t, getFrom(t, settingsHandler(t, inRussian()), http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType)
	var page struct {
		Purpose, Description string
		Steps                []struct{ Name string }
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.Purpose != kit.Purpose.Ru || page.Description != kit.Description.Ru {
		t.Errorf("the kit is %+v, want %+v and %+v", page, kit.Purpose, kit.Description)
	}
	steps, err := image.LayeredSteps()
	if err != nil {
		t.Fatal(err)
	}
	for i, step := range steps {
		if page.Steps[i].Name != step.Name {
			t.Errorf("the step %d is %q, want the Dockerfile's %q", i, page.Steps[i].Name, step.Name)
		}
	}
}

// Each kit's page is its own description and its own commands, from its folder.
func TestAKitIsItsDescriptionItsStepsAndItsCommands(t *testing.T) {
	withTheKitOfTheTests(t)
	for _, kit := range registry {
		testAKitsPage(t, kit)
	}
}

func testAKitsPage(t *testing.T, kit kits.Kit) {
	t.Helper()
	body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID), jsonType)
	var page struct {
		ID, Name, Purpose, Description string
		Steps                          []struct{ Name, Layer string }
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
	// The steps, the versions among them, and their layers are the Dockerfile's, read from it, the
	// names in English: no second list.
	steps, err := image.LayeredSteps()
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Steps) != len(steps) {
		t.Fatalf("the steps are %q, want the Dockerfile's %q", page.Steps, steps)
	}
	for i, step := range steps {
		if page.Steps[i].Name != image.StepIn(step.Name, language.English) || page.Steps[i].Layer != step.Layer {
			t.Errorf("the step %d is %q, want the Dockerfile's %q", i, page.Steps[i], step)
		}
	}
	if !strings.Contains(string(body), `"steps":[{"name":"code-server 4.149.1","layer":"ide"},`) {
		t.Errorf("a step is not given as its name and its layer: %s", body)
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
	if want := []string{"commands", "description", "id", "limitSeconds", "name", "purpose", "steps"}; !slices.Equal(keys, want) {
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
	for _, kit := range registry {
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

func TestAKitWithNoStepsIsAFaultOfGradus(t *testing.T) {
	kit := withTheKitOfTheTests(t)
	saved := layeredSteps
	t.Cleanup(func() { layeredSteps = saved })
	layeredSteps = func() ([]image.LayeredStep, error) { return nil, errors.New("line 1, FROM, is a step with no name") }
	response := get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+kit.ID)
	body, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusInternalServerError || !strings.Contains(string(body), "the steps of the image: line 1") {
		t.Errorf("%d %s, want 500", response.StatusCode, body)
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
	for _, kit := range registry {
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
