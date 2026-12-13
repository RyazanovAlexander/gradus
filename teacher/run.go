package teacher

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Commands is the teacher's list of what the model may run, teacher.yaml (DECISIONS.md, entries 14
// and 35): read once, as the prompt is; a list that cannot be read is a fault of gradus, found by
// its first test.
var Commands = func() List {
	list, err := ReadList(rawCommands)
	if err != nil {
		panic(fmt.Sprintf("teacher.yaml: %v", err))
	}
	return list
}()

//go:embed teacher.yaml
var rawCommands []byte

// List is what the model may run, and for how long at most.
type List struct {
	Limit    time.Duration `yaml:"limit"`
	Commands []Command     `yaml:"commands"`
}

// Command is a command the model may run: the arguments it starts with, its program first, named
// as the toolchain names it; the flags that may follow them, those that take a value ending in
// "="; and whether paths may follow the flags.
type Command struct {
	Run   []string `yaml:"run"`
	Flags []string `yaml:"flags"`
	Paths bool     `yaml:"paths"`
}

// maxLimit is the longest a command may run: a call of the model waits for it.
const maxLimit = 4 * time.Minute

// ReadList reads a list of commands, strictly: a field it does not know fails it, as a command
// with no program, a program named by a path, a flag that is not one, or a second document after
// the list.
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
	if list.Limit <= 0 || list.Limit > maxLimit {
		return List{}, fmt.Errorf("the limit is %v, not more than nothing and at most %v", list.Limit, maxLimit)
	}
	if len(list.Commands) == 0 {
		return List{}, errors.New("there is no command")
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
	return list, nil
}

// Allow says why the list refuses a command, a list of arguments with its program first; nil if
// it allows it. It allows the start of a command of the list, then its flags, then paths, if the
// command takes them: each relative, inside the folder it runs in, no flag.
func (l List) Allow(argv []string) error {
	var command *Command
	for i := range l.Commands {
		if len(argv) >= len(l.Commands[i].Run) && slices.Equal(argv[:len(l.Commands[i].Run)], l.Commands[i].Run) {
			command = &l.Commands[i]
			break
		}
	}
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
	}
	return b.String()
}
