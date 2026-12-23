package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// ownKit is gradus with a kit of the learner's own, haskell, put into their folder.
type ownKit struct {
	t       *testing.T
	folder  string // the kit's
	marks   string
	store   *course.Store
	tu      *tutor.Tutor
	env     *fakeEnv
	ide     *fakeIDE
	handler http.Handler
}

func withOwnKit(t *testing.T) *ownKit {
	t.Helper()
	courses := filepath.Join(t.TempDir(), "courses")
	own := kits.OwnFolder(courses)
	kittest.PutOwn(t, own, "haskell")
	o := &ownKit{t: t, folder: filepath.Join(own, "haskell"), marks: filepath.Join(courses, kits.MarksFile), store: course.NewStore(courses), env: testEnv(), ide: testIDE()}
	o.tu = newTutorOf(t, context.Background(), o.store, &fake.Provider{}, kits.NewRegistry(kittest.Kits(t), own))
	o.tu.Execute(o.ide, "")
	o.handler = signedIn(o.tu, o.env, o.ide, testSettings())
	return o
}

const confirmationPath, confirmPath = "/api/kits/own-haskell/confirmation", "/api/kits/own-haskell/confirm"

func (o *ownKit) shown() kitConfirmation {
	o.t.Helper()
	var got kitConfirmation
	answer(o.t, getFrom(o.t, o.handler, http.MethodGet, testHost, confirmationPath), http.StatusOK, &got)
	return got
}

func (o *ownKit) confirm(hash string, status int, value any) {
	o.t.Helper()
	answer(o.t, postTo(o.t, o.handler, confirmPath, `{"hash":"`+hash+`"}`, nil), status, value)
}

// change adds a line of a comment to the kit's list of commands, and that alone.
func (o *ownKit) change() {
	o.t.Helper()
	at := filepath.Join(o.folder, "teacher.yaml")
	content, err := os.ReadFile(at)
	if err != nil {
		o.t.Fatal(err)
	}
	if err := os.WriteFile(at, append(content, "# more\n"...), 0o600); err != nil {
		o.t.Fatal(err)
	}
}

// tile is the tile of the kit on the page of kits.
func (o *ownKit) tile() listedKit {
	o.t.Helper()
	list := listed(o.t, o.handler)
	at := slices.IndexFunc(list.Kits, func(tile listedKit) bool { return tile.ID == "own-haskell" })
	if at < 0 {
		o.t.Fatalf("the tiles are %+v", list.Kits)
	}
	return list.Kits[at]
}

// listed is what the page of kits shows.
func listed(t *testing.T, handler http.Handler) kitList {
	t.Helper()
	var list kitList
	answer(t, getFrom(t, handler, http.MethodGet, testHost, "/api/kits"), http.StatusOK, &list)
	return list
}

// course is a course whose goal names the kit, with a folder lesson.
func (o *ownKit) course() string {
	o.t.Helper()
	created, err := o.store.Create("Haskell")
	if err != nil {
		o.t.Fatal(err)
	}
	writeGoal(o.t, o.store, created.ID, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(o.store.Folder(created.ID)), "lesson"), 0o700); err != nil {
		o.t.Fatal(err)
	}
	return created.ID
}

