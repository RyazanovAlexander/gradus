package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/settings"
)

func TestATakenPortIsNamed(t *testing.T) {
	taken, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = taken.Close() })
	port := strconv.Itoa(taken.Addr().(*net.TCPAddr).Port)

	var stdout, stderr bytes.Buffer
	// A folder of its own: the default one holds the learner's real settings, which could fail the
	// start before the port is tried.
	if code := run(context.Background(), []string{"-port", port, "-courses", t.TempDir()}, &stdout, &stderr); code != exitError {
		t.Fatalf("the exit code is %d, want %d", code, exitError)
	}
	if want := "port " + port + " is taken"; !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr is %q, want it to say %q", stderr.String(), want)
	}
}

func TestArguments(t *testing.T) {
	cases := []struct {
		args   []string
		code   int
		stderr string
	}{
		{[]string{"-port", "x"}, exitUsage, "invalid value"},
		{[]string{"-host", "0.0.0.0"}, exitUsage, "flag provided but not defined"},
		{[]string{"serve"}, exitUsage, "takes no arguments"},
		{[]string{"-port", "70000"}, exitUsage, "from 0 to 65535"},
		{[]string{"-port", "-1"}, exitUsage, "from 0 to 65535"},
		{[]string{"-h"}, exitOK, "-port"},
		{[]string{"-h"}, exitOK, "-courses"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), c.args, &stdout, &stderr); code != c.code {
			t.Errorf("%q: the exit code is %d, want %d", c.args, code, c.code)
		}
		if !strings.Contains(stderr.String(), c.stderr) {
			t.Errorf("%q: stderr is %q, want it to contain %q", c.args, stderr.String(), c.stderr)
		}
	}
}

func TestFlagsThatDoNotGoTogetherAreRefused(t *testing.T) {
	cases := []struct {
		args []string
		key  string
		says string
	}{
		{[]string{"-provider", "gemini"}, "", `-provider is claude-code, codex, openai or anthropic, not "gemini"`},
		{[]string{"-provider", "codex"}, "", "-provider codex needs -model NAME"},
		{[]string{"-provider", "codex", "-model", "gpt-6.2-sol", "-base-url", "https://api.openai.com/v1"}, "", "-base-url is for a provider of an API, not codex"},
		{[]string{"-base-url", "http://localhost:11434/v1"}, "", "-base-url is for a provider of an API, not claude-code"},
		{[]string{"-model", "--dangerously-skip-permissions"}, "", `-model "--dangerously-skip-permissions" is not the name of a model`},
		{[]string{"-provider", "codex", "-model", "gpt 6"}, "", `-model "gpt 6" is not the name of a model`},
		{[]string{"-provider", "openai", "-model", "qwen3\nx"}, "", `-model "qwen3\nx" is not the name of a model: it holds a character of control`},
		{[]string{"-provider", "openai"}, "", "-provider openai needs -model NAME"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "localhost:11434"}, "", `-base-url takes http:// or https:// and a host, not "localhost:11434"`},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "ftp://host/v1"}, "", "-base-url takes"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "http:///v1"}, "", "-base-url takes"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "http://192.168.1.5:11434/v1"}, "sk-test", "plain http to another machine"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "http://:11434/v1"}, "", "-base-url takes"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "https://me:hunter2@llm.example/v1"}, "", "-base-url https://me:xxxxx@llm.example/v1 holds a name or a password: give the key in GRADUS_API_KEY instead"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "https://x.example/openai/v1?api-version=1"}, "", "holds a query or a fragment"},
		{[]string{"-provider", "openai", "-model", "m", "-base-url", "https://x.example/v1#a"}, "", "holds a query or a fragment"},
		{[]string{"-provider", "anthropic"}, "", "-provider anthropic needs -model NAME"},
		{[]string{"-provider", "anthropic", "-model", "m", "-base-url", "http://localhost:11434/v1"}, "", "-base-url of -provider anthropic is the address before /v1/messages, without /v1: http://localhost:11434"},
		{[]string{"-provider", "anthropic", "-model", "m", "-base-url", "https://llm.example/anthropic/v1/"}, "", "without /v1: https://llm.example/anthropic\n"},
		{[]string{"-provider", "anthropic", "-model", "m", "-base-url", "http://localhost:11434/v1/messages"}, "", "without /v1/messages: http://localhost:11434\n"},
		{[]string{"-provider", "anthropic", "-model", "m", "-base-url", "https://me:hunter2@llm.example/v1"}, "", "holds a name or a password"},
		{[]string{"-provider", "anthropic", "-model", "m", "-base-url", "http://192.168.1.5:11434"}, "sk-test", "plain http to another machine"},
	}
	for _, c := range cases {
		t.Setenv("GRADUS_API_KEY", c.key)
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), append([]string{"-port", "0", "-courses", t.TempDir()}, c.args...), &stdout, &stderr); code != exitUsage {
			t.Errorf("%q: the exit code is %d, want %d", c.args, code, exitUsage)
		}
		if !strings.Contains(stderr.String(), c.says) || stdout.Len() != 0 {
			t.Errorf("%q: stderr is %q, want it to say %q; stdout is %q", c.args, stderr.String(), c.says, stdout.String())
		}
		if strings.Contains(stderr.String(), "sk-test") || strings.Contains(stderr.String(), "hunter2") {
			t.Errorf("%q: stderr holds a secret: %q", c.args, stderr.String())
		}
	}
}

