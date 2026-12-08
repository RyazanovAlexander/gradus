package main

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/openai"
)

// choice is what the flags say of the provider: its name, and for an API its base URL and model,
// "" where no flag gave one; and the key of the environment, "" where there is none.
type choice struct {
	name    string
	baseURL string
	model   string
	key     string
}

// chooseProvider is the provider the learner chose (DECISIONS.md, entry 27), and the line that
// tells them what the model is called through. Its error is the flags' fault: what they lack, or
// what does not go together.
func chooseProvider(c choice) (provider.Provider, string, error) {
	switch c.name {
	case claudecode.Name:
		if c.baseURL != "" || c.model != "" {
			return nil, "", fmt.Errorf("-base-url and -model are for a provider of an API, not %s", c.name)
		}
		return claudecode.New(claudecode.Config{}), "The model is called through Claude Code, the learner's own.", nil
	case openai.Name:
		if c.model == "" {
			return nil, "", fmt.Errorf("-provider %s needs -model NAME, the provider's name of the model", c.name)
		}
		base := c.baseURL
		if base == "" {
			base = openai.DefaultBaseURL
		}
		if err := checkBaseURL(base, c.key != ""); err != nil {
			return nil, "", err
		}
		key := "with no key: " + api.KeyEnv + " is not set"
		if c.key != "" {
			key = "with the key of " + api.KeyEnv
		}
		line := fmt.Sprintf("The model is called through %s: %s at %s, %s.", c.name, c.model, base, key)
		return openai.New(openai.Config{BaseURL: base, Model: c.model, Key: c.key}), line, nil
	}
	return nil, "", fmt.Errorf("-provider is %s or %s, not %q", claudecode.Name, openai.Name, c.name)
}

// checkBaseURL refuses a base URL that is not http or https to a host; one with a name and a
// password, which would be printed and sent beside the key; one with a query or a fragment, to
// which no path can be joined; and a key sent in plain text to a host other than this machine.
func checkBaseURL(base string, keyed bool) error {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return fmt.Errorf("-base-url takes http:// or https:// and a host, not %q", base)
	}
	if u.User != nil {
		return fmt.Errorf("-base-url %s holds a name or a password: give the key in %s instead", u.Redacted(), api.KeyEnv)
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return fmt.Errorf("-base-url %s holds a query or a fragment: give the address the API's paths follow", base)
	}
	if keyed && u.Scheme == "http" && !loopback(u.Hostname()) {
		return fmt.Errorf("-base-url %s is plain http to another machine, and the key of %s would cross the network unencrypted: use https", base, api.KeyEnv)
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
