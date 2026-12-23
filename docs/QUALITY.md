# gradus — quality

How the quality of the code is held: the checks, where they run, and where
their results are read. The steps that end every task are in
[AGENTS.md](../AGENTS.md), "Finishing a task"; this document is what those
steps rely on. Why it is set up this way is entry 20 of
[DECISIONS.md](DECISIONS.md).

## The idea

The code is written mostly by coding agents, and the owner reviews it. Three
layers keep that review small:

1. **Local checks** — `just check` in the dev container, before anything is
   shown to the owner.
2. **A review by a model** — `/code-review high`, one round, after the checks
   are green.
3. **CI and the services** — the same checks again on every pull request, and
   the analyses that need the whole repository or its history.

What can run locally runs first: CI confirms, it does not find.

## Local checks

The recipes of the [justfile](../justfile). `just check` runs them all, in
the order of the table, and CI runs the same, a step each, but `ci-image`, a
job of its own; `just fmt` formats
the code, `just notice` writes [NOTICE](../NOTICE), and `just run` builds the
interface and starts gradus on 127.0.0.1, at the address it prints: with its token,
which a browser needs once (DECISIONS.md, entry 46).

| Recipe | What it runs | It fails when |
|---|---|---|
| `ci-build` | `npm ci`, which installs exactly what `package-lock.json` names and runs no package's script ([.npmrc](../.npmrc)); then `vite build` of `web/` into `web/dist/`, which package `web` embeds into the binary | a package cannot be installed, or the interface does not build |
| `ci-lint` | golangci-lint by [.golangci.yml](../.golangci.yml), over the tests of the build tag `docker` too: errcheck, govet, ineffassign, staticcheck, unused, errorlint, misspell, nolintlint, unconvert; the formatters gofmt and goimports; and a check of the image of each kit, `kits/<id>/image/Dockerfile`, and of its `kit.yaml` (DECISIONS.md, entry 41) | a linter reports, or a formatter would rewrite a file; the image of a kit takes a base not by tag and digest — nor scratch —, it has a `# syntax=` line, or a download of it is not checked by a sha256; a kit names no `hosts` of its build |
| `ci-test` | `go test -race`, with the coverage of every package written to `coverage/go.out` | a test fails or the race detector reports |
| `ci-vuln` | govulncheck | the code reaches a symbol with a known vulnerability, in a dependency or in Go's standard library |
| `ci-licenses` | go-licenses | a Go package the binary is built from carries a license outside `ALLOWED_LICENSES` of the justfile |
| `ci-web-licenses` | the check of `tools/licenses/` over every package of `package-lock.json`, the tools of development too, and over `NOTICE`, with the report of go-licenses on `cmd/gradus` | a package's license expression is not satisfied by `ALLOWED_LICENSES` — one license of an OR, every license of an AND — and [licenses.json](../licenses.json) does not except the package with that very license, or does and the binary is built from it; a package names no license; a file of the list `embedded` of `licenses.json` is under a license `ALLOWED_LICENSES` does not satisfy, or is gone; `NOTICE` is not what `just notice` would write |
| `ci-web-lint` | Biome by [biome.json](../biome.json) over `web/`, `tools/licenses/`, `tools/screens/` and the configuration at the root; `tsc --noEmit` by [tsconfig.json](../tsconfig.json) and, for `tools/licenses/`, by its own, which alone knows the types of Node | Biome reports, a warning too, or would format a file otherwise; a type does not check; the browser of `.devcontainer/Dockerfile` is not the one `playwright` of the lock drives: another tag of Playwright's image, or another revision of Chrome Headless Shell than playwright-core's `browsers.json` names, or `node_modules/` holds another `playwright` than the lock |
| `ci-web-test` | Vitest by [vitest.config.ts](../vitest.config.ts): the project `node` in Node, the project `chromium`, the files `*.browser.test.tsx`, in Chrome Headless Shell, headless; the coverage of `web/src/` and `tools/licenses/` from both written to `coverage/lcov.info` | a test fails; the image has no Chrome Headless Shell of the revision `playwright` asks for — a dev container built before it — and the recipe says to rebuild it |
| `ci-web-vuln` | `npm audit --omit=dev`: the npm packages the binary is built from, the `dependencies` of `package.json` | such a package has a known vulnerability |
| `mockup-test` | the tests of `tools/mockup/`, by Node's own test runner | a test fails |
| `ci-web-mockup` | builds the binary from the working tree and compares its start screen, «Мои курсы» with no course and with courses, its course's chat, its course's page, its lesson with the IDE and in each state of the IDE, its finish, «Наборы» and the page of a kit, and «Настройки», with the mockup's, `draft/mockup/Start.dc.html`, `Courses.dc.html`, `CourseList.dc.html`, `Main.dc.html`, `CourseHome.dc.html`, `Lesson.dc.html`, the seven boards of its states and the two of its kit that waits to be confirmed, the finish with `FinishChat.dc.html`, `FinishHome.dc.html` and `FinishList.dc.html`, the kits with `Kits.dc.html`, `KitsOwn.dc.html`, `Kit.dc.html`, `KitOwn.dc.html` and `KitOwnFailed.dc.html`, the dialog that deletes a kit with `KitDeletion.dc.html`, the card of a kit in the chat of a course and of a lesson with the sheet of its states, `ChatKit.dc.html`, the places where the learner waits for the tutor with `Waiting.dc.html`, and the settings with `Settings.dc.html`, by snapshots in Chrome Headless Shell: `tools/screens/`, by Node's own test runner, with the tests of the comparison itself; and, in the same browser, that a hostile page answered in the place of a course's IDE, in the lesson's own frame, reads nothing of gradus and changes nothing in it, with the policies of the pages and without them (DECISIONS.md, entry 45) | a state of the screen differs from the mockup's by a pixel, but where the owner decided otherwise; a departure from the mockup no longer departs; the page of the IDE reached something of gradus's; the build of the interface, the packages or the browser are missing, as for `ci-web-test` |
| `ci-image` | the Go tests of the build tag `docker`, in `internal/docker`, `internal/image` and `internal/container`, one package at a time, which `ci-test` leaves out, in two runs (DECISIONS.md, entry 41, "Decided in the task of the kits in CI"): first gradus's code, `GRADUS_KITS` unset, on the kit of the tests and the reference, the kit its tests run in; then the example of each kit whose folder differs from that of `main` where the branch left it, a file not yet added among them, a kit of `ci: false` too, by `GRADUS_KITS`, the build waited for up to four hours. In them the images of the kits (entries 35 and 41) built from `kits/<id>/image/` by gradus's own builder through the machine's Docker — the dev container's own, Docker in Docker —, the image's tag taken off first so that the build runs, from BuildKit's cache after the first: the kit of the tests', its one program built in a stage of its own and a file on scratch, labelled by its kit, its program run and no shell in it, and a build of it that ended well removing the tag of an earlier version of the kit and keeping a tag of another name on that image and an image a container was made of, and removing the image and the volume of a kit retired and none of a kit gradus does not know; and the kit the tests of a course run in, the first whose list runs `go test`, BuildKit's steps counted as its marks count them; again for another uid and gid; and a container of it, run as a course's is — no network, the learner's uid, no capability, a read-only root —, checked: `id`, `gcc`, Go, gopls and Delve, `go test -race` catching a race, no Copilot Chat, no `sudo` without a password, no `fixuid`, no set-uid or set-gid file, the cache volume the uid's; the container of a course as gradus starts it, behind gradus's own server: the containers of the uid whose gradus has ended removed at its start, and those of a gradus that runs or of another uid kept, the start by its request and the state from starting to running, code-server's workbench through `/ide/` on the origin of the course's IDE (entry 45), with its own headers and the bridge's two policies beside them, and no `/ide/` on gradus's own origin, a WebSocket of the IDE's origin 101, a foreign `Host` 421, an upgrade with a foreign, `null` or no `Origin` 403, an HTML of `workspace/` with `sandbox` and `nosniff`, inside the learner's uid and gid, Docker's init the first process and no zombie left behind a shell, `CapEff` and `CapBnd` 0 of it and of code-server, `NoNewPrivs`, a read-only root, only `lo`, none of the learner's home, of `~/.claude`, `~/.codex` or Docker's socket, no variable of an engine or a key though gradus has them, the files written inside the learner's, `dlv test` stopping at a breakpoint, with and without `-race`, and nothing of it left in the lesson's folder, `dlv dap` listening on the loopback, a container killed — crashed, with its code and its log — started again, stopped after its grace once its last page goes, and stopped with gradus; and the model's commands sent to gradus's API as `gradus mcp` sends them: one off the teacher's list refused, the first starting the container, `go test -race` passing and catching a race, the files a command writes the learner's, 0644 and 0755, no network reached, a command past its limit killed inside with what it started, and the container stopped after its grace once no page is open and no command runs; and the kit of the tests, the reference and each kit that changed (entry 41), each image built, a course's container of it started by gradus's manager and the kit's example, copied as a lesson's folder, passing its command there, checked as a command of the model, the kit of the tests' with no `timeout` and no shell; and the kit of the tests as one of the learner's own (entry 45), confirmed by gradus's API, built and its example run by gradus itself: passed, a wrong sum failed with the code of the command, a limit too short, no command, and a container that ends at once, with no container, volume or folder left after each; and that kit deleted by gradus's API while a course's container of it runs, its container, image and volume gone and those of the kit of the same id of another folder of courses in place; and the kit of the tests of the container that widens its boundary, `internal/container/testdata/tunnel` (entry 44): its image built, a container of it started with gradus's profile of seccomp, with the rules of `namespaces`, `aslr` and `perf`, and `/dev/net/tun`, one of the same image with no widening, in which `unshare -Urn` and `setarch -R` are refused, and `perf_event_open` by `EPERM`, and there is no `/dev/net/tun`, one of `aslr` alone, in which `unshare -Urn` and `perf_event_open` are refused, and one of `perf` alone, in which `unshare -Urn` and `setarch -R` are refused; in the first and the third, `setarch -R` turning the randomization off, personality 00040000, and `setarch -X`, `-L`, `-Z` and `-RX` refused; in the first and the last, by a program of Perl, a process opening the software clock of its own task and of pid 1 and counting its own cycles — unless the machine's `perf_event_paranoid` refuses every event, or the machine has no counters of its hardware, which the test writes in its log as the measure of entry 44 —, and a counter of every process of a CPU and one of a cgroup refused by `EACCES`, gradus's rules, not by the kernel's `EINVAL` and `EBADF`; in the first, its example making a network of the learner's own with veth and TUN — unless the machine's AppArmor keeps user namespaces from a container, which the test writes in its log as the measure of entry 44, skipping the rest | a build fails, an example fails or a check of the container does; there is no Docker that answers, which the recipe says rather than passing with nothing built; neither `origin/main` nor `main` shares a commit with HEAD; a kit `main` has is not in `kits/`, and its id not in `kits/retired.go` |