// The learner is shown the kit's card and the contents of its files, and confirms what they were shown:
// the kit is then one of those a course may take, and those very files are built.
func TestTheLearnerConfirmsAKitOfTheirOwn(t *testing.T) {
	o := withOwnKit(t)
	shown := o.shown()
	if shown.ID != "own-haskell" || shown.Standing != kits.Unconfirmed || shown.Error != "" || shown.Card == nil || len(shown.Card.Hash) != 64 ||
		shown.Card.Files[0].Path != "image/Dockerfile" || !strings.Contains(shown.Texts["image/Dockerfile"], "FROM ") || shown.Texts["teacher.yaml"] == "" {
		t.Fatalf("the learner is shown %+v", shown)
	}
	var state image.State
	o.confirm(shown.Card.Hash, http.StatusAccepted, &state)
	if state.State != image.Building || o.env.builds != 1 || o.env.built.ID != "own-haskell" || o.env.built.Confirmed != shown.Card.Hash || state.Version != shown.Card.Hash || o.ide.woken != 1 {
		t.Errorf("confirmed, the state is %+v, %d built, the kit %s of %q, %d woken", state, o.env.builds, o.env.built.ID, o.env.built.Confirmed, o.ide.woken)
	}
	if again := o.shown(); again.Standing != kits.Ready || again.Card.Hash != shown.Card.Hash {
		t.Errorf("confirmed, the learner is shown %s", again.Standing)
	}
	if tile := o.tile(); tile.Standing != kits.Ready || tile.Hash != shown.Card.Hash {
		t.Errorf("confirmed, the tile is %+v", tile)
	}
	answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/environment/own-haskell"), http.StatusOK, &state)

	// A file changed asks for it again, and the card says what changed.
	o.change()
	if tile := o.tile(); tile.Standing != kits.Unconfirmed || tile.Hash == shown.Card.Hash {
		t.Errorf("changed, the tile is %+v", tile)
	}
	if again := o.shown(); again.Standing != kits.Unconfirmed || again.Card.Replaces == nil || again.Card.Replaces.Hash != shown.Card.Hash ||
		!slices.Equal(again.Card.Replaces.Changed, []string{"teacher.yaml"}) {
		t.Errorf("changed, the learner is shown %s, %+v", again.Standing, again.Card)
	}
	var refused map[string]string
	answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/environment/own-haskell"), http.StatusConflict, &refused)
}

