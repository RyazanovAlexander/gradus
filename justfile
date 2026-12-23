# The checks of gradus. The ci- recipes are what CI runs, one step each, in the toolchain stage of
# .devcontainer/Dockerfile, which pins Go, just, golangci-lint, Node and the browser; in the dev
# container they run with the same tools. docs/QUALITY.md says what each one is for.

# The tools only the checks need, at exact versions. Each is a Go program run straight from its
# module, so nothing is installed for it and go.mod gains no require: the Go module proxy serves
# that version, and the Go checksum database vouches for it and for every module it is built from,
# as a sha256 written here would. Dependabot does not see them, so they are raised by hand.
GOVULNCHECK := "golang.org/x/vuln/cmd/govulncheck@v1.9.0"
GO_LICENSES := "github.com/google/go-licenses/v2@v2.0.1"

# The licenses gradus may be built from: the ASF's Category A, as SPDX identifiers. gradus is
# Apache-2.0, and these are the ones that put no condition on it beyond their notice. go-licenses
# checks the Go packages against them, ci-web-licenses the npm packages.
ALLOWED_LICENSES := "0BSD,Apache-2.0,BlueOak-1.0.0,BSD-2-Clause,BSD-3-Clause,CC0-1.0,ISC,MIT,MIT-0,Unlicense"

# Without a module a Go check has nothing to check. The checks run in the module at the root: Go
# code without a go.mod there — a module moved into a folder, a go.work, a go.mod lost in a merge —
# would be checked by none of them, so it fails every one.
no_module := '''
if [ ! -f go.mod ]; then
    if [ -n "$(find . -path ./.git -prune -o -type f \( -name "*.go" -o -name go.mod -o -name go.work \) -print -quit)" ]; then
        echo "Go code without a go.mod at the root: the checks run in the root's module and would check none of it." >&2
        exit 1
    fi
    echo "no Go code yet: nothing to check"
    exit 0
fi
'''

# The binary embeds the build of the interface, web/dist/, which is not in the repository: without
# it no Go package that serves the interface compiles. A check says so rather than failing on it.
no_build := '''
if [ ! -f web/dist/index.html ]; then
    echo "there is no build of the interface in web/dist/, which the binary embeds: run just ci-build first." >&2
    exit 1
fi
'''

# The checks of the interface run the npm packages that ci-build installs, from node_modules/ and
# nowhere else: npx would download a package it does not find.
no_packages := '''
if [ ! -d node_modules ]; then
    echo "the npm packages are not installed: run just ci-build first." >&2
    exit 1
fi
'''

# The tests of the screens run in Chrome Headless Shell, which the toolchain stage copies from
# Playwright's image to PLAYWRIGHT_BROWSERS_PATH; no package downloads it. The revision is the one the
# installed playwright-core asks for: a container built before playwright was raised has another,
# and Playwright's own error would say to download a browser rather than to rebuild.
no_browser := '''
revision="$(node -p "require('./node_modules/playwright-core/browsers.json').browsers.find((b) => b.name === 'chromium-headless-shell').revision")"
if [ -z "${PLAYWRIGHT_BROWSERS_PATH:-}" ] || [ ! -d "$PLAYWRIGHT_BROWSERS_PATH/chromium_headless_shell-$revision" ]; then
    echo "there is no Chrome Headless Shell $revision under PLAYWRIGHT_BROWSERS_PATH, which playwright needs for the tests of the screens: rebuild the dev container, whose image copies it." >&2
    exit 1
fi
'''

# The report of go-licenses on the binary, for NOTICE: each Go library it is built from but gradus's
# own module, with its version, its license and the file of its text, a line each, as
# tools/licenses/go-report.tpl writes it, into $go_report, which is removed on exit. go-licenses is
# built for the machine and run for linux/amd64, whatever the machine: the libraries it names depend
# on the platform, and NOTICE has to be the same on every one. What it says besides reaches the
# terminal only when it fails. The recipe sets $go_licenses first.
go_report := '''
go_report="$(mktemp)"
go_report_log="$(mktemp)"
trap 'rm -f "$go_report" "$go_report_log"' EXIT
if ! go run -exec "env GOOS=linux GOARCH=amd64" "$go_licenses" report ./cmd/gradus --ignore "$(go list -m)" --template tools/licenses/go-report.tpl > "$go_report" 2> "$go_report_log"; then
    cat "$go_report_log" >&2
    exit 1
fi
'''