A `//nolint` names its linter and gives its reason, or `nolintlint` fails.

The Go checks run in the module at the root, "The Go module" below: Go code
without a `go.mod` there fails every recipe, and the Go analysis of
CodeQL, rather than passing unchecked. They need the build of the interface,
which the binary embeds and the repository does not hold: without
`web/dist/` they fail and say to run `ci-build` first. The checks of the
interface take their tools from `node_modules/`, which `ci-build` installs,
and fail without it; `ci-lint` fails too where there is a `go.mod` and
Dependabot has no `gomod`, `ci-web-lint` where there is a `package.json` and
it has no `npm`.

**The comparison with the mockup.** `tools/screens/` draws each screen of
the binary and of the mockup side by side in the same browser, at the size
the mockup draws it at, its `$preview`, in each state it names. The start
screen, against `Start.dc.html` at 1440 × 900: the start, the tooltip of
each item of the rail, the panel open, an example chosen. «Мои курсы» with
no course, against `Courses.dc.html` at 1440 × 900. The course's chat,
against `Main.dc.html` at 1440 × 1340: the mockup's conversation, and a
message typed in the field. The course's page, against `CourseHome.dc.html`
at 1440 × 1060: the page of the same course once its goal is confirmed, its
route built and its lesson opened. «Мои курсы» with courses, against
`CourseList.dc.html` at 1440 × 900: a course still in its chat and the course
with the route and the lesson, the list and the panel open. The lesson,
against `Lesson.dc.html` at 1440 × 944: the same course's lesson, a question
asked in its chat, with the chat shown and hidden, and the board's drawing of
code-server's workbench in its iframe. The lesson with the IDE in each of its
states, against the board that draws it at 1440 × 944 — Docker missing, out
of reach, Podman in its place, with no limits, the image not built, building, failed, the container starting and
fallen —: the same lesson, its gradus started again before each snapshot,
its Docker in that state; and the IDE running on a Docker with no limit of swap,
against `LessonNoSwapLimit.dc.html`. The lesson on a kit of the learner's own that waits
to be confirmed, a copy of the kit «Go» confirmed and then changed in its folder,
against `LessonKitWaits.dc.html` with no container and `LessonKitLives.dc.html`
with that of the version confirmed still running, both at 1440 × 944; and on such a kit that
failed, at the same size: against `LessonKitFailed.dc.html` a new version of it whose build
failed, the image of the earlier one kept, and against `LessonKitFallen.dc.html` its container
ending as it starts, for the example and for the lesson. The finish, against
`FinishChat.dc.html` at 1440 × 1400, `FinishHome.dc.html` at 1440 × 1440 and
`FinishList.dc.html` at 1440 × 900: the same course taken on to its finish —
the chat with the proposal, with «Ещё не готов» pressed and with the finish
confirmed; the page and «Мои курсы» at the finish. «Наборы», against
`Kits.dc.html` at 1440 × 900: the kits, a category of the filter pressed, the
tooltip of «Наборы» and the panel open; and with kits of the learner's own,
against `KitsOwn.dc.html` at 1440 × 1360: the three of
`tools/screens/ownkit.mjs`, one confirmed whose example did not pass, one that waits and one that cannot be
read, among the others, and alone, by their button of the filter. The page of the kit «Go», against `Kit.dc.html` at 1440 × 1240:
the image built, the page and the panel open; and not built, its gradus
started again with its Docker in that state, the board's chip drawn in the
words the mockup's README gives it. The page of a kit of the learner's own,
against `KitOwn.dc.html` at 1440 × 1840: the kit of `tools/screens/ownkit.mjs`,
confirmed and then changed in its folder, the card, and a file of it opened; and, against
`KitOwnFailed.dc.html` at 1440 × 1320, that kit confirmed again, its build failing. The menu of a kit is
open in one state more of «Наборы» and of that page, and the dialog that deletes it is drawn alone against
`KitDeletion.dc.html`, what gradus answers it given by the comparison: with no course on the kit, of one never
confirmed, with three courses, with many, what goes with it not known, under way, not deleted, and deleted with
Docker silent or refusing.
The card of a kit the tutor wrote, alone, cut out of its chat, against
`ChatKit.dc.html`, at 772 px in the chat of a course — waiting, its files opened,
out of date, replaced by a later one, and the skeleton in its place while the tutor writes the kit, at 388 px too; confirmed, its image building, with the
output shown and not, and with no Docker, and built, with its example passed,
running, failed, given to the tutor, with no container, not run and not to be run, its gradus started again
with its Docker in that state; and a new version whose build failed, the return of the earlier
one asked for, the failure given to the tutor and the earlier version put back; and its kit deleted —, and at 388 px in the chat of the lesson: a new version of
a kit confirmed before, and that one confirmed there, its build failing, with the return asked for and the failure given,
its example passed and failed, and the kit deleted.
The places where the learner waits for the tutor, each alone, cut out of its screen, against `Waiting.dc.html`:
the chat before the first words, a picture, a lesson, a check in the tasks and on the card of the lesson, and a course
deleted, each in a course of its own whose tutor holds its call there.
«Настройки», against `Settings.dc.html`
at 1440 × 900: the page, the tooltip of «Настройки» and the panel open, its
gradus given Claude Code on the page first. Each screen is drawn by a gradus of its own, in
Russian, the language of the mockup, by the `settings.json` of its folder of courses, and dark,
the theme of the mockup, which that file leaves unchosen, started
with `-provider openai` against `tools/screens/tutor.mjs`, an
OpenAI-compatible API on 127.0.0.1 with no package that answers in the
mockup's words, builds the mockup's route, opens the mockup's lesson and
proposes the finish, counting the learner's turns of each course itself,
with a `docker` program of the comparison's own first on its `PATH`,
which runs nothing and answers as a Docker in the state a screen draws,
giving the board's workbench through gradus's bridge in place of the live
IDE, and with `-courses` in a temporary folder of its own; a course is made from
the start screen, the learner's message typed, the goal confirmed and
«Продолжить урок» pressed, as a learner does. Before a
snapshot the whole page is painted anew, and the browser draws a part that
changed whole, not by its pieces, so that both are drawn as a page
drawn at once, for a learner who asked for less motion, so that nothing moves. No snapshot is
kept: the mockup, served by `tools/mockup/`, is the reference. The page asks
the network for nothing, so the mockup takes the system's font, as gradus
does. The two must be the same to the pixel; where the owner decided that
gradus departs from the mockup, the departure is laid over the mockup, and
`tools/screens/screens.mjs` holds the list. A state that differs leaves the
mockup's snapshot, gradus's and their difference in `.screens/`, which git
ignores and CI keeps as the artifact `screens`. Codecov sees no coverage of
it, as of the mockup's runtime. Why it is so is entry 26 of
[DECISIONS.md](DECISIONS.md).

