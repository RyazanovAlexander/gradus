//go:build unix

// The signal is sent by syscall.Kill, which Windows has not; the home folder is $HOME, which on
// Windows it is not.

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// started is a run of the program in the background: the lines it prints, and its exit code.
type started struct {
	lines  chan string
	code   chan int
	stderr *bytes.Buffer
}

func start(t *testing.T, args ...string) started {
	t.Helper()
	reader, writer := io.Pipe()
	s := started{lines: make(chan string, 16), code: make(chan int, 1), stderr: new(bytes.Buffer)}
	go func() {
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			s.lines <- scanner.Text()
		}
		close(s.lines)
	}()
	go func() {
		code := run(context.Background(), args, writer, s.stderr)
		_ = writer.Close()
		s.code <- code
	}()
	return s
}

func (s started) line(t *testing.T) string {
	t.Helper()
	select {
	case line, ok := <-s.lines:
		if !ok {
			t.Fatalf("the program ended without a line; stderr: %s", s.exit(t))
		}
		return line
	case <-time.After(5 * time.Second):
		t.Fatal("the program printed nothing for 5 s")
		return ""
	}
}

// exit waits for the program to end and returns its stderr; the code is checked by the caller.
func (s started) exit(t *testing.T) string {
	t.Helper()
	select {
	case code := <-s.code:
		s.code <- code
		return s.stderr.String()
	case <-time.After(10 * time.Second):
		t.Fatal("the program did not end in 10 s")
		return ""
	}
}

// opened is the address of gradus the first line it prints holds, without its token, and a client that
// brings the token as a script does.
func opened(t *testing.T, line string) (string, *http.Client) {
	t.Helper()
	address, secret, ok := strings.Cut(strings.Fields(strings.TrimPrefix(line, "gradus is at "))[0], "?token=")
	if !ok || !strings.HasSuffix(line, " — Ctrl+C stops it.") {
		t.Fatalf("the first line is %q, want the address with the token", line)
	}
	return address, &http.Client{Transport: bearer(secret)}
}

// bearer is a transport that brings the token it is.
type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func TestASignalStopsTheServer(t *testing.T) {
	for _, signal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			courses := t.TempDir()
			s := start(t, "-port", "0", "-courses", courses)

			first := s.line(t)
			url, client := opened(t, first)
			if !strings.HasPrefix(url, "http://127.0.0.1:") {
				t.Fatalf("the first line is %q, want the address on 127.0.0.1", first)
			}
			if second := s.line(t); second != "The courses are kept in "+courses+"." {
				t.Fatalf("the second line is %q, want the folder of courses", second)
			}
			if third := s.line(t); third != "The model is called through Claude Code, the learner's own, with its own model." {
				t.Fatalf("the third line is %q, want the provider", third)
			}
			response, err := client.Get(url)
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			if response.StatusCode != http.StatusOK {
				t.Fatalf("GET %s is %d, want 200", url, response.StatusCode)
			}

			// The program has caught the signal before it printed the address, so the signal
			// stops the server, not the test.
			if err := syscall.Kill(syscall.Getpid(), signal); err != nil {
				t.Fatal(err)
			}
			stderr := s.exit(t)
			if code := <-s.code; code != exitOK {
				t.Fatalf("the exit code is %d, want 0; stderr: %s", code, stderr)
			}
			if last := s.line(t); last != "gradus stopped." {
				t.Errorf("the last line is %q", last)
			}
		})
	}
}

func TestTheFolderOfCourses(t *testing.T) {
	t.Setenv("HOME", "/home/learner")
	t.Setenv("XDG_DATA_HOME", "/data/learner")
	want := "/data/learner/gradus/courses"
	if runtime.GOOS == "darwin" {
		want = "/home/learner/Library/Application Support/gradus/courses"
	}
	if dir, err := coursesDir(""); err != nil || dir != want {
		t.Errorf("without a flag the folder of courses is %q, %v, want %q", dir, err, want)
	}
	if dir, err := coursesDir("/srv/courses"); err != nil || dir != "/srv/courses" {
		t.Errorf("-courses /srv/courses is %q, %v", dir, err)
	}
	wd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	if dir, err := coursesDir("my/courses"); err != nil || dir != filepath.Join(wd, "my", "courses") {
		t.Errorf("-courses my/courses is %q, %v, want it made absolute", dir, err)
	}
}

