package image

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// abacus is the kit of the tests (internal/kittest), whose image is a file on scratch.
func abacus(t *testing.T) kits.Kit {
	t.Helper()
	kit, ok := kits.Find(kittest.Kits(t), kittest.ID)
	if !ok {
		t.Fatal("there is no kit of the tests")
	}
	return kit
}

// goKit is the kit of the binary whose image the tests of the content of an image check: the
// first whose list runs go test, as the tests of the course's container choose it. The image is the
// kit's own (DECISIONS.md, entry 41), and these tests are of what this repository's kit of Go
// holds, not of gradus's contract.
func goKit(t *testing.T) kits.Kit {
	t.Helper()
	at := slices.IndexFunc(kits.Builtin, func(kit kits.Kit) bool {
		return kit.Commands.Allow([]string{"go", "test", "-race", "."}) == nil
	})
	if at < 0 {
		t.Fatal("no kit of the binary runs go test")
	}
	return kits.Builtin[at]
}

// file is the file of the kit's image at the path.
func file(t *testing.T, kit kits.Kit, path string) []byte {
	t.Helper()
	content, found := kit.Image.File(path)
	if !found {
		t.Fatalf("the image of %s has no %s", kit.ID, path)
	}
	return content
}

// arg is the default of an ARG of the Dockerfile of the kit's image.
func arg(t *testing.T, kit kits.Kit, name string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^ARG ` + name + `=(\S+)$`).FindSubmatch(kit.Image.Dockerfile())
	if m == nil {
		t.Fatalf("the Dockerfile of %s has no ARG %s=…", kit.ID, name)
	}
	return string(m[1])
}

func TestTheContextIsTheKitsImage(t *testing.T) {
	kit := abacus(t)
	tarred, err := contextTar(kit)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := contextTar(kit)
	if !bytes.Equal(tarred, again) {
		t.Error("the context is not the same twice")
	}
	archive := tar.NewReader(bytes.NewReader(tarred))
	var got []string
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(archive)
		want, _ := kit.Image.File(header.Name)
		if !bytes.Equal(content, want) || header.Mode != 0o644 || header.Uid != 0 || !header.ModTime.Equal(time.Unix(0, 0)) {
			t.Errorf("%s in the context: mode %o, uid %d, time %v, its content the file's: %v", header.Name, header.Mode, header.Uid, header.ModTime, bytes.Equal(content, want))
		}
		got = append(got, header.Name)
	}
	// The description of the environment, README.md and README.ru.md, is no part of it.
	if want := []string{"Dockerfile", "abacus.go", "beads.txt"}; !slices.Equal(got, want) {
		t.Errorf("the context holds %q, want %q", got, want)
	}
}

// readAbacus reads the kit of the tests from its folder with the files of set written over it.
func readAbacus(t *testing.T, set map[string]string) kits.Kit {
	t.Helper()
	folder := fstest.MapFS{}
	if err := fs.WalkDir(kittest.Folder(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(kittest.Folder(), path)
		folder[path] = &fstest.MapFile{Data: raw}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for path, data := range set {
		folder["abacus/"+path] = &fstest.MapFile{Data: []byte(data)}
	}
	read, err := kits.Read(folder)
	if err != nil {
		t.Fatal(err)
	}
	return read[0]
}

func TestTheTagIsOfTheUidTheKitAndTheFiles(t *testing.T) {
	kit := abacus(t)
	hash := Hash(kit)
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(hash) {
		t.Fatalf("the hash is %q", hash)
	}
	tag, err := Tag(1000, 1000, kit.ID, hash)
	if err != nil || tag != "gradus-course:1000-1000-abacus-"+hash[:12] {
		t.Fatalf("the tag is %q, %v", tag, err)
	}
	other, _ := Tag(501, 20, kit.ID, hash)
	if other != "gradus-course:501-20-abacus-"+hash[:12] {
		t.Errorf("the tag of another uid is %q", other)
	}
	if Hash(readAbacus(t, nil)) != hash {
		t.Error("the same files give another hash")
	}
	// A word of the description of the environment changes no hash: it is no part of the image.
	if Hash(readAbacus(t, map[string]string{"image/README.md": "Other beads."})) != hash {
		t.Error("the description of the environment changes the hash")
	}
	// Another file, or a file changed, is another hash, and so another image; so are the bytes of
	// one file moved into another: each is hashed with its length.
	for name, set := range map[string]map[string]string{
		"changed": {"image/beads.txt": "11\n"},
		"added":   {"image/more/beads.txt": ""},
		"moved":   {"image/beads.txt": "", "image/Dockerfile": string(kit.Image.Dockerfile()) + "10\n"},
	} {
		if Hash(readAbacus(t, set)) == hash {
			t.Errorf("files %s give the same hash", name)
		}
	}
}

func TestATagNeedsAUidAKitAndAHash(t *testing.T) {
	if _, err := Tag(-1, -1, "abacus", strings.Repeat("a", 64)); err == nil || !strings.Contains(err.Error(), "no uid and gid") {
		t.Errorf("a tag with no uid: %v", err)
	}
	if _, err := Tag(1000, 1000, "abacus", "abc"); err == nil {
		t.Error("a tag of a short hash")
	}
	if _, err := Tag(1000, 1000, "", strings.Repeat("a", 64)); err == nil {
		t.Error("a tag of no kit")
	}
}

func TestTheCacheVolumeIsOfTheUidAndTheKit(t *testing.T) {
	if got := CacheVolume(1000, "abacus"); got != "gradus-cache-1000-abacus" {
		t.Errorf("the volume is %q", got)
	}
}

func TestNoImageIsBuiltForRoot(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for _, c := range []struct {
		uid, gid int
		says     string
	}{
		{0, 0, "gradus runs as root, uid 0"},
		{0, 1000, "gradus runs as root, uid 0"},
		{1000, 0, "gradus runs in the group root, gid 0"},
	} {
		if tag, err := Tag(c.uid, c.gid, "abacus", hash); err == nil || !strings.HasPrefix(err.Error(), c.says) {
			t.Errorf("uid %d, gid %d: %q, %v", c.uid, c.gid, tag, err)
		}
	}
}

// The kits of this repository pin what their images take (DECISIONS.md, entry 41, a rule of the
// repository, not of gradus's contract; `just ci-lint` checks the same): each base by its tag and
// digest, or scratch, the empty image; no syntax line, which pulls a frontend of BuildKit; each
// download by curl checked by its sha256.
func TestTheKitsPinWhatTheirImagesTake(t *testing.T) {
	from := regexp.MustCompile(`(?mi)^FROM\s+(\S+)`)
	pinned := regexp.MustCompile(`^[a-z0-9./-]+:[A-Za-z0-9._-]+@sha256:[0-9a-f]{64}$`)
	for _, kit := range kits.Builtin {
		dockerfile := string(kit.Image.Dockerfile())
		bases := from.FindAllStringSubmatch(dockerfile, -1)
		if len(bases) == 0 {
			t.Errorf("the Dockerfile of %s has no FROM", kit.ID)
		}
		for _, base := range bases {
			if !pinned.MatchString(base[1]) && !strings.EqualFold(base[1], "scratch") {
				t.Errorf("the Dockerfile of %s takes %s, not by its tag and digest", kit.ID, base[1])
			}
		}
		if regexp.MustCompile(`(?mi)^#\s*syntax\s*=`).MatchString(dockerfile) {
			t.Errorf("the Dockerfile of %s has a syntax line, which pulls a frontend of BuildKit", kit.ID)
		}
		if got := strings.Count(dockerfile, "curl "); got != strings.Count(dockerfile, "sha256sum --check --strict") {
			t.Errorf("the Dockerfile of %s has %d downloads, and not each checked by its sha256", kit.ID, got)
		}
		if len(kit.Hosts) == 0 {
			t.Errorf("the kit %s names no host of its build", kit.ID)
		}
	}
}

