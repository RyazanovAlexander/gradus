package kits

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// Container is what gradus needs to run a kit's image (DECISIONS.md, entry 41), `container` of
// kit.yaml, each part optional: the kit's web interface, by its relay, and whether it is
// code-server; the paths the container writes besides /workspace and /tmp, each a tmpfs of the
// learner's uid; the path of the volume of the cache; and what widens its boundary, by names of
// gradus's short list (entry 44). The boundary is gradus's, by the flags the container starts with,
// and none of it is here but those names. The start is the image's own.
//
//	container:
//	  relay: [socat, STDIO, "UNIX-CONNECT:/run/ide/ide.sock"]
//	  codeServer:
//	    settings: /home/learner/data/User/settings.json
//	  tmpfs: [/home/learner, /run/ide]
//	  cache: /cache
//	  widen: [namespaces, tun, aslr, perf]
type Container struct {
	// Relay is a command of the image, its program first, whose standard input and output it joins
	// to the kit's web interface: gradus runs it by `docker exec --interactive` for each connection
	// of the bridge of /ide/ (entry 41, "The kit names its relay"). None: the kit has no web
	// interface, and its lessons no IDE area.
	Relay []string `yaml:"relay"`
	// CodeServer says that the web interface is code-server, which lets gradus show a lesson's file
	// in it and give it the theme of the interface (entry 35); nil for another interface.
	CodeServer *CodeServer `yaml:"codeServer"`
	// Tmpfs are the paths the container writes besides /workspace and /tmp.
	Tmpfs []string `yaml:"tmpfs"`
	// Cache is the path the volume of the cache of the uid and the kit is mounted on; none, no volume.
	Cache string `yaml:"cache"`
	// Widen are the names of gradus's short list that widen the container's boundary (DECISIONS.md,
	// entry 44), each at most once, tun only with namespaces; none, the boundary of entries 35 and 41.
	Widen []Widening `yaml:"widen"`
}

// Widening is a name of gradus's short list by which a kit widens its container's boundary
// (DECISIONS.md, entry 44): each one gradus has measured, starts the container with a flag of its
// own and says to the learner in its own words.
type Widening string

// The names of the short list, today.
const (
	// Namespaces: the container starts with gradus's profile of seccomp, which allows unshare, setns
	// and clone whatever their flags, so that the learner's uid makes user namespaces and, in them,
	// networks of its own.
	Namespaces Widening = "namespaces"
	// TUN: the container has /dev/net/tun, so that a TUN or a TAP may be made in a network of the
	// learner's own; it needs Namespaces.
	TUN Widening = "tun"
	// ASLR: the container starts with gradus's profile of seccomp, which allows personality with
	// ADDR_NO_RANDOMIZE beside the values Docker's allows, so that a process turns off the
	// randomization of its own addresses, and its children's, as ThreadSanitizer, MemorySanitizer
	// and gdb do.
	ASLR Widening = "aslr"
	// Perf: the container starts with gradus's profile of seccomp, which allows perf_event_open for a
	// process the container sees, the caller or another, and refuses it, by the kernel's own answer, for
	// every process of a CPU or of a cgroup, so that a program counts the hardware events of its own
	// processes — cycles, instructions, misses of the cache — as perf stat and perf record do.
	Perf Widening = "perf"
)

// Widenings are the names of the short list, in the order gradus says them.
var Widenings = []Widening{Namespaces, TUN, ASLR, Perf}

// Widens says whether the kit's container widens its boundary by the name.
func (c Container) Widens(name Widening) bool {
	return slices.Contains(c.Widen, name)
}

// Widened are the names the kit's container widens its boundary by, in the order of Widenings, so
// that what they open is said in that order whatever the kit's; [] for none.
func (c Container) Widened() []Widening {
	widened := []Widening{}
	for _, name := range Widenings {
		if c.Widens(name) {
			widened = append(widened, name)
		}
	}
	return widened
}

// CodeServer is what gradus needs of a kit's code-server: the path of its user's settings.json in
// the container, which gradus writes in the theme of the interface, from the image's own
// SettingsFile.
type CodeServer struct {
	Settings string `yaml:"settings"`
}

// SettingsFile is code-server's settings.json in the context of the image of a kit of code-server,
// which the image copies into the user's data of code-server at each start, and which gradus writes
// there again in the theme of the interface.
const SettingsFile = "settings.json"

// Web says whether the kit has a web interface, which the lesson frames under /ide/.
func (c Container) Web() bool {
	return len(c.Relay) > 0
}

// Interface is the kind of the kit's web interface as the screen takes it: "code-server", "web" for
// another, or "" for none.
func (c Container) Interface() string {
	switch {
	case c.CodeServer != nil:
		return "code-server"
	case c.Web():
		return "web"
	}
	return ""
}

