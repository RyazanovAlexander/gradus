// Command abacus is the one program of the image of the kit of the tests (DECISIONS.md, entry 41),
// so that a container of an image with no shell, no timeout and no web interface starts, and runs
// the kit's commands. Alone, it is the image's start: it reads its standard input until it ends,
// which gradus keeps open, and so it lasts. "abacus count" says the beads of each file, a bead an
// "o"; "abacus check" checks the sums of each file, a line "ooo + oo = ooooo", and with -strict a
// line that is no sum fails too. A path is a file or a folder, whose files it takes.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		_, _ = io.Copy(io.Discard, os.Stdin)
		return
	}
	command, args := args[0], args[1:]
	strict := len(args) > 0 && args[0] == "-strict"
	if strict {
		args = args[1:]
	}
	files, err := filesOf(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	switch {
	case command == "count" && !strict:
		os.Exit(count(files))
	case command == "check":
		os.Exit(check(files, strict))
	default:
		fmt.Fprintln(os.Stderr, "usage: abacus [count | check [-strict]] paths")
		os.Exit(2)
	}
}

// filesOf are the files of the paths, a folder's taken whole, in the order of their names.
func filesOf(paths []string) ([]string, error) {
	var files []string
	for _, path := range paths {
		err := filepath.WalkDir(path, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && entry.Type().IsRegular() {
				files = append(files, name)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// count says the beads of each file, and gives the code of the exit.
func count(files []string) int {
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Printf("%s: %d\n", file, strings.Count(string(raw), "o"))
	}
	return 0
}

// check checks the sums of each file, and gives the code of the exit: 1 if a sum is wrong, or, with
// strict, a line is no sum.
func check(files []string, strict bool) int {
	code := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		wrong := false
		for i, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			left, right, isSum := strings.Cut(line, "=")
			a, b, plus := strings.Cut(left, "+")
			switch {
			case !isSum || !plus || !beads(a) || !beads(b) || !beads(right):
				if strict {
					fmt.Printf("%s:%d: no sum: %s\n", file, i+1, line)
					wrong = true
				}
			case len(strings.TrimSpace(a))+len(strings.TrimSpace(b)) != len(strings.TrimSpace(right)):
				fmt.Printf("%s:%d: wrong: %s\n", file, i+1, line)
				wrong = true
			}
		}
		if wrong {
			code = 1
		} else {
			fmt.Printf("%s: ok\n", file)
		}
	}
	return code
}

// beads says whether the word is a row of beads, one at least.
func beads(word string) bool {
	word = strings.TrimSpace(word)
	return word != "" && strings.Trim(word, "o") == ""
}
