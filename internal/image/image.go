// Package image is the image of a course's container (DECISIONS.md, entry 35): its files, embedded
// in the binary — the Dockerfile, code-server's settings and configuration, and the script it
// starts by —, its name, and its build on the learner's machine by their own Docker, once, on the
// learner's explicit action, with the state of the build for the screen.
package image

import (
	"archive/tar"
	"bufio"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

//go:embed files
var embedded embed.FS

// buildFiles are the files of the build's context, the embedded folder files/; a variable, so that
// a test can give others.
var buildFiles = func() fs.FS {
	sub, err := fs.Sub(embedded, "files")
	if err != nil {
		panic(err)
	}
	return sub
}()

// Repository is the name of the image, without its tag.
const Repository = "gradus-course"

// Label marks the images gradus built, key=value: `docker image ls --filter label=…` lists them.
const Label = "io.gradus.image=course"

// CacheVolume is the name of the named volume of Docker's that holds gradus's cache of the
// toolchain — Go's caches, its modules, gopls's cache — for the uid: one per uid, since a volume
// written by one uid refused another (entry 35, "The probe of the container"). The container of a
// course mounts it on the image's /cache, which is the uid's.
func CacheVolume(uid int) string {
	return "gradus-cache-" + strconv.Itoa(uid)
}

// hashLength is how many hex digits of the hash of the files the tag holds.
const hashLength = 12

// Files are the embedded files of the build's context, by name, sorted.
func Files() ([]string, error) {
	entries, err := fs.ReadDir(buildFiles, ".")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("the image's files hold %s, which is not a file", entry.Name())
		}
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names, nil
}

// readFile is an embedded file of the build's context, by its name, which is a plain name of a
// file at the context's root, as Files gives it: a path, with a folder or a parent in it, is refused.
func readFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) || path.Base(name) != name || name == "." {
		return nil, fmt.Errorf("%q is not the name of a file of the image's context", name)
	}
	return fs.ReadFile(buildFiles, name)
}

