package server

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
)

// testToken is the token of the gradus of the tests.
var testToken = newToken()

func newToken() token.Token {
	dir, err := os.MkdirTemp("", "gradus-token-")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	t, err := token.Load(dir, func(string, ...any) {})
	if err != nil {
		panic(err)
	}
	return t
}

// signedIn is Handler as a browser that has gradus's token reaches it: what the tests of everything
// but the gate ask.
func signedIn(tu *tutor.Tutor, env Environment, ide IDE, set Settings) http.Handler {
	return bringing(Handler(tu, env, ide, set, testToken))
}

// bringing brings the token with each request, as the cookie of the browser is: to gradus's own names,
// not to the IDE's.
func bringing(next http.Handler) http.Handler { return bringer{next} }

type bringer struct{ next http.Handler }

func (b bringer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, ofIDE := ideCourse(r.Host); !ofIDE {
		r.AddCookie(testToken.Cookie())
	}
	b.next.ServeHTTP(w, r)
}

// keepToken writes the token of the tests into its file in the folder of courses, where gradus mcp
// finds it.
func keepToken(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, token.FileName), []byte(testToken.Secret()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// ask sends the request to a gradus of no course at the host, with the headers, and gives its answer.
func ask(t *testing.T, set *fakeSettings, method, host, path string, header map[string]string) (*http.Response, string) {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader("{}"))
	request.Host = host
	for name, value := range header {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	Handler(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), set, testToken).ServeHTTP(recorder, request)
	return recorder.Result(), recorder.Body.String()
}

// cookieOf is the header of a request that brings the token as the browser does.
func cookieOf(key token.Token) string {
	cookie := key.Cookie()
	return cookie.Name + "=" + cookie.Value
}

// registered are the patterns of every route of gradus's, as the files of this package register them.
func registered(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`\.Handle(?:Func)?\("([^"]+)"`)
	calls := regexp.MustCompile(`\.Handle(?:Func)?\(`)
	var found []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		matches := pattern.FindAllSubmatch(source, -1)
		if all := calls.FindAll(source, -1); len(all) != len(matches) {
			t.Errorf("%s registers %d routes, and the test reads %d", file, len(all), len(matches))
		}
		for _, match := range matches {
			found = append(found, string(match[1]))
		}
	}
	return found
}

// Every route of gradus's is refused without the token, with another's, and with this one in the
// address of the API; and is reached with it, in the cookie and in the header. No answer tells it.
func TestEveryRouteAsksForTheToken(t *testing.T) {
	routes := registered(t)
	if len(routes) < 30 {
		t.Fatalf("the package registers %q", routes)
	}
	wildcard := regexp.MustCompile(`\{[^}]*\}`)
	another := newToken()
	for _, route := range routes {
		method, path, ok := strings.Cut(route, " ")
		if !ok {
			t.Errorf("the route %q takes any method", route)
			continue
		}
		path = wildcard.ReplaceAllStringFunc(path, func(name string) string {
			if name == "{$}" {
				return ""
			}
			return "2026-12-08-153012-zzzz"
		})
		json := map[string]string{"Content-Type": "application/json"}
		with := func(name, value string) map[string]string {
			return map[string]string{"Content-Type": "application/json", name: value}
		}
		for what, header := range map[string]map[string]string{
			"no token":                 json,
			"another's cookie":         with("Cookie", cookieOf(another)),
			"another's by the name":    with("Cookie", testToken.Cookie().Name+"="+another.Secret()),
			"an empty one by the name": with("Cookie", testToken.Cookie().Name+"="),
			"another's header":         with("Authorization", "Bearer "+another.Secret()),
			"a header of no bearer":    with("Authorization", testToken.Secret()),
		} {
			response, body := ask(t, testSettings(), method, testHost, path, header)
			if response.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s with %s is %d, want 401", route, what, response.StatusCode)
			}
			if strings.Contains(body, testToken.Secret()) || len(response.Cookies()) != 0 {
				t.Errorf("%s with %s tells the token", route, what)
			}
			for name, want := range headers {
				if name != "Cache-Control" && response.Header.Get(name) != want {
					t.Errorf("%s with %s: %s is %q", route, what, name, response.Header.Get(name))
				}
			}
		}
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/assets/") {
			if response, _ := ask(t, testSettings(), method, testHost, path+"?token="+testToken.Secret(), json); response.StatusCode != http.StatusUnauthorized || len(response.Cookies()) != 0 {
				t.Errorf("%s with the token in its address is %d, want 401", route, response.StatusCode)
			}
		}
		for name, value := range map[string]string{"Cookie": "gradus_0=x; " + cookieOf(testToken), "Authorization": "Bearer " + testToken.Secret()} {
			response, body := ask(t, testSettings(), method, testHost, path, with(name, value))
			if response.StatusCode == http.StatusUnauthorized {
				t.Errorf("%s with the token in %s is 401", route, name)
			}
			if strings.Contains(body, testToken.Secret()) {
				t.Errorf("%s with the token in %s says it", route, name)
			}
		}
	}
}

