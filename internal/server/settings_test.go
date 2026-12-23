package server

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/internal/theme"
	"github.com/RyazanovAlexander/gradus/web"
)

// fakeSettings keeps the settings in memory: a choice with the provider "nope" is refused by the
// field of the provider, and a choice with the model "disk" fails as a disk would, as does any
// language or theme chosen while broken.
type fakeSettings struct {
	mu      sync.Mutex
	current settings.Settings
	key     bool
	broken  bool
}

func testSettings() *fakeSettings {
	return &fakeSettings{current: settings.Settings{Provider: "claude-code"}}
}

// inRussian is the settings with the interface in Russian.
func inRussian() *fakeSettings {
	return &fakeSettings{current: settings.Settings{Provider: "claude-code", Language: language.Russian}}
}

func (f *fakeSettings) Get() settings.View {
	f.mu.Lock()
	defer f.mu.Unlock()
	return settings.View{
		Provider: f.current.Provider,
		Model:    f.current.Model,
		BaseURL:  f.current.BaseURL,
		Key:      f.key,
		Language: settings.LanguageOf(f.current),
		Theme:    settings.ThemeOf(f.current),
	}
}

func (f *fakeSettings) Language() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return settings.LanguageOf(f.current)
}

func (f *fakeSettings) Set(s settings.Settings) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case s.Provider == "nope":
		return &settings.ChoiceError{
			Field: settings.FieldProvider,
			Err:   errors.New(`-provider is claude-code, codex, openai or anthropic, not "nope"`),
			Said:  language.Words{En: "gradus knows no such provider.", Ru: "Такого провайдера gradus не знает."},
		}
	case s.Provider == "unsaid":
		return &settings.ChoiceError{Field: settings.FieldProvider, Err: errors.New(`-provider is not "unsaid"`)}
	case s.Model == "disk":
		return fs.ErrPermission
	}
	s.Language = f.current.Language
	s.Theme = f.current.Theme
	f.current = s
	return nil
}

func (f *fakeSettings) Theme() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return settings.ThemeOf(f.current)
}

func (f *fakeSettings) SetTheme(chosen string) error {
	if err := theme.Check(chosen); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.broken {
		return fs.ErrPermission
	}
	f.current.Theme = chosen
	return nil
}

func (f *fakeSettings) SetLanguage(chosen string) error {
	if err := language.Check(chosen); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.broken {
		return fs.ErrPermission
	}
	f.current.Language = chosen
	return nil
}

// put sends the body to /api/settings as the page of gradus does.
func put(t *testing.T, handler http.Handler, body string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://127.0.0.1:8158")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

func settingsHandler(t *testing.T, set *fakeSettings) http.Handler {
	t.Helper()
	return signedIn(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), set)
}

func TestThePageOfTheSettingsIsTheInterface(t *testing.T) {
	want, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/settings"), "text/html; charset=utf-8"); string(body) != string(want) {
		t.Errorf("/settings is %q", body)
	}
}

func TestTheSettingsSayWhetherThereIsAKeyAndNotWhatItIs(t *testing.T) {
	set := testSettings()
	set.current = settings.Settings{Provider: "openai", Model: "qwen3", BaseURL: "http://localhost:11434/v1"}
	set.key = true
	body := served(t, getFrom(t, settingsHandler(t, set), http.MethodGet, "127.0.0.1:8158", "/api/settings"), jsonType)
	if want := `{"provider":"openai","model":"qwen3","baseURL":"http://localhost:11434/v1","key":true,"language":"en","theme":"dark"}` + "\n"; string(body) != want {
		t.Errorf("the settings are %s, want %s", body, want)
	}
}

func TestAChoiceIsKeptAndGivenBack(t *testing.T) {
	set := testSettings()
	handler := settingsHandler(t, set)
	var got settings.View
	answer(t, put(t, handler, `{"provider":"codex","model":"gpt-6.2-sol"}`), http.StatusOK, &got)
	if want := (settings.View{Provider: "codex", Model: "gpt-6.2-sol", Language: "en", Theme: "dark"}); got != want || set.Get() != want {
		t.Errorf("the answer is %+v, the settings %+v, want %+v", got, set.Get(), want)
	}
}