func TestTheGoKitsDockerfilePinsWhatItTakes(t *testing.T) {
	kit := goKit(t)
	dockerfile := string(kit.Image.Dockerfile())
	if !strings.Contains(dockerfile, "\nFROM codercom/code-server:4.149.1@sha256:1f1b0f56afa94fff5296af7e691b8590be72642c0723f9a9c4315c2906628baa\n") {
		t.Error("the base is not code-server 4.149.1 by its tag and digest")
	}
	if strings.Count(dockerfile, "\nFROM ") != 1 {
		t.Error("the Dockerfile is not one stage")
	}
	if regexp.MustCompile(`(?mi)^#\s*syntax\s*=`).MatchString(dockerfile) {
		t.Error("the Dockerfile has a syntax line, which pulls a frontend of BuildKit")
	}
	for _, name := range []string{"GO_SHA256_AMD64", "GO_SHA256_ARM64", "GOLANG_GO_SHA256"} {
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(arg(t, kit, name)) {
			t.Errorf("%s is not a sha256", name)
		}
	}
	if got := strings.Count(dockerfile, "curl "); got != strings.Count(dockerfile, "sha256sum --check --strict") || got == 0 {
		t.Errorf("%d downloads, and not each checked by its sha256", got)
	}
	for _, want := range []string{
		`"gcc=${GCC_VERSION}" "libc6-dev=${LIBC6_DEV_VERSION}"`,
		"--no-install-recommends",
		"https://snapshot.debian.org/archive/debian/${DEBIAN_SNAPSHOT}",
		"https://snapshot.debian.org/archive/debian-security/${DEBIAN_SNAPSHOT}",
		"Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp",
		"Check-Valid-Until: no",
		`go install "golang.org/x/tools/gopls@v${GOPLS_VERSION}"`,
		`go install "github.com/go-delve/delve/cmd/dlv@v${DELVE_VERSION}"`,
		"usermod -o -u",
		"groupmod -o -g",
		"find / -xdev -perm /6000 -exec chmod ug-s {} +",
		"/usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk-linux-*",
		"/usr/lib/code-server/lib/vscode/extensions/copilot",
		"/etc/sudoers.d/nopasswd",
		"/usr/local/bin/fixuid",
		"GOPROXY=off",
		`EXTENSIONS_GALLERY='{"serviceUrl":""}'`,
		`ENTRYPOINT ["/etc/gradus-ide/start.sh"]`,
	} {
		if !strings.Contains(dockerfile, want) {
			t.Errorf("the Dockerfile has no %s", want)
		}
	}
	for _, name := range []string{"DEBIAN_SNAPSHOT", "GCC_VERSION", "LIBC6_DEV_VERSION"} {
		arg(t, kit, name)
	}
	if !regexp.MustCompile(`^\d{8}T\d{6}Z$`).MatchString(arg(t, kit, "DEBIAN_SNAPSHOT")) {
		t.Error("DEBIAN_SNAPSHOT is not a time of snapshot.debian.org")
	}
}

