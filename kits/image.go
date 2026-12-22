package kits

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// Image is the image of a kit's container (DECISIONS.md, entry 41), wholly the kit's: the files of
// the context of its build, which are the folder of its image but the description of its
// environment, its Dockerfile among them; and the mark of each step of the Dockerfile.
type Image struct {
	// Files are the files of the context, each by its path in the folder of the image, with
	// slashes, in the order of their paths.
	Files []File
	// Marks are the names the Dockerfile gives its steps, by `# step: <name>` above each, in their
	// order: one for each instruction BuildKit numbers, "" for an instruction with no name.
	Marks []string
}

// File is a file of a kit's folder, or of the context of its image, by its path there, with slashes.
type File struct {
	Path    string
	Content []byte
}

// IsText says whether the file is text: UTF-8 with no NUL.
func (f File) IsText() bool {
	return isText(f.Content)
}

// Describes says whether the file of a kit's folder is of the description of its environment.
func (f File) Describes() bool {
	return slices.ContainsFunc(forms, func(form environmentForm) bool {
		return f.Path == imageFolder+"/"+form.files[0] || f.Path == imageFolder+"/"+form.files[1]
	})
}

// dockerfile is the file of the image's build, at the top of the folder of the image.
const dockerfile = "Dockerfile"

// readImage reads the image of a kit from the files of the folder of its image: every one but those
// of the description of the environment, at its top. An image with no Dockerfile at its top, or a
// Dockerfile whose marks fail readMarks, fails it.
func readImage(files []File) (Image, error) {
	described := map[string]bool{}
	for _, form := range forms {
		for _, name := range form.files {
			described[name] = true
		}
	}
	var image Image
	for _, file := range files {
		if !described[file.Path] {
			image.Files = append(image.Files, file)
		}
	}
	slices.SortFunc(image.Files, byPath)
	at := slices.IndexFunc(image.Files, func(f File) bool { return f.Path == dockerfile })
	if at < 0 {
		return Image{}, errors.New("there is no " + dockerfile)
	}
	var err error
	if image.Marks, err = readMarks(image.Files[at].Content); err != nil {
		return Image{}, fmt.Errorf("%s: %w", dockerfile, err)
	}
	return image, nil
}

// byPath is the order of files by their paths.
func byPath(a, b File) int {
	return strings.Compare(a.Path, b.Path)
}

// Hash is the sha256 of the files, in hex, each by its path, its length and its contents, in the
// order given, which is that of their paths: a file changed, added or taken away is another hash.
func Hash(files []File) string {
	sum := sha256.New()
	for _, file := range files {
		sum.Write([]byte(file.Path))
		sum.Write([]byte{0})
		sum.Write(binary.BigEndian.AppendUint64(nil, uint64(len(file.Content))))
		sum.Write(file.Content)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// Dockerfile is the content of the image's Dockerfile.
func (i Image) Dockerfile() []byte {
	for _, file := range i.Files {
		if file.Path == dockerfile {
			return file.Content
		}
	}
	return nil
}

// File is the content of the file of the context at the path, and whether there is one.
func (i Image) File(name string) ([]byte, bool) {
	name = path.Clean(name)
	for _, file := range i.Files {
		if file.Path == name {
			return file.Content, true
		}
	}
	return nil, false
}

// numbered are the instructions of a Dockerfile that BuildKit numbers as steps, [k/N]: the others —
// ARG, ENV, USER, ENTRYPOINT and the like — change only the image's configuration. A FROM of scratch, the
// empty image, BuildKit does not number either.
var numbered = map[string]bool{"FROM": true, "RUN": true, "COPY": true, "ADD": true, "WORKDIR": true}

// scratch says whether the words of an instruction are a FROM of scratch, the empty image, its flags
// — --platform=… — before the base.
func scratch(words []string) bool {
	if !strings.EqualFold(words[0], "FROM") {
		return false
	}
	for _, word := range words[1:] {
		if !strings.HasPrefix(word, "--") {
			return strings.EqualFold(word, "scratch")
		}
	}
	return false
}

// stepMark opens the comment that names the step below it.
const stepMark = "# step:"

// readMarks reads the names a Dockerfile gives its steps: for each instruction BuildKit numbers,
// the name of the comment `# step: <name>` above it, since the instruction numbered before, or ""
// where there is none. The mark is the kit's choice (DECISIONS.md, entry 41): an instruction may have
// none. A mark with no name, two marks for one instruction, or a mark with no instruction after it
// fails it.
func readMarks(content []byte) ([]string, error) {
	var (
		marks   []string
		pending string
		named   int // the line of the pending mark, 0 if none
		goesOn  bool
	)
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if goesOn {
			// Docker skips a comment or an empty line inside an instruction continued, which goes on.
			if text != "" && !strings.HasPrefix(text, "#") {
				goesOn = strings.HasSuffix(text, `\`)
			}
			continue
		}
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "#") {
			name, isMark := strings.CutPrefix(text, stepMark)
			if !isMark {
				continue
			}
			if named != 0 {
				return nil, fmt.Errorf("line %d names a step, and line %d named one with no instruction between", line, named)
			}
			if pending = strings.TrimSpace(name); pending == "" {
				return nil, fmt.Errorf("line %d names a step with no name", line)
			}
			named = line
			continue
		}
		goesOn = strings.HasSuffix(text, `\`)
		words := strings.Fields(text)
		if !numbered[strings.ToUpper(words[0])] || scratch(words) {
			continue
		}
		marks = append(marks, pending)
		pending, named = "", 0
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if named != 0 {
		return nil, fmt.Errorf("line %d names a step, and no instruction follows", named)
	}
	return marks, nil
}