func TestAChoiceThatCannotBeCalledNamesItsField(t *testing.T) {
	for _, c := range []struct {
		set  *fakeSettings
		says string
	}{{testSettings(), "gradus knows no such provider."}, {inRussian(), "Такого провайдера gradus не знает."}} {
		var refused struct{ Error, Field string }
		answer(t, put(t, settingsHandler(t, c.set), `{"provider":"nope"}`), http.StatusBadRequest, &refused)
		if refused.Field != "provider" || refused.Error != c.says {
			t.Errorf("the refusal in %s is %+v, want %q", c.set.Language(), refused, c.says)
		}
		if c.set.Get().Provider != "claude-code" {
			t.Errorf("the settings are %+v", c.set.Get())
		}
	}
	// A refusal with no words of the page's is said as the flags say it.
	var refused struct{ Error, Field string }
	answer(t, put(t, settingsHandler(t, testSettings()), `{"provider":"unsaid"}`), http.StatusBadRequest, &refused)
	if refused.Field != "provider" || refused.Error != `-provider is not "unsaid"` {
		t.Errorf("the refusal is %+v", refused)
	}
}

func TestSettingsThatCannotBeWrittenAreAFault(t *testing.T) {
	var failed struct{ Error string }
	answer(t, put(t, settingsHandler(t, testSettings()), `{"provider":"codex","model":"disk"}`), http.StatusInternalServerError, &failed)
	if failed.Error == "" {
		t.Error("the fault says nothing")
	}
}

func TestABodyThatIsNotTheSettingsIsRefused(t *testing.T) {
	handler := settingsHandler(t, testSettings())
	for _, body := range []string{`{"provider":"codex","key":"sk-test"}`, `{"provider":"codex","language":"ru"}`, `"codex"`, `{"provider":"codex"} {}`} {
		var refused struct{ Error string }
		answer(t, put(t, handler, body), http.StatusBadRequest, &refused)
		if !strings.Contains(refused.Error, `{"provider": "…", "model": "…", "baseURL": "…"}`) {
			t.Errorf("%s: the refusal is %q", body, refused.Error)
		}
	}
}

func TestAnotherSiteCannotChangeTheSettings(t *testing.T) {
	set := testSettings()
	request := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(`{"provider":"codex","model":"m"}`))
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	recorder := httptest.NewRecorder()
	settingsHandler(t, set).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || set.Get().Provider != "claude-code" {
		t.Errorf("the answer is %d, the settings %+v", recorder.Code, set.Get())
	}
}

// putLanguage sends the body to /api/settings/language as the page of gradus does.
func putLanguage(t *testing.T, handler http.Handler, body string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPut, "/api/settings/language", strings.NewReader(body))
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

func TestALanguageIsKeptAndGivenBack(t *testing.T) {
	set := testSettings()
	handler := settingsHandler(t, set)
	var got settings.View
	answer(t, putLanguage(t, handler, `{"language":"ru"}`), http.StatusOK, &got)
	if want := (settings.View{Provider: "claude-code", Language: "ru", Theme: "dark"}); got != want || set.Get() != want {
		t.Errorf("the answer is %+v, the settings %+v, want %+v", got, set.Get(), want)
	}
	// The page is in the language chosen from its next load on.
	body := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/settings"), "text/html; charset=utf-8")
	if !strings.Contains(string(body), `<html lang="ru" data-theme="dark">`) {
		t.Errorf("the page is %s", body)
	}
}

func TestALanguageTheInterfaceIsNotInIsRefused(t *testing.T) {
	set := testSettings()
	handler := settingsHandler(t, set)
	for _, body := range []string{`{"language":"de"}`, `{"language":""}`, `{}`} {
		var refused struct{ Error string }
		answer(t, putLanguage(t, handler, body), http.StatusBadRequest, &refused)
		if !strings.Contains(refused.Error, "the interface is in en or ru") {
			t.Errorf("%s: the refusal is %q", body, refused.Error)
		}
	}
	for _, body := range []string{`{"language":"ru","provider":"codex"}`, `"ru"`} {
		var refused struct{ Error string }
		answer(t, putLanguage(t, handler, body), http.StatusBadRequest, &refused)
		if !strings.Contains(refused.Error, `{"language": "en" or "ru"}`) {
			t.Errorf("%s: the refusal is %q", body, refused.Error)
		}
	}
	if set.Language() != "en" {
		t.Errorf("the language is %q", set.Language())
	}
}

func TestALanguageThatCannotBeWrittenIsAFault(t *testing.T) {
	set := testSettings()
	set.broken = true
	var failed struct{ Error string }
	answer(t, putLanguage(t, settingsHandler(t, set), `{"language":"ru"}`), http.StatusInternalServerError, &failed)
	if failed.Error == "" || set.Language() != "en" {
		t.Errorf("the fault says %q; the language is %q", failed.Error, set.Language())
	}
}