func TestAChoiceRefusedIsSaidOnThePageInEachLanguage(t *testing.T) {
	cases := []struct {
		choice
		field, en, ru string
	}{
		{choice{name: "gemini"}, settings.FieldProvider, "gradus knows no such provider", "Такого провайдера gradus не знает"},
		{choice{name: "codex"}, settings.FieldModel, "Codex needs a model", "Codex нужна модель"},
		{choice{name: "codex", model: "m", baseURL: "https://x.example"}, settings.FieldBaseURL, "An address is given to an API alone", "Адрес задаётся только для API"},
		{choice{name: "claude-code", baseURL: "https://x.example"}, settings.FieldBaseURL, "An address is given to an API alone", "Адрес задаётся только для API"},
		{choice{name: "claude-code", model: "gpt 6"}, settings.FieldModel, "Latin letters, digits", "латинские буквы, цифры"},
		{choice{name: "openai", model: "a\nb"}, settings.FieldModel, "no control characters", "управляющих символов"},
		{choice{name: "openai"}, settings.FieldModel, "An API needs a model", "API нужна модель"},
		{choice{name: "openai", model: "m", baseURL: "localhost:1"}, settings.FieldBaseURL, "http:// or https:// and a host", "http:// или https:// и хост"},
		{choice{name: "openai", model: "m", baseURL: "https://me:pw@x.example"}, settings.FieldBaseURL, "a name or a password", "имя или пароль"},
		{choice{name: "openai", model: "m", baseURL: "https://x.example/v1?a=1"}, settings.FieldBaseURL, "a query or a fragment", "запрос или фрагмент"},
		{choice{name: "openai", model: "m", baseURL: "http://192.168.1.5/v1", key: "sk-test"}, settings.FieldBaseURL, "use https", "нужен https"},
		{choice{name: "anthropic", model: "m", baseURL: "http://localhost:11434/v1"}, settings.FieldBaseURL, "without /v1: http://localhost:11434", "без /v1: http://localhost:11434"},
	}
	for _, c := range cases {
		_, _, err := chooseProvider(c.choice)
		var refused *settings.ChoiceError
		if !errors.As(err, &refused) || refused.Field != c.field {
			t.Errorf("%+v: the refusal is %v", c.choice, err)
			continue
		}
		if en, ru := refused.Said.In(language.English), refused.Said.In(language.Russian); !strings.Contains(en, c.en) || !strings.Contains(ru, c.ru) {
			t.Errorf("%+v: the page says %q and %q", c.choice, en, ru)
		}
	}
}