// The token does not stand in for the checks of the Host and of the site: another site's page, whose
// request the browser would send with the cookie of some other rule, changes nothing.
func TestTheTokenDoesNotReplaceTheOtherChecks(t *testing.T) {
	header := map[string]string{"Cookie": cookieOf(testToken), "Content-Type": "application/json", "Origin": "http://evil.example"}
	if response, _ := ask(t, testSettings(), http.MethodPost, testHost, "/api/courses", header); response.StatusCode != http.StatusForbidden {
		t.Errorf("a POST of another site is %d, want 403", response.StatusCode)
	}
	if response, _ := ask(t, testSettings(), http.MethodGet, "evil.example:8158", "/?token="+testToken.Secret(), nil); response.StatusCode != http.StatusMisdirectedRequest || len(response.Cookies()) != 0 {
		t.Errorf("a GET at another host is %d, want 421", response.StatusCode)
	}
}

// refresh is the address the page of the gate opens at once.
var refresh = regexp.MustCompile(`<meta http-equiv="refresh" content="0;url=([^"]*)">`)

// The address gradus prints gives the browser the cookie and leads to the same page without the token,
// by a page of its own; the cookie is this host's alone, out of reach of a script and of another site.
func TestTheAddressWithTheTokenLetsTheBrowserIn(t *testing.T) {
	secret := testToken.Secret()
	for path, want := range map[string]string{
		"/?token=" + secret:                               "/",
		"/kits?category=languages&token=" + secret:        "/kits?category=languages",
		"/?token=" + secret + "&request=a%20%22b%22%2Fc":  "/?request=a+%22b%22%2Fc",
		"/courses/2026-12-08-153012-zzzz?token=" + secret: "/courses/2026-12-08-153012-zzzz",
		"//evil.example/a?token=" + secret:                "/evil.example/a",
		"/%22%3E%3Cscript%3E?token=" + secret:             "/%22%3E%3Cscript%3E",
	} {
		response, body := ask(t, testSettings(), http.MethodGet, testHost, "http://"+testHost+path, map[string]string{"Sec-Fetch-Site": "cross-site"})
		to := refresh.FindStringSubmatch(body)
		if response.StatusCode != http.StatusOK || to == nil || html.UnescapeString(to[1]) != want {
			t.Errorf("GET %s is %d and leads to %q, want 200 and %q", path, response.StatusCode, to, want)
		}
		cookies := response.Cookies()
		if len(cookies) != 1 || cookies[0].Value != secret || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode ||
			cookies[0].Path != "/" || cookies[0].Domain != "" || cookies[0].MaxAge < 24*60*60 {
			t.Errorf("GET %s gives the cookies %v", path, cookies)
		}
		if strings.Contains(body, secret) || response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("Referrer-Policy") != "no-referrer" {
			t.Errorf("GET %s keeps the token: %v\n%s", path, response.Header, body)
		}
		if got := response.Header.Get("Content-Security-Policy"); got != gatePolicy+gateFramers {
			t.Errorf("GET %s has the policy %q", path, got)
		}
	}
	// A token that is not this gradus's gives nothing, and with the cookie the page opens all the same.
	if response, body := ask(t, testSettings(), http.MethodGet, testHost, "/?token="+newToken().Secret(), nil); response.StatusCode != http.StatusUnauthorized || len(response.Cookies()) != 0 || refresh.MatchString(body) {
		t.Errorf("the address of another token is %d with the cookies %v", response.StatusCode, response.Cookies())
	}
	if response, _ := ask(t, testSettings(), http.MethodGet, testHost, "/?token=old", map[string]string{"Cookie": cookieOf(testToken)}); response.StatusCode != http.StatusOK {
		t.Errorf("an old address with the cookie is %d, want 200", response.StatusCode)
	}
}

