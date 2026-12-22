package server

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

const ownKitPath, deletionPath = "/api/kits/own-haskell", "/api/kits/own-haskell/deletion"

func (o *ownKit) deletion() kitDeletion {
	o.t.Helper()
	var got kitDeletion
	answer(o.t, getFrom(o.t, o.handler, http.MethodGet, testHost, deletionPath), http.StatusOK, &got)
	return got
}

// Before a kit is deleted the learner is told the courses of it, those changed last first, and no other;
// whether Docker may hold something of it; and whether its image is being built.
func TestWhatGoesWithAKitIsShown(t *testing.T) {
	o := withOwnKit(t)
	if got := o.deletion(); !reflect.DeepEqual(got, kitDeletion{Courses: []kitCourse{}}) {
		t.Errorf("of a kit never confirmed there is shown %+v", got)
	}
	first, second := o.course(), o.course()
	other, err := o.store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	writeGoal(t, o.store, other.ID, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"abacus"}`)
	// A course that left the kit is of it no more; one with no goal is of none.
	left := o.course()
	writeGoal(t, o.store, left, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"abacus"}`)
	if _, err := o.store.Create("Haskell"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := o.store.Append(first, journal.Learner, "message", map[string]string{"text": "more"}); err != nil {
		t.Fatal(err)
	}
	var state image.State
	o.confirm(o.shown().Hash, http.StatusAccepted, &state)
	o.env.state.State = image.Building
	want := kitDeletion{Courses: []kitCourse{{first, "S"}, {second, "S"}}, Docker: true, Building: true}
	got := o.deletion()
	for i := range got.Courses {
		if got.Courses[i].Name == "" {
			t.Errorf("the course %s has no name", got.Courses[i].ID)
		}
		got.Courses[i].Name = "S"
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("there is shown %+v, want %+v", got, want)
	}
	for _, id := range []string{"abacus", "own-none", "none"} {
		var body map[string]string
		answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/kits/"+id+"/deletion"), http.StatusNotFound, &body)
	}
}

// The deletion answers what is left in Docker, or that nothing is, or why the kit is not deleted.
func TestTheLearnerDeletesAKitOfTheirOwn(t *testing.T) {
	o := withOwnKit(t)
	if got := deleteAt(t, o.handler, ownKitPath, nil).StatusCode; got != http.StatusNoContent {
		t.Errorf("a deletion is %d", got)
	}
	o.env.left = &image.Left{Images: []string{"gradus-course:x"}, Volume: "gradus-cache", Error: "busy"}
	var said struct {
		Left image.Left `json:"left"`
	}
	answer(t, deleteAt(t, o.handler, ownKitPath, nil), http.StatusOK, &said)
	if !reflect.DeepEqual(said.Left, *o.env.left) {
		t.Errorf("there is left %+v", said.Left)
	}
	for _, refused := range []struct {
		err    error
		status int
	}{
		{kits.ErrNoOwn, http.StatusNotFound},
		{container.ErrStopping, http.StatusServiceUnavailable},
		{errors.New("no space left on device"), http.StatusInternalServerError},
	} {
		o.env.deleteErr = refused.err
		var body map[string]string
		if answer(t, deleteAt(t, o.handler, ownKitPath, nil), refused.status, &body); body["error"] == "" {
			t.Errorf("the refusal of %v says nothing", refused.err)
		}
	}
	if want := slices.Repeat([]string{"own-haskell"}, 5); !slices.Equal(o.env.deleted, want) {
		t.Errorf("deleted are %q", o.env.deleted)
	}
}

// Another site deletes no kit, nor does the page of an IDE, which is of an origin of its own.
func TestAnotherSiteCannotDeleteAKit(t *testing.T) {
	o := withOwnKit(t)
	for _, header := range []map[string]string{
		{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"},
		{"Origin": "http://2026-12-10-120000-abcd.localhost:8158", "Sec-Fetch-Site": "cross-site"},
		{"Origin": "http://2026-12-10-120000-abcd.localhost:8158", "Sec-Fetch-Site": ""},
	} {
		if got := deleteAt(t, o.handler, ownKitPath, header).StatusCode; got != http.StatusForbidden {
			t.Errorf("a deletion from %s is %d, want 403", header["Origin"], got)
		}
	}
	if len(o.env.deleted) != 0 {
		t.Errorf("deleted are %q", o.env.deleted)
	}
}

// Files of the kit kept, which the learner never confirmed, are told of.
func TestTheFilesKeptAreShownBeforeTheDeletion(t *testing.T) {
	o := withOwnKit(t)
	kittest.PutOwn(t, filepath.Join(filepath.Dir(o.folder), ".kept", "haskell"), "0123456789ab")
	if got := o.deletion(); !got.Kept {
		t.Errorf("there is shown %+v", got)
	}
}

// While the folder of the kits cannot be read nobody knows whether the kit is there: it is not said to be
// gone. One of the binary is still none of the learner's.
func TestAKitIsNotGoneWhileItsFolderCannotBeRead(t *testing.T) {
	o := withOwnKit(t)
	folder := filepath.Dir(o.folder)
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(folder, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var refused map[string]string
	answer(t, getFrom(t, o.handler, http.MethodGet, testHost, deletionPath), http.StatusInternalServerError, &refused)
	if refused["error"] == "" || strings.Contains(refused["error"], folder) {
		t.Errorf("the refusal says %q", refused["error"])
	}
	answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/kits/"+kittest.ID+"/deletion"), http.StatusNotFound, &refused)
}

// Docker may hold something of a kit where its mark does not say that it does not: the confirmations
// cannot be read, or the deletion of one of the same name is not over.
func TestDockerIsToldOfWhereTheMarkSaysNothing(t *testing.T) {
	for name, given := range map[string]func(*ownKit) error{
		"confirmations not read": func(o *ownKit) error { return os.WriteFile(o.marks, []byte("{"), 0o600) },
		"a deletion not over": func(o *ownKit) error {
			return os.MkdirAll(filepath.Join(filepath.Dir(o.folder), ".removed", "haskell"), 0o700)
		},
	} {
		t.Run(name, func(t *testing.T) {
			o := withOwnKit(t)
			if got := o.deletion(); got.Docker {
				t.Fatalf("of a kit never confirmed there is shown %+v", got)
			}
			if err := given(o); err != nil {
				t.Fatal(err)
			}
			if got := o.deletion(); !got.Docker {
				t.Errorf("there is shown %+v", got)
			}
		})
	}
}