# A recipe that needs Node fails where there is none, rather than passing with nothing run.
no_node := '''
if ! command -v node > /dev/null; then
    echo "there is no Node here: the checks run in the dev container or in the toolchain stage of its image." >&2
    exit 1
fi
'''

# List the recipes.
default:
    @just --list

# Run every check, as CI runs them: the build first, which the Go checks need, then the checks of
# Go, of the interface and of the mockup's runtime, the comparison of gradus's screens with the
# mockup, and last the image of a course's container, built with Docker. A task ends with this green.
check: ci-build ci-lint ci-test ci-vuln ci-licenses ci-web-licenses ci-web-lint ci-web-test ci-web-vuln mockup-test ci-web-mockup ci-image

# gradus as the working tree has it, built by `go run` on a fresh build of the interface: nothing
# is installed. It listens on 127.0.0.1 and not on the port of `just mockup`, so the two run side
# by side; the editor forwards the port to the browser on the host. Open the address it prints, which
# holds its token (DECISIONS.md, entry 46); the browser keeps it. Ctrl+C stops it.
# Run gradus on 127.0.0.1, port 8158 or -port N.
[positional-arguments]
run *args: build
    go run ./cmd/gradus "$@"

# The check by hand of what an engine reaches (DECISIONS.md, entry 27): start gradus with
# HTTPS_PROXY and HTTP_PROXY set to http://127.0.0.1:8159, and NO_PROXY and ALL_PROXY unset in
# both cases, since a host NO_PROXY names goes past it; each host the engine asks for is a line on
# the terminal. It listens only on this machine and decrypts nothing. Ctrl+C stops it.
# Run the proxy that logs the hosts an engine reaches, on 127.0.0.1:8159 or -addr.
[positional-arguments]
proxy *args:
    go run ./tools/hostlog "$@"

# The check by hand of the profile of seccomp gradus embeds (DECISIONS.md, entry 44), which says too
# how it is raised: github.com/moby/profiles is asked for its latest commit and for the profile at it,
# each a few times, should the network fail. Exits with 0 where the two are the same file, with 1 where
# they differ, naming the rule of each call that is in one alone, and with 2 where it could not ask. It
# is not a check of `just check`: a commit of others would fail it.
# Compare the profile of seccomp gradus embeds with the latest one of Docker's.
docker-profile:
    #!/usr/bin/env bash
    set -euo pipefail
    export LC_ALL=C
    ours=internal/container/seccomp/default.json
    name="github.com/moby/profiles seccomp/default.json"
    if ! command -v jq > /dev/null; then
        echo "docker-profile: there is no jq here: run it in the dev container." >&2
        exit 2
    fi
    folder="$(mktemp -d)"
    trap 'rm -rf "$folder"' EXIT
    ask() {
        curl -fsSL --user-agent curl --connect-timeout 10 --max-time 60 --retry 8 --retry-delay 2 --retry-all-errors "$@" 2> "$folder/said" && return
        cat "$folder/said" >&2
        echo "docker-profile: could not ask GitHub for the latest profile: nothing was compared." >&2
        exit 2
    }
    pinned="$(jq -er --arg name "$name" '.embedded[] | select(.name == $name) | .version' licenses.json)"
    ask -H "Accept: application/vnd.github.sha" -o "$folder/commit" https://api.github.com/repos/moby/profiles/commits/HEAD
    latest="$(cat "$folder/commit")"
    ask -o "$folder/latest.json" "https://raw.githubusercontent.com/moby/profiles/$latest/seccomp/default.json"
    echo "gradus's: moby/profiles at $pinned"
    echo "latest:   moby/profiles at $latest"
    if cmp -s "$ours" "$folder/latest.json"; then
        echo "The profile is the same file: there is nothing to raise."
        exit 0
    fi
    # A line for each call of each rule, with the rest of its rule, and one for each other field.
    lines='(del(.syscalls) | to_entries[] | "\(.key) \(.value | tojson)"),
        (.syscalls[] | . as $rule | .names[] | "\(.) \($rule | del(.names, .comment) | tojson)")'
    jq -r "$lines" "$ours" | sort > "$folder/ours"
    jq -r "$lines" "$folder/latest.json" | sort > "$folder/theirs"
    comm -23 "$folder/ours" "$folder/theirs" | sed 's/^/only in gradus: /'
    comm -13 "$folder/ours" "$folder/theirs" | sed 's/^/only in Docker: /'
    if cmp -s "$folder/ours" "$folder/theirs"; then
        echo "The rules of every call are the same: the files differ in their order, their comments or their form."
    fi
    echo "The profile differs from Docker's latest. DECISIONS.md, entry 44, \"How the profile is raised\", says how to raise it."
    exit 1

