package kits

import (
	"encoding/json"
	"slices"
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
example: [go, test, -race, ./...]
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
	good := "limit: 1m\ncommands:\n  - run: [go, vet]\n    flags: [-v, -run=]\n    paths: true\nexample: [go, vet, -v, .]\n"
	list, err := ReadList([]byte(good))
	if err != nil || !slices.Equal(list.Example, []string{"go", "vet", "-v", "."}) {
		t.Fatalf("the list is %+v, %v", list, err)
	}
	// A kit may have no command, and then it has no limit and no example.
	for _, raw := range []string{"commands: []\n", "{}\n"} {
		if none, err := ReadList([]byte(raw)); err != nil || len(none.Commands) != 0 || none.Limit != 0 || none.Example != nil {
			t.Errorf("%q: the list of no command is %+v, %v", raw, none, err)
		}
	}
	const example = "example: [go]\n"
	for name, test := range map[string]struct{ raw, why string }{
		"unknown field":         {good + "shell: true\n", "there is no field shell here"},
		"no limit":              {"commands:\n  - run: [go]\n" + example, "the limit is 0s"},
		"long limit":            {"limit: 1h\ncommands:\n  - run: [go]\n" + example, "the limit is 1h0m0s"},
		"a limit of no command": {"limit: 1m\n", "there is no command, and a limit"},
		"an example of none":    {"example: [go]\n", "there is no command, and an example"},
		"an empty example":      {"example: []\n", "there is no command, and an example"},
		"no example":            {"limit: 1m\ncommands:\n  - run: [go]\n", "there is no example"},
		"an example refused":    {"limit: 1m\ncommands:\n  - run: [go]\nexample: [go, -v]\n", `the example: go takes no flag "-v"`},
		"an example off it":     {"limit: 1m\ncommands:\n  - run: [go, vet]\nexample: [go, test]\n", "the example: [\"go\" \"test\"] is not on the teacher's list"},
		"reads is no boolean":   {"limit: 1m\ncommands:\n  - run: [go]\n    reads: often\n" + example, "true or false is expected here"},
		"empty run":             {"limit: 1m\ncommands:\n  - run: []\n" + example, "names no program"},
		"program by a path":     {"limit: 1m\ncommands:\n  - run: [/bin/sh]\n" + example, "names no program"},
		"not a flag":            {"limit: 1m\ncommands:\n  - run: [go]\n    flags: [race]\n" + example, `"race" of ["go"] is no flag`},
		"a flag and value":      {"limit: 1m\ncommands:\n  - run: [go]\n    flags: [-count=2]\n" + example, "is no flag"},
		"not yaml":              {"limit: [\n", "a value was expected here"},
		"two documents":         {good + "---\nlimit: 2m\n", "more than one document"},
		"rubbish after it":      {good + "---\n[\n", "more than one document"},
	} {
		if _, err := ReadList([]byte(test.raw)); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: got %v, want %q", name, err, test.why)
		}
	}
}

func TestListString(t *testing.T) {
	list := List{Commands: []Command{{Run: []string{"go", "test"}, Flags: []string{"-race"}, Paths: true}, {Run: []string{"go", "vet"}}, {Run: []string{"go", "doc"}, Paths: true, Reads: true}}}
	if got := list.String(); got != "go test with -race and paths; go vet; go doc and paths, which only reads" {
		t.Errorf("got %q", got)
	}
}

func TestTheLimitIsSaidInWholeSecondsRoundedUp(t *testing.T) {
	for d, want := range map[time.Duration]int{
		2 * time.Minute:         120,
		1500 * time.Millisecond: 2,
		500 * time.Millisecond:  1,
		0:                       0,
	} {
		if got := (List{Limit: d}).LimitSeconds(); got != want {
			t.Errorf("%v is %d seconds, want %d", d, got, want)
		}
	}
}

// A command that only reads is said so by the first command of the list the run starts with, the one that
// allows it; a list that says nothing of it has commands that check.
func TestReads(t *testing.T) {
	list, err := ReadList([]byte("limit: 1m\ncommands:\n  - run: [tool, show]\n    flags: [-v]\n    paths: true\n    reads: true\n" +
		"  - run: [tool]\n    paths: true\nexample: [tool, x]\n"))
	if err != nil {
		t.Fatal(err)
	}
	for argv, want := range map[string]bool{"tool show": true, "tool show -v a.txt": true, "tool shown": false, "tool": false, "other": false} {
		if got := list.Reads(strings.Fields(argv)); got != want {
			t.Errorf("%q reads: %v, want %v", argv, got, want)
		}
	}
	if raw, err := json.Marshal(list.Said()); err != nil ||
		string(raw) != `[{"run":["tool","show"],"flags":["-v"],"paths":true,"reads":true},{"run":["tool"],"flags":[],"paths":true}]` {
		t.Errorf("the commands are said %s, %v", raw, err)
	}
}