// At a name of this machine whose cookie would not be the page's, the token goes along to localhost.
func TestTheTokenGoesToTheHostThePageIsAt(t *testing.T) {
	path := "/kits?token=" + testToken.Secret()
	response, _ := ask(t, testSettings(), http.MethodGet, "[::1]:9000", path, nil)
	if got := response.Header.Get("Location"); response.StatusCode != http.StatusTemporaryRedirect || got != "http://localhost:9000"+path || len(response.Cookies()) != 0 {
		t.Errorf("the address at [::1] is %d to %q", response.StatusCode, got)
	}
}

// With no token a page says what to open, in the language and the theme of the interface; after a link
// of another site, with which the browser holds the cookie back, it first asks once more for itself.
func TestAPageWithNoTokenSaysWhatToOpen(t *testing.T) {
	light := testSettings()
	light.current = settings.Settings{Language: "ru", Theme: "light"}
	for _, c := range []struct {
		set        *fakeSettings
		says, page string
	}{
		{testSettings(), "<h1>Open the address from the terminal</h1>", "background: #0f1114"},
		{light, "<h1>Откройте адрес из терминала</h1>", "background: #f7f8fa"},
	} {
		for _, site := range []string{"", "none", "same-origin"} {
			response, body := ask(t, c.set, http.MethodGet, testHost, "/courses", map[string]string{"Sec-Fetch-Site": site})
			if response.StatusCode != http.StatusUnauthorized || !strings.Contains(body, c.says) || !strings.Contains(body, c.page) || refresh.MatchString(body) {
				t.Errorf("a page asked from %q is %d:\n%s", site, response.StatusCode, body)
			}
			if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Errorf("Content-Type is %q", got)
			}
		}
	}
	response, body := ask(t, testSettings(), http.MethodGet, testHost, "/courses?a=b", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Dest": "document"})
	if to := refresh.FindStringSubmatch(body); response.StatusCode != http.StatusUnauthorized || to == nil || to[1] != "/courses?a=b" {
		t.Errorf("a page after a link of another site is %d and leads to %q", response.StatusCode, to)
	}
	// A frame of a sandbox is another site each time it asks: it is not sent to ask again.
	response, body = ask(t, testSettings(), http.MethodGet, testHost, "/courses", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Dest": "iframe"})
	if response.StatusCode != http.StatusUnauthorized || refresh.MatchString(body) || !strings.Contains(body, "<h1>") {
		t.Errorf("a page in a frame of a sandbox is %d:\n%s", response.StatusCode, body)
	}
	// The API says it as it says any error.
	response, body = ask(t, testSettings(), http.MethodGet, testHost, "/api/courses", map[string]string{"Sec-Fetch-Site": "cross-site"})
	if response.StatusCode != http.StatusUnauthorized || response.Header.Get("WWW-Authenticate") != "Bearer" ||
		response.Header.Get("Content-Type") != jsonType || !strings.Contains(body, `{"error":"`) {
		t.Errorf("the API with no token is %d, %v: %s", response.StatusCode, response.Header, body)
	}
}

// The page of the gate has the colours of the interface, which it may not load.
func TestTheGateHasTheColoursOfTheInterface(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "theme.css"))
	if err != nil {
		t.Fatal(err)
	}
	dark, light, ok := strings.Cut(string(source), `:root[data-theme="light"]`)
	if !ok {
		t.Fatal("theme.css has no light theme")
	}
	for chosen, css := range map[string]string{"dark": dark, "light": light} {
		ground, text, quiet := gateColours(chosen)
		for name, colour := range map[string]string{"--page": ground, "--text": text, "--text-secondary": quiet} {
			if !strings.Contains(css, name+": "+colour+";") {
				t.Errorf("in the %s theme %s is not %s", chosen, name, colour)
			}
		}
	}
}

// A gradus started again on its folder of courses lets in the pages open since before: the token is
// the folder's.
func TestAPageOpenBeforeARestartIsLetIn(t *testing.T) {
	dir := t.TempDir()
	var cookie string
	for range 2 {
		key, err := token.Load(dir, t.Errorf)
		if err != nil {
			t.Fatal(err)
		}
		if cookie == "" {
			cookie = cookieOf(key)
		}
		srv := httptest.NewServer(Handler(newTutorIn(t, context.Background(), course.NewStore(dir), &fake.Provider{}), testEnv(), testIDE(), testSettings(), key))
		request, err := http.NewRequest(http.MethodGet, srv.URL+"/api/courses", nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Cookie", cookie)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
		srv.Close()
		if response.StatusCode != http.StatusOK {
			t.Errorf("the list of the courses is %d, want 200", response.StatusCode)
		}
	}
}