// The folder of the data of programs is each system's own: the XDG Base Directory specification's
// on Linux and the other Unixes, which ignores a relative path, Application Support on macOS, which
// has no XDG, and the local AppData on Windows.
func TestTheFolderOfTheDataOfPrograms(t *testing.T) {
	cases := []struct {
		goos, xdg, localAppData, want string
	}{
		{goos: "linux", want: "/home/learner/.local/share"},
		{goos: "linux", xdg: "/data/learner", want: "/data/learner"},
		{goos: "linux", xdg: "data/learner", want: "/home/learner/.local/share"},
		{goos: "freebsd", xdg: "/data/learner", want: "/data/learner"},
		{goos: "darwin", want: "/home/learner/Library/Application Support"},
		{goos: "darwin", xdg: "/data/learner", want: "/home/learner/Library/Application Support"},
		{goos: "windows", xdg: "/data/learner", localAppData: "/appdata/local", want: "/appdata/local"},
	}
	for _, c := range cases {
		t.Setenv("HOME", "/home/learner")
		t.Setenv("XDG_DATA_HOME", c.xdg)
		t.Setenv("LOCALAPPDATA", c.localAppData)
		if dir, err := dataHome(c.goos); err != nil || dir != c.want {
			t.Errorf("on %s with XDG_DATA_HOME %q the folder of data is %q, %v, want %q", c.goos, c.xdg, dir, err, c.want)
		}
	}
}

func TestWithoutLocalAppDataThereIsNoFolderOfData(t *testing.T) {
	t.Setenv("HOME", "/home/learner")
	for _, dir := range []string{"", "appdata"} {
		t.Setenv("LOCALAPPDATA", dir)
		if got, err := dataHome("windows"); err == nil {
			t.Errorf("with LOCALAPPDATA %q the folder of data is %q, want an error", dir, got)
		}
	}
}

func TestWithoutAHomeTheFolderOfCoursesIsAskedFor(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"-port", "0"}, &stdout, &stderr); code != exitError {
		t.Fatalf("the exit code is %d, want %d", code, exitError)
	}
	if !strings.Contains(stderr.String(), "-courses DIR") {
		t.Errorf("stderr is %q, want it to name -courses", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("it printed %q before it failed", stdout.String())
	}
}

// aCourse starts gradus with the flags, makes a course through its API, waits for the call of the
// model to end, stops gradus, and returns the lines gradus printed, the course's journal and what
// gradus said on stderr.
func aCourse(t *testing.T, args ...string) (lines []string, journal, stderr string) {
	t.Helper()
	return aCourseIn(t, t.TempDir(), args...)
}

