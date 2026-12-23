package kits

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// List is what the model may run, and for how long at most, and the command of the kit's example:
// a kit's teacher.yaml (DECISIONS.md, entries 14, 35 and 41). A kit may have no command, and then
// it has no limit and no example.
type List struct {
	Limit    time.Duration `yaml:"limit"`
	Commands []Command     `yaml:"commands"`
	// Example is a command the list allows, a list of arguments with its program first, which
	// passes, exiting 0, when it runs in the folder of the kit's example/ in a container of the kit.
	Example []string `yaml:"example"`
}

// Command is a command the model may run: the arguments it starts with, its program first, named
// as the toolchain names it; the flags that may follow them, those that take a value ending in
// "="; whether paths may follow the flags; and whether it only reads, checking nothing of a solution,
// so that a verdict does not rest on a run of it (DECISIONS.md, entry 32). A command whose list does not
// say so checks, as every command did before there was the word: its JSON leaves it out then, as the
// card of a kit in an earlier journal does.
type Command struct {
	Run   []string `yaml:"run" json:"run"`
	Flags []string `yaml:"flags" json:"flags"`
	Paths bool     `yaml:"paths" json:"paths"`
	Reads bool     `yaml:"reads" json:"reads,omitempty"`
}

// Said are the commands as the interface is given them, in JSON: each with its flags, [] for none.
func (l List) Said() []Command {
	said := make([]Command, len(l.Commands))
	for i, command := range l.Commands {
		if command.Flags == nil {
			command.Flags = []string{}
		}
		said[i] = command
	}
	return said
}

// LimitSeconds is the limit in whole seconds, a fraction of one rounded up: a limit of half a second is
// not said to be none.
func (l List) LimitSeconds() int {
	return int(math.Ceil(l.Limit.Seconds()))
}

// maxLimit is the longest a command may run: a call of the model waits for it.
const maxLimit = 4 * time.Minute

// ReadList reads a list of commands, strictly: a field it does not know fails it, as a command
// with no program, a program named by a path, a flag that is not one, an example the list does not
// allow, or a second document after the list. A list of commands has a limit and an example; a list
// of none has neither.
func ReadList(raw []byte) (List, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	var list List
	if err := decoder.Decode(&list); err != nil {
		return List{}, err
	}
	// One list, one document: a second after it would be dropped unread.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return List{}, errors.New("the file holds more than one document")
	}
	if len(list.Commands) == 0 {
		switch {
		case list.Limit != 0:
			return List{}, errors.New("there is no command, and a limit, which bounds none")
		case list.Example != nil:
			return List{}, errors.New("there is no command, and an example, which would run none")
		}
		return list, nil
	}
	if list.Limit <= 0 || list.Limit > maxLimit {
		return List{}, fmt.Errorf("the limit is %v, not more than nothing and at most %v", list.Limit, maxLimit)
	}
	for _, command := range list.Commands {
		if len(command.Run) == 0 || command.Run[0] == "" || strings.ContainsAny(command.Run[0], `/\`) {
			return List{}, fmt.Errorf("the command %q names no program of the toolchain by its name", command.Run)
		}
		for _, flag := range command.Flags {
			if len(flag) < 2 || flag[0] != '-' || strings.Contains(strings.TrimSuffix(flag, "="), "=") {
				return List{}, fmt.Errorf("%q of %q is no flag", flag, command.Run)
			}
		}
	}
	if len(list.Example) == 0 {
		return List{}, errors.New("there is no example, the command that passes in the kit's example/")
	}
	if err := list.Allow(list.Example); err != nil {
		return List{}, fmt.Errorf("the example: %w", err)
	}
	return list, nil
}

// Allow says why the list refuses a command, a list of arguments with its program first; nil if
// it allows it. It allows the start of a command of the list, then its flags, then paths, if the
// command takes them: each relative, inside the folder it runs in, no flag.
func (l List) Allow(argv []string) error {
	command := l.find(argv)
	if command == nil {
		return fmt.Errorf("%q is not on the teacher's list: %s", argv, l)
	}
	rest := argv[len(command.Run):]
	name := strings.Join(command.Run, " ")
	for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
		if !command.allows(rest[0]) {
			return fmt.Errorf("%s takes no flag %q: it takes %q", name, rest[0], command.Flags)
		}
		rest = rest[1:]
	}
	if len(rest) > 0 && !command.Paths {
		return fmt.Errorf("%s takes no path, and was given %q", name, rest)
	}
	for _, path := range rest {
		switch {
		case strings.HasPrefix(path, "-"):
			return fmt.Errorf("%s takes its flags before its paths, not %q after them", name, path)
		case !filepath.IsLocal(path):
			return fmt.Errorf("%s takes paths inside the folder it runs in, not %q", name, path)
		}
	}
	return nil
}

// find is the command of the list that argv, a list of arguments with its program first, starts with,
// the first of them; nil if none is.
func (l List) find(argv []string) *Command {
	for i := range l.Commands {
		if run := l.Commands[i].Run; len(argv) >= len(run) && slices.Equal(argv[:len(run)], run) {
			return &l.Commands[i]
		}
	}
	return nil
}

// Reads says whether argv, a command the list allows, only reads, as the list says of it.
func (l List) Reads(argv []string) bool {
	command := l.find(argv)
	return command != nil && command.Reads
}

// allows says whether the command takes the flag as given: as it is on the list, or, for one that
// takes a value, as -flag=value.
func (c Command) allows(flag string) bool {
	for _, allowed := range c.Flags {
		if strings.HasSuffix(allowed, "=") {
			if strings.HasPrefix(flag, allowed) {
				return true
			}
		} else if flag == allowed {
			return true
		}
	}
	return false
}

// String is the list as the model is told of it, the commands one after another.
func (l List) String() string {
	var b strings.Builder
	for i, command := range l.Commands {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(strings.Join(command.Run, " "))
		if len(command.Flags) > 0 {
			b.WriteString(" with " + strings.Join(command.Flags, " "))
		}
		if command.Paths {
			b.WriteString(" and paths")
		}
		if command.Reads {
			b.WriteString(", which only reads")
		}
	}
	return b.String()
}