func TestTheGoKitsCodeServerStartsAsTheDecisionSays(t *testing.T) {
	kit := goKit(t)
	script := file(t, kit, "start.sh")
	for _, want := range []string{
		"--config /etc/gradus-ide/config.yaml", "--auth none", "--disable-telemetry", "--disable-update-check",
		"--disable-workspace-trust", "--disable-proxy", "--socket /run/ide/ide.sock", "--socket-mode 600",
		"--reconnection-grace-time 300", `--user-data-dir "$HOME/data"`, "--extensions-dir /usr/lib/gradus-ide/extensions",
		`cp /etc/gradus-ide/settings.json "$HOME/data/User/settings.json"`, "/workspace\n",
	} {
		if !strings.Contains(string(script), want) {
			t.Errorf("start.sh has no %s", want)
		}
	}
	if config := file(t, kit, "config.yaml"); string(config) != "auth: none\n" {
		t.Errorf("the configuration is %q", config)
	}
}

func TestTheGoKitsSettingsTurnOffWhatReachesOut(t *testing.T) {
	content := file(t, goKit(t), SettingsFile)
	var settings map[string]any
	if err := json.Unmarshal(content, &settings); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"chat.disableAIFeatures":                         true,
		"telemetry.telemetryLevel":                       "off",
		"update.mode":                                    "none",
		"extensions.autoCheckUpdates":                    false,
		"extensions.autoUpdate":                          false,
		"extensions.ignoreRecommendations":               true,
		"workbench.enableExperiments":                    false,
		"security.workspace.trust.enabled":               false,
		"task.allowAutomaticTasks":                       "off",
		"go.toolsManagement.checkForUpdates":             "off",
		"go.toolsManagement.autoUpdate":                  false,
		"go.survey.prompt":                               false,
		"go.showWelcome":                                 false,
		"workbench.settings.enableNaturalLanguageSearch": false,
	}
	for key, value := range want {
		if settings[key] != value {
			t.Errorf("%s is %v, want %v", key, settings[key], value)
		}
	}
	// The workbench as the board of the lesson draws it (draft/mockup/Lesson.dc.html): dark, whatever
	// the learner's browser prefers, with no side bar on the right.
	for key, value := range map[string]any{
		"workbench.colorTheme":                         "Default Dark Modern",
		"workbench.secondarySideBar.defaultVisibility": "hidden",
	} {
		if settings[key] != value {
			t.Errorf("%s is %v, want %v", key, settings[key], value)
		}
	}
	if tools, _ := settings["go.alternateTools"].(map[string]any); tools["gopls"] != "/usr/local/bin/gopls" || tools["dlv"] != "/usr/local/bin/dlv" {
		t.Errorf("go.alternateTools is %v, want gopls and dlv of the image", settings["go.alternateTools"])
	}
	for key := range settings {
		if strings.Contains(strings.ToLower(key), "vulncheck") {
			t.Errorf("the settings have %s: a key of gopls's vulncheck is a duplicate to gopls", key)
		}
	}
}