**The mockup's runtime.** `tools/mockup/` is a server and a runtime, in
JavaScript with no package, that draw the interface mockup of `draft/mockup/`
in a browser (`just mockup`), and a program in Go, `tools/mockup/kits`, which
gives the board of the kits the kits of `kits/` as gradus reads them (entry 41)
and whose tests are Go's; `mockup-test` needs neither the packages nor the
build, but Go, which runs that program. CodeQL reads it with the interface; Codecov sees no coverage of it, as
Node's test runner writes none here. Why it is gradus's own is entry 23 of
[DECISIONS.md](DECISIONS.md).

**The licenses of the npm packages.** go-licenses sees only Go, so
`tools/licenses/` checks the npm packages (entry 24): TypeScript that Node
runs itself, with no package, and its tests in Vitest, whose coverage goes to
Codecov. It parses the license expressions of SPDX on its own. An exception
of `licenses.json` names a package, or a prefix of names ended by `*`, the
license it is let in under and the reason. It holds only for a tool of
development, a package npm marks `dev` in the lock: a package the binary is
built from fails under an exception too. Once the package's license is
another, the exception no longer holds. `NOTICE` lists what the binary is
built from, each with the texts of its license files: first the Go libraries
that go-licenses reports on `cmd/gradus`, gradus's own module left out, by
the template `tools/licenses/go-report.tpl` and for linux/amd64 whatever the
machine, since the libraries it names depend on the platform; then the files
of others the binary embeds, neither Go modules nor npm packages, which the
list `embedded` of `licenses.json` names with their path and the text of
their license — Docker's profile of seccomp (DECISIONS.md, entry 44) —, each
checked against the allowed licenses and failing once its file is gone; then the npm
packages — the `dependencies` of `package.json` and theirs, the packages npm
does not mark `dev` in the lock — with their files from `node_modules/`. A
package that ships no license file takes its text from `tools/licenses/texts/`,
by the list `texts` of `licenses.json`, and so does one the lock marks
`optional`, installed or not: npm leaves out the package of another platform,
and NOTICE must be the same on amd64 and arm64. With no text kept for it the
check fails and says what to keep; where it is installed, the text kept must
hold the files it ships. NOTICE is committed: after a Go module or such a package changes, `just notice`
writes it anew. `licenses.json` names Chrome Headless
Shell too, the browser below: it is no package of the lock, so the check
matches the entry with none, and the entry is there so that every exception
stands in one list.

