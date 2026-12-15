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

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// arg is the default of an ARG of the embedded Dockerfile.
func arg(t *testing.T, name string) string {
	t.Helper()
	content, err := readFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^ARG ` + name + `=(\S+)$`).FindSubmatch(content)
	if m == nil {
		t.Fatalf("the Dockerfile has no ARG %s=…", name)
	}
	return string(m[1])
}

// upstream is a version of a Debian package without its epoch and its revision, as the name of a
// step gives it: 14.2.0 of 4:14.2.0-1, 2.41 of 2.41-12+deb13u6.
func upstream(version string) string {
	if _, rest, epoch := strings.Cut(version, ":"); epoch {
		version = rest
	}
	if i := strings.LastIndex(version, "-"); i >= 0 {
		version = version[:i]
	}
	return version
}

func TestUpstreamDropsTheEpochAndTheRevision(t *testing.T) {
	for version, want := range map[string]string{
		"4:14.2.0-1":      "14.2.0",
		"2.41-12+deb13u6": "2.41",
		"1:2.3-4-5":       "2.3-4",
		"2.41":            "2.41",
	} {
		if got := upstream(version); got != want {
			t.Errorf("upstream(%q) = %q, want %q", version, got, want)
		}
	}
}

func TestTheFilesAreTheBuildsContext(t *testing.T) {
	names, err := Files()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Dockerfile", "config.yaml", "settings.json", "start.sh"}; !slices.Equal(names, want) {
		t.Fatalf("the files are %q, want %q", names, want)
	}
	tarred, err := contextTar()
	if err != nil {
		t.Fatal(err)
	}
	again, _ := contextTar()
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
		want, _ := readFile(header.Name)
		if !bytes.Equal(content, want) || header.Mode != 0o644 || header.Uid != 0 || !header.ModTime.Equal(time.Unix(0, 0)) {
			t.Errorf("%s in the context: mode %o, uid %d, time %v, its content the file's: %v", header.Name, header.Mode, header.Uid, header.ModTime, bytes.Equal(content, want))
		}
		got = append(got, header.Name)
	}
	if !slices.Equal(got, names) {
		t.Errorf("the context holds %q", got)
	}
}

func TestTheTagIsOfTheUidAndOfTheFiles(t *testing.T) {
	hash, err := Hash()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(hash) {
		t.Fatalf("the hash is %q", hash)
	}
	tag, err := Tag(1000, 1000, hash)
	if err != nil || tag != "gradus-course:1000-1000-"+hash[:12] {
		t.Fatalf("the tag is %q, %v", tag, err)
	}
	other, _ := Tag(501, 20, hash)
	if other != "gradus-course:501-20-"+hash[:12] {
		t.Errorf("the tag of another uid is %q", other)
	}

	// Another file, or a file changed, is another hash, and so another image.
	saved := buildFiles
	t.Cleanup(func() { buildFiles = saved })
	hashOf := func(files fstest.MapFS) string {
		t.Helper()
		buildFiles = files
		hash, err := Hash()
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	base := fstest.MapFS{"Dockerfile": {Data: []byte("FROM x\n")}, "start.sh": {Data: []byte("#!/bin/sh\n")}}
	first := hashOf(base)
	if hashOf(base) != first {
		t.Error("the same files give another hash")
	}
	changed := fstest.MapFS{"Dockerfile": {Data: []byte("FROM y\n")}, "start.sh": {Data: []byte("#!/bin/sh\n")}}
	added := fstest.MapFS{"Dockerfile": {Data: []byte("FROM x\n")}, "start.sh": {Data: []byte("#!/bin/sh\n")}, "a": {Data: []byte{}}}
	// The bytes of one file moved into another are another hash too: each is hashed with its length.
	moved := fstest.MapFS{"Dockerfile": {Data: []byte("FROM x\n#")}, "start.sh": {Data: []byte("!/bin/sh\n")}}
	for name, files := range map[string]fstest.MapFS{"changed": changed, "added": added, "moved": moved} {
		if hashOf(files) == first {
			t.Errorf("files %s give the same hash", name)
		}
	}
	buildFiles = fstest.MapFS{"files": {Mode: fs.ModeDir}}
	if _, err := Hash(); err == nil {
		t.Error("a folder among the files gives a hash")
	}
}

func TestATagNeedsAUidAndAHash(t *testing.T) {
	if _, err := Tag(-1, -1, strings.Repeat("a", 64)); err == nil || !strings.Contains(err.Error(), "no uid and gid") {
		t.Errorf("a tag with no uid: %v", err)
	}
	if _, err := Tag(1000, 1000, "abc"); err == nil {
		t.Error("a tag of a short hash")
	}
}

func TestTheCacheVolumeIsOfTheUid(t *testing.T) {
	if got := CacheVolume(1000); got != "gradus-cache-1000" {
		t.Errorf("the volume is %q", got)
	}
}

func TestEachStepOfTheDockerfileHasItsName(t *testing.T) {
	names, err := StepNames()
	if err != nil {
		t.Fatal(err)
	}
	// The names that hold a version hold the Dockerfile's, so that a version raised without its
	// name fails here.
	want := []string{
		"code-server 4.149.1",
		"Без Copilot, sudo и fixuid",
		"gcc " + upstream(arg(t, "GCC_VERSION")) + " и libc6-dev " + upstream(arg(t, "LIBC6_DEV_VERSION")),
		"Go " + arg(t, "GO_VERSION"),
		"gopls " + arg(t, "GOPLS_VERSION"),
		"Delve " + arg(t, "DELVE_VERSION"),
		"Расширение Go " + arg(t, "GOLANG_GO_VERSION"),
		"Настройки code-server",
		"Пользователь ученика",
	}
	if !slices.Equal(names, want) {
		t.Errorf("the steps are %q, want %q", names, want)
	}
	dockerfile, _ := readFile("Dockerfile")
	if !regexp.MustCompile(`(?m)^FROM codercom/code-server:4\.149\.1@`).Match(dockerfile) {
		t.Error("the first step does not name the base's version")
	}
}

func TestEachStepOfTheDockerfileLiesOnItsLayer(t *testing.T) {
	steps, err := LayeredSteps()
	if err != nil {
		t.Fatal(err)
	}
	layers := make([]string, len(steps))
	for i, step := range steps {
		layers[i] = step.Layer
	}
	want := []string{"ide", "system", "toolchain", "toolchain", "tools", "tools", "tools", "ide", "system"}
	if !slices.Equal(layers, want) {
		t.Errorf("the layers are %q, want %q", layers, want)
	}
}

func TestStepsAreReadFromTheComments(t *testing.T) {
	good := "# about\nARG A=1\n# step: base\n# layer: system\nFROM x\n\nUSER root\n# a comment\n# step: two\n# layer:  ide \nRUN a \\\n    && b \\\n    # step: not this\n    # layer: nor this\n\n    copy c\n# step: three\n# layer: tools\ncopy a b\nENV X=1\n"
	steps, err := layeredSteps([]byte(good))
	want := []LayeredStep{{"base", "system"}, {"two", "ide"}, {"three", "tools"}}
	if err != nil || !slices.Equal(steps, want) {
		t.Errorf("the steps are %q, %v", steps, err)
	}
	for _, bad := range []string{
		"FROM x\n",
		"# step: a\n# layer: ide\n# step: b\n# layer: ide\nFROM x\n",
		"# step: a\n# layer: ide\nFROM x\n# step: b\n# layer: ide\n",
		"# step:\n# layer: ide\nFROM x\n",
		"# step: a\n# layer: ide\nFROM x\nWORKDIR /w\n",
		// A name with no layer right under it, of another id, or two; a layer under no name.
		"# step: a\nFROM x\n",
		"# step: a\n\n# layer: ide\nFROM x\n",
		"# step: a\n# layer: kernel\nFROM x\n",
		"# step: a\n# layer:\nFROM x\n",
		"# step: a\n# layer: ide\n# layer: tools\nFROM x\n",
		"# layer: ide\n# step: a\nFROM x\n",
		"# step: a\n# layer: ide\nFROM x\n# layer: tools\nRUN b\n",
		"# step: a\n",
	} {
		if steps, err := layeredSteps([]byte(bad)); err == nil {
			t.Errorf("%q gives %q", bad, steps)
		}
	}
}

func TestTheDockerfilePinsWhatItTakes(t *testing.T) {
	content, err := readFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	dockerfile := string(content)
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
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(arg(t, name)) {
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
		arg(t, name)
	}
	if !regexp.MustCompile(`^\d{8}T\d{6}Z$`).MatchString(arg(t, "DEBIAN_SNAPSHOT")) {
		t.Error("DEBIAN_SNAPSHOT is not a time of snapshot.debian.org")
	}
}

func TestCodeServerStartsAsTheDecisionSays(t *testing.T) {
	script, err := readFile("start.sh")
	if err != nil {
		t.Fatal(err)
	}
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
	if config, _ := readFile("config.yaml"); string(config) != "auth: none\n" {
		t.Errorf("the configuration is %q", config)
	}
}

func TestTheSettingsTurnOffWhatReachesOut(t *testing.T) {
	content, err := readFile("settings.json")
	if err != nil {
		t.Fatal(err)
	}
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
func TestTheSettingsOfferTheProfilesOfDebugging(t *testing.T) {
	content, err := readFile("settings.json")
	if err != nil {
		t.Fatal(err)
	}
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
		if tag, err := Tag(c.uid, c.gid, hash); err == nil || !strings.HasPrefix(err.Error(), c.says) {
			t.Errorf("uid %d, gid %d: %q, %v", c.uid, c.gid, tag, err)
		}
	}
}

func TestOnlyAFileAtTheRootOfTheContextIsRead(t *testing.T) {
	for _, name := range []string{"../image.go", "../../go.mod", "/etc/passwd", "files/Dockerfile", "a/../Dockerfile", ".", ""} {
		if content, err := readFile(name); err == nil {
			t.Errorf("%q was read, %d bytes", name, len(content))
		}
	}
	if _, err := readFile("Dockerfile"); err != nil {
		t.Errorf("the Dockerfile was not read: %v", err)
	}
}

func TestEachStepHasItsNameInEnglish(t *testing.T) {
	names, err := StepNames()
	if err != nil {
		t.Fatal(err)
	}
	cyrillic := regexp.MustCompile(`\p{Cyrillic}`)
	var english []string
	for _, name := range names {
		got := StepIn(name, language.English)
		if cyrillic.MatchString(got) {
			t.Errorf("the step %q has no name in English: a version raised, its name in englishSteps not", name)
		}
		if StepIn(name, language.Russian) != name {
			t.Errorf("the step %q is %q in Russian", name, StepIn(name, language.Russian))
		}
		english = append(english, got)
	}
	// A name in englishSteps of no step is one the Dockerfile renamed.
	for name := range englishSteps {
		if !slices.Contains(names, name) {
			t.Errorf("englishSteps names %q, which no step of the Dockerfile is", name)
		}
	}
	want := []string{
		"code-server 4.149.1",
		"No Copilot, sudo or fixuid",
		"gcc " + upstream(arg(t, "GCC_VERSION")) + " and libc6-dev " + upstream(arg(t, "LIBC6_DEV_VERSION")),
		"Go " + arg(t, "GO_VERSION"),
		"gopls " + arg(t, "GOPLS_VERSION"),
		"Delve " + arg(t, "DELVE_VERSION"),
		"Go extension " + arg(t, "GOLANG_GO_VERSION"),
		"code-server settings",
		"The learner's user",
	}
	if !slices.Equal(english, want) {
		t.Errorf("the steps in English are %q, want %q", english, want)
	}
}
