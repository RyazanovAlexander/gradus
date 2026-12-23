package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// pageCourse is a course with a route and a lesson open on it, in lessons/01, by the seq of its call;
// with the handler, and how to append a call of a tool with its result, by the call's seq.
func pageCourse(t *testing.T) (http.Handler, func(name, input, text string, failed bool) int64, string, int64) {
	t.Helper()
	tu := newTutor(t, context.Background(), &fake.Provider{})
	handler, store := signedIn(tu, testEnv(), testIDE(), testSettings()), tu.Store()
	id := routed(t, store)
	opened := called(t, store, id, lesson.Name, `{"node":"memory","title":"тест падает","dir":"lessons/01","theory":"Т","task":"З"}`, false)
	call := func(name, input, text string, failed bool) int64 {
		t.Helper()
		seq, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: seq.Seq, Text: text, Failed: failed}); err != nil {
			t.Fatal(err)
		}
		return seq.Seq
	}
	return handler, call, id, opened
}

// pageInput is the input of show_page.
func pageInput(title, html string) string {
	raw, _ := json.Marshal(map[string]string{"title": title, "html": html})
	return string(raw)
}

// shownText is the result of a page shown in the lesson in the folder lessons/01.
const shownText = `The page is shown in the lesson in the folder "lessons/01": the learner opens it.`

// pageFor asks for the path as a browser does for dest, its Sec-Fetch-Dest: empty for none.
func pageFor(t *testing.T, handler http.Handler, path, dest string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Host = "127.0.0.1:8158"
	if dest != "" {
		request.Header.Set("Sec-Fetch-Dest", dest)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

// framedPage asks for the path as a frame of gradus's page does, dest its Sec-Fetch-Dest, and follows
// where it is led, to the address with the page's key, which it gives too.
func framedPage(t *testing.T, handler http.Handler, path, dest string) (*http.Response, string) {
	t.Helper()
	led := pageFor(t, handler, path, dest)
	to := led.Header.Get("Location")
	if led.StatusCode != http.StatusSeeOther || !strings.HasPrefix(to, "/pages/") {
		t.Fatalf("the frame at %s is %d and led to %q", path, led.StatusCode, to)
	}
	return pageFor(t, handler, to, dest), to
}

// headersAre fails unless the answer is 200 with each header given, alone.
func headersAre(t *testing.T, response *http.Response, want map[string]string) {
	t.Helper()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the answer is %d", response.StatusCode)
	}
	for name, value := range want {
		if got := response.Header.Values(name); len(got) != 1 || got[0] != value {
			t.Errorf("%s is %q, want %q alone", name, got, value)
		}
	}
}

func TestAPageIsServedInItsSandboxToAFrame(t *testing.T) {
	handler, call, id, _ := pageCourse(t)
	seq := call(pages.Name, pageInput("Две горутины", "<!doctype html><title>x</title><script>step()</script>"), shownText, false)
	path := "/pages/" + id + "/" + strconv.FormatInt(seq, 10)

	// To a frame, as the lesson's page asks: the page, sandboxed.
	for _, address := range []string{path, path + "?framed", path + "?key=none"} {
		response, _ := framedPage(t, handler, address, "iframe")
		headersAre(t, response, map[string]string{
			"Content-Type":            "text/html; charset=utf-8",
			"Content-Security-Policy": "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; webrtc 'block'; frame-ancestors 'self'",
			"Referrer-Policy":         "no-referrer",
			"X-Frame-Options":         "SAMEORIGIN",
			"X-Content-Type-Options":  "nosniff",
			"Cache-Control":           "no-cache",
		})
		body, _ := io.ReadAll(response.Body)
		if want := pages.Document("<!doctype html><title>x</title><script>step()</script>"); string(body) != want {
			t.Errorf("the page is %q, want %q", body, want)
		}
		if !strings.HasPrefix(string(body), "<!doctype html><script>") {
			t.Errorf("the guard is not at the page's head: %q", body)
		}
	}
	// However the address writes the number, the frame is led to the one gradus writes, once.
	for _, written := range []string{"0", "+", "000"} {
		response, to := framedPage(t, handler, "/pages/"+id+"/"+written+strconv.FormatInt(seq, 10)+"?a=b", "iframe")
		if response.StatusCode != http.StatusOK || !strings.HasPrefix(to, path+"?a=b&key=") {
			t.Errorf("the number after %q led to %s, which is %d", written, to, response.StatusCode)
		}
	}
	// A browser that says no Sec-Fetch-Dest: gradus's frame asks with ?framed, and gets the page.
	response, _ := framedPage(t, handler, path+"?framed", "")
	headersAre(t, response, map[string]string{"X-Frame-Options": "SAMEORIGIN"})
}

// The sandbox makes the page another site to the browser, which sends no cookie when the page loads
// itself anew: its own address lets it in, and into nothing else.
func TestAPageLoadsItselfAnewWithNoCookie(t *testing.T) {
	handler, call, id, _ := pageCourse(t)
	path := func(seq int64) string { return "/pages/" + id + "/" + strconv.FormatInt(seq, 10) }
	first := path(call(pages.Name, pageInput("Одна", "<p>1</p>"), shownText, false))
	second := path(call(pages.Name, pageInput("Другая", "<p>2</p>"), shownText, false))
	_, address := framedPage(t, handler, first, "iframe")
	_, query, _ := strings.Cut(address, "?")
	if strings.Contains(address, testToken.Secret()) {
		t.Errorf("the page's address tells the token: %s", address)
	}
	anew := func(path string) *http.Response {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Host = "127.0.0.1:8158"
		request.Header.Set("Sec-Fetch-Dest", "iframe")
		request.Header.Set("Sec-Fetch-Site", "cross-site")
		recorder := httptest.NewRecorder()
		handler.(bringer).next.ServeHTTP(recorder, request)
		return recorder.Result()
	}
	response := anew(address)
	headersAre(t, response, map[string]string{"X-Frame-Options": "SAMEORIGIN"})
	if body, _ := io.ReadAll(response.Body); string(body) != pages.Document("<p>1</p>") {
		t.Errorf("the page loaded anew is %q", body)
	}
	for _, other := range []string{first, first + "?key=", second + "?" + query, "/courses?" + query, "/api/courses?" + query} {
		if got := anew(other).StatusCode; got != http.StatusUnauthorized {
			t.Errorf("%s with no cookie is %d, want 401", other, got)
		}
	}
}

func TestAPageOpenedInATabIsFramedByGradus(t *testing.T) {
	handler, call, id, _ := pageCourse(t)
	seq := call(pages.Name, pageInput(`Две <горутины> & "счётчик"`, "<script>location.href='https://example.com'</script>"), shownText, false)
	path := "/pages/" + id + "/" + strconv.FormatInt(seq, 10)
	// At the top of a tab, by the browser's word or for want of it, and ?framed at the top too.
	for _, response := range []*http.Response{
		pageFor(t, handler, path, "document"),
		pageFor(t, handler, path, ""),
		pageFor(t, handler, path+"?framed", "document"),
	} {
		headersAre(t, response, map[string]string{
			"Content-Type":            "text/html; charset=utf-8",
			"Content-Security-Policy": "default-src 'none'; frame-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
			"X-Frame-Options":         "DENY",
			"Referrer-Policy":         "no-referrer",
		})
		body, _ := io.ReadAll(response.Body)
		for _, want := range []string{
			"<title>Две &lt;горутины&gt; &amp; &#34;счётчик&#34;</title>",
			`<iframe src="/pages/` + id + "/" + strconv.FormatInt(seq, 10) + `?framed" title="Две &lt;горутины&gt; &amp; &#34;счётчик&#34;" sandbox="allow-scripts" referrerpolicy="no-referrer"></iframe>`,
		} {
			if !strings.Contains(string(body), want) {
				t.Errorf("gradus's frame has no %q: %s", want, body)
			}
		}
		if strings.Contains(string(body), "example.com") || strings.Contains(string(body), "<script") {
			t.Errorf("gradus's frame holds the page itself: %s", body)
		}
	}
}

func TestAPageThatIsNotThereIsNotFound(t *testing.T) {
	handler, call, id, opened := pageCourse(t)
	refused := call(pages.Name, pageInput("T", "<p>x</p>"), "No page is shown: …", true)
	for _, path := range []string{
		"/pages/" + id + "/" + strconv.FormatInt(opened, 10),  // another tool's call
		"/pages/" + id + "/" + strconv.FormatInt(refused, 10), // a page refused
		"/pages/" + id + "/999",
		"/pages/" + id + "/0",
		"/pages/" + id + "/x",
		"/pages/2026-01-01-000000-none/1",
	} {
		if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
		}
	}
	// Another method than GET is not taken.
	if response := getFrom(t, handler, http.MethodPost, "127.0.0.1:8158", "/pages/"+id+"/"+strconv.FormatInt(refused, 10)); response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST of a page is %d", response.StatusCode)
	}
}