**The browser.** The screens are tested in Chrome Headless Shell (entry 24),
which the toolchain stage of `.devcontainer/Dockerfile` copies from
Microsoft's Playwright image, by tag and digest, to `PLAYWRIGHT_BROWSERS_PATH`;
no package downloads it. The libraries it links against come by apt from the
Ubuntu archive as it stood on the day `UBUNTU_SNAPSHOT` names,
snapshot.ubuntu.com, so every build installs the same versions. A test of a
screen is a file `*.browser.test.tsx`: Vitest runs it in that browser, and
Testing Library for React renders it there. A dev container built before the
browser came has none, and `ci-web-test` says to rebuild it.

## CI

Three workflows in `.github/workflows/`.

| Workflow | Check | What it does | When |
|---|---|---|---|
| `ci.yml` | Secrets | gitleaks over the whole history of the commit; `.gitleaksignore` names, by fingerprint and with the reason, the findings of old commits that are no secret | pull request, push to `main` |
| `ci.yml` | Checks | builds the toolchain stage of `.devcontainer/Dockerfile`, which pulls Playwright's image for the browser, and runs in it every recipe of `just check`, a step each: `ci-build` first, and the checks that need its build or its packages only once it passed | pull request, push to `main` |
| `ci.yml` | Coverage | sends to Codecov `coverage/go.out` and `coverage/lcov.info`, each if its tests passed | after Checks, when tests passed and wrote a report |
| `ci.yml` | Dev container | builds the whole image of `.devcontainer/Dockerfile`, both stages | pull request, push to `main`; the build runs once for each content of the Dockerfile |
| `ci.yml` | Kits changed | the folders `kits/<id>/` with a `kit.yaml` that the change touched, but those of `ci: false`, against the base of a pull request, the commit before a push, or, run by hand, where the branch left `main`; the list of their ids is the matrix of Kit image | pull request, push to `main` |
| `ci.yml` | Course image | on a runner of Linux, `ubuntu-24.04`, with its own Docker and Go of the Dockerfile's version from its archive checked against its sum, by the action `.github/actions/go`, as `codeql.yml` takes it, the first run of `ci-image`, `GRADUS_KITS` unset: the images of the kit of the tests and of the reference built from nothing, a container of the reference checked, the container of a course behind gradus's server with its bridge and the model's commands, the examples of both kits passing in their containers, and the kit of the tests that widens its boundary, whose log says whether the runner's AppArmor lets a container make a user namespace (entry 44) | pull request, push to `main`; the build runs once for each content of `internal/image/`, `internal/kittest/`, `internal/docker/`, `internal/container/`, `internal/server/`, `internal/tutor/run.go`, `internal/workspace/`, the registry `kits/*.go`, `teacher/`, `go.mod`, `go.sum`, the action and `ci.yml` itself — not of a kit's folder |
| `ci.yml` | Kit image (`<id>`) | for each kit Kits changed found, on a runner of its own: the tests with Docker of `internal/image` and `internal/container` with `GRADUS_KITS` its id — its image and the kit of the tests' built, a course's container of each started and their examples passed, and for the reference its tests as well; a kit of `ci: false` left out by Kits changed, with a notice, and its test skipped should it come, `CI` being `true` on the runner, its author checking it by `just check` | pull request, push to `main`, when Kits changed found a kit; once for each content of the kit's folder and of the files Course image runs for |
| `codeql.yml` | analyze (actions), analyze (go), analyze (javascript-typescript) | CodeQL with the `security-extended` queries over the workflows, the Go code and the JavaScript and TypeScript, `draft/` left out; for Go an empty page stands in for the build of the interface | pull request, push to `main` |
| `scorecard.yml` | Scorecard | OpenSSF Scorecard, published | push to `main`, weekly |

