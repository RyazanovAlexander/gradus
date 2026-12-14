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

	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/web"
)

// fakeSettings keeps the settings in memory: a choice with the provider "nope" is refused by the
// field of the provider, and a choice with the model "disk" fails as a disk would.
type fakeSettings struct {
	mu      sync.Mutex
	current settings.Settings
	key     bool
}

func testSettings() *fakeSettings {
	return &fakeSettings{current: settings.Settings{Provider: "claude-code"}}
}

func (f *fakeSettings) Get() settings.View {
	f.mu.Lock()
	defer f.mu.Unlock()
	return settings.View{Provider: f.current.Provider, Model: f.current.Model, BaseURL: f.current.BaseURL, Key: f.key}
}

func (f *fakeSettings) Set(s settings.Settings) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case s.Provider == "nope":
		return &settings.ChoiceError{Field: settings.FieldProvider, Err: errors.New(`-provider is claude-code, codex, openai or anthropic, not "nope"`)}
	case s.Model == "disk":
		return fs.ErrPermission
	}
	f.current = s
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
	return Handler(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), set)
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
	if want := `{"provider":"openai","model":"qwen3","baseURL":"http://localhost:11434/v1","key":true}` + "\n"; string(body) != want {
		t.Errorf("the settings are %s, want %s", body, want)
	}
}

func TestAChoiceIsKeptAndGivenBack(t *testing.T) {
	set := testSettings()
	handler := settingsHandler(t, set)
	var got settings.View
	answer(t, put(t, handler, `{"provider":"codex","model":"gpt-6.2-sol"}`), http.StatusOK, &got)
	if want := (settings.View{Provider: "codex", Model: "gpt-6.2-sol"}); got != want || set.Get() != want {
		t.Errorf("the answer is %+v, the settings %+v, want %+v", got, set.Get(), want)
	}
}

func TestAChoiceThatCannotBeCalledNamesItsField(t *testing.T) {
	set := testSettings()
	var refused struct{ Error, Field string }
	answer(t, put(t, settingsHandler(t, set), `{"provider":"nope"}`), http.StatusBadRequest, &refused)
	if refused.Field != "provider" || !strings.Contains(refused.Error, `not "nope"`) {
		t.Errorf("the refusal is %+v", refused)
	}
	if set.Get().Provider != "claude-code" {
		t.Errorf("the settings are %+v", set.Get())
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
	for _, body := range []string{`{"provider":"codex","key":"sk-test"}`, `"codex"`, `{"provider":"codex"} {}`} {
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