# The packages already in node_modules/ are taken as they are: `npm ci` runs only where there are
# none, so a run of gradus neither needs the network nor reinstalls them. ci-build always installs.
# Build the interface into web/dist/, installing the npm packages if there are none.
build:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    if [ ! -d node_modules ]; then
        npm ci --no-audit --no-fund
    fi
    node_modules/.bin/vite build

# Format the code: Go by the formatters of .golangci.yml, the interface by Biome, biome.json, once
# the npm packages are installed.
fmt:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -d node_modules ]; then
        node_modules/.bin/biome check --write .
    else
        echo "the npm packages are not installed, so the interface is not formatted: run just ci-build first." >&2
    fi
    {{ no_module }}
    golangci-lint fmt ./...

# npm ci installs exactly what package-lock.json names, checked against the registry's hashes, and
# runs no package's script (.npmrc). Vite then writes the build into web/dist/, which package web
# embeds into the binary.
# Install the npm packages and build the interface.
ci-build:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    npm ci --no-audit --no-fund
    node_modules/.bin/vite build

# Fails on what the linters of .golangci.yml report and on code its formatters would rewrite, and
# on a go.mod whose modules Dependabot does not raise; and on the image of a kit whose base or
# downloads are not pinned, or a kit that names no hosts of its build.
# Lint the Go code and check its formatting.
ci-lint:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    {{ no_build }}
    # Without its entry Dependabot raises none of the Go modules, and nothing else would notice.
    if ! grep -Eq '^[[:space:]]*-[[:space:]]*package-ecosystem:[[:space:]]*"?gomod"?[[:space:]]*$' .github/dependabot.yml; then
        echo "ci-lint: there is a go.mod, and .github/dependabot.yml has no package-ecosystem gomod: add it, for the directory /." >&2
        exit 1
    fi
    # The image of each kit of this repository pins what it takes (DECISIONS.md, entry 41, a rule of
    # the repository, not of gradus's contract): each base by tag and digest, or scratch, the empty
    # image; no syntax line, which pulls a frontend of BuildKit; each download by curl checked by its
    # sha256. Its versions are the kit's own, raised by hand with their sums. Each kit names the hosts
    # of its build in its kit.yaml, which the card of a build lists and `just proxy` checks by hand.
    kits=0
    for dockerfile in kits/*/image/Dockerfile; do
        [ -e "$dockerfile" ] || continue
        kits=$((kits + 1))
        kit="${dockerfile%/image/Dockerfile}"
        if ! grep -Eqi '^FROM[[:space:]]' "$dockerfile"; then
            echo "ci-lint: ${dockerfile} has no FROM." >&2
            exit 1
        fi
        if grep -Ei '^FROM[[:space:]]' "$dockerfile" | grep -Evq '^FROM[[:space:]]+([a-z0-9./-]+:[A-Za-z0-9._-]+@sha256:[0-9a-f]{64}|scratch)([[:space:]]+AS[[:space:]]+[A-Za-z0-9._-]+)?[[:space:]]*$'; then
            echo "ci-lint: ${dockerfile} takes a base not by tag and digest: FROM <image>:<tag>@sha256:<digest>, or scratch." >&2
            exit 1
        fi
        if grep -Eiq '^#[[:space:]]*syntax[[:space:]]*=' "$dockerfile"; then
            echo "ci-lint: ${dockerfile} has a syntax line, which pulls a frontend of BuildKit at each build: remove it." >&2
            exit 1
        fi
        if [ "$(grep -c 'curl ' "$dockerfile")" -ne "$(grep -c 'sha256sum --check --strict' "$dockerfile")" ]; then
            echo "ci-lint: each download of ${dockerfile}, a curl, must be checked by its sha256: sha256sum --check --strict." >&2
            exit 1
        fi
        if ! grep -q '^hosts:' "${kit}/kit.yaml"; then
            echo "ci-lint: ${kit}/kit.yaml names no hosts of its build: add hosts, what is fetched and from which hosts." >&2
            exit 1
        fi
    done
    if [ "$kits" -eq 0 ]; then
        echo "ci-lint: no kit of kits/ has an image/Dockerfile." >&2
        exit 1
    fi
    golangci-lint config verify
    golangci-lint run ./...

# The coverage goes into coverage/go.out, one Go profile, which CI sends to Codecov. Every test
# counts for every package of the module, -coverpkg=./...: a test that drives the loop through
# several packages covers their lines where they are, and a package no test runs is in the profile
# too, its statements at zero.
# Run the tests, with the race detector, and write their coverage.
ci-test:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    {{ no_build }}
    mkdir -p coverage
    go test -race -count=1 -covermode=atomic -coverpkg=./... -coverprofile=coverage/go.out ./...

# govulncheck reports a known vulnerability only where the code reaches the vulnerable symbol.
# Check the code and its dependencies, Go's standard library too, for known vulnerabilities.
ci-vuln:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    {{ no_build }}
    go run {{ GOVULNCHECK }} ./...

# Fails if a Go package the binary is built from carries a license outside ALLOWED_LICENSES.
# Check the licenses of the Go packages the binary is built from.
ci-licenses:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    {{ no_build }}
    go run {{ GO_LICENSES }} check ./... --allowed_licenses="{{ ALLOWED_LICENSES }}"

# Every package of package-lock.json, the tools of development too: one whose license expression
# ALLOWED_LICENSES does not satisfy fails, unless it is a tool of development, which the lock marks
# dev, and licenses.json names it with that very license and a reason. NOTICE, which lists the
# packages the binary is built from with their license texts, must be what `just notice` writes
# from go-licenses' report on the binary, the lock and node_modules/. The check is
# tools/licenses/main.ts, which Node runs itself.
# Check the licenses of the npm packages, and that NOTICE is up to date.
ci-web-licenses:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    {{ no_build }}
    {{ no_node }}
    {{ no_packages }}
    go_licenses="{{ GO_LICENSES }}"
    {{ go_report }}
    node tools/licenses/main.ts check --allowed="{{ ALLOWED_LICENSES }}" --go="$go_report"

# NOTICE is committed: after a Go module the binary is built from changes, or a package of
# package.json's dependencies or one of theirs, run this and commit what it writes, or
# ci-web-licenses fails.
# Write NOTICE: the Go modules and the npm packages the binary is built from, with their license texts.
notice:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    {{ no_build }}
    {{ no_node }}
    {{ no_packages }}
    go_licenses="{{ GO_LICENSES }}"
    {{ go_report }}
    node tools/licenses/main.ts notice --go="$go_report"

# Biome by biome.json lints the interface, the check of the npm licenses and the comparison with the
# mockup, and fails on a file it would format otherwise, a warning too. tsc checks the types and
# writes nothing: the interface's by tsconfig.json, the licenses' by tools/licenses/tsconfig.json,
# the one that knows Node's; the comparison is JavaScript, which tsc does not check. Fails
# as well where there is a package.json and Dependabot does not raise its packages, and where the
# browser of .devcontainer/Dockerfile is not the one the npm package playwright drives.
# Lint the interface, check its formatting and its types.
ci-web-lint:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    {{ no_packages }}
    # Without its entry Dependabot raises none of the npm packages, and nothing else would notice.
    if ! grep -Eq '^[[:space:]]*-[[:space:]]*package-ecosystem:[[:space:]]*"?npm"?[[:space:]]*$' .github/dependabot.yml; then
        echo "ci-web-lint: there is a package.json, and .github/dependabot.yml has no package-ecosystem npm: add it, for the directory /." >&2
        exit 1
    fi
    # The image the browser is copied from is tagged with the version of playwright, and the folder
    # copied is named by the revision that version asks for, HEADLESS_SHELL_REVISION: both are
    # raised by hand, with the package, and a browser of another version is one playwright may not
    # drive. The revision is read from the playwright-core installed, so it must be the lock's.
    version="$(node -p "require('./package-lock.json').packages['node_modules/playwright'].version")"
    installed="$(node -p "require('./node_modules/playwright-core/package.json').version")"
    if [ "$installed" != "$version" ]; then
        echo "ci-web-lint: node_modules/ holds playwright-core ${installed}, and package-lock.json names playwright ${version}: run just ci-build first." >&2
        exit 1
    fi
    revision="$(node -p "require('./node_modules/playwright-core/browsers.json').browsers.find((b) => b.name === 'chromium-headless-shell').revision")"
    if ! grep -Eq "^FROM mcr\.microsoft\.com/playwright:v${version//./\\.}-noble@sha256:[0-9a-f]{64} AS playwright$" .devcontainer/Dockerfile; then
        echo "ci-web-lint: .devcontainer/Dockerfile does not take the browser from mcr.microsoft.com/playwright:v${version}-noble, by tag and digest, the version of playwright in package-lock.json: raise the image with the package." >&2
        exit 1
    fi
    if ! grep -xq "ARG HEADLESS_SHELL_REVISION=${revision}" .devcontainer/Dockerfile; then
        echo "ci-web-lint: HEADLESS_SHELL_REVISION of .devcontainer/Dockerfile is not ${revision}, the revision of chromium-headless-shell playwright ${version} asks for in playwright-core's browsers.json." >&2
        exit 1
    fi
    node_modules/.bin/biome ci --error-on-warnings .
    node_modules/.bin/tsc --noEmit -p .
    node_modules/.bin/tsc --noEmit -p tools/licenses

# Vitest by vitest.config.ts: the project node in Node, the project chromium in the browser of the
# image. The coverage of both goes into coverage/lcov.info, which CI sends to Codecov beside
# coverage/go.out.
# Run the tests of the interface, in Node and in Chromium, and write their coverage.
ci-web-test:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    {{ no_packages }}
    {{ no_browser }}
    mkdir -p coverage
    node_modules/.bin/vitest run --coverage

# What the binary is built from, the dependencies of package.json; the tools of development, its
# devDependencies, are not built into it.
# Check the npm packages the binary is built from for known vulnerabilities.
ci-web-vuln:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    npm audit --omit=dev

# The interface mockup of draft/mockup/ is drawn by gradus's own runtime, tools/mockup/, written
# for Node with no package.
# Serve the interface mockup to a browser on 127.0.0.1, port 8157 or --port N.
[positional-arguments]
mockup *args:
    node {{ quote(justfile_directory() / "tools/mockup/serve.mjs") }} "$@"

# Node's own test runner: the mockup's runtime takes no package, so its tests need no build; the
# kits it gives the board of the kits are read by Go, go run of tools/mockup/kits.
# Run the tests of the mockup's server and runtime.
mockup-test:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    node --test 'tools/mockup/test/*.test.mjs'

# The screens of gradus, the binary built here from the working tree — the start screen, the list of
# the courses, the course's chat, the course's page, the lesson with its IDE and each state of the
# IDE, the finish, the kits and the page of a kit, and the settings — against draft/mockup/Start.dc.html,
# Courses.dc.html, CourseList.dc.html, Main.dc.html, CourseHome.dc.html, Lesson.dc.html and the
# boards of its states, LessonNoDocker, LessonNoAccess, LessonPodman, LessonNoLimits,
# LessonNoSwapLimit, LessonNoImage, LessonBuilding, LessonBuildFailed, LessonStarting and LessonFallen, and of its kit that waits to be confirmed,
# LessonKitWaits and LessonKitLives, and that failed, LessonKitFailed and LessonKitFallen,
# FinishChat.dc.html, FinishHome.dc.html and FinishList.dc.html, Kits.dc.html, KitsOwn.dc.html,
# Kit.dc.html, KitOwn.dc.html and KitOwnFailed.dc.html, the dialog that deletes a kit with the sheet of
# its states, KitDeletion.dc.html, the card of a kit
# in the chat with the sheet of its states, ChatKit.dc.html, and Settings.dc.html, which tools/mockup/ serves: each drawn at the size of its mockup in the Chrome Headless Shell of the image, with no network, in
# each state of tools/screens/screens.mjs. gradus calls the tutor of tools/screens/tutor.mjs, which
# answers in the mockup's words, runs a docker program of the comparison's own, which answers as a
# Docker in the state a screen draws and gives the board's workbench in place of the live IDE, and
# keeps its courses in a temporary folder. They must be the same to the pixel, but where the owner decided that gradus departs from
# the mockup: those departures are laid over the mockup. A state that differs leaves the two
# snapshots and their difference in .screens/. No snapshot is kept: the mockup is the reference. The
# tests of the comparison itself run with it.
# Compare gradus's screens with the interface mockup, by snapshots in the browser.
ci-web-mockup:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_node }}
    {{ no_build }}
    {{ no_packages }}
    {{ no_browser }}
    bin="$(mktemp -d)"
    trap 'rm -rf "$bin"' EXIT
    go build -o "$bin/gradus" ./cmd/gradus
    GRADUS="$bin/gradus" node --test 'tools/screens/test/*.test.mjs'

# The images of the kits (DECISIONS.md, entries 35 and 41), built from kits/<id>/image/ by gradus's
# own Builder through the Docker of this machine — in the dev container its own, Docker in Docker
# —, in two runs. First the check of gradus's code, on the kit of the tests and the kit the tests of
# its code run in, the first whose list runs go test, chosen by what it runs: the kit of the tests',
# its one program and a file on scratch, with no shell in it; a container of the other run as a
# course's is: gcc and the race detector, no Copilot, no set-uid program, the learner's uid; and the
# container of a course behind gradus's own server, as gradus starts it: the bridge of /ide/ and its
# checks of Host and Origin, the boundary inside, the model's commands run in it through gradus's API
# — the list, go test -race, the learner's files, no network, the limit of time inside —, a crash,
# the grace and the stop; and both kits' images built, a course's container of each started and the
# kit's example passing its command there. Then the kits whose folder differs from that of main
# where this branch left it, a file not yet added among them, by GRADUS_KITS: each image built, its
# container started and its example passed, a kit of ci: false too, which CI does not build and its
# author checks here. A kit main has and the branch has not, taken out or renamed, fails the recipe
# until kits/retired.go holds its id. Neither run names a kit. BuildKit keeps its cache, so a build
# here after the first takes seconds; the first pulls each base and downloads everything, a minute or two for the
# Go kit, more for others, and hours for one of ci: false, for which the second run waits four.
# The tests have the build tag docker, which ci-test leaves out. Without a Docker that answers they
# cannot run, and the recipe fails, saying so, rather than passing with nothing built. One package
# at a time: the test of the image removes the image and builds it again, which the container's
# would be run from.
# Build the images of the kits with Docker, check their containers behind gradus and their examples.
ci-image:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    if ! command -v docker > /dev/null || ! docker version --format '{{{{.Server.Version}}' > /dev/null 2>&1; then
        echo "ci-image: there is no Docker that answers here, and the image of a course's container is built and checked with it: run the checks in the dev container, which runs Docker of its own, or start Docker." >&2
        exit 1
    fi
    if ! base="$(git merge-base origin/main HEAD 2> /dev/null || git merge-base main HEAD 2> /dev/null)"; then
        echo "ci-image: neither origin/main nor main shares a commit with HEAD here, and the kits whose folder changed are found against main: git fetch origin main." >&2
        exit 1
    fi
    changed=()
    while IFS= read -r kit; do
        if [[ -f "kits/${kit}/kit.yaml" ]]; then
            changed+=("$kit")
        elif git cat-file -e "${base}:kits/${kit}/kit.yaml" 2> /dev/null && ! grep -qF "\"${kit}\"" kits/retired.go; then
            echo "ci-image: the kit ${kit} of main is not in kits/ any more: write its id into Retired of kits/retired.go, so that its image and the volume of its cache leave the learner's disk." >&2
            exit 1
        fi
    done < <({ git diff --name-only --no-renames "$base" -- kits/; git ls-files --others --exclude-standard -- kits/; } |
        sed -n 's|^kits/\([a-z][a-z0-9-]*\)/.*|\1|p' | sort -u)
    unset GRADUS_KITS
    go test -tags docker -count=1 -p 1 -timeout 30m ./internal/docker/... ./internal/image/... ./internal/container/...
    if [[ ${#changed[@]} -eq 0 ]]; then
        echo "ci-image: no kit's folder differs from main's: the code is checked, and no other kit."
        exit 0
    fi
    echo "ci-image: the kits whose folder differs from main's: ${changed[*]}"
    GRADUS_KITS="${changed[*]}" go test -tags docker -count=1 -timeout 4h -run '^TestEveryKitRunsItsExample$' ./internal/container/