CI runs the checks in the image the dev container is built from, so a check
that is green in the container is green in CI unless the code differs, or
the container does: the dev container is privileged since entry 35, for
its own Docker — no seccomp profile of Docker's, every capability —, while
CI runs the toolchain stage unprivileged, under Docker's default seccomp
profile. A check that needs a privilege, or that a filter of seccomp
refuses, may pass in the dev container and fail in CI. The model's commands
run in the container of a course (entry 35), whose tests need Docker: the
jobs Course image and Kit image run them, not Checks. Every job of
`ci.yml` also runs by hand on a branch with no pull request yet: `gh
workflow run ci.yml --ref <branch>`. The job Checks keeps Go's module and build caches, golangci-lint's
and npm's between runs; the toolchain stage itself is built on every run.
The jobs Course image and Kit image keep no cache of Docker's: the base of
a kit is pulled again each time it builds, about 20 seconds for the Go
kit's; their time does not grow with the number of kits, since Course image
builds two and Kit image one on each runner; and the tests of the image do
not run in the toolchain stage, which has no Docker, but on the runner, whose
Docker is GitHub's, not the dev container's.

## The services

| Service | What it holds | Where its result is read |
|---|---|---|
| Codecov | the status `codecov/patch`: at least 90 % of a pull request's changed lines are covered ([.github/codecov.yml](../.github/codecov.yml)); the coverage of the whole only informs | the pull request; the Coverage badge |
| SonarCloud | automatic analysis of merged code: bugs, code smells, security hotspots, duplication; [.sonarcloud.properties](../.sonarcloud.properties) leaves out `draft/`, the files of a design canvas, and, of the search for duplication alone, the descriptions of the kits' environments, `kits/*/image/README*.html`, each a whole document with its own style | [New Code](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus); its badges |
| CodeQL | alerts of code scanning | the Security tab; `gh api 'repos/RyazanovAlexander/gradus/code-scanning/alerts?state=open'` |
| OpenSSF Scorecard | the security practices of the repository itself: pinned dependencies, token permissions, branch protection | the same alerts; its badge |
| Dependabot | pull requests that raise the actions, the base image, the Go modules and the npm packages ([.github/dependabot.yml](../.github/dependabot.yml)) | pull requests |

