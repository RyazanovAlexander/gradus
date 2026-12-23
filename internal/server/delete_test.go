package server

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
)

// deleteCourseOf sends DELETE for the course as the page of gradus does, with the headers given on
// top.
func deleteCourseOf(t *testing.T, handler http.Handler, id string, header map[string]string) *http.Response {
	t.Helper()
	return deleteAt(t, handler, "/api/courses/"+id, header)
}

// deleteAt is deleteCourseOf, for any path.
func deleteAt(t *testing.T, handler http.Handler, path string, header map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodDelete, path, nil)
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Origin", "http://127.0.0.1:8158")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	for name, value := range header {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

func TestADeletionInterruptsTheTutorAndTellsTheOpenPages(t *testing.T) {
	hold := make(chan struct{})
	defer close(hold)
	ide := testIDE()
	addr, tu, _, _ := liveWith(t, &fake.Provider{Events: []provider.Event{provider.Message{Text: "Привет"}}, Hold: hold}, ide)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	s := watch(t, addr, created.ID, nil)
	s.says(t,
		`entry 1 {"seq":1,"at":…,"by":"learner","type":"course.created","data":{"request":"Go"}}`,
		`entry 2 {"seq":2,"at":…,"by":"gradus","type":"call.started","data":{"cause":1,"provider":"fake"}}`,
	)
	// The message of the model, written before the deletion, whether in the backlog or after it.
	for {
		event, ok := s.next(t)
		if !ok {
			t.Fatal("the stream ended")
		}
		if event.name == "entry" && event.id == "3" {
			break
		}
	}

	request, err := http.NewRequest(http.MethodDelete, "http://"+addr+"/api/courses/"+created.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("the deletion is %d, want 204", response.StatusCode)
	}

	// The call interrupted, nothing more written, and the page told last.
	var said []sse
	for event, ok := s.next(t); ok; event, ok = s.next(t) {
		if event.comment == "" {
			said = append(said, event)
		}
	}
	if len(said) == 0 || said[len(said)-1] != (sse{name: "deleted", data: "{}"}) {
		t.Fatalf("the stream said %+v, want deleted last", said)
	}
	for _, event := range said {
		if event.name == "entry" {
			t.Errorf("an entry was written after the message: %+v", event)
		}
	}
	if _, err := os.Lstat(tu.Store().Folder(created.ID)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the course's folder is still there: %v", err)
	}
	ide.mu.Lock()
	removed := slices.Clone(ide.removed)
	ide.mu.Unlock()
	if !slices.Equal(removed, []string{created.ID}) {
		t.Errorf("the containers removed are %q, want the course's", removed)
	}
	again := watch(t, addr, created.ID, nil)
	if again.response.StatusCode != http.StatusNotFound {
		t.Errorf("the stream of the deleted course is %d, want 404", again.response.StatusCode)
	}
}

func TestACourseThatIsNotThereIsNotDeleted(t *testing.T) {
	handler, _ := courses(t)
	for _, id := range []string{"2026-12-08-153012-aaaa", "nothing"} {
		var body map[string]string
		answer(t, deleteCourseOf(t, handler, id, nil), http.StatusNotFound, &body)
		if body["error"] == "" {
			t.Errorf("the refusal of %q says nothing", id)
		}
	}
}

func TestAnotherSiteCannotDeleteACourse(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	response := deleteCourseOf(t, handler, created.ID, map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("a deletion from another site is %d, want 403", response.StatusCode)
	}
	if !store.Has(created.ID) {
		t.Error("another site deleted the course")
	}
}

func TestADeletionWhoseContainerStaysCanBeAskedAgain(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	ide := testIDE()
	ide.removeErr = errors.New("docker did not answer")
	handler := signedIn(tu, testEnv(), ide, testSettings())
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}

	var body map[string]string
	answer(t, deleteCourseOf(t, handler, created.ID, nil), http.StatusInternalServerError, &body)
	if !tu.Store().Has(created.ID) {
		t.Fatal("the course is erased while its container stays")
	}

	ide.mu.Lock()
	ide.removeErr = nil
	ide.mu.Unlock()
	if response := deleteCourseOf(t, handler, created.ID, nil); response.StatusCode != http.StatusNoContent {
		t.Fatalf("the deletion asked again is %d, want 204", response.StatusCode)
	}
	if tu.Store().Has(created.ID) {
		t.Error("the course is still there")
	}
}

func TestNoCourseIsDeletedOnceGradusStops(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	handler := signedIn(tu, testEnv(), testIDE(), testSettings())
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if err := tu.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	answer(t, deleteCourseOf(t, handler, created.ID, nil), http.StatusServiceUnavailable, &body)
	if !tu.Store().Has(created.ID) {
		t.Error("the course is erased while gradus stops")
	}
}

func TestTheIDEOfADeletedCourseIsNotFound(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	ide := testIDE()
	// The course was deleted after the page asked whether it is there.
	ide.startErr = container.ErrDeleted
	handler := signedIn(tu, testEnv(), ide, testSettings())
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	answer(t, postTo(t, handler, "/api/courses/"+created.ID+"/ide", `{}`, nil), http.StatusNotFound, &body)
}

func TestADeletionGoesOnWhenItsPageIsClosed(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequestWithContext(gone, http.MethodDelete, "/api/courses/"+created.ID, nil)
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("the deletion of a page closed is %d, want 204: %s", recorder.Code, recorder.Body)
	}
	if store.Has(created.ID) {
		t.Error("the course is still there")
	}
}

// A deletion that interrupted the tutor and failed: the open page is given what the tutor had said and that
// it was interrupted, and the learner may write again.
func TestADeletionThatFailedTellsTheOpenPageThatTheAnswerWasInterrupted(t *testing.T) {
	hold := make(chan struct{})
	defer close(hold)
	ide := testIDE()
	ide.removeErr = errors.New("docker did not answer")
	addr, tu, _, _ := liveWith(t, &fake.Provider{Events: []provider.Event{provider.Delta{Text: "Горутина — это"}}, Hold: hold}, ide)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	s := watch(t, addr, created.ID, nil)
	entry := func(id string) sse {
		t.Helper()
		for {
			event, ok := s.next(t)
			if !ok {
				t.Fatalf("the stream ended before the entry %s", id)
			}
			if event.name == "entry" && event.id == id {
				return event
			}
		}
	}
	// The words come as a piece of the message, or as the whole of it so far.
	for {
		event, ok := s.next(t)
		if !ok {
			t.Fatal("the stream ended")
		}
		if event.name == "delta" || event.name == "partial" {
			break
		}
	}

	request, err := http.NewRequest(http.MethodDelete, "http://"+addr+"/api/courses/"+created.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("the deletion is %d, want 500", response.StatusCode)
	}
	if said := entry("3"); !strings.Contains(said.data, `"type":"call.message","data":{"call":2,"text":"Горутина — это"}`) {
		t.Errorf("the stream said %s, want the words of the tutor", said.data)
	}
	if end := entry("4"); !strings.Contains(end.data, `"type":"call.ended"`) || !strings.Contains(end.data, `"outcome":"interrupted"`) {
		t.Errorf("the stream said %s, want the call interrupted", end.data)
	}
	if _, err := tu.Send(created.ID, "Ещё"); err != nil {
		t.Errorf("a message after the failed deletion gave %v", err)
	}
}
