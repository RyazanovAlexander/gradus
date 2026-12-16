package kits

import (
	"strings"
	"testing"
	"time"
)

// commands is a list of a toolchain's commands, as a kit's teacher.yaml holds them.
const commands = `limit: 2m
commands:
  - run: [go, test]
    flags: [-race, -v, -run=, -count=]
    paths: true
  - run: [go, vet]
    paths: true
  - run: [go, run]
    flags: [-race]
    paths: true
  - run: [gofmt, -l]
    paths: true
`

func TestAllow(t *testing.T) {
	list, err := ReadList([]byte(commands))
	if err != nil {
		t.Fatal(err)
	}
	if list.Limit != 2*time.Minute || len(list.Commands) != 4 {
		t.Fatalf("the list: %+v", list)
	}
	for _, argv := range [][]string{
		{"go", "test"},
		{"go", "test", "-race", "-count=10", "-run=TestX", "."},
		{"go", "test", "-race", "./...", "sub"},
		{"go", "vet", "./..."},
		{"go", "run", "-race", "."},
		{"gofmt", "-l", "main.go"},
	} {
		if err := list.Allow(argv); err != nil {
			t.Errorf("%q: %v", argv, err)
		}
	}
	for argv, why := range map[string]string{
		"rm -rf .":                       "not on the teacher's list",
		"go env":                         "not on the teacher's list",
		"go":                             "not on the teacher's list",
		"/usr/local/go/bin/go test":      "not on the teacher's list",
		"go test -exec /bin/sh .":        "takes no flag",
		"go test -toolexec=x .":          "takes no flag",
		"go test -o /tmp/x .":            "takes no flag",
		"go test -C /tmp .":              "takes no flag",
		"go test -modfile=/tmp/go.mod .": "takes no flag",
		"go test -overlay=/tmp/o.json .": "takes no flag",
		"go test -race=false .":          "takes no flag",
		"go test -runx .":                "takes no flag",
		"go test . -args -x":             "flags before its paths",
		"go test ../other":               "inside the folder",
		"go test /etc":                   "inside the folder",
		"go test sub/../../x":            "inside the folder",
		"go vet -race .":                 "takes no flag",
	} {
		err := list.Allow(strings.Fields(argv))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: got %v, want %q", argv, err, why)
		}
	}
	noPaths := List{Limit: time.Second, Commands: []Command{{Run: []string{"go", "version"}}}}
	if err := noPaths.Allow([]string{"go", "version", "x"}); err == nil || !strings.Contains(err.Error(), "takes no path") {
		t.Errorf("a path to a command with none: %v", err)
	}
}

func TestReadList(t *testing.T) {
	good := "limit: 1m\ncommands:\n  - run: [go, vet]\n    flags: [-v, -run=]\n    paths: true\n"
	if _, err := ReadList([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string]string{
		"unknown field":     good + "shell: true\n",
		"no limit":          "commands:\n  - run: [go]\n",
		"long limit":        "limit: 1h\ncommands:\n  - run: [go]\n",
		"no command":        "limit: 1m\n",
		"empty run":         "limit: 1m\ncommands:\n  - run: []\n",
		"program by a path": "limit: 1m\ncommands:\n  - run: [/bin/sh]\n",
		"not a flag":        "limit: 1m\ncommands:\n  - run: [go]\n    flags: [race]\n",
		"a flag and value":  "limit: 1m\ncommands:\n  - run: [go]\n    flags: [-count=2]\n",
		"not yaml":          "limit: [\n",
		"two documents":     good + "---\nlimit: 2m\n",
		"rubbish after it":  good + "---\n[\n",
	} {
		if _, err := ReadList([]byte(raw)); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

func TestListString(t *testing.T) {
	list := List{Commands: []Command{{Run: []string{"go", "test"}, Flags: []string{"-race"}, Paths: true}, {Run: []string{"go", "vet"}}}}
	if got := list.String(); got != "go test with -race and paths; go vet" {
		t.Errorf("got %q", got)
	}
}