SonarCloud, CodeQL and Scorecard judge code that is already merged or already
pushed, so their findings arrive after a task. Step 8 of "Finishing a task"
closes them before the next task starts.

Scorecard also judges what no change of code closes: the age of the
repository, how many people review a change, a badge it has not applied for.
Such an alert is the owner's to dismiss on GitHub, with its reason; an agent
names it in its report and neither works around it nor dismisses it.

A finding of SonarCloud's that is false on one line is silenced there, by
`// NOSONAR` with the reason beside it: the script of a screen in
`tools/mockup/runtime.js`, and in `web/src/KitCard.tsx` the box of a kit's
file, which takes the focus so that the keyboard scrolls it (typescript:S6845).

In a `Dockerfile`, and where a rule judges a whole command, the owner marks such
a finding "False positive" on SonarCloud, with its reason in the comment. These
come back with new code — a line that changes is a new finding —, and each is
false only while its reason holds:

- docker:S6472, a secret in an `ARG` or an `ENV`, goes by the name of the
  variable, which has `KEY` in it: the sha256 of a public key a build
  downloads, as `POSTGRES_KEY_SHA256` of the SQL kit, or the name of a setting
  of git, as `GIT_CONFIG_KEY_0` of the Lean kit. Neither is a secret.
- docker:S5332, a clear-text protocol: the image of the kit of the tests in
  `internal/container/testdata/tunnel/` takes Debian's packages over HTTP, since
  its base has no certificates; apt checks them by the signatures of the
  keyring of the base. No kit of `kits/` does so: their builds use HTTPS.
