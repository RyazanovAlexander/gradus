package main

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/anthropic"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/codex"
	"github.com/RyazanovAlexander/gradus/internal/provider/openai"
	"github.com/RyazanovAlexander/gradus/internal/settings"
)

// choice is what the flags or the settings say of the provider: its name, and its model and for an
// API its base URL, "" where none is given; and the key of the environment, "" where there is none.
type choice struct {
	name    string
	baseURL string
	model   string
	key     string
	// withheld says that the environment gives a key, kept for the API gradus started with, not
	// this one.
	withheld bool
	// self is gradus's own program, which an engine starts as the server of its tools.
	self string
}

// chooseProvider is the provider the learner chose (DECISIONS.md, entry 27), and the line that
// tells them what the model is called through. Its error, a *settings.ChoiceError, is the choice's
// fault, by the flags or on the page of the settings: what it lacks, or what does not go together.
func chooseProvider(c choice) (provider.Provider, string, error) {
	if err := checkModel(c.name, c.model); err != nil {
		return nil, "", err
	}
	switch c.name {
	case claudecode.Name:
		if c.baseURL != "" {
			return nil, "", refused(settings.FieldBaseURL, noAddress, "-base-url is for a provider of an API, not %s", c.name)
		}
		engine := claudecode.New(claudecode.Config{Server: []string{c.self, toolsCommand}, Model: c.model})
		if c.model == "" {
			return engine, "The model is called through Claude Code, the learner's own, with its own model.", nil
		}
		return engine, fmt.Sprintf("The model is called through Claude Code, the learner's own: %s.", c.model), nil
	case codex.Name:
		if c.baseURL != "" {
			return nil, "", refused(settings.FieldBaseURL, noAddress, "-base-url is for a provider of an API, not %s", c.name)
		}
		if c.model == "" {
			return nil, "", refused(settings.FieldModel, language.Words{
				En: "Codex needs a model: its name at OpenAI.",
				Ru: "Codex нужна модель: её название у OpenAI.",
			}, "-provider %s needs -model NAME, OpenAI's name of the model", c.name)
		}
		return codex.New(codex.Config{Server: []string{c.self, toolsCommand}, Model: c.model}),
			fmt.Sprintf("The model is called through Codex, the learner's own: %s.", c.model), nil
	case openai.Name:
		return chooseAPI(c, openai.DefaultBaseURL, func(base string) provider.Provider {
			return openai.New(openai.Config{BaseURL: base, Model: c.model, Key: c.key})
		}, nil)
	case anthropic.Name:
		return chooseAPI(c, anthropic.DefaultBaseURL, func(base string) provider.Provider {
			return anthropic.New(anthropic.Config{BaseURL: base, Model: c.model, Key: c.key})
		}, beforeMessages)
	}
	return nil, "", refused(settings.FieldProvider, language.Words{
		En: "gradus knows no such provider: Claude Code, Codex, the OpenAI API or the Anthropic API.",
		Ru: "Такого провайдера gradus не знает: Claude Code, Codex, API OpenAI или API Anthropic.",
	}, "-provider is %s, %s, %s or %s, not %q", claudecode.Name, codex.Name, openai.Name, anthropic.Name, c.name)
}

// noAddress is what the page says of an address given to an engine.
var noAddress = language.Words{
	En: "An address is given to an API alone, not to an engine.",
	Ru: "Адрес задаётся только для API, не для программы провайдера.",
}

// refused is a choice refused by the field: as the page says it, and as the format says it to the
// flags.
func refused(field string, said language.Words, format string, args ...any) error {
	return &settings.ChoiceError{Field: field, Err: fmt.Errorf(format, args...), Said: said}
}