func TestTheRouteGivesThePagesOfTheOpenLesson(t *testing.T) {
	handler, call, id, _ := pageCourse(t)
	read := func() *openLesson {
		var got courseRoute
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &got)
		return got.Lesson
	}
	if got := read(); got == nil || got.Pages == nil || len(got.Pages) != 0 {
		t.Fatalf("the lesson with no page is %+v", got)
	}
	first := call(pages.Name, pageInput("Две горутины", "<p>1</p>"), shownText, false)
	call(pages.Name, pageInput("Канал", "<p>x</p>"), "No page is shown: …", true)
	second := call(pages.Name, pageInput("Канал", "<p>2</p>"), shownText, false)
	again := call(pages.Name, pageInput("Две горутины", "<p>1 снова</p>"), shownText, false)
	want := []shownPage{{Seq: again, Title: "Две горутины"}, {Seq: second, Title: "Канал"}}
	if got := read(); got == nil || !reflect.DeepEqual(got.Pages, want) {
		t.Errorf("the pages of the open lesson are %+v, want %+v", got, want)
	}
	// The page replaced is still served by its own call.
	if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/pages/"+id+"/"+strconv.FormatInt(first, 10)); response.StatusCode != http.StatusOK {
		t.Errorf("the page replaced is %d", response.StatusCode)
	}
	// The pages of the next lesson are its own.
	call(lesson.Name, `{"node":"memory","title":"ещё","dir":"lessons/02","theory":"Т","task":"З"}`, "open", false)
	if got := read(); got == nil || len(got.Pages) != 0 {
		t.Errorf("the next lesson's pages are %+v", got)
	}
}