func TestTheProviderChosen(t *testing.T) {
	cases := []struct {
		choice
		name, line string
	}{
		{choice{name: "claude-code", key: "sk-test"}, "claude-code", "The model is called through Claude Code, the learner's own, with its own model."},
		{choice{name: "claude-code", model: "claude-opus-5-5[1m]"}, "claude-code", "The model is called through Claude Code, the learner's own: claude-opus-5-5[1m]."},
		{choice{name: "openai", model: "openrouter/qwen3-coder:30b+x.1_a", baseURL: "http://localhost:11434/v1"}, "openai", "The model is called through openai: openrouter/qwen3-coder:30b+x.1_a at http://localhost:11434/v1, with no key: GRADUS_API_KEY is not set."},
		{choice{name: "codex", model: "gpt-6.2-sol", key: "sk-test"}, "codex", "The model is called through Codex, the learner's own: gpt-6.2-sol."},
		{choice{name: "openai", model: "gpt-5.1", key: "sk-test"}, "openai", "The model is called through openai: gpt-5.1 at https://api.openai.com/v1, with the key of GRADUS_API_KEY."},
		{choice{name: "openai", model: "qwen3", baseURL: "http://localhost:11434/v1", key: "sk-test"}, "openai", "The model is called through openai: qwen3 at http://localhost:11434/v1, with the key of GRADUS_API_KEY."},
		{choice{name: "openai", model: "qwen3", baseURL: "http://[::1]:8080/v1", key: "sk-test"}, "openai", "The model is called through openai: qwen3 at http://[::1]:8080/v1, with the key of GRADUS_API_KEY."},
		{choice{name: "openai", model: "qwen3", baseURL: "http://192.168.1.5:11434/v1"}, "openai", "The model is called through openai: qwen3 at http://192.168.1.5:11434/v1, with no key: GRADUS_API_KEY is not set."},
		{choice{name: "anthropic", model: "claude-opus-5-5", key: "sk-test"}, "anthropic", "The model is called through anthropic: claude-opus-5-5 at https://api.anthropic.com, with the key of GRADUS_API_KEY."},
		{choice{name: "anthropic", model: "qwen3", baseURL: "http://localhost:11434"}, "anthropic", "The model is called through anthropic: qwen3 at http://localhost:11434, with no key: GRADUS_API_KEY is not set."},
		{choice{name: "anthropic", model: "m", baseURL: "https://llm.example/v1beta/"}, "anthropic", "The model is called through anthropic: m at https://llm.example/v1beta/, with no key: GRADUS_API_KEY is not set."},
		{choice{name: "openai", model: "~anthropic/claude sonnet", baseURL: "http://localhost:11434/v1"}, "openai", "The model is called through openai: ~anthropic/claude sonnet at http://localhost:11434/v1, with no key: GRADUS_API_KEY is not set."},
		{choice{name: "openai", model: "qwen3", withheld: true}, "openai", "The model is called through openai: qwen3 at https://api.openai.com/v1, with no key: the key of GRADUS_API_KEY is kept for the API gradus started with."},
	}
	for _, c := range cases {
		p, line, err := chooseProvider(c.choice)
		if err != nil || p.Name() != c.name || line != c.line {
			t.Errorf("%+v is %v, %q, %v", c.choice, p, line, err)
		}
	}
}

func TestABuildIsKilledBeforeAFailedServerStopsWaiting(t *testing.T) {
	// A gradus whose server failed waits callsTimeout for a build; docker's group is killed before.
	if docker.StopDelay >= callsTimeout {
		t.Errorf("docker is killed %v after a cancel, and gradus waits %v", docker.StopDelay, callsTimeout)
	}
}

func TestTheKeyGoesToTheAPIGradusStartedWith(t *testing.T) {
	started := settings.Settings{Provider: "openai", Model: "qwen3"}
	cases := []struct {
		s    settings.Settings
		same bool
	}{
		{settings.Settings{Provider: "openai", Model: "gpt-5.1"}, true},
		{settings.Settings{Provider: "openai", Model: "qwen3", BaseURL: "https://api.openai.com/v1"}, true},
		{settings.Settings{Provider: "openai", Model: "qwen3", BaseURL: "https://openrouter.ai/api/v1"}, false},
		{settings.Settings{Provider: "anthropic", Model: "qwen3"}, false},
		{settings.Settings{Provider: "codex", Model: "qwen3"}, false},
	}
	for _, c := range cases {
		if got := sameAPI(c.s, started); got != c.same {
			t.Errorf("%+v: sameAPI is %v", c.s, got)
		}
	}
}

// A gradus that starts gives a kit of the learner's own back whose replacement another was stopped in.
func TestAStartRecoversTheLearnersKits(t *testing.T) {
	courses := t.TempDir()
	if err := os.MkdirAll(filepath.Join(courses, "kits", ".replaced", "haskell"), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	var stdout, stderr bytes.Buffer
	if code := run(ctx, []string{"-port", "0", "-courses", courses, "-provider", "openai", "-base-url", "http://127.0.0.1:9", "-model", "none"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("the exit code is %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(courses, "kits", "haskell")); err != nil {
		t.Error(err)
	}
}