func TestThePageIsInTheLanguageOfTheSettings(t *testing.T) {
	build, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(build), htmlLang) {
		t.Fatalf("the build does not open as %s: %s", htmlLang, build)
	}
	russian := settingsHandler(t, inRussian())
	for _, path := range []string{"/", "/courses", "/kits", "/kits/go", "/settings"} {
		body := served(t, getFrom(t, russian, http.MethodGet, "127.0.0.1:8158", path), "text/html; charset=utf-8")
		if want := strings.Replace(string(build), htmlLang, `<html lang="ru" data-theme="dark">`, 1); string(body) != want {
			t.Errorf("%s is %s", path, body)
		}
	}
}

// putTheme sends the body to /api/settings/theme as the page of gradus does.
func putTheme(t *testing.T, handler http.Handler, body string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPut, "/api/settings/theme", strings.NewReader(body))
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

func TestAThemeIsKeptGivenBackAndTurnsTheIDEs(t *testing.T) {
	set := testSettings()
	ide := testIDE()
	handler := signedIn(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), ide, set)
	var got settings.View
	answer(t, putTheme(t, handler, `{"theme":"light"}`), http.StatusOK, &got)
	if want := (settings.View{Provider: "claude-code", Language: "en", Theme: "light"}); got != want || set.Get() != want {
		t.Errorf("the answer is %+v, the settings %+v, want %+v", got, set.Get(), want)
	}
	if ide.repainted != 1 {
		t.Errorf("the IDEs were turned %d times, want once", ide.repainted)
	}
	// The page is in the theme chosen from its next load on.
	body := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/settings"), "text/html; charset=utf-8")
	if !strings.Contains(string(body), `<html lang="en" data-theme="light">`) {
		t.Errorf("the page is %s", body)
	}
}

func TestAThemeTheInterfaceDoesNotHaveIsRefused(t *testing.T) {
	set := testSettings()
	ide := testIDE()
	handler := signedIn(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), ide, set)
	for _, body := range []string{`{"theme":"sepia"}`, `{"theme":""}`, `{}`} {
		var refused struct{ Error string }
		answer(t, putTheme(t, handler, body), http.StatusBadRequest, &refused)
		if !strings.Contains(refused.Error, "the interface is dark or light") {
			t.Errorf("%s: the refusal is %q", body, refused.Error)
		}
	}
	for _, body := range []string{`{"theme":"light","language":"ru"}`, `"light"`} {
		var refused struct{ Error string }
		answer(t, putTheme(t, handler, body), http.StatusBadRequest, &refused)
		if !strings.Contains(refused.Error, `{"theme": "dark" or "light"}`) {
			t.Errorf("%s: the refusal is %q", body, refused.Error)
		}
	}
	if set.Theme() != "dark" || ide.repainted != 0 {
		t.Errorf("the theme is %q; the IDEs were turned %d times", set.Theme(), ide.repainted)
	}
}

func TestAThemeThatCannotBeWrittenIsAFault(t *testing.T) {
	set := testSettings()
	set.broken = true
	ide := testIDE()
	handler := signedIn(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), ide, set)
	var failed struct{ Error string }
	answer(t, putTheme(t, handler, `{"theme":"light"}`), http.StatusInternalServerError, &failed)
	if failed.Error == "" || set.Theme() != "dark" || ide.repainted != 0 {
		t.Errorf("the fault says %q; the theme is %q; the IDEs were turned %d times", failed.Error, set.Theme(), ide.repainted)
	}
}

func TestAnotherSiteCannotChangeTheTheme(t *testing.T) {
	set := testSettings()
	request := httptest.NewRequest(http.MethodPut, "/api/settings/theme", strings.NewReader(`{"theme":"light"}`))
	request.Host = "127.0.0.1:8158"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	recorder := httptest.NewRecorder()
	settingsHandler(t, set).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || set.Theme() != "dark" {
		t.Errorf("another site's theme is %d; the theme is %q", recorder.Code, set.Theme())
	}
}

func TestThePageIsInTheThemeOfTheSettings(t *testing.T) {
	build, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	light := testSettings()
	light.current.Theme = "light"
	handler := settingsHandler(t, light)
	for _, path := range []string{"/", "/courses", "/kits", "/settings"} {
		body := served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path), "text/html; charset=utf-8")
		if want := strings.Replace(string(build), htmlLang, `<html lang="en" data-theme="light">`, 1); string(body) != want {
			t.Errorf("%s is %s", path, body)
		}
	}
}