- docker:S6471, an image that runs as root: the image of the kit of the tests in
  `internal/kittest/testdata/abacus/` names no user on purpose, since gradus
  requires nothing of an image and gives the container the learner's uid itself
  (DECISIONS.md, entry 41).
- javascript:S4036, a program found by `PATH`: a tool of `tools/` that a
  developer runs calls the developer's own `go` with arguments of its own, and
  nothing of a request.

## Versions

Each version has one home, and is raised there.

| What | Where it is pinned | Who raises it |
|---|---|---|
| Base image | `FROM` of `.devcontainer/Dockerfile`, by tag and digest | Dependabot |
| Go, just, golangci-lint, Node.js, gh | an `ARG` of `.devcontainer/Dockerfile`, with a sha256 for each architecture's archive; all but gh in the toolchain stage | by hand |
| Chrome Headless Shell | the `FROM` of the stage `playwright` of `.devcontainer/Dockerfile`, Playwright's image by tag and digest, and `HEADLESS_SHELL_REVISION`, the revision of the folder it copies; the tag is the version of `playwright` in `package-lock.json`, the revision the one its playwright-core's `browsers.json` names, and `ci-web-lint` fails where either differs | by hand, with `playwright`; Dependabot ignores both |
| The browser's libraries | `UBUNTU_SNAPSHOT` of `.devcontainer/Dockerfile`: the day of the Ubuntu archive apt installs them from, after the base image was built; the list is playwright-core's for Ubuntu 24.04 | by hand; a raised base image may need a later day, and its build fails until it has one |
| Docker, buildx | `DOCKER_VERSION` and `BUILDX_VERSION`, an `ARG` of the devcontainer stage of `.devcontainer/Dockerfile`, with a sha256 for each architecture's archive, `DOCKER_SHA256_*` and `BUILDX_SHA256_*`: the `.sha256` Docker publishes beside its static archive, the `checksums.txt` of buildx's release; Dependabot does not follow an `ARG` | by hand |
| gopls, Claude Code | an `ARG` of `.devcontainer/Dockerfile`; `go install` and `npm install` fetch them at that version, checked by the Go checksum database and the npm registry's hash | by hand |
| The image of a kit: its versions | in `kits/<id>/image/Dockerfile`, the kit's own (DECISIONS.md, entry 41), not held to the dev container's: each base by tag and digest in its `FROM`, each download by its version and a sha256, Debian's packages by exact versions from a snapshot of the archive; `ci-lint` checks the pins. The Go kit's: Go and its sums per architecture, gopls and Delve by `go install` at their versions, the Go extension, Open VSX's `.vsix`, Debian's `gcc` and `libc6-dev` from the snapshot of `DEBIAN_SNAPSHOT`, the first that holds the base's `libc6`, whose version `libc6-dev` must have — the build fails, saying so, where it has not. The step's mark, `# step:`, the English name of a mark in Russian in `steps` of `kit.yaml`, and the kit's description of its environment name the versions too, which the tests of `kits` hold together, and to what the step pins: an `ARG` it uses, the tag of its `FROM`, a package's own version. A new value is a new hash of the image's files, and so a new build on the learner's machine. Dependabot does not see these Dockerfiles: gradus builds them, not a workflow | by hand; a raised base may need a later snapshot and another `libc6-dev` |
| Docker's profile of seccomp | `internal/container/seccomp/default.json`, the file of `github.com/moby/profiles` at the commit `licenses.json` names, held to its size and sha256 by a test | by hand, as entry 44 of DECISIONS.md says; `just docker-profile` compares it with the latest, by the network, and is no part of `just check`: run it when Docker is raised |
| VS Code extensions | `.devcontainer/devcontainer.json`; the Claude Code extension and `CLAUDE_CODE_VERSION` move together | by hand |
| govulncheck, go-licenses | the justfile; `go run` fetches them at that version, checked by the Go checksum database | by hand |
| gitleaks, the Codecov CLI | `.github/workflows/ci.yml`, with a sha256 | by hand |
| Actions | the workflows, by SHA with the version beside it | Dependabot |
| Go modules | `go.mod` | Dependabot |
| npm packages | `package.json` and `package-lock.json`, exact versions (`save-exact` of [.npmrc](../.npmrc)); `npm ci` checks each against the hash of the lock | Dependabot; Vitest with Vite, and React with its types, one pull request each group; `@types/node` within its major version, which follows Node.js and is raised by hand with it; `playwright` by hand, with the image of the browser |