// aCourseIn is aCourse in the folder of courses.
func aCourseIn(t *testing.T, courses string, args ...string) (lines []string, journal, stderr string) {
	t.Helper()
	s := start(t, append([]string{"-port", "0", "-courses", courses}, args...)...)
	lines = []string{s.line(t), s.line(t), s.line(t)}
	url, client := opened(t, lines[0])

	request, err := http.NewRequest(http.MethodPost, url+"api/courses", strings.NewReader(`{"request": "Go"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var created struct{ ID string }
	err = json.NewDecoder(response.Body).Decode(&created)
	_ = response.Body.Close()
	if err != nil || response.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/courses is %d, %v", response.StatusCode, err)
	}

	path := filepath.Join(courses, created.ID, "state", "journal.jsonl")
	deadline := time.Now().Add(5 * time.Second)
	for {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		journal = string(content)
		if strings.Contains(journal, `"type":"call.ended"`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the call did not end in 5 s; the journal is\n%s", journal)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	stderr = s.exit(t)
	if code := <-s.code; code != exitOK {
		t.Fatalf("the exit code is %d, want 0; stderr: %s", code, stderr)
	}
	return lines, journal, stderr
}

func TestACourseCallsTheModelThroughClaudeCode(t *testing.T) {
	// No Claude Code on this machine: the call ends at once, and says so in the journal.
	t.Setenv("PATH", t.TempDir())
	_, journal, stderr := aCourse(t)
	if !strings.Contains(journal, `"provider":"claude-code"`) || !strings.Contains(journal, `"outcome":"not-found"`) {
		t.Errorf("the journal is\n%s", journal)
	}
	if !strings.Contains(stderr, "not installed") {
		t.Errorf("stderr is %q, want it to say what to do", stderr)
	}
}

// openAI is an OpenAI-compatible API that answers every call with the same short greeting, as
// qwen3:8b, and keeps the Authorization of the last request.
func openAI(t *testing.T) (*httptest.Server, *atomic.Value) {
	t.Helper()
	auth := new(atomic.Value)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth.Store(r.Header.Get("Authorization"))
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"model":"qwen3:8b","choices":[{"index":0,"delta":{"content":"Привет!"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	return server, auth
}

func TestACourseCallsTheModelThroughAnOpenAICompatibleAPI(t *testing.T) {
	server, auth := openAI(t)
	t.Setenv("GRADUS_API_KEY", "")
	lines, journal, _ := aCourse(t, "-provider", "openai", "-base-url", server.URL+"/v1", "-model", "qwen3")
	if want := "The model is called through openai: qwen3 at " + server.URL + "/v1, with no key: GRADUS_API_KEY is not set."; lines[2] != want {
		t.Errorf("the third line is %q, want %q", lines[2], want)
	}
	for _, want := range []string{`"provider":"openai"`, `"text":"Привет!"`, `"model":"qwen3:8b"`, `"outcome":"answered"`} {
		if !strings.Contains(journal, want) {
			t.Errorf("the journal has no %s:\n%s", want, journal)
		}
	}
	if got := auth.Load(); got != "" {
		t.Errorf("with no key the request has Authorization %q", got)
	}
}

func TestTheKeyIsTakenFromItsVariable(t *testing.T) {
	server, auth := openAI(t)
	t.Setenv("GRADUS_API_KEY", " sk-test\n")
	lines, journal, _ := aCourse(t, "-provider", "openai", "-base-url", server.URL+"/v1", "-model", "qwen3")
	if !strings.HasSuffix(lines[2], ", with the key of GRADUS_API_KEY.") || strings.Contains(lines[2], "sk-test") {
		t.Errorf("the third line is %q", lines[2])
	}
	if got := auth.Load(); got != "Bearer sk-test" {
		t.Errorf("the request has Authorization %q", got)
	}
	if strings.Contains(journal, "sk-test") {
		t.Errorf("the journal holds the key:\n%s", journal)
	}
}

func TestACourseCallsTheModelThroughAnAPIOfAnthropicsMessages(t *testing.T) {
	key := new(atomic.Value)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key.Store(r.Header.Get("x-api-key"))
		if r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"model\":\"claude-opus-5-5\"}}\n\n"+
			"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"Привет!\"}}\n\n"+
			"event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"}}\n\n"+
			"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	}))
	t.Cleanup(server.Close)
	t.Setenv("GRADUS_API_KEY", "sk-ant-test")
	lines, journal, _ := aCourse(t, "-provider", "anthropic", "-base-url", server.URL, "-model", "claude-opus-5-5")
	if want := "The model is called through anthropic: claude-opus-5-5 at " + server.URL + ", with the key of GRADUS_API_KEY."; lines[2] != want {
		t.Errorf("the third line is %q, want %q", lines[2], want)
	}
	for _, want := range []string{`"provider":"anthropic"`, `"text":"Привет!"`, `"model":"claude-opus-5-5"`, `"outcome":"answered"`} {
		if !strings.Contains(journal, want) {
			t.Errorf("the journal has no %s:\n%s", want, journal)
		}
	}
	if got := key.Load(); got != "sk-ant-test" {
		t.Errorf("the request has x-api-key %q", got)
	}
	if strings.Contains(journal, "sk-ant-test") {
		t.Errorf("the journal holds the key:\n%s", journal)
	}
}

// settingsIn writes the file of the settings into the folder of courses.
func settingsIn(t *testing.T, courses, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(courses, "settings.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheSettingsChooseTheModelWithoutFlags(t *testing.T) {
	server, _ := openAI(t)
	t.Setenv("GRADUS_API_KEY", "")
	courses := t.TempDir()
	settingsIn(t, courses, `{"provider": "openai", "model": "qwen3", "baseURL": "`+server.URL+`/v1"}`)
	lines, journal, _ := aCourseIn(t, courses)
	if want := "The model is called through openai: qwen3 at " + server.URL + "/v1, with no key: GRADUS_API_KEY is not set."; lines[2] != want {
		t.Errorf("the third line is %q, want %q", lines[2], want)
	}
	if !strings.Contains(journal, `"provider":"openai"`) || !strings.Contains(journal, `"outcome":"answered"`) {
		t.Errorf("the journal is\n%s", journal)
	}
}

func TestTheFlagsChooseOverTheSettingsAndWriteNothing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	courses := t.TempDir()
	const kept = `{"provider": "openai", "model": "qwen3"}`
	settingsIn(t, courses, kept)
	lines, journal, _ := aCourseIn(t, courses, "-provider", "claude-code", "-model", "sonnet")
	if lines[2] != "The model is called through Claude Code, the learner's own: sonnet." {
		t.Errorf("the third line is %q", lines[2])
	}
	if !strings.Contains(journal, `"provider":"claude-code"`) {
		t.Errorf("the journal is\n%s", journal)
	}
	if body, err := os.ReadFile(filepath.Join(courses, "settings.json")); err != nil || string(body) != kept {
		t.Errorf("the settings are %q, %v", body, err)
	}
}

func TestSettingsThatCannotBeReadStopTheStart(t *testing.T) {
	cases := []struct {
		body string
		code int
		says string
	}{
		{"provider: codex", exitError, "settings.json is not the settings of gradus"},
		{`{"provider": "codex"}`, exitUsage, "settings.json choose what cannot be called: -provider codex needs -model NAME"},
	}
	for _, c := range cases {
		courses := t.TempDir()
		settingsIn(t, courses, c.body)
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), []string{"-port", "0", "-courses", courses}, &stdout, &stderr); code != c.code {
			t.Errorf("%s: the exit code is %d, want %d", c.body, code, c.code)
		}
		if !strings.Contains(stderr.String(), c.says) || stdout.Len() != 0 {
			t.Errorf("%s: stderr is %q, stdout %q", c.body, stderr.String(), stdout.String())
		}
	}
}

func TestAChoiceOnThePageIsKeptAndSaid(t *testing.T) {
	courses := t.TempDir()
	s := start(t, "-port", "0", "-courses", courses, "-provider", "claude-code")
	first := s.line(t)
	url, client := opened(t, first)
	s.line(t)
	s.line(t)

	request, err := http.NewRequest(http.MethodPut, url+"api/settings", strings.NewReader(`{"provider": "codex", "model": "gpt-6.2-sol"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("PUT /api/settings is %d", response.StatusCode)
	}
	if line := s.line(t); line != "The settings changed. The model is called through Codex, the learner's own: gpt-6.2-sol." {
		t.Errorf("the line is %q", line)
	}
	if body, err := os.ReadFile(filepath.Join(courses, "settings.json")); err != nil || !strings.Contains(string(body), `"provider": "codex"`) {
		t.Errorf("the settings are %q, %v", body, err)
	}

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	stderr := s.exit(t)
	if code := <-s.code; code != exitOK {
		t.Fatalf("the exit code is %d, want 0; stderr: %s", code, stderr)
	}
}

func TestTheLanguageAndTheThemeAreTheFilesWithTheFlagsToo(t *testing.T) {
	courses := t.TempDir()
	settingsIn(t, courses, `{"provider": "openai", "model": "qwen3", "language": "ru", "theme": "light"}`)
	s := start(t, "-port", "0", "-courses", courses, "-provider", "claude-code")
	url, client := opened(t, s.line(t))
	s.line(t)
	s.line(t)

	response, err := client.Get(url + "api/settings")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if want := `{"provider":"claude-code","model":"","baseURL":"","key":false,"language":"ru","theme":"light"}` + "\n"; string(body) != want {
		t.Errorf("the settings are %s, want %s", body, want)
	}
	// English chosen keeps the model of the file, not the flags'.
	request, err := http.NewRequest(http.MethodPut, url+"api/settings/language", strings.NewReader(`{"language": "en"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("PUT /api/settings/language is %d", response.StatusCode)
	}
	kept, err := os.ReadFile(filepath.Join(courses, "settings.json"))
	if want := "{\n  \"provider\": \"openai\",\n  \"model\": \"qwen3\",\n  \"language\": \"en\",\n  \"theme\": \"light\"\n}\n"; err != nil || string(kept) != want {
		t.Errorf("the settings are %q, %v", kept, err)
	}
	// The dark theme chosen keeps the model of the file too.
	request, err = http.NewRequest(http.MethodPut, url+"api/settings/theme", strings.NewReader(`{"theme": "dark"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("PUT /api/settings/theme is %d", response.StatusCode)
	}
	kept, err = os.ReadFile(filepath.Join(courses, "settings.json"))
	if want := "{\n  \"provider\": \"openai\",\n  \"model\": \"qwen3\",\n  \"language\": \"en\",\n  \"theme\": \"dark\"\n}\n"; err != nil || string(kept) != want {
		t.Errorf("the settings are %q, %v", kept, err)
	}

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	stderr := s.exit(t)
	if code := <-s.code; code != exitOK {
		t.Fatalf("the exit code is %d, want 0; stderr: %s", code, stderr)
	}
}

func TestSettingsThatCannotBeReadStopTheStartWithTheFlagsToo(t *testing.T) {
	courses := t.TempDir()
	settingsIn(t, courses, `{"language": "de"}`)
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"-port", "0", "-courses", courses, "-provider", "claude-code"}, &stdout, &stderr); code != exitError {
		t.Errorf("the exit code is %d, want %d", code, exitError)
	}
	if !strings.Contains(stderr.String(), "settings.json is not the settings of gradus: the interface is in en or ru") || stdout.Len() != 0 {
		t.Errorf("stderr is %q, stdout %q", stderr.String(), stdout.String())
	}
}

func TestAFileWithNoProviderLeavesItClaudeCode(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	courses := t.TempDir()
	settingsIn(t, courses, `{}`)
	lines, journal, _ := aCourseIn(t, courses)
	if lines[2] != "The model is called through Claude Code, the learner's own, with its own model." || !strings.Contains(journal, `"provider":"claude-code"`) {
		t.Errorf("the third line is %q; the journal is\n%s", lines[2], journal)
	}
}

func TestTheKeyIsNotGivenToAnAPIChosenOnThePage(t *testing.T) {
	server, auth := openAI(t)
	t.Setenv("GRADUS_API_KEY", "sk-test")
	s := start(t, "-port", "0", "-courses", t.TempDir(), "-provider", "openai", "-model", "qwen3", "-base-url", server.URL+"/v1")
	url, client := opened(t, s.line(t))
	s.line(t)
	s.line(t)
	put := func(body string) {
		t.Helper()
		request, err := http.NewRequest(http.MethodPut, url+"api/settings", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		var got struct{ Key bool }
		err = json.NewDecoder(response.Body).Decode(&got)
		_ = response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("PUT %s is %d, %v", body, response.StatusCode, err)
		}
		if want := strings.Contains(body, "/v1\""); got.Key != want {
			t.Errorf("PUT %s: the page is told the key is %v", body, got.Key)
		}
	}

	// The same API at another address, on this machine: no key.
	put(`{"provider": "openai", "model": "qwen3", "baseURL": "` + strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + `/v1/"}`)
	if line := s.line(t); !strings.HasSuffix(line, "with no key: the key of GRADUS_API_KEY is kept for the API gradus started with.") {
		t.Errorf("the line is %q", line)
	}
	request, err := http.NewRequest(http.MethodPost, url+"api/courses", strings.NewReader(`{"request": "Go"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	deadline := time.Now().Add(5 * time.Second)
	for auth.Load() == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := auth.Load(); got != "" {
		t.Errorf("the API chosen on the page got Authorization %q", got)
	}
	// Back to the API gradus started with: the key again.
	put(`{"provider": "openai", "model": "qwen3", "baseURL": "` + server.URL + `/v1"}`)
	if line := s.line(t); !strings.HasSuffix(line, "with the key of GRADUS_API_KEY.") {
		t.Errorf("the line is %q", line)
	}

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	stderr := s.exit(t)
	if code := <-s.code; code != exitOK {
		t.Fatalf("the exit code is %d, want 0; stderr: %s", code, stderr)
	}
}

// The token is in the address gradus prints and in its file, readable by its owner alone, and nowhere
// else: not in another line, on stderr, in the journal, nor in an answer. A start again prints the same.
func TestTheTokenIsSaidOnceAndKept(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	courses := t.TempDir()
	lines, journal, stderr := aCourseIn(t, courses)
	_, secret, _ := strings.Cut(strings.Fields(lines[0])[3], "?token=")
	if len(secret) != 64 {
		t.Fatalf("the first line is %q", lines[0])
	}
	if strings.Contains(strings.Join(lines[1:], "\n")+journal+stderr, secret) {
		t.Errorf("gradus says its token: %q, %s, %s", lines, journal, stderr)
	}
	info, err := os.Stat(filepath.Join(courses, "token"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the file of the token: %v, %v", info, err)
	}
	again, _, _ := aCourseIn(t, courses)
	if _, kept, _ := strings.Cut(strings.Fields(again[0])[3], "?token="); kept != secret {
		t.Errorf("a start again prints another token")
	}

	// A token that cannot be kept stops the start, before an address is printed.
	broken := t.TempDir()
	if err := os.Mkdir(filepath.Join(broken, "token"), 0o700); err != nil {
		t.Fatal(err)
	}
	var stdout, errors bytes.Buffer
	if code := run(context.Background(), []string{"-port", "0", "-courses", broken}, &stdout, &errors); code != exitError || stdout.Len() != 0 || !strings.Contains(errors.String(), "is not kept") {
		t.Errorf("with no file of the token the exit code is %d, stdout %q, stderr %q", code, stdout.String(), errors.String())
	}
}
