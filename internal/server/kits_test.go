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
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/teacher"
	"github.com/RyazanovAlexander/gradus/web"
)

const jsonType = "application/json; charset=utf-8"

func TestTheKitsAreTheirTiles(t *testing.T) {
	body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits"), jsonType)
	want := `[{"id":"go","name":"Go","purpose":"` + teacher.Kits[0].Purpose.En + `"}]` + "\n"
	if string(body) != want {
		t.Errorf("the tiles are %s, want %s", body, want)
	}
	body = served(t, getFrom(t, settingsHandler(t, inRussian()), http.MethodGet, "127.0.0.1:8158", "/api/kits"), jsonType)
	want = `[{"id":"go","name":"Go","purpose":"` + teacher.Kits[0].Purpose.Ru + `"}]` + "\n"
	if string(body) != want {
		t.Errorf("the tiles in Russian are %s, want %s", body, want)
	}
}

func TestAKitIsInTheLanguageOfTheInterface(t *testing.T) {
	body := served(t, getFrom(t, settingsHandler(t, inRussian()), http.MethodGet, "127.0.0.1:8158", "/api/kits/go"), jsonType)
	var page struct {
		Purpose, Description string
		Steps                []struct{ Name string }
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	kit := teacher.Kits[0]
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

func TestAKitIsItsDescriptionItsStepsAndItsCommands(t *testing.T) {
	body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/go"), jsonType)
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
	kit := teacher.Kits[0]
	if page.ID != "go" || page.Name != kit.Name || page.Purpose != kit.Purpose.En || page.Description != kit.Description.En {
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
	if page.LimitSeconds != int(teacher.Commands.Limit.Seconds()) || page.LimitSeconds != 120 {
		t.Errorf("the limit is %d seconds, want teacher.yaml's", page.LimitSeconds)
	}
	if len(page.Commands) != len(teacher.Commands.Commands) {
		t.Fatalf("the commands are %+v, want teacher.yaml's", page.Commands)
	}
	for i, command := range teacher.Commands.Commands {
		got := page.Commands[i]
		if !slices.Equal(got.Run, command.Run) || !slices.Equal(got.Flags, command.Flags) || got.Paths != command.Paths {
			t.Errorf("the command %d is %+v, want %+v", i, got, command)
		}
	}
	// A command with no flag gives an empty list of them, not null; the page holds no state of the
	// image, which it asks /api/environment for.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw["commands"]), `{"run":["go","vet"],"flags":[],"paths":true}`) {
		t.Errorf("go vet is not given with no flag: %s", raw["commands"])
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

func TestTheKitsPictureIsItsFile(t *testing.T) {
	body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/go/picture"), "image/svg+xml")
	if !bytes.Equal(body, teacher.Kits[0].Picture) || !bytes.HasPrefix(body, []byte("<svg ")) {
		t.Errorf("the picture is %s, want the kit's", body)
	}
	if response := get(t, http.MethodPost, "127.0.0.1:8158", "/api/kits/go/picture"); response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST the picture: %d, want 405", response.StatusCode)
	}
}

func TestAKitThatIsNotThereIsNotFound(t *testing.T) {
	for _, path := range []string{"/api/kits/nope", "/api/kits/Go", "/api/kits/go%2Fx", "/api/kits/nope/picture", "/api/kits/go%2Fx/picture"} {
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
	saved := layeredSteps
	t.Cleanup(func() { layeredSteps = saved })
	layeredSteps = func() ([]image.LayeredStep, error) { return nil, errors.New("line 1, FROM, is a step with no name") }
	response := get(t, http.MethodGet, "127.0.0.1:8158", "/api/kits/go")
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
	want, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/kits", "/kits/go"} {
		if body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", path), "text/html; charset=utf-8"); !bytes.Equal(body, want) {
			t.Errorf("%s is not the page of the build:\n%s", path, body)
		}
	}
}

func TestThePageOfAKitThatIsNotThereIsNotFound(t *testing.T) {
	for _, path := range []string{"/kits/nope", "/kits/Go", "/kits/go%2Fx", "/kits/go/x", "/kits/"} {
		if response := get(t, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
		}
	}
	if response := get(t, http.MethodPost, "127.0.0.1:8158", "/kits/go"); response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /kits/go: %d, want 405", response.StatusCode)
	}
}