CodeQL builds the Go code with the Go of the Dockerfile, and the job Course
image tests with it: `codeql.yml` and `ci.yml` read `GO_VERSION` and
`GO_SHA256_AMD64` from it, so raising Go there raises it everywhere but in
the image of a kit, whose Go is the kit's own.

**Decided by entry 41, and built:** the image of a course's container is
its kit's, whole, from `kits/<id>/image/`. Each kit
pins its own versions there, by hand, under the rule "Exact versions only"
of [AGENTS.md](../AGENTS.md) — each `FROM` by tag and digest, each download
by version and sha256, or by an exact version from a registry whose own
hash vouches for it, as `go install module@version` — and the hosts of its
build in its `kit.yaml`, and `ci-lint` checks that rule for each kit; it no
longer holds the image's Go and gopls to the dev container's, whose Go
builds gradus, and the tests of `internal/image` no longer read the versions
in the names of the steps.
The Lean kit's Mathlib is neither a download of one archive nor a
package of a registry, but a repository of git and a cache of the files its
CI built: its build pins Mathlib by its commit, which it checks, its
dependencies by the commits of Mathlib's manifest, which Lake checks out,
and the cache by one sha256 of the list of its files' sha256 (entry 41,
"Decided in the task of the Lean kit").
A kit installs its Python packages from wheels it downloaded by version and
sha256, by `pip install --require-hashes … --only-binary :all: … -r wheels.txt`,
the list of those files with the same sums, written as each is checked. The
two judge the step apart: SonarCloud asks for `--only-binary :all:`, and
Scorecard takes `:all:`, and any flag of the form `--name=value`, for a package
with no pin, unless `--require-hashes` stands before it.
The Go kit takes gopls and Delve by `go install module@version`. SonarCloud's
rule docker:S8545 marks each such step, "Dependency versions are not
predictable", and asks for a lock file. The finding is false here: the version
is exact, the modules the program is built from are those its own `go.mod`
names at that version, and the Go checksum database vouches for each of them;
a `go.mod` and a `go.sum` of the kit's own beside the `Dockerfile` would
repeat them and add a second home of the version. The step stays as it is, and
the owner marks the finding "False positive" on SonarCloud with this reason.
gradus itself requires nothing of a kit's image: the rule is the
repository's.

## The Go module

- `go.mod` is at the root of the repository: the checks and CodeQL run in the
  root's module, and Go code outside it fails them ("Local checks").
- Its `go` line is the Go of the Dockerfile, `GO_VERSION`, and is raised by
  hand with it; the badge of the Go version in the README reads it.
- It ignores `node_modules/`, its `ignore` directive: an npm package may ship
  Go code — `flatted`, which Vitest's interface brings, does — and `./...`
  would take it into every Go check and into the coverage.
- Dependabot raises its modules: `.github/dependabot.yml` has the ecosystem
  `gomod` for the directory `/`, with the schedule and the cooldown of the
  others, and `ci-lint` fails where there is a `go.mod` and that entry is
  missing.

## Outside the repository

What the files above assume about GitHub and the services. It is set by the
owner, not by a file here.

- **Codecov** has the repository enabled. The upload uses OIDC and needs no
  token.
- **SonarCloud** has the project `RyazanovAlexander_gradus` with automatic
  analysis.
- **Code scanning** stays on advanced setup: with the default setup on, GitHub
  disables `codeql.yml`.
- **Private vulnerability reporting** is on: [SECURITY.md](../SECURITY.md)
  sends a report there.
- **A ruleset of `main`** requires a pull request and the checks `Secrets`,
  `Checks`, `Dev container`, `analyze (actions)`, `analyze (go)`,
  `analyze (javascript-typescript)` and, once it has
  come on a pull request, `codecov/patch`.
