//go:build unix

package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
)

// Every action in a course another gradus has is 409, and says so by its word; the course is read.
func TestACourseAnotherGradusHasIsRefusedByItsWord(t *testing.T) {
	first := newTutor(t, context.Background(), &fake.Provider{})
	created, err := first.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	second := newTutorIn(t, context.Background(), course.NewStore(first.Store().Dir()), &fake.Provider{})
	handler := signedIn(second, testEnv(), testIDE(), testSettings())

	at := "/api/courses/" + created.ID
	hash := strings.Repeat("a", 64)
	refused := map[string]*http.Response{"the deletion": deleteCourseOf(t, handler, created.ID, nil)}
	for path, body := range map[string]string{
		"/messages":     `{"text":"Привет"}`,
		"/answers":      `{"tool":3,"answer":{"text":"да"}}`,
		"/goal":         `{"tool":3}`,
		"/finish":       `{"tool":3}`,
		"/kit":          `{"tool":3,"hash":"` + hash + `"}`,
		"/kit/failure":  `{"kit":"own-haskell","hash":"` + hash + `","stage":"build"}`,
		"/lesson":       `{}`,
		"/lesson/check": `{"lesson":3}`,
		"/lesson/skip":  `{"lesson":3}`,
	} {
		refused[path] = postTo(t, handler, at+path, body, nil)
	}
	for what, response := range refused {
		var said map[string]string
		answer(t, response, http.StatusConflict, &said)
		if said["why"] != "elsewhere" || said["error"] == "" {
			t.Errorf("%s is refused with %v", what, said)
		}
	}
	var got course.Course
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", at), http.StatusOK, &got)
	if got.Name != "Go" {
		t.Errorf("the course is %+v", got)
	}
	if entries, err := first.Store().Entries(created.ID); err != nil || len(entries) != 1 {
		t.Errorf("the journal holds %d entries, %v; want the one", len(entries), err)
	}
}