// A folder of kits that cannot be read does not say that a kit is not there: the learner is told why, with
// no path of their disk. A kit of the binary, or of no such name, is still none of theirs.
func TestAKitSaysThatItsFolderCannotBeRead(t *testing.T) {
	o := withOwnKit(t)
	folder := filepath.Dir(o.folder)
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(folder, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if list := listed(t, o.handler); len(list.Kits) != len(kittest.Kits(t)) || list.MarksFault != "" ||
		!strings.HasPrefix(list.Fault, "the folder of your own kits cannot be read: ") || strings.Contains(list.Fault, folder) {
		t.Errorf("the page of kits shows %+v", list)
	}
	shown := o.shown()
	if shown.Standing != kits.Unreadable || !strings.HasPrefix(shown.Error, "the folder of your own kits cannot be read: ") ||
		strings.Contains(shown.Error, folder) || shown.Card != nil || shown.Previous != nil {
		t.Errorf("the learner is shown %+v", shown)
	}
	var refused map[string]string
	answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/kits/"+kittest.ID+"/confirmation"), http.StatusNotFound, &refused)
}

// The confirmations that cannot be read are said with the kit, which is then not confirmed: the one that
// follows writes them anew.
func TestAKitSaysThatTheConfirmationsCannotBeRead(t *testing.T) {
	o := withOwnKit(t)
	if fault := o.shown().MarksFault; fault != "" {
		t.Errorf("with no confirmation at all, the learner is told %q", fault)
	}
	if err := os.WriteFile(o.marks, []byte(`{"kitz": {}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	shown := o.shown()
	if shown.Standing != kits.Unconfirmed || !strings.Contains(shown.MarksFault, "kitz") {
		t.Errorf("the learner is shown %s, %q", shown.Standing, shown.MarksFault)
	}
	if list := listed(t, o.handler); list.MarksFault != shown.MarksFault || list.Fault != "" || o.tile().Standing != kits.Unconfirmed {
		t.Errorf("the page of kits shows %+v", list)
	}
	var state image.State
	o.confirm(shown.Hash, http.StatusAccepted, &state)
	if again := o.shown(); again.Standing != kits.Ready || again.MarksFault != "" {
		t.Errorf("confirmed, the learner is shown %s, %q", again.Standing, again.MarksFault)
	}
}

// The kit confirmed, its state is said whatever Docker answers.
func TestAConfirmationSaysTheStateOfTheImage(t *testing.T) {
	for _, state := range []string{image.Built, image.NoDocker} {
		o := withOwnKit(t)
		o.env.onBuild = image.State{State: state, Image: testImage}
		var got image.State
		o.confirm(o.shown().Card.Hash, http.StatusOK, &got)
		if got.State != state || o.shown().Standing != kits.Ready {
			t.Errorf("confirmed, the state is %+v and the kit %s", got, o.shown().Standing)
		}
	}
}

// A confirmation of files that changed since they were shown, of a kit that cannot be read or is not
// there, one with no hash and one that cannot be written confirm nothing and build nothing.
func TestAConfirmationRefused(t *testing.T) {
	o := withOwnKit(t)
	hash := o.shown().Card.Hash
	var refused map[string]string
	for body, status := range map[string]int{
		`{}`: http.StatusBadRequest, `{"hash":""}`: http.StatusBadRequest, `{"hash":"` + hash + `","more":1}`: http.StatusBadRequest,
		`{"hash":1}`: http.StatusBadRequest, `[]`: http.StatusBadRequest, `{"hash":"` + strings.Repeat("a", 1<<20) + `"}`: http.StatusRequestEntityTooLarge,
	} {
		answer(t, postTo(t, o.handler, confirmPath, body, nil), status, &refused)
	}
	answer(t, postTo(t, o.handler, confirmPath, `{"hash":"`+hash+`"}`, map[string]string{"Content-Type": "text/plain"}), http.StatusUnsupportedMediaType, &refused)
	if response := postTo(t, o.handler, confirmPath, `{"hash":"`+hash+`"}`, map[string]string{"Origin": "https://example.com", "Sec-Fetch-Site": "cross-site"}); response.StatusCode != http.StatusForbidden {
		t.Errorf("another site's confirmation is %d, want 403", response.StatusCode)
	}
	for _, id := range []string{"own-none", kittest.ID, "haskell"} {
		answer(t, postTo(t, o.handler, "/api/kits/"+id+"/confirm", `{"hash":"`+hash+`"}`, nil), http.StatusNotFound, &refused)
		answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/kits/"+id+"/confirmation"), http.StatusNotFound, &refused)
	}

	o.change()
	o.confirm(hash, http.StatusConflict, &refused)
	if refused["why"] != "changed" || refused["error"] == "" {
		t.Errorf("files changed since are refused with %v", refused)
	}
	extra := filepath.Join(o.folder, "notes.md")
	if err := os.WriteFile(extra, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	o.confirm(hash, http.StatusConflict, &refused)
	if refused["why"] != "unreadable" {
		t.Errorf("a kit that cannot be read is refused with %v", refused)
	}
	if shown := o.shown(); shown.Standing != kits.Unreadable || shown.Card != nil || shown.Error != "the file notes.md is not one a kit holds" {
		t.Errorf("of a kit that cannot be read the learner is shown %+v", shown)
	}
	if _, err := os.Lstat(o.marks); !os.IsNotExist(err) {
		t.Errorf("a mark was written: %v", err)
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}

	// A folder in the place of the file of the marks: it cannot be written.
	if err := os.MkdirAll(filepath.Join(o.marks, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	o.confirm(o.shown().Card.Hash, http.StatusInternalServerError, &refused)
	if refused["error"] == "" {
		t.Error("a confirmation that is not written says nothing")
	}
	if o.env.builds != 0 || o.ide.woken != 0 {
		t.Errorf("refused, %d were built and %d woken", o.env.builds, o.ide.woken)
	}
}

// A command of the model runs in the kit as it is confirmed when the command comes (DECISIONS.md, entry
// 45), through gradus mcp too: refused once a file changed, and run again once that version is
// confirmed.
func TestACommandRunsInTheKitConfirmedNow(t *testing.T) {
	o := withOwnKit(t)
	o.ide.result = container.Result{Output: "ok\n"}
	id := o.course()
	keepToken(t, o.store.Dir())
	srv := httptest.NewServer(o.handler)
	defer srv.Close()
	run := func() error {
		_, err := toolset.Remote(srv.URL, o.store.Folder(id))(context.Background(), "lesson", []string{"abacus", "count", "."})
		return err
	}
	var state image.State
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
	if err := run(); err != nil {
		t.Errorf("of a kit confirmed the run is refused: %v", err)
	}
	o.change()
	const want = `the course has no kit to run it in: the goal confirmed last names the learner's own kit "own-haskell", whose files, as they are now, the learner has not confirmed`
	if err := run(); err == nil || err.Error() != want {
		t.Errorf("of a kit changed the run gives %v", err)
	}
	if len(o.ide.ran) != 1 {
		t.Errorf("the container ran %q", o.ide.ran)
	}
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
	if err := run(); err != nil || len(o.ide.ran) != 2 {
		t.Errorf("confirmed again, the run gives %v; ran %q", err, o.ide.ran)
	}
}

// The container of a course whose kit was changed under it goes on: the IDE is there, with why no
// other would start, and shows the files of the lesson; its start starts nothing.
func TestTheIDEOfAKitChangedUnderItGoesOn(t *testing.T) {
	o := withOwnKit(t)
	id := o.course()
	var state image.State
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
	o.ide.living = o.env.built
	o.change()
	path := "/api/courses/" + id + "/ide"
	for _, response := range []*http.Response{getFrom(t, o.handler, http.MethodGet, testHost, path), postTo(t, o.handler, path, `{}`, nil)} {
		var got ideState
		answer(t, response, http.StatusOK, &got)
		if got.State.State != container.Running || got.Why != kits.Unconfirmed || got.Kit != "own-haskell" {
			t.Errorf("the IDE is %+v", got)
		}
	}
	if len(o.ide.started) != 0 {
		t.Errorf("started %q", o.ide.started)
	}
	if err := os.WriteFile(filepath.Join(course.WorkspacePath(o.store.Folder(id)), "lesson", "sums.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var paths map[string][]string
	answer(t, getFrom(t, o.handler, http.MethodGet, testHost, "/api/courses/"+id+"/paths"), http.StatusOK, &paths)
	if !slices.Contains(paths["paths"], "lesson/sums.txt") {
		t.Errorf("the paths are %v", paths)
	}
}

// The page of a course on the kit is told at once that it was confirmed.
func TestAConfirmationReachesThePageOfTheCourse(t *testing.T) {
	o := withOwnKit(t)
	id := o.course()
	states, stop := watchIDE(t.Context(), "http://x", o.ide, o.env, id, func() kits.Named {
		named, err := o.tu.Kit(id)
		if err != nil {
			t.Error(err)
		}
		return named
	}, testSettings().Language)
	defer stop()
	next := func(want string, why kits.Standing) {
		t.Helper()
		select {
		case got := <-states:
			if got.State.State != want || got.Why != why {
				t.Errorf("the page is told %+v, want %s %q", got, want, why)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("the page is not told %s", want)
		}
	}
	next(container.NoKit, kits.Unconfirmed)
	var state image.State
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
	next(image.Built, "")
}

// The page of a course is told of the build of a kit whose files the learner put back by hand, which wakes
// nobody: the build is watched while the kit is not confirmed too.
func TestTheBuildOfAKitPutBackByHandReachesThePageOfTheCourse(t *testing.T) {
	o := withOwnKit(t)
	id := o.course()
	var state image.State
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
	at := filepath.Join(o.folder, "teacher.yaml")
	confirmed, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	o.change()
	states, stop := watchIDE(t.Context(), "http://x", o.ide, o.env, id, func() kits.Named {
		named, err := o.tu.Kit(id)
		if err != nil {
			t.Error(err)
		}
		return named
	}, testSettings().Language)
	defer stop()
	next := func(want string, why kits.Standing) {
		t.Helper()
		select {
		case got := <-states:
			if got.State.State != want || got.Why != why {
				t.Errorf("the page is told %+v, want %s %q", got, want, why)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("the page is not told %s", want)
		}
	}
	next(container.NoKit, kits.Unconfirmed)
	if err := os.WriteFile(at, confirmed, 0o600); err != nil {
		t.Fatal(err)
	}
	o.ide.set(id, image.State{State: image.Building}, 0)
	o.env.set(image.State{State: image.Building})
	next(image.Building, "")
}

// A Docker that takes as long to answer as the server has to write an answer does not lose it, of the
// confirmation and of the build alike; and the pages of the courses do not wait for it.
func TestASlowDockerDoesNotLoseTheAnswer(t *testing.T) {
	o := withOwnKit(t)
	srv := httptest.NewUnstartedServer(o.handler)
	srv.Config.WriteTimeout = 50 * time.Millisecond
	srv.Start()
	defer srv.Close()
	o.env.onBuild = image.State{State: image.NoDocker}
	woken := 0
	o.env.building = func() {
		o.ide.mu.Lock()
		woken = o.ide.woken
		o.ide.mu.Unlock()
		time.Sleep(4 * srv.Config.WriteTimeout)
	}
	for _, c := range []struct {
		path, body string
		status     int
	}{
		{confirmPath, `{"hash":"` + o.shown().Card.Hash + `"}`, http.StatusOK},
		{"/api/environment/own-haskell/build", "{}", http.StatusConflict},
	} {
		response, err := http.Post(srv.URL+c.path, "application/json", strings.NewReader(c.body))
		if err != nil {
			t.Errorf("%s: %v", c.path, err)
			continue
		}
		var got image.State
		answer(t, response, c.status, &got)
		_ = response.Body.Close()
		if got.State != image.NoDocker || woken != 1 {
			t.Errorf("%s: the state is %+v, and the pages were woken %d times before Docker answered", c.path, got, woken)
		}
	}
}

// A kit confirmed or changed while the container was asked for is taken again.
func TestAStartTakesTheKitAgain(t *testing.T) {
	o := withOwnKit(t)
	id := o.course()
	var state image.State
	o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
	o.ide.onStarting = func(tries int) error {
		if tries == 1 {
			o.change()
			o.confirm(o.shown().Card.Hash, http.StatusAccepted, &state)
			return container.ErrAnotherVersion
		}
		return nil
	}
	var got ideState
	answer(t, postTo(t, o.handler, "/api/courses/"+id+"/ide", `{}`, nil), http.StatusAccepted, &got)
	if len(o.ide.started) != 2 || got.State.State != container.Starting {
		t.Errorf("started %d times, the IDE is %+v", len(o.ide.started), got)
	}
	o.ide.onStarting = func(int) error { o.change(); return container.ErrAnotherVersion }
	answer(t, postTo(t, o.handler, "/api/courses/"+id+"/ide", `{}`, nil), http.StatusConflict, &got)
	if got.Why != kits.Unconfirmed {
		t.Errorf("of a kit changed meanwhile the IDE is %+v", got)
	}
}

// The learner puts the version a draft replaced back, with no build: the state of its environment is
// the answer, the courses are told, and what they are shown says whether there is such a version. One
// they had never confirmed waits for it, and says so.
func TestTheLearnerPutsAnEarlierVersionBack(t *testing.T) {
	o := withOwnKit(t)
	created, err := o.store.Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	folder := o.store.Folder(created.ID)
	// draft puts another version over the kit, from the course, and gives the hashes of the two.
	draft := func() (earlier, now string) {
		t.Helper()
		earlier = o.shown().Card.Hash
		drafts := filepath.Join(folder, "kits")
		kittest.PutOwn(t, drafts, "haskell")
		at := filepath.Join(drafts, "haskell", "prompt.md")
		if err := os.WriteFile(at, []byte("Another.\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		read, err := o.tu.Registry().ReadDraft(folder, "own-haskell")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := o.tu.Registry().ConfirmDraft(folder, "own-haskell", read.Hash, earlier); err != nil {
			t.Fatal(err)
		}
		return earlier, read.Hash
	}
	const path = "/api/kits/own-haskell/previous"
	putBack := func(hash, replaces string, status int, value any) {
		t.Helper()
		answer(t, postTo(t, o.handler, path, `{"hash":"`+hash+`","replaces":"`+replaces+`"}`, nil), status, value)
	}
	if o.shown().Previous != nil {
		t.Error("a kit replaced by none has an earlier version")
	}

	byHand, now := draft()
	if shown := o.shown(); shown.Previous == nil || *shown.Previous != (kits.Previous{Hash: byHand, Standing: kits.Unconfirmed}) {
		t.Fatalf("the earlier version is %+v", shown.Previous)
	}
	var refused map[string]string
	for _, body := range []string{`{}`, `{"hash":"` + byHand + `"}`, `{"replaces":""}`, `{"hash":"` + byHand + `","replaces":null}`} {
		answer(t, postTo(t, o.handler, path, body, nil), http.StatusBadRequest, &refused)
	}
	for _, id := range []string{kittest.ID, "haskell"} {
		answer(t, postTo(t, o.handler, "/api/kits/"+id+"/previous", `{"hash":"`+byHand+`","replaces":""}`, nil), http.StatusNotFound, &refused)
	}
	if response := postTo(t, o.handler, path, `{"hash":"`+byHand+`","replaces":"`+now+`"}`, map[string]string{"Origin": "https://example.com", "Sec-Fetch-Site": "cross-site"}); response.StatusCode != http.StatusForbidden {
		t.Errorf("another site's request is %d, want 403", response.StatusCode)
	}
	if putBack(byHand, byHand, http.StatusConflict, &refused); refused["why"] != "changed" {
		t.Errorf("files changed since are refused with %v", refused)
	}
	if o.ide.woken != 0 {
		t.Errorf("refused, %d are woken", o.ide.woken)
	}
	var waits map[string]string
	if putBack(byHand, now, http.StatusOK, &waits); len(waits) != 1 || waits["why"] != "unconfirmed" || o.ide.woken != 1 {
		t.Errorf("put back, a version never confirmed is %v, %d woken", waits, o.ide.woken)
	}
	if putBack(byHand, byHand, http.StatusConflict, &refused); refused["why"] != "none" {
		t.Errorf("with no earlier version it is refused with %v", refused)
	}

	var state image.State
	o.confirm(byHand, http.StatusAccepted, &state)
	confirmed, now := draft()
	builds := o.env.builds
	o.env.state = image.State{State: image.Built, Image: testImage}
	if putBack(confirmed, now, http.StatusOK, &state); state.State != image.Built || o.env.builds != builds || o.ide.woken != 3 {
		t.Errorf("put back, the state is %+v, %d built, %d woken", state, o.env.builds-builds, o.ide.woken)
	}
	if shown := o.shown(); shown.Standing != kits.Ready || shown.Card.Hash != confirmed || shown.Previous != nil {
		t.Errorf("put back, the learner is shown %s, %+v", shown.Standing, shown.Previous)
	}

	// Of a kit that cannot be read there is no card, and the answer gives what the request names.
	draft()
	if err := os.WriteFile(filepath.Join(o.folder, "kit.yaml"), []byte("id: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	broken := o.shown()
	if broken.Standing != kits.Unreadable || broken.Card != nil || broken.Hash == "" || broken.Previous == nil {
		t.Fatalf("of a kit broken by hand the learner is shown %+v", broken)
	}
	if putBack(broken.Previous.Hash, broken.Hash, http.StatusOK, &state); state.State != image.Built || o.shown().Standing != kits.Ready {
		t.Errorf("put back over it, the state is %+v and the kit %s", state, o.shown().Standing)
	}
}

// A fault of the YAML of a kit's file is said in the language of the interface, with its line and with no
// word of Go's; a fault of another kind stays in English.
func TestAFaultOfAKitsYAMLIsSaidInTheLanguageOfTheInterface(t *testing.T) {
	o := withOwnKit(t)
	at := filepath.Join(o.folder, "kit.yaml")
	content, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	const blank = "kit.yaml: the field name is missing or empty"
	for kit, want := range map[string]map[string]string{
		"colour: red\n" + string(content): {
			language.English: "kit.yaml: line 1: there is no field colour here",
			language.Russian: "kit.yaml: строка 1: поля colour здесь не бывает",
		},
		"id: haskell\n": {language.English: blank, language.Russian: blank},
	} {
		if err := os.WriteFile(at, []byte(kit), 0o600); err != nil {
			t.Fatal(err)
		}
		for lang, why := range want {
			set := testSettings()
			if lang == language.Russian {
				set = inRussian()
			}
			o.handler = signedIn(o.tu, o.env, o.ide, set)
			if shown := o.shown(); shown.Standing != kits.Unreadable || shown.Error != why {
				t.Errorf("in %s the learner is shown %s, %q, want %q", lang, shown.Standing, shown.Error, why)
			}
		}
	}
}