// Hash is the sha256 of the embedded files, each by its name, its length and its contents, in the
// order of their names, in hex: any change of what the image is built from is another hash.
func Hash() (string, error) {
	names, err := Files()
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	for _, name := range names {
		content, err := readFile(name)
		if err != nil {
			return "", err
		}
		sum.Write([]byte(name))
		sum.Write([]byte{0})
		sum.Write(binary.BigEndian.AppendUint64(nil, uint64(len(content))))
		sum.Write(content)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// Tag is the image built from the files of hash for the uid and gid: gradus-course:<uid>-<gid>-
// <the first 12 digits of hash>. A new uid, gid or hash is another image, and so another build.
// Root, uid 0 or gid 0, has none, nor has a system with no uid.
func Tag(uid, gid int, hash string) (string, error) {
	if uid < 0 || gid < 0 {
		return "", fmt.Errorf("this system gives gradus no uid and gid, which the image of a course is built for: Docker on it is not decided yet (uid %d, gid %d)", uid, gid)
	}
	// The container runs as the learner, with nothing of root: an image built for root would give
	// its user, the terminal and the model's commands, root's files and root's group.
	const asUser = ": the container of a course runs as the learner's own user, never as root; start gradus as your own user"
	if uid == 0 {
		return "", errors.New("gradus runs as root, uid 0" + asUser)
	}
	if gid == 0 {
		return "", errors.New("gradus runs in the group root, gid 0" + asUser)
	}
	if len(hash) < hashLength {
		return "", fmt.Errorf("the hash of the image's files is %q, shorter than %d digits", hash, hashLength)
	}
	return fmt.Sprintf("%s:%d-%d-%s", Repository, uid, gid, hash[:hashLength]), nil
}

// contextTar is the build's context as `docker build -` takes it on its stdin: the embedded files,
// at its root, each of mode 0644, owned by root and of one fixed time, so that the same files are
// the same context.
func contextTar() ([]byte, error) {
	names, err := Files()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	archive := tar.NewWriter(&buf)
	for _, name := range names {
		content, err := readFile(name)
		if err != nil {
			return nil, err
		}
		header := &tar.Header{
			Typeflag: tar.TypeReg,
			Name:     name,
			Mode:     0o644,
			Size:     int64(len(content)),
			ModTime:  time.Unix(0, 0).UTC(),
			Format:   tar.FormatPAX,
		}
		if err := archive.WriteHeader(header); err != nil {
			return nil, err
		}
		if _, err := archive.Write(content); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// The instructions of a Dockerfile that BuildKit numbers as steps, [k/N], in a stage: the others —
// ARG, ENV, USER, ENTRYPOINT and the like — change only the image's configuration.
var numbered = map[string]bool{"FROM": true, "RUN": true, "COPY": true, "ADD": true, "WORKDIR": true}

// stepPrefix opens the comment that names the step below it, and layerPrefix the comment right
// under that name, which puts the step on its layer.
const (
	stepPrefix  = "# step:"
	layerPrefix = "# layer:"
)

// Layers are the layers a step may be marked with (DECISIONS.md, entry 36), from the bottom: the
// system, the subject's toolchain, the tools of its language, the IDE. The page of a kit drew its
// diagram from them; since entry 41 it shows the kit's own description, and the marks are only
// checked, kept in the Dockerfile so that its hash, and the learner's image, do not change for them
// until the Dockerfile leaves for its kit's folder.
var Layers = []string{"system", "toolchain", "tools", "ide"}

// LayeredStep is a step of the embedded Dockerfile: its name, the version among it, which the card
// of a build shows, and the layer it is marked with.
type LayeredStep struct {
	Name  string
	Layer string
}

// LayeredSteps are the steps of the embedded Dockerfile, in order: the comment `# step: <name>` above each
// instruction BuildKit numbers, and the comment `# layer: <id>` right under that name, one of
// Layers. An instruction with no name above it, a name with no instruction under it, two names for
// one, a name with no layer right under it, a layer of another id, or a layer under no name, is an
// error.
func LayeredSteps() ([]LayeredStep, error) {
	content, err := readFile("Dockerfile")
	if err != nil {
		return nil, err
	}
	return layeredSteps(content)
}

// StepNames are the names of the steps of the embedded Dockerfile, in order, as LayeredSteps reads
// them.
func StepNames() ([]string, error) {
	steps, err := LayeredSteps()
	if err != nil {
		return nil, err
	}
	names := make([]string, len(steps))
	for i, step := range steps {
		names[i] = step.Name
	}
	return names, nil
}

func layeredSteps(dockerfile []byte) ([]LayeredStep, error) {
	var (
		found   []LayeredStep
		pending *LayeredStep
		named   int // the line of the pending name
		goesOn  bool
	)
	scanner := bufio.NewScanner(bytes.NewReader(dockerfile))
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if goesOn {
			// Docker skips a comment or an empty line inside an instruction continued, which goes on.
			if text != "" && !strings.HasPrefix(text, "#") {
				goesOn = strings.HasSuffix(text, `\`)
			}
			continue
		}
		layer, isLayer := strings.CutPrefix(text, layerPrefix)
		if pending != nil && pending.Layer == "" {
			if !isLayer {
				return nil, fmt.Errorf("line %d names a step, and the line under it gives no %q", named, layerPrefix)
			}
			if pending.Layer = strings.TrimSpace(layer); !slices.Contains(Layers, pending.Layer) {
				return nil, fmt.Errorf("line %d gives the layer %q, not one of %q", line, pending.Layer, Layers)
			}
			continue
		}
		if isLayer {
			return nil, fmt.Errorf("line %d gives a layer right under no step's name", line)
		}
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "#") {
			name, isStep := strings.CutPrefix(text, stepPrefix)
			if !isStep {
				continue
			}
			if pending != nil {
				return nil, fmt.Errorf("line %d names a step, and line %d named one with no instruction between", line, named)
			}
			pending = &LayeredStep{Name: strings.TrimSpace(name)}
			if pending.Name == "" {
				return nil, fmt.Errorf("line %d names a step with no name", line)
			}
			named = line
			continue
		}
		goesOn = strings.HasSuffix(text, `\`)
		instruction, _, _ := strings.Cut(text, " ")
		if !numbered[strings.ToUpper(instruction)] {
			continue
		}
		if pending == nil {
			return nil, fmt.Errorf("line %d, %s, is a step with no %q above it", line, strings.ToUpper(instruction), stepPrefix)
		}
		found = append(found, *pending)
		pending = nil
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if pending != nil {
		if pending.Layer == "" {
			return nil, fmt.Errorf("line %d names a step, and the line under it gives no %q", named, layerPrefix)
		}
		return nil, fmt.Errorf("line %d names a step, and no instruction follows", named)
	}
	return found, nil
}

// englishSteps are the names of the steps of the embedded Dockerfile in English, by the names it
// gives them where those are Russian, the language the screens were drawn in (DECISIONS.md, entry
// 24): kept here, not beside the names, so that the words of the interface do not change the
// files of the image, its hash and so its tag, which a learner would build again for them. A name
// of programs and versions alone, code-server 4.149.1, is the same in either language.
var englishSteps = map[string]string{
	"Без Copilot, sudo и fixuid":  "No Copilot, sudo or fixuid",
	"gcc 14.2.0 и libc6-dev 2.41": "gcc 14.2.0 and libc6-dev 2.41",
	"Расширение Go 0.58.0":        "Go extension 0.58.0",
	"Настройки code-server":       "code-server settings",
	"Пользователь ученика":        "The learner's user",
}

// StepIn is the name of a step of the embedded Dockerfile, as it names it, in the language of the
// interface: in Russian as it is, in English by englishSteps, or as it is where it has no English
// name of its own.
func StepIn(name, lang string) string {
	if lang == language.Russian {
		return name
	}
	if english, found := englishSteps[name]; found {
		return english
	}
	return name
}