// modelName is the name of a model as gradus passes it to an engine, as an argument: letters, digits
// and the marks the providers' names hold — openai/gpt-5, qwen3-coder:30b, claude-opus-5-5[1m], a
// model of a cloud's region —, never a space and never a dash first, so that the engine never takes
// it for a flag. An API takes the name in JSON, where any name is a name.
var modelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+\[\]-]{0,199}$`)

// checkModel refuses a name that is not that of a model for the provider; "" is none: for an engine,
// one modelName refuses; for an API, one with a character of control, a line's end among them.
func checkModel(name, model string) error {
	if name != claudecode.Name && name != codex.Name {
		if strings.IndexFunc(model, unicode.IsControl) >= 0 {
			return refused(settings.FieldModel, language.Words{
				En: "The name of a model holds no control characters.",
				Ru: "В названии модели не бывает управляющих символов.",
			}, "-model %q is not the name of a model: it holds a character of control", model)
		}
		return nil
	}
	if model != "" && !modelName.MatchString(model) {
		return refused(settings.FieldModel, language.Words{
			En: "The name of a model is Latin letters, digits and . _ : / @ + [ ] -, a letter or a digit first.",
			Ru: "Название модели — латинские буквы, цифры и . _ : / @ + [ ] -, первой буква или цифра.",
		}, "-model %q is not the name of a model: letters, digits and . _ : / @ + [ ] -, a letter or a digit first", model)
	}
	return nil
}

// chooseAPI is the provider of an API that build makes at the base URL the choice names, or at the
// format's own, and the line that tells the learner what it calls. The base URL passes
// checkBaseURL, then the format's own check, if it has one; either refuses it with a
// *settings.ChoiceError.
func chooseAPI(c choice, defaultBase string, build func(base string) provider.Provider, check func(base string) error) (provider.Provider, string, error) {
	if c.model == "" {
		return nil, "", refused(settings.FieldModel, language.Words{
			En: "An API needs a model: its name at the provider.",
			Ru: "API нужна модель: её название у провайдера.",
		}, "-provider %s needs -model NAME, the provider's name of the model", c.name)
	}
	base := c.baseURL
	if base == "" {
		base = defaultBase
	}
	if err := checkBaseURL(base, c.key != ""); err != nil {
		return nil, "", err
	}
	if check != nil {
		if err := check(base); err != nil {
			return nil, "", err
		}
	}
	key := "with no key: " + api.KeyEnv + " is not set"
	switch {
	case c.withheld:
		key = "with no key: the key of " + api.KeyEnv + " is kept for the API gradus started with"
	case c.key != "":
		key = "with the key of " + api.KeyEnv
	}
	return build(base), fmt.Sprintf("The model is called through %s: %s at %s, %s.", c.name, c.model, base, key), nil
}

// checkBaseURL refuses, with a *settings.ChoiceError, a base URL that is not http or https to a
// host; one with a name and a password, which would be printed and sent beside the key; one with a
// query or a fragment, to which no path can be joined; and a key sent in plain text to a host other
// than this machine.
func checkBaseURL(base string, keyed bool) error {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return refused(settings.FieldBaseURL, language.Words{
			En: "The address is http:// or https:// and a host.",
			Ru: "Адрес — это http:// или https:// и хост.",
		}, "-base-url takes http:// or https:// and a host, not %q", base)
	}
	if u.User != nil {
		return refused(settings.FieldBaseURL, language.Words{
			En: "The address holds a name or a password: the key is given in " + api.KeyEnv + " instead.",
			Ru: "В адресе имя или пароль: ключ задаётся в " + api.KeyEnv + ".",
		}, "-base-url %s holds a name or a password: give the key in %s instead", u.Redacted(), api.KeyEnv)
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return refused(settings.FieldBaseURL, language.Words{
			En: "The address holds a query or a fragment: give the address the API's paths follow.",
			Ru: "В адресе запрос или фрагмент: нужен адрес, за которым идут пути API.",
		}, "-base-url %s holds a query or a fragment: give the address the API's paths follow", base)
	}
	if keyed && u.Scheme == "http" && !loopback(u.Hostname()) {
		return refused(settings.FieldBaseURL, language.Words{
			En: "Over plain http to another machine the key of " + api.KeyEnv + " would cross the network unencrypted: use https.",
			Ru: "По http на другую машину ключ из " + api.KeyEnv + " ушёл бы по сети незашифрованным: нужен https.",
		}, "-base-url %s is plain http to another machine, and the key of %s would cross the network unencrypted: use https", base, api.KeyEnv)
	}
	return nil
}

// loopback says whether the host is this machine.
func loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// beforeMessages refuses, with a *settings.ChoiceError, a base URL of Anthropic's format that ends
// in /v1, as the OpenAI-compatible one does, or in /v1/messages, the address of the call: the
// format's is the address before /v1/messages, and either would be called past it and answer "not
// found". checkBaseURL has refused a name, a password, a query and a fragment, so the address may
// be printed.
func beforeMessages(base string) error {
	path := strings.TrimSuffix(base, "/")
	for _, end := range []string{"/v1/messages", "/v1"} {
		if strings.HasSuffix(path, end) {
			before := strings.TrimSuffix(path, end)
			return refused(settings.FieldBaseURL, language.Words{
				En: "Anthropic's address is the one before /v1/messages, without " + end + ": " + before,
				Ru: "Адрес Anthropic — тот, что перед /v1/messages, без " + end + ": " + before,
			}, "-base-url of -provider %s is the address before /v1/messages, without %s: %s", anthropic.Name, end, before)
		}
	}
	return nil
}

// sameAPI says whether two choices call the same API at the same address, the format's own where
// none is given. The key of the environment goes only to the API gradus started with (DECISIONS.md,
// entry 27): a choice made on the page for another API or address is called with no key.
func sameAPI(a, b settings.Settings) bool {
	base := func(s settings.Settings) string {
		switch {
		case s.BaseURL != "":
			return s.BaseURL
		case s.Provider == openai.Name:
			return openai.DefaultBaseURL
		case s.Provider == anthropic.Name:
			return anthropic.DefaultBaseURL
		}
		return ""
	}
	return a.Provider == b.Provider && base(a) == base(b)
}