// Build are the facts of a kit's build, for the card of a build (entry 35), each in both languages
// and each optional: what the environment holds, a few sentences, and, one line each, how long the
// build takes, how much it downloads and how much the image takes on the disk.
type Build struct {
	Contents language.Words `yaml:"contents" json:"contents"`
	Time     language.Words `yaml:"time" json:"time"`
	Download language.Words `yaml:"download" json:"download"`
	Disk     language.Words `yaml:"disk" json:"disk"`
}

// mounted are the paths gradus mounts itself in every container: no path of a kit's may be one of
// them or under one.
var mounted = []string{"/workspace", "/tmp"}

// checkContainer checks `container` of kit.yaml: a relay, if any, of no empty word; code-server only
// with a relay, its settings a path under one of the kit's tmpfs, the root being read-only; each path absolute, clean, not the root, not one gradus mounts
// or under it, not another of the kit's or under it, and with neither a comma nor a colon, which
// Docker's flags of a mount read as their own; and what widens the boundary (checkWiden).
func checkContainer(c Container) error {
	for _, word := range c.Relay {
		if word == "" || strings.ContainsRune(word, 0) {
			return fmt.Errorf("the relay %q has an empty word, or a NUL", c.Relay)
		}
	}
	if c.CodeServer != nil {
		if !c.Web() {
			return errors.New("code-server is named with no relay to it")
		}
		if err := checkPath(c.CodeServer.Settings); err != nil {
			return fmt.Errorf("the settings of code-server: %w", err)
		}
		// The root is read-only: gradus writes the settings only on a tmpfs of the kit's.
		if !slices.ContainsFunc(c.Tmpfs, func(tmpfs string) bool { return within(c.CodeServer.Settings, tmpfs) && c.CodeServer.Settings != tmpfs }) {
			return fmt.Errorf("the settings of code-server, %s, are on no tmpfs of the kit's, where gradus could write them", c.CodeServer.Settings)
		}
	}
	var paths []string
	for _, p := range c.Tmpfs {
		if err := checkPath(p); err != nil {
			return fmt.Errorf("the tmpfs %q: %w", p, err)
		}
		paths = append(paths, p)
	}
	if c.Cache != "" {
		if err := checkPath(c.Cache); err != nil {
			return fmt.Errorf("the cache %q: %w", c.Cache, err)
		}
		paths = append(paths, c.Cache)
	}
	for i, p := range paths {
		for _, other := range append(slices.Clone(mounted), paths[:i]...) {
			if within(p, other) || within(other, p) {
				return fmt.Errorf("the path %s meets %s", p, other)
			}
		}
	}
	return checkWiden(c.Widen)
}

// checkWiden checks what widens the boundary: names of the short list alone, each at most once,
// and tun only beside namespaces, since a TUN is made in a network of the learner's own.
func checkWiden(widen []Widening) error {
	for i, name := range widen {
		if !slices.Contains(Widenings, name) {
			return fmt.Errorf("widen names %q, which gradus does not know: it knows %q", name, Widenings)
		}
		if slices.Contains(widen[:i], name) {
			return fmt.Errorf("widen names %q twice", name)
		}
	}
	if slices.Contains(widen, TUN) && !slices.Contains(widen, Namespaces) {
		return fmt.Errorf("widen names %q without %q, in whose networks a TUN is made", TUN, Namespaces)
	}
	return nil
}

// checkPath checks a path of the container: absolute, clean, not the root, with no comma or colon.
func checkPath(p string) error {
	switch {
	case p == "":
		return errors.New("the path is empty")
	case !path.IsAbs(p) || path.Clean(p) != p:
		return errors.New("the path is not absolute and clean")
	case p == "/":
		return errors.New("the path is the root")
	case strings.ContainsAny(p, ",:\x00\r\n"):
		return errors.New("the path holds a comma, a colon or a control character")
	}
	return nil
}

// within says whether the path p is base or under it.
func within(p, base string) bool {
	return p == base || strings.HasPrefix(p, base+"/")
}

// checkBuild checks the facts of a build: each in both languages or in neither, the contents a few
// sentences, the rest one line each.
func checkBuild(b Build) error {
	for _, fact := range []struct {
		name  string
		words language.Words
		line  bool
	}{
		{"contents", b.Contents, false}, {"time", b.Time, true}, {"download", b.Download, true}, {"disk", b.Disk, true},
	} {
		en, ru := strings.TrimSpace(fact.words.En), strings.TrimSpace(fact.words.Ru)
		if (en == "") != (ru == "") {
			return fmt.Errorf("the fact %s of the build is in one language alone", fact.name)
		}
		if fact.line && (strings.ContainsAny(en, "\r\n") || strings.ContainsAny(ru, "\r\n")) {
			return fmt.Errorf("the fact %s of the build is more than one line", fact.name)
		}
	}
	return nil
}