// The profiles of launch and debug the IDE offers in every lesson from its user's settings, with no
// file of the workspace (DECISIONS.md, entry 35, the IDE ready to debug): the tests of the open
// file's package, the same with the race detector, and its program, each built into the container's
// /tmp, so that a session cut short leaves no binary in the lesson's folder.
func TestTheGoKitsSettingsOfferTheProfilesOfDebugging(t *testing.T) {
	content := file(t, goKit(t), SettingsFile)
	var settings struct {
		Launch struct {
			Version        string           `json:"version"`
			Configurations []map[string]any `json:"configurations"`
		} `json:"launch"`
	}
	if err := json.Unmarshal(content, &settings); err != nil {
		t.Fatal(err)
	}
	if settings.Launch.Version != "0.2.0" {
		t.Errorf("launch has the version %q", settings.Launch.Version)
	}
	of := func(mode string) map[string]any {
		return map[string]any{"type": "go", "request": "launch", "mode": mode, "program": "${fileDirname}", "output": "/tmp/__debug_bin"}
	}
	race := of("test")
	race["buildFlags"] = "-race"
	want := []struct {
		name    string
		profile map[string]any
	}{
		{"Debug tests", of("test")},
		{"Debug tests (-race)", race},
		{"Debug program", of("debug")},
	}
	if len(settings.Launch.Configurations) != len(want) {
		t.Fatalf("launch has %d profiles, want %d", len(settings.Launch.Configurations), len(want))
	}
	for i, w := range want {
		got := settings.Launch.Configurations[i]
		w.profile["name"] = w.name
		if len(got) != len(w.profile) {
			t.Errorf("the profile %d is %v, want %v", i, got, w.profile)
			continue
		}
		for key, value := range w.profile {
			if got[key] != value {
				t.Errorf("the profile %q has %s %v, want %v", w.name, key, got[key], value)
			}
		}
	}
}
