package kits_test

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/kits"
)

// shelf is a folder of the learner's own kits.
type shelf struct {
	t   *testing.T
	dir string
}

func newShelf(t *testing.T) shelf {
	t.Helper()
	dir := kits.OwnFolder(t.TempDir())
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return shelf{t, dir}
}

// put puts the kit of the tests there as the kit with the id, its folder named so.
func (s shelf) put(id string) {
	s.t.Helper()
	kittest.PutOwn(s.t, s.dir, id)
}

func (s shelf) write(path, content string) {
	s.t.Helper()
	at := filepath.Join(s.dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(at, []byte(content), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

func (s shelf) read(path string) string {
	s.t.Helper()
	content, err := os.ReadFile(filepath.Join(s.dir, filepath.FromSlash(path)))
	if err != nil {
		s.t.Fatal(err)
	}
	return string(content)
}

func (s shelf) edit(path, old, new string) {
	s.t.Helper()
	content := s.read(path)
	if !strings.Contains(content, old) {
		s.t.Fatalf("%s holds no %q", path, old)
	}
	s.write(path, strings.Replace(content, old, new, 1))
}

func (s shelf) remove(path string) {
	s.t.Helper()
	if err := os.RemoveAll(filepath.Join(s.dir, filepath.FromSlash(path))); err != nil {
		s.t.Fatal(err)
	}
}

func (s shelf) link(target, path string) {
	s.t.Helper()
	if err := os.Symlink(target, filepath.Join(s.dir, filepath.FromSlash(path))); err != nil {
		s.t.Fatal(err)
	}
}

// only is the one kit of the folder.
func only(t *testing.T, r *kits.Registry) kits.Own {
	t.Helper()
	own := r.Now().Own
	if len(own) != 1 {
		t.Fatalf("the learner's own kits are %d, want one", len(own))
	}
	return own[0]
}

func ids(own []kits.Own) string {
	var ids []string
	for _, kit := range own {
		id := kit.ID
		if kit.Err != nil {
			id += "!"
		}
		ids = append(ids, id)
	}
	return strings.Join(ids, " ")
}

// A kit of the learner's own is seen as it is put, changed, broken, mended and removed, with no
// restart; a snapshot stays as it was taken; and the kits a course may take are the binary's alone.
func TestTheRegistrySeesTheLearnersKitsAsTheyAre(t *testing.T) {
	s := newShelf(t)
	r := kits.NewRegistry(kits.Builtin, s.dir)
	if now := r.Now(); len(now.Own) != 0 || now.Fault != nil {
		t.Fatalf("an empty folder gives %+v, %v", now.Own, now.Fault)
	}
	s.put("haskell")
	first := r.Now()
	if ids(first.Own) != "own-haskell" {
		t.Fatalf("after a kit is put there the kits are %q: %v", ids(first.Own), first.Own)
	}
	kit := first.Own[0]
	if !kit.Kit.Own() || kit.Kit.ID != "own-haskell" || kit.Kit.Name != "Abacus" || kit.Hash != kits.Hash(kit.Files) || len(kit.Hash) != 64 {
		t.Errorf("the kit is %+v", kit)
	}
	var paths []string
	for _, file := range kit.Files {
		paths = append(paths, file.Path)
	}
	if want := []string{"example/sums.txt", "image/Dockerfile", "image/README.md", "image/README.ru.md", "image/abacus.go", "image/beads.txt",
		"kit.svg", "kit.yaml", "prompt.md", "teacher.yaml"}; !slices.Equal(paths, want) {
		t.Errorf("its files are %v, want %v", paths, want)
	}
	if again := only(t, r); again.Hash != kit.Hash || again.Err != nil {
		t.Errorf("read again it is %s, %v", again.Hash, again.Err)
	}

	// Each file is in the hash, the example's and the description's too.
	prompt := kit.Kit.Prompt
	for _, path := range paths {
		before, was := only(t, r).Hash, s.read("haskell/"+path)
		s.write("haskell/"+path, was+"\n")
		if after := only(t, r); after.Hash == before || after.Err != nil {
			t.Errorf("%s changed, and the kit is %s, %v", path, after.Hash, after.Err)
		}
	}
	if now := only(t, r); now.Kit.Prompt != prompt+"\n" || kit.Kit.Prompt != prompt || first.Own[0].Kit.Prompt != prompt {
		t.Errorf("the prompt is %q now and %q in the snapshot before", now.Kit.Prompt, kit.Kit.Prompt)
	}

	// One that fails stands beside the others, with its reason, and no kit is made of it.
	s.put("alpha")
	s.write("haskell/notes.md", "x")
	now := r.Now()
	if ids(now.Own) != "own-alpha own-haskell!" || now.Own[1].Err.Error() != "the file notes.md is not one a kit holds" ||
		now.Own[1].Kit.ID != "" || now.Own[1].Hash == "" {
		t.Errorf("with a kit that fails the kits are %q: %v", ids(now.Own), now.Own)
	}
	s.remove("haskell/notes.md")
	if now := r.Now(); ids(now.Own) != "own-alpha own-haskell" {
		t.Errorf("mended, the kits are %q", ids(now.Own))
	}
	s.remove("haskell")
	now = r.Now()
	if ids(now.Own) != "own-alpha" {
		t.Errorf("with one removed the kits are %q", ids(now.Own))
	}
	if !slices.Equal(kits.IDs(now.Kits), kits.IDs(kits.Builtin)) {
		t.Errorf("a course may take %v", kits.IDs(now.Kits))
	}
}

// A kit of this repository, its folder copied, is one of the learner's own as it is (DECISIONS.md,
// entry 45): this folder is read as theirs, its Go passed over as any file there.
func TestEveryKitOfTheRepositoryIsReadAsTheLearnersOwn(t *testing.T) {
	now := kits.NewRegistry(kits.Builtin, ".").Now()
	if len(now.Own) != len(kits.Builtin) || now.Fault != nil {
		t.Fatalf("%d kits are read, want %d; %v", len(now.Own), len(kits.Builtin), now.Fault)
	}
	for i, own := range now.Own {
		built := kits.Builtin[i]
		if own.Err != nil {
			t.Errorf("%s: %v", own.ID, own.Err)
			continue
		}
		if built.Own() || own.ID != "own-"+built.ID || own.Kit.ID != own.ID || own.Kit.Prompt != built.Prompt ||
			kits.Hash(own.Kit.Image.Files) != kits.Hash(built.Image.Files) || own.Kit.Example != nil {
			t.Errorf("%s is not the kit %s", own.ID, built.ID)
		}
	}
}

// With no folder of the learner's own kits there are none, and it is not made; the folder may be a
// link; and one that cannot be read is said in the log once, and hides no kit of the binary.
func TestTheFolderOfTheLearnersKits(t *testing.T) {
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	dir := t.TempDir()
	r := kits.NewRegistry(kits.Builtin, kits.OwnFolder(dir))
	for _, none := range []*kits.Registry{r, kits.NewRegistry(kits.Builtin, "")} {
		if now := none.Now(); now.Own != nil || now.Fault != nil || len(now.Kits) != len(kits.Builtin) {
			t.Errorf("with no folder the kits are %+v, %v", now.Own, now.Fault)
		}
	}
	if _, err := os.Lstat(kits.OwnFolder(dir)); !os.IsNotExist(err) {
		t.Errorf("the folder was made: %v", err)
	}

	if err := os.WriteFile(kits.OwnFolder(dir), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if now := r.Now(); now.Fault == nil || len(now.Kits) != len(kits.Builtin) {
			t.Errorf("a file in the folder's place gives %v and %d kits", now.Fault, len(now.Kits))
		}
	}
	if n := strings.Count(said.String(), "the learner's own kits in "+kits.OwnFolder(dir)+" cannot be read"); n != 1 {
		t.Errorf("the log says it %d times:\n%s", n, said.String())
	}

	s := newShelf(t)
	s.put("haskell")
	if err := os.Remove(kits.OwnFolder(dir)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(s.dir, kits.OwnFolder(dir)); err != nil {
		t.Fatal(err)
	}
	if now := r.Now(); ids(now.Own) != "own-haskell" || now.Fault != nil {
		t.Errorf("the folder a link, the kits are %q, %v", ids(now.Own), now.Fault)
	}
}

// What is no kit in the folder is passed over; what a system or an editor leaves in a kit's folder is
// neither read nor hashed.
// A name of a folder may be no UTF-8, which JSON holds as U+FFFD for each such byte: the id tells the
// bytes, so that it stays one kit's, and finds it, however it is sent.
func TestAFolderWhoseNameIsNoTextHasAnIDOfText(t *testing.T) {
	s := newShelf(t)
	for _, name := range []string{"caf\xe8", "caf\xe9"} {
		if err := os.Mkdir(filepath.Join(s.dir, name), 0o755); err != nil {
			t.Skipf("this file system holds no such name: %v", err)
		}
	}
	now := kits.NewRegistry(kits.Builtin, s.dir).Now()
	var ids []string
	for _, own := range now.Own {
		ids = append(ids, own.ID)
		if found, is := now.OwnKit(own.ID); !is || found.Err == nil {
			t.Errorf("the kit %q: found %v, its fault %v, want it found and unreadable", own.ID, is, found.Err)
		}
	}
	if want := []string{`own-caf\xe8`, `own-caf\xe9`}; !slices.Equal(ids, want) {
		t.Errorf("the ids are %q, want %q", ids, want)
	}
}

func TestWhatIsLeftInAFolderIsPassedOver(t *testing.T) {
	s := newShelf(t)
	s.put("haskell")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	before := only(t, r)
	s.write(".previous/haskell/kit.yaml", "x")
	s.write("README.md", "x")
	for _, name := range []string{".DS_Store", "._kit.yaml", "Thumbs.db", "desktop.ini", ".kit.yaml.swp", "kit.yaml~"} {
		s.write("haskell/"+name, name)
		s.write("haskell/image/"+name, name)
		s.write("haskell/example/deep/"+name, name)
	}
	s.link("/nowhere", "haskell/image/link~")
	after := only(t, r)
	if after.Err != nil || after.Hash != before.Hash || len(after.Kit.Image.Files) != len(before.Kit.Image.Files) {
		t.Errorf("the kit is %v, %s, want %s", after.Err, after.Hash, before.Hash)
	}
	// A folder of such a name is a folder.
	s.write("haskell/image/old~/x", "x")
	if after := only(t, r); after.Err != nil || after.Hash == before.Hash {
		t.Errorf("a folder with a file in it is passed over: %v", after.Err)
	}
}

// The folder of a kit is not trusted: a link, a file past a bound and what the contract refuses fail
// the kit, in words that name no path of the disk.
func TestAKitOfTheLearnersOwnIsReadStrictly(t *testing.T) {
	large := func(n int) string { return strings.Repeat("x", n) }
	many := func(s shelf, n int) {
		for i := range n {
			s.write(fmt.Sprintf("haskell/image/many/%03d", i), "")
		}
	}
	folders := func(s shelf, n int) {
		for i := range n {
			if err := os.MkdirAll(filepath.Join(s.dir, "haskell", "image", "f", fmt.Sprint(i)), 0o700); err != nil {
				s.t.Fatal(err)
			}
		}
	}
	const files = 10 // of the kit of the tests
	for name, test := range map[string]struct {
		change func(s shelf)
		why    string // "" for a kit that reads
	}{
		"a link in place of a file": {func(s shelf) { s.remove("haskell/prompt.md"); s.link("teacher.yaml", "haskell/prompt.md") },
			"prompt.md is a link, and gradus follows none"},
		"a link out of the folder": {func(s shelf) { s.link("/etc/passwd", "haskell/image/passwd") },
			"image/passwd is a link, and gradus follows none"},
		"a link in place of a folder": {func(s shelf) { s.remove("haskell/example"); s.link("image", "haskell/example") },
			"example is a link, and gradus follows none"},
		"a kit that is a link": {func(s shelf) {
			if err := os.Rename(filepath.Join(s.dir, "haskell"), filepath.Join(s.dir, ".haskell")); err != nil {
				s.t.Fatal(err)
			}
			s.link(".haskell", "haskell")
		}, "the folder is a link, and gradus follows none"},
		"200 files":     {func(s shelf) { many(s, 200-files) }, ""},
		"201 files":     {func(s shelf) { many(s, 201-files) }, "the kit holds more than 200 files"},
		"200 folders":   {func(s shelf) { folders(s, 197) }, ""},
		"201 folders":   {func(s shelf) { folders(s, 198) }, "the kit holds more than 200 folders"},
		"256 KB":        {func(s shelf) { s.write("haskell/image/large", large(256<<10)) }, ""},
		"more than it":  {func(s shelf) { s.write("haskell/image/large", large(256<<10+1)) }, "image/large is larger than 256 KB"},
		"a long prompt": {func(s shelf) { s.write("haskell/prompt.md", large(64<<10)) }, ""},
		"a longer one":  {func(s shelf) { s.write("haskell/prompt.md", large(64<<10+1)) }, "prompt.md is larger than 64 KB"},
		"more than 1 MB": {func(s shelf) {
			for i := range 4 {
				s.write(fmt.Sprintf("haskell/image/%d", i), large(256<<10))
			}
		}, "the files of the kit are more than 1024 KB in all"},
		"a repository of git": {func(s shelf) {
			for i := range 300 {
				s.write(fmt.Sprintf("haskell/.git/objects/%d", i), "")
			}
		}, "the folder .git is not one a kit holds"},
		"an empty folder": {func(s shelf) { s.remove("haskell/example"); s.write("haskell/example/.DS_Store", "") }, "there is no folder example"},
		"a Dockerfile not text": {func(s shelf) { s.write("haskell/image/Dockerfile", s.read("haskell/image/Dockerfile")+"# \xff\n") },
			"image/Dockerfile is not text in UTF-8"},
		"a prompt not text":        {func(s shelf) { s.write("haskell/prompt.md", s.read("haskell/prompt.md")+"\x00") }, "prompt.md is not text in UTF-8"},
		"a name drawn as nothing":  {func(s shelf) { s.write("haskell/image/a\u3164", "") }, `the name "image/a`},
		"a name not seen":          {func(s shelf) { s.write("haskell/image/a\u202eb", "") }, `the name "image/a\u202eb" is not UTF-8, or holds a character that is not seen`},
		"a name of two lines":      {func(s shelf) { s.write("haskell/image/a\nb", "") }, `the name "image/a\nb" is not UTF-8, or holds a character that is not seen`},
		"a name of two paragraphs": {func(s shelf) { s.write("haskell/image/a\u2029b", "") }, `the name "image/a\u2029b" is not UTF-8, or holds a character that is not seen`},
		"a category by an escape": {func(s shelf) {
			s.edit("haskell/kit.yaml", "ru: Арифметика", `ru: "Ариф\u202eметика"`)
		},
			`"Ариф\u202eметика", which gradus shows before the kit is confirmed, holds a character that is not seen`},
		"a command by an escape": {func(s shelf) { s.edit("haskell/teacher.yaml", "[abacus, count]", `[abacus, "count\u202e"]`) },
			`"count\u202e", which gradus shows before the kit is confirmed, holds a character that is not seen`},
		"a flag by an escape": {func(s shelf) { s.edit("haskell/teacher.yaml", "flags: [-strict]", `flags: [-strict, "-a\u200bb"]`) },
			`"-a\u200bb", which gradus shows`},
		"a name by an escape": {func(s shelf) { s.edit("haskell/kit.yaml", "name: Abacus\n", `name: "Aba\u202ecus"`+"\n") },
			`"Aba\u202ecus", which gradus shows`},
		"a purpose by an escape": {func(s shelf) {
			s.edit("haskell/kit.yaml", "Mental arithmetic on an abacus: a kit of the tests.", `Mental\u2066 a`)
		},
			`"Mental\u2066 a", which gradus shows`},
		"a host's words by an escape": {func(s shelf) { s.edit("haskell/kit.yaml", "Go to build abacus", `"Go\u0007"`) },
			`"Go\a", which gradus shows`},
		"a fact of the build by an escape": {func(s shelf) {
			s.write("haskell/kit.yaml", s.read("haskell/kit.yaml")+`build: {time: {en: "a\u200d", ru: b}}`+"\n")
		}, `"a\u200d", which gradus shows`},
		"another id":                {func(s shelf) { s.edit("haskell/kit.yaml", "id: haskell", "id: ghc") }, `kit.yaml: the id is "ghc", not the name of its folder`},
		"an id with the prefix":     {func(s shelf) { s.edit("haskell/kit.yaml", "id: haskell", "id: own-haskell") }, `kit.yaml: the id is "own-haskell", not the name of its folder`},
		"a fault of the contract":   {func(s shelf) { s.edit("haskell/teacher.yaml", "limit:", "limits:") }, "teacher.yaml: yaml:"},
		"no example":                {func(s shelf) { s.remove("haskell/example") }, "there is no folder example"},
		"no example and no command": {func(s shelf) { s.write("haskell/teacher.yaml", "commands: []\n"); s.remove("haskell/example") }, "there is no folder example"},
		"no command":                {func(s shelf) { s.write("haskell/teacher.yaml", "commands: []\n") }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := newShelf(t)
			s.put("haskell")
			test.change(s)
			kit := only(t, kits.NewRegistry(kits.Builtin, s.dir))
			switch {
			case kit.ID != "own-haskell":
				t.Errorf("the id is %s", kit.ID)
			case test.why == "" && kit.Err != nil:
				t.Errorf("it fails: %v", kit.Err)
			case test.why != "" && (kit.Err == nil || !strings.HasPrefix(kit.Err.Error(), test.why)):
				t.Errorf("got %v, want %q", kit.Err, test.why)
			case kit.Err != nil && strings.Contains(kit.Err.Error(), s.dir):
				t.Errorf("the reason names the learner's disk: %v", kit.Err)
			}
		})
	}
}

// The id of the kit is the name of its folder, 60 characters at most, so that own- before it fits the
// bound of a kit's id; and `tutor` is 2,000 characters at most.
func TestTheBoundsOfWhatAKitSays(t *testing.T) {
	s := newShelf(t)
	r := kits.NewRegistry(kits.Builtin, s.dir)
	const notID = "the name of the folder, the kit's id, is not lowercase Latin letters, digits and hyphens, a letter first, 60 at most"
	for _, test := range []struct {
		id  string
		why string
	}{
		{strings.Repeat("a", 60), ""}, {strings.Repeat("a", 61), notID}, {"My Kit", notID}, {"own-haskell", ""},
	} {
		s.put(test.id)
		kit := only(t, r)
		if got := fmt.Sprint(kit.Err); kit.ID != "own-"+test.id || test.why == "" && kit.Err != nil || test.why != "" && got != test.why {
			t.Errorf("%s is %s, %v; want %q", test.id, kit.ID, kit.Err, test.why)
		}
		s.remove(test.id)
	}
	for n, fails := range map[int]bool{2000: false, 2001: true} {
		s.put("haskell")
		tutor := only(t, r).Kit.Tutor
		yaml := s.read("haskell/kit.yaml")
		at := strings.Index(yaml, "\ntutor:")
		end := at + 1 + strings.Index(yaml[at+1:], "\nexamples:")
		if tutor == "" || at < 0 || end <= at {
			t.Fatal("the kit's description has no tutor where the test looks")
		}
		s.write("haskell/kit.yaml", yaml[:at]+"\ntutor: "+strings.Repeat("я", n)+yaml[end:])
		if kit := only(t, r); (kit.Err != nil) != fails || fails && kit.Err.Error() != "kit.yaml: the field tutor is 2001 characters, more than 2000" {
			t.Errorf("a tutor of %d characters: %v", n, kit.Err)
		}
		s.remove("haskell")
	}
}

// A category whose key a kit of the binary names has that kit's name; one of own kits alone, that of
// the first of them by id; and neither fails a kit, nor changes its hash.
func TestAnOwnKitTakesTheNamesOfCategories(t *testing.T) {
	s := newShelf(t)
	r := kits.NewRegistry(kits.Builtin, s.dir)
	s.put("beta")
	before := only(t, r)
	s.put("alpha")
	s.edit("beta/kit.yaml", "Programming languages", "Tongues")
	s.edit("alpha/kit.yaml", "Арифметика", "Счёт")
	own := r.Now().Own
	if ids(own) != "own-alpha own-beta" {
		t.Fatalf("the kits are %q: %v", ids(own), own)
	}
	for _, kit := range own {
		names := map[string]language.Words{}
		for _, category := range kit.Kit.Categories {
			names[category.ID] = category.Name
		}
		if names["languages"].En != "Programming languages" || names["arithmetic"].Ru != "Счёт" {
			t.Errorf("the categories of %s are %+v", kit.ID, names)
		}
	}
	// Its own name is back once the other kit is gone: the names are the snapshot's, not the kit's.
	s.remove("alpha")
	s.edit("beta/kit.yaml", "Tongues", "Programming languages")
	if after := only(t, r); after.Hash != before.Hash || after.Kit.Categories[1].Name.Ru != "Арифметика" {
		t.Errorf("alone, the kit's categories are %+v", after.Kit.Categories)
	}
}

// The words of a kit the learner has not confirmed are in no other kit: the tutor reads the names of the
// categories of those confirmed.
func TestAKitNotConfirmedNamesNoCategoryOfOneConfirmed(t *testing.T) {
	s := newShelf(t)
	r := kits.NewRegistry(kits.Builtin, s.dir)
	s.put("beta")
	if _, err := r.Confirm("own-beta", only(t, r).Hash); err != nil {
		t.Fatal(err)
	}
	s.put("alpha")
	s.edit("alpha/kit.yaml", "Арифметика", "Счёт")
	name := func(id string) string {
		t.Helper()
		for _, own := range r.Now().Own {
			if own.ID == id {
				return own.Kit.Categories[1].Name.Ru
			}
		}
		t.Fatalf("there is no %s", id)
		return ""
	}
	for _, kit := range r.Now().Kits {
		if kit.ID == "own-beta" && kit.Categories[1].Name.Ru != "Арифметика" {
			t.Errorf("the kit confirmed has the categories %+v", kit.Categories)
		}
	}
	// The one not confirmed takes the name instead: a category has one still.
	if name("own-beta") != "Арифметика" || name("own-alpha") != "Арифметика" {
		t.Errorf("the category is %q of the kit confirmed, %q of the other", name("own-beta"), name("own-alpha"))
	}
	// Once it is confirmed too, the first by id gives the name.
	for _, own := range r.Now().Own {
		if own.ID == "own-alpha" {
			if _, err := r.Confirm(own.ID, own.Hash); err != nil {
				t.Fatal(err)
			}
		}
	}
	if name("own-beta") != "Счёт" || name("own-alpha") != "Счёт" {
		t.Errorf("both confirmed, the category is %q and %q", name("own-beta"), name("own-alpha"))
	}
}

// The registry is asked from many requests at once while the learner's folder changes: each snapshot
// holds whole kits, whose files have the hash it says.
func TestTheRegistryIsAskedWhileTheFolderChanges(t *testing.T) {
	s := newShelf(t)
	s.put("alpha")
	s.put("beta")
	r := kits.NewRegistry(kits.Builtin, s.dir)
	stop := make(chan struct{})
	var asking sync.WaitGroup
	for range 4 {
		asking.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				for _, own := range r.Now().Own {
					if own.Err == nil && (own.Hash != kits.Hash(own.Files) || own.Kit.ID != own.ID || len(own.Kit.Categories) != 2) {
						t.Errorf("the kit is %+v", own)
					}
				}
			}
		})
	}
	for i := range 50 {
		s.write("beta/prompt.md", fmt.Sprintf("The version %d.\n", i))
		s.remove("alpha")
		s.put("alpha")
	}
	close(stop)
	asking.Wait()
	now := r.Now()
	if ids(now.Own) != "own-alpha own-beta" || now.Own[1].Kit.Prompt != "The version 49.\n" {
		t.Errorf("in the end the kits are %q", ids(now.Own))
	}
}
