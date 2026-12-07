# Decision log

Each entry: what was decided, why, and what was rejected. Rejected options are
listed on purpose, so that they are not reintroduced without a new reason.

Status values: **Accepted** (decided by the owner), **Proposed** (suggested
during design, not yet confirmed), **Deferred** (to be decided later).

The entries date from the design session of 2026-12-06, but where an entry
names another day.

**In question since the interface mockup.** Later the same day the owner
agreed an interface mockup and decided with it things that put entries 2, 5,
6, 7, 8, 9, 10, 12, 14, 16 and 19 in question. What was decided, and each
difference by entry, is in
[draft/mockup/README.md](../draft/mockup/README.md), "What the owner decided"
and "Where the documents differ". An entry on that list reads as it stood
before the mockup, and a task that rests on it stops and asks. Where a later
entry has taken part of the mockup in, that part is settled: entry 25 holds
the frame of the interface, which replaces part of entry 10; the rest of
entry 10 is still in question.

---

## 1. Courses are generated dynamically — Accepted

**Decision.** Nothing is written in advance. Theory, tasks and checks are
generated per learner, on the fly.

**Why.** It is impossible to pre-write and review a course for every subject
and every version of every tool, and tokens should not be spent on courses
nobody takes. Dynamic generation is the point of the product.

**Rejected.** A static, curated lesson plan. A hand-curated base graph that the
model may not change. A repository of pre-validated tasks.

## 2. The LLM owns the route — Accepted

**Decision.** A base graph exists, but the LLM restructures it as it learns the
learner's actual competence: shorter when things are easy, extra nodes when
they are hard.

**Why.** The route must fit a specific learner and their current skills.

**Rejected.** Deterministic node selection in code with the LLM limited to
scoring attempts.

## 3. No rigid frames for the LLM — Accepted

**Decision.** Code does not impose pedagogical rules. The model works out how
to build the course from its context and the learner's data.

**Why.** Models keep improving; hard-coded pedagogy would cap what a better
model can do.

**Consequence.** Code is responsible for state, safety and execution. The model
is responsible for pedagogy.

## 4. LLM mistakes are tolerated — Accepted

**Decision.** The LLM will make mistakes and that is acceptable. They will
become rarer as models improve.

**Why.** For most subjects there is no alternative verifier anyway.

## 5. The LLM decides how to verify — Accepted

**Decision.** The LLM chooses the verification method, guided by the teacher
prompt or by the learner's request.

**Why.** A hard-coded pipeline (generate tests, run reference solution, run a
broken variant) fits only code. Letting the model choose is universal.

**Rejected.** A fixed verification pipeline in code.

## 6. Give the model an execution tool and tell it to prefer execution — Proposed

**Decision.** The model gets a `run` tool. The teacher prompt says: if the
answer can be checked by execution, execute it rather than judge the text.
Each verdict is marked `executed` or `judged`.

**Why.** "The model chooses the method" is different from "the model judges by
eye". Without the tool it has nothing to choose from; without the prompt line
it often takes the shortcut. A false "correct" on code with a race or a leak is
the one mistake the learner cannot detect.

## 7. LLM is called only on explicit triggers — Accepted

**Decision.** For now the LLM is called when the learner finishes a task. It is
not called on save, on a timer, or on small actions.

**Proposed addition.** A second trigger: the learner asks a question or says
they are stuck. Without it, on-the-fly questions (which create side nodes in
the graph) have no entry point.

**Rejected.** A file watcher that sends an event envelope to the LLM on every
save, with debounce and deduplication.

## 8. Single-user, local, no server — Accepted

**Decision.** The whole application runs on the learner's machine. The only
external dependency is the learner's own LLM API key.

**Why.** It removes hosting cost, sandboxing of other people's code, session
orchestration and authentication.

**Rejected for now.** Multi-user mode, a teacher catalog with a launcher and a
reverse proxy, cloud-hosted sessions.

**Amended by entry 27.** The only external dependency is the model the
learner chose: their own Claude Code or Codex under their subscription, an
API by their key, or a local model, which needs no key. The learner's API
key is one option among several.

## 9. No teacher Docker image for now — Accepted

**Decision.** A teacher is a folder with a prompt, not a Docker image or dev
container. The subject's toolchain is installed on the machine.

**Why.** With a single local user and one subject, an image adds build and
distribution work and no value yet.

**Not rejected, only postponed.** Packaged environments may return when there
are several subjects with different toolchains or third-party teachers.

## 10. UI is a local web panel next to the editor — Accepted; the frame superseded by entry 25

**Decision.** The local process serves a web panel. It sits next to any editor.
Tabs: Lesson, Dialog, Route. Buttons: Check, Question / stuck, Skip. The panel
shows a route (done, current, next few, queued side branches), not the whole
graph. State lives in files in the working folder and the panel only renders
them.

**Why.** It works with any editor and any subject, including subjects with no
code. Because the panel only renders files, it can be replaced without touching
the engine.

**Rejected.** A VS Code extension (ties the product to one editor and does not
fit non-code subjects). A terminal-only interface as the main UI.

**Superseded in part by entry 25.** The interface is pages in the browser
under a rail of icons, not one panel of tabs. What the pages hold — the
tabs, the buttons, a route instead of the whole graph, an editor of the
learner's choice — stands as above and is in question since the interface
mockup (the note at the top of this log). That the local process serves the
interface, that state lives in files and that the interface only renders
them, and what is rejected here, stand.

## 11. No fixed repetition schedule — Accepted

**Decision.** There is no spaced-repetition requirement. Revisiting happens
through prerequisite dependencies, or when the LLM decides, or when the learner
asks.

**Why.** In hierarchical subjects higher-level skills depend on lower-level
ones, so repetition happens organically.

**Rejected.** Fixed expanding intervals computed in code. Defining "mastered"
as passing a delayed check.

**Proposed addition.** Store the date of the last successful use of each node
and pass it into the context. It is data for the model's decision, not a rule.
It matters most for leaf nodes that nothing else builds on, and for
non-hierarchical subjects.

## 12. Journal as source of truth, graph as projection — Proposed

**Decision.** Keep a raw append-only journal (code, test output, time, hints,
verdicts, graph operations). The model changes the graph by emitting operations
with a reason; code applies and logs them. Mastery is derived, not stored as the
primary fact.

**Why.** A better model can re-evaluate the whole history later, so today's
mistakes are reversible. The route stays explainable and can be rolled back.
The model's freedom to restructure is not reduced.

**Rejected.** The model returning a complete new graph state on each call.

## 13. Log intermediate test runs locally — Proposed

**Decision.** The local process records each test run without calling the LLM.
The summary goes to the model when a trigger fires.

**Why.** With only the final code, the model cannot tell a first-try solution
from a fifteenth attempt, and that is the main signal for reshaping the route.

## 14. Command allowlist for execution — Proposed

**Decision.** `run` accepts only commands listed in the teacher config.
`write_file` writes only inside `workspace/`.

**Why.** Without a container the model executes commands on the learner's own
machine. This is a safety boundary and does not limit how the model builds the
course.

## 15. Own agent loop, Go, htmx — Proposed; the interface superseded by entry 24, the providers by entry 27

**Decision.** One Go binary; `net/http`, `html/template`, `embed`, SSE; htmx
without a build step; an own tool-use loop over a provider SDK behind a
`Provider` interface; model output through tool calls only; state in files.

**Why.** One agent and about six tools do not need multi-agent orchestration,
sessions or cloud deployment, which is what Eino and ADK Go mainly add. Their
session and memory layers would compete with the journal as a second source of
truth. A framework saves a couple of hundred lines once and adds a permanent
dependency on a changing API.

**Considered.** Eino (strong at graph orchestration and provider adapters; still
0.x). ADK Go (sessions, memory, multi-agent, debug web UI; Gemini-native, other
models through OpenAI-compatible endpoints). Community Go ports of the Claude
Agent SDK (they wrap the Claude Code CLI, which breaks "only an API key").

**Open.** The owner has not yet confirmed: own loop vs framework, first
provider.

**Superseded in part by entry 24.** The interface is an SPA on React, built
by Vite and served from `embed`; `html/template` and htmx are not the
interface.

**Superseded in part by entry 27.** The providers: an engine, the learner's
Claude Code by default, or an API adapter, behind the `Provider` interface,
on `net/http` rather than a provider SDK. The own loop stands for an API
adapter; an engine runs its own loop, bounded by gradus. What "Open" left to
the owner, own loop or framework and the first provider, entry 27 decides:
no framework, the learner's Claude Code first. The rest of this entry stands
as it was.

## 16. Starting level — Deferred

How the tutor determines what the learner already knows is not decided.

## 17. iPad — Deferred

The main scenario is a desktop or laptop. iPad conflicts with "no server" for
subjects that need a local toolchain and will be thought through later.

## 18. Repository — Accepted

**Decision.** Personal repository named `gradus` (after "Gradus ad Parnassum",
step by step to mastery), not under any brand. SHA-1 object format.

**Why SHA-1.** GitHub's SHA-256 repositories were a three-day-old preview at
creation time, the choice cannot be changed afterwards, and Go tooling support
was unverified.

## 19. The project is developed in a dev container — Accepted

**Decision.** The repository has a `.devcontainer/` with only what development
needs, in two stages of one image. `toolchain` holds what the checks run with:
Go, just and golangci-lint; CI builds this stage alone (entry 20).
`devcontainer` adds what a person works with: gopls, Claude Code, the GitHub
CLI, and Node.js because Claude Code is installed from npm. Versions are
pinned.

**Why.** The owner's other projects are developed this way; the environment is
reproducible and the coding agent works inside it rather than on the host.

**Not a change to entry 9.** That entry is about how a teacher is packaged for
a learner, and still stands: a teacher is a folder, and the product needs no
container. This container is the developer's environment only. When gradus
runs inside it, it is "the learner's machine": the subject's toolchain is the
Go installed in the image.

**Not a sandbox.** The container does not replace the command allowlist of
entry 14.

**Amended by entry 24.** The toolchain stage is to hold Node too, and the
browser the screens are tested in, so that CI runs the checks of the
interface there; the `devcontainer` stage keeps gopls, Claude Code and the
GitHub CLI. Node moved on 2026-12-07, and the browser came the same day after
it: Chrome Headless Shell, copied from Microsoft's Playwright image, with its
libraries from a snapshot of the Ubuntu archive (entry 24). Both are in the
toolchain stage, so CI pulls Playwright's image on every run.

**Rejected.** Copying the multi-repository setup this one is modelled on (buf,
Codex, shared volumes, a submodule, a separate stage for releases): there is
one repository.

**Came back.** A build stage for CI and just were first rejected with the rest,
for the reason "no CI yet". Entry 20 brought CI and the checks it runs, so the
reason no longer held: the stage is what CI runs the checks in, and just is
what runs them.

## 20. Quality is held by local checks, CI and a review after every task — Accepted

**Decision.** Every task ends with `just check` green and one round of
`/code-review high`; the steps are in `AGENTS.md`, "Finishing a task". The
checks are recipes of the `justfile` — golangci-lint, the tests with the race
detector and their coverage, govulncheck, go-licenses — and CI runs the same
recipes in the toolchain stage of the dev container's image. Beside them CI
runs gitleaks, CodeQL and OpenSSF Scorecard; Codecov holds 90 % of the changed
lines; SonarCloud analyses merged code; Dependabot raises the pins. The tools
and where their results are read are in `docs/QUALITY.md`.

**Why.** The code is written mostly by coding agents. A fixed end of every
task, checked by programs, is what keeps the review the owner does small. It
is set up before the first line of code so that no code predates it.

**Not a dependency of the harness.** These are development tools: none of them
is built into the binary or needed by a learner.

**Amended by entry 24.** The interface is to bring checks of its own: Biome,
`tsc`, Vitest with its coverage in lcov, `npm audit` and a check of the
licenses of `package-lock.json`; CodeQL is to analyse JavaScript and
TypeScript too. They came on 2026-12-07 with the interface's packages, all
but the check of the licenses of `package-lock.json`, which came the same day
after them, with a `NOTICE` of the npm packages the binary is built from.

**Rejected.** Calling NovaTrail's shared workflows, which this setup is
modelled on: the repository stands under no brand (entry 18) and would follow
another project's releases. Its checks that have nothing to hold here: the
documents check, DCO sign-off, signed releases, bit-for-bit builds across
targets. A required coverage of the whole project: only changed lines are held.

## 21. The work is planned in files: epics, tasks of one review, debt — Accepted

**Decision.** The plan is `RUN.md` at the root and the files of `run/`.
`RUN.md` holds the rules of a task and the current epic: its description, its
table of tasks and their bodies. `run/EPICS.md` holds the epics for later,
`run/TASKS.md` the open tasks outside an epic, `run/DEBT.md` what was put off
on purpose, with its risk and when to return. A task is sized to one review by
the owner, about 30–60 minutes of reading, and runs in a session of its own.
When it is done, its body moves to an archive under `docs/plan/`, so the plan
holds only what is open. Numbers of tasks, epics and rows of the debt are
never reused. The rules and the tables of `run/` are in English; the current
epic with its table, the bodies of the tasks and the archives are in Russian,
because the owner writes them and reads them line by line.

**Why.** The reason of entry 20: the code is written mostly by coding agents,
and the owner reviews it. A task of one review keeps each review small. A plan
that holds only what is open keeps small what a session reads before it
starts. A number that is never reused lets one search find a task.

**Rejected.** A file of questions to the owner, `run/QUESTIONS.md` in the
setup this one is modelled on: the owner's decision. What it would hold has a
place already: "Open questions" of `docs/DESIGN.md`, an entry here with the
status Proposed or Deferred, the report that ends a task. The parts of that
setup that belong to NovaTrail's platform: citations of a shared
specification, the hook that holds a session to one task, an orchestrator that
runs an epic, measurements of the sessions. A program that checks the numbers
and the links of the plan: the documents check is rejected in entry 20, and
the rules that open each file hold them.

## 22. Speed or proof when the two clash — Deferred

Which comes first is not decided: the shortest way to the goal, or proof by
doing at every step. The case that raises it: a learner says "I know this,
skip it".

**Why deferred.** The owner will decide it when the detail is worked
through; on 2026-12-06 it was not yet clear.

**What stands meanwhile.** The interface mockup gives a node two different
states, «со слов» — the learner said so — and «подтверждено делом» — the
learner did it and it was checked — so a skipped node is neither blocked nor
counted as proven. What is left is whether a course may reach its finish with
nodes «со слов»: [draft/mockup/README.md](../draft/mockup/README.md), "What
is open".

**Suggested, not confirmed.** Proof first, with a skip replaced by a short
check: for an interview a false "I know" costs more than ten minutes.

## 23. The mockup is opened by gradus's own runtime and tested in `check` — Proposed

**Decision.** The interface mockup of `draft/mockup/` is opened in a browser by
`just mockup`: a server and a runtime of gradus's own in `tools/mockup/`,
JavaScript for Node with no package. The server gives the runtime at the
address each file of the canvas loads its own runtime from, so the files stay
as published. Their tests, `just mockup-test`, are part of `just check`,
which a task ends with in the dev container. CI does not run them: it calls
the `ci-` recipes one by one, in an image without Node.

**Why.** The owner looks at the mockup's pages and mechanics from the
repository, without the design canvas. The canvas's runtime cannot be kept
here: it is not gradus's, and its license is unknown. Node is already in the
dev container, for Claude Code (entry 19), so nothing is installed for it.

**Not the product.** `tools/mockup/` draws a draft. Nothing of it is built
into gradus, and the stack of entries 15 and 24 is not chosen by it.

**Was open, answered on 2026-12-07 by entry 24.** Whether these tests stay
outside CI: they do not. Node goes into the toolchain stage of the image, at
a pinned version (entry 19), CI runs `mockup-test` there, and CodeQL reads
this JavaScript (entry 20). Done on 2026-12-07: the paragraph above, that CI
does not run them, no longer holds.

**Used by entry 26.** What this runtime draws is the reference gradus's
screens are compared with, by snapshots in the browser.

**Rejected.** A copy of the canvas's runtime. A server and tests in Go: the
runtime runs in the browser and is JavaScript either way, and the first
`go.mod` of the repository would be a tool for a draft. A package for a
document to test on, such as jsdom: the tests use a small document of their
own.

## 24. The interface is an SPA: React, Vite and TypeScript, built into the binary — Accepted

Decided on 2026-12-07, for the whole interface mockup of `draft/mockup/`, not
for its first screen alone.

**Decision.** The interface in the browser is a single-page application. The
set is the one of the owner's other project, NovaTrail's `app`:

- **React** 19 (`react`, `react-dom`, MIT), written in **TypeScript** 7
  (Apache-2.0), which checks the types by `tsc --noEmit`;
- **Vite** 8 with `@vitejs/plugin-react` (MIT) builds it, and esbuild (MIT)
  minifies its CSS, `build.cssMinify: 'esbuild'`;
- **Biome** 2 (MIT OR Apache-2.0) formats and lints it;
- **Vitest** 5 (MIT) tests the logic in Node and the screens in Chromium, by
  `@vitest/browser-playwright`, headless, with the input of `userEvent` from
  `vitest/browser` and the screens rendered by Testing Library for React
  (MIT). `@vitest/coverage-v8` writes `coverage/lcov.info`, which goes to
  Codecov beside `coverage/go.out`;
- `playwright` (Apache-2.0) drives the browser; the browser is Chrome Headless
  Shell, copied from Microsoft's Playwright image by tag and digest into the
  image, not downloaded by a package.

The build goes into the Go binary by `embed`, and the core serves it with JSON
and SSE. Node is needed to build and check gradus, not to run it.

The versions when this was decided, 2026-12-07: React 19.3.1, TypeScript
7.0.2, Vite 8.4.1, `@vitejs/plugin-react` 6.3.1, esbuild 0.28.2, Biome
2.6.10, Vitest 5.1.2, Testing Library for React 16.3.3 and its DOM part
10.4.2, `playwright` 1.65.2, Node.js 24.21.0. The change that installs them
pins exact versions in `package-lock.json`.

**Added by the owner on 2026-12-07:** `@types/react` 19.3.3 and
`@types/react-dom` 19.3.0 (MIT), the types of React for `tsc`. React ships
none, and without them `tsc --noEmit` fails on every import of it. Tools of
development: nothing of them is built into the binary.

**Added by the owner on 2026-12-07:** `@types/node` 24.19.4 (MIT), with its
`undici-types` (MIT), the types of Node for `tsc` over the check of the
licenses, which reads files. Only `tools/licenses/tsconfig.json` takes them,
so the code of the page does not see Node's. Their major version follows the
Node of the image, 24, and Dependabot raises them within it. A tool of
development, as the types of React.

How it is held, by the same rules as the Go code (entries 19 and 20):

- Node and the browser go into the toolchain stage of the image, so CI runs the
  checks of the JavaScript as it runs those of Go;
- `.npmrc` keeps every version exact, `save-exact`, and lets no package run a
  script while it is installed, `ignore-scripts`;
- Dependabot raises the npm packages; `playwright` moves by hand, with the
  image the browser comes from, and Dependabot ignores both; `ci-web-lint`
  fails where the tag of the image is not the version of `playwright`;
- the libraries the browser links against come by apt from the Ubuntu
  archive as it stood on one day, snapshot.ubuntu.com, which an `ARG` of the
  Dockerfile names and which is raised by hand: the archive itself keeps, in
  each pocket, only the newest version of a package, so a pinned version would
  not stay installable;
- `npm audit --omit=dev` checks for known vulnerabilities what ships;
- go-licenses sees only Go, so a check of gradus's own reads
  `package-lock.json` against `ALLOWED_LICENSES` of the justfile, with the
  named exceptions of a file `licenses.json`, each with its reason;
- CodeQL analyses `javascript-typescript` beside Go.

**The IDE of a lesson** stands in an iframe beside the chat, served by the
IDE's own server in the kit. The page does not hold an editor of its own.

**Named license exceptions.** Both are tools of development: neither is built
into the binary, and gradus is built and runs without them.

- `lightningcss`, MPL-2.0: Vite requires it and by default minifies CSS with
  it. Here esbuild minifies the CSS, so it handles nothing that ships.
- Chrome Headless Shell, under Google's terms: the browser the screens are
  tested in. gradus does not distribute it. It is no npm package, so the
  check of the lock matches its entry in `licenses.json` with none; the entry
  keeps every exception in one list (decided by the owner on 2026-12-07).

**Why.** The interface will hold much: a chat with the model's answer streamed
and with widgets, the graph of a course, lists with menus, a dialog, a lesson
with an IDE. That is work for components. The set is the one the owner already
builds with, and the reasons it was chosen there hold here: TypeScript 7 has
no API, so typescript-eslint cannot lint it and Biome does; the screens are
tested in a real browser, with real events, not in an emulated document.
Testing in a browser keeps entry 23's rejection of a package for a document.
The same browser serves the comparison of the screens with the mockup by
snapshots.

**Not now.** WebKit and Firefox: there is one learner, at a desktop browser.

**Rejected.**

- `html/template` with htmx 4.0.2 (0BSD), no build step: the agent's
  recommendation. The logic would stay in Go, but with much functionality to
  come the owner chose components.
- `html/template` with JavaScript of its own and no library: the same reason,
  and more code of its own to test.
- ES modules without a build, Preact 11.3.0 and htm 3.1.1 by an import map:
  components without the tools to check and test them as one set.
- Preact 11, a new major version (11.0.0 came out on 2026-09-30); Svelte 5,
  Vue, Solid: outside the set the owner builds with.
- A document emulated for the tests, happy-dom or jsdom: entry 23, and its
  events are faked.
- ESLint with typescript-eslint: it does not support TypeScript 7.
- An editor in the page, Monaco or CodeMirror with xterm: the iframe leaves
  the page independent of the IDE.
- elkjs for the layout of the graph: EPL-2.0 or GPL, outside
  `ALLOWED_LICENSES`.
- Calling NovaTrail's shared workflows or its recipe for licenses: entry 20.

**Open.** How the types of the JSON are kept the same on both sides. How the
chat renders the model's Markdown and highlights code: the stack named
goldmark and chroma for pages the server renders, and with them gone the
choice is between the server and the SPA. The widgets:
[draft/mockup/README.md](../draft/mockup/README.md), "What is open", 5. The
layout of the graph. The IDE's server: the same list, 9.

## 25. Pages under a rail; the first screen asks what to learn and why — Accepted

Decided on 2026-12-07, for what the first screen to be built needs: the
start screen of the interface mockup, `Start.dc.html` of `draft/mockup/`.
The frame and the request were agreed with the mockup on 2026-12-06; the
first screen was chosen when its building was planned.

**Decision.**

- **The frame.** The interface is pages in the browser. On the left of every
  page is a rail of icons, each with its name as a tooltip on hover and on
  focus. The application's icon opens a panel with the same items in words
  and a list of recent courses. The rail has no item to create a course, no
  search, no settings and no profile. What its items lead to is not decided
  here.
- **The first screen** is the start screen: the title «Чему хотите
  научиться?», one field for the request and examples of requests.
- **A request is a subject and a goal**: what the learner wants to learn and
  why. The field asks for both, «Опишите, что и зачем хотите изучить». The
  example the owner gave: a course of concurrency in Go from the basics to an
  advanced level, to pass an interview for Staff Golang.

**Why.**

- The frame: the mockup has more than a lesson — a list of courses, a
  course's page, a catalogue of kits —, and one panel of three tabs next to
  an editor (entry 10) has no place for them. The rail holds them all, and
  every screen of the mockup has it.
- The request: gradus brings a learner to their goal by the shortest way
  ([draft/mockup/README.md](../draft/mockup/README.md), "What the owner
  decided"). Without the why there is no goal to shorten the way to.
- The first screen: the owner's choice.

**Not decided here.** What sending a request does, and how the start screen
stands beside the dialog «Новый курс», which asks «Что и зачем хотите
изучить?» too. The button «Новый курс на этом наборе» of «Наборы». The finish
of a course. The pages behind the rail and what is on them. All are in the
README of the mockup, "What is open" and "Where the documents differ".

**Rejected.**

- One panel of three tabs, Lesson, Dialog and Route, next to the editor
  (entry 10): see "Why".
- Dropping the start screen and opening on «Мои курсы»: the recommendation
  of the mockup's README, "What is open", 1. The owner kept the start screen.
- A request of a subject alone, as `docs/DESIGN.md` had it: see "Why".

## 26. gradus's screens are compared with the mockup by snapshots, in `check` and in CI — Accepted

Decided by the owner on 2026-12-07, for the start screen, the first screen
built (entry 25).

**Decision.** `just ci-web-mockup` builds the binary of gradus from the
working tree and draws its start screen beside `Start.dc.html` of
`draft/mockup/`, which `tools/mockup/` serves (entry 23), in the Chrome
Headless Shell of the image (entry 24). The program is
`tools/screens/`: JavaScript that Node runs, with `playwright`, the package
entry 24 brought, and no other; its tests run by Node's own test runner.

- **Directly against the mockup.** Both screens are drawn in the same run of
  the same browser, at 1440 × 900, the mockup's `$preview`, and no snapshot
  is kept: the mockup is the reference, as it is in the repository.
- **The states:** the start; the tooltip of each item of the rail; the panel
  open; each of two examples chosen, a long request and a short one.
- **No network.** A request of the page to another origin than its server's
  is aborted, so the mockup takes the system's font, as gradus does.
- **No tolerance.** The two snapshots must be the same to the pixel: one
  browser draws both, so the smoothing of the fonts is the same in both. A
  state that differs fails, and leaves the mockup's snapshot, gradus's and
  their difference, red over gradus's, in `.screens/`; in CI an artifact.
- **The departures the owner decided are laid over the mockup** before it is
  drawn, written in one place, `tools/screens/screens.mjs`: «Мои курсы» and
  «Наборы», on the rail and in the panel, in the secondary colour with no
  highlight; «Начать курс» muted, not amber; the focus in the field once an
  example is chosen. The rest of the screen is compared whole. Each departure
  is left out in turn, in the state it is seen in, and a test fails where the
  mockup without it is still drawn as gradus: none outlives its reason.
- `ci-web-mockup` is part of `just check`, and CI runs it as a step of its
  own after the build.

**Why.** A difference of the look should not rest on the owner's eye alone.
A snapshot kept in the repository would be a second copy of the mockup, to
be renewed on every change of it; the mockup drawn beside gradus needs none.
Vitest's comparison of snapshots draws the components in its own page and
keeps references: the check is of what the binary serves. The browser
decodes and compares the snapshots itself, so no package is added.

**Rejected.** Snapshots kept in the repository. A comparison in Vitest's
browser mode, `toMatchScreenshot`. A package to compare images, pixelmatch or
pngjs. Masks over the departures: a change there would pass unseen. A
tolerance of colour or of a share of pixels: none was needed, and it would let
a small change through. The comparison in the dev container alone: the
image of CI has the same tools.

## 27. The model is reached through the learner's own engine or an API, behind gradus's own `Provider` — Accepted

Decided by the owner on 2026-12-07, on the survey of
[PROVIDERS.md](PROVIDERS.md): its variant B. The survey holds the terms
quoted, the candidates and the probe this entry rests on.

**Decision.**

- **gradus's own `Provider` interface**, no framework and no library over
  several providers. Two kinds stand behind it:
  - **an engine**: an agent CLI the learner installed and signed in to
    themself, under their own subscription, started by gradus one process per
    call. The learner's **Claude Code is the default**. **Codex** is a
    second engine, built only if its tools can be locked as below
    (`apply_patch` is not proved yet); if they cannot, it is not built;
  - **an API adapter**, by base URL, model and key: one for the
    **OpenAI-compatible** chat completions, which reaches OpenAI, OpenRouter,
    Ollama and llama.cpp, and one for **Anthropic's messages** by the
    learner's key. A local model needs no key.
- **The learner chooses by flags**: the provider, the base URL, the model;
  with no flag, Claude Code. A key comes from an environment variable gradus
  names and is passed to its adapter explicitly. There is no file of
  settings.
- **The adapters are written on `net/http`**, both formats with their
  streams: no module is added, and nothing reads a key or a base URL from the
  environment behind gradus. **gradus's tools reach an engine through an MCP
  server** built on the official Go MCP SDK, v1.9.0 when decided, added by the
  change that first needs it.
- **The agent loop.** For an API adapter the loop is gradus's own, as entry
  15 has it. For an engine the loop is the engine's, bounded by gradus: a
  limit of turns and a time limit.
- **An engine is locked to gradus's tools.** Claude Code is started as in the
  survey's probe: `--tools ""`, `--strict-mcp-config` with gradus's server
  alone, `--allowedTools` naming gradus's tools, `--setting-sources ""`,
  `--disable-slash-commands`, `--system-prompt`, `--no-session-persistence`,
  a limit of turns, no prompts for permission. It runs in an empty directory
  of gradus's own. Its `init` event is checked before the model's answer is
  taken: any tool or MCP server that is not gradus's stops the call, and so
  does any plugin but the built-in ones the check was written against, named
  one by one, since a plugin may bring hooks, which run commands without a
  tool call. The learner sees why the call stopped. Hooks of the user's and
  the project's settings are not loaded (`--setting-sources ""`); managed
  settings belong to whoever administers the machine and stay outside the
  lock. gradus accepts Claude Code from 2.1.331, the version probed, with no
  upper bound: the check of `init` is what holds a later one.
- **An engine's environment is gradus's choice.** gradus passes what the
  engine needs to run, unchanged and never reading what lies behind it —
  `PATH`, `HOME` and, if set, `CLAUDE_CONFIG_DIR`, where Claude Code finds its
  own sign-in — and sets the switches of its traffic: for Claude Code
  `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`, `DISABLE_TELEMETRY=1`,
  `DISABLE_ERROR_REPORTING=1`, `DISABLE_AUTOUPDATER=1`,
  `CLAUDE_CODE_DISABLE_FEATURE_FLAGS=1`,
  `CLAUDE_CODE_DISABLE_OFFICIAL_MARKETPLACE_AUTOINSTALL=1`,
  `ENABLE_CLAUDEAI_MCP_SERVERS=false`
  ([Data usage](https://code.claude.com/docs/en/data-usage),
  [Environment variables](https://code.claude.com/docs/en/env-vars)): the
  first covers the rest today, and each is set on its own so that a release
  that narrows it changes nothing. It passes no key, no base URL and no
  token: not `ANTHROPIC_API_KEY`, which would win over the subscription, not
  `ANTHROPIC_BASE_URL`, not `CLAUDE_CODE_OAUTH_TOKEN`.
- **What leaves the machine** is the traffic to the provider the learner
  chose, and nothing else. That an engine with these switches reaches only
  its vendor's hosts is checked by hand, through a proxy, when the tutor is
  first tried on a real model.
- **gradus never handles the learner's credentials** for Claude or another
  engine: it offers no sign-in to claude.ai, and does not read, store or pass
  on the files of `~/.claude` or of Codex's `~/.codex`, the keychain,
  `CLAUDE_CODE_OAUTH_TOKEN` or the output of `claude setup-token`. The
  learner signs in to the unmodified engine by its vendor's own flow.
- **The share of the subscription's window** that Claude Code reports in its
  stream (`rate_limit_event`) is shown to the learner in the course's chat: a
  departure from the mockup, which has no place for it.
- **The frame of the call contract**, which every provider has to carry:
  gradus's tools are described once, by JSON Schema; the context is put
  together by gradus from the journal for every call, since no engine keeps
  a session; nothing is used that not every provider has, such as
  `tool_choice`, which the engines and Ollama lack, or Claude Code's
  `--json-schema`. Which tools and what
  context is not decided here.

**Why.**

- The owner decided that the model is reached by default not by an API key
  but through the learner's own subscription, and that the learner chooses
  among several providers, local models among them.
- Anthropic's terms allow the learner to sign in to the unmodified Claude
  Code with their own subscription, and forbid a program to offer a sign-in
  to claude.ai or to touch its credentials (PROVIDERS.md, "Anthropic's
  terms"). OpenAI's allow its plan in local programs; Google's forbid
  reaching Gemini CLI's services with its sign-in from other software.
- The probe showed Claude Code locked to gradus's tools: no built-in tool,
  gradus's tools by MCP, its own prompt, a stream and no session of its own.
- The wire formats have converged: the two formats reach the clouds,
  OpenRouter and every local runtime surveyed. Two thin clients on `net/http`
  cost less than any library, which adds 20 to 79 modules and reads keys from
  the environment.

**What changed for entry 15.** It considered the Go ports of the Claude
Agent SDK and set them aside because they wrap the Claude Code CLI, which
broke "only an API key". The owner has since decided that a subscription is
the default and an API key one option among several, and the probe showed
the CLI can be locked to gradus's tools. The CLI is started directly; the
ports save little over it.

**Rejected.**

- A library over several providers: any-llm-go (variant C) is a young v0
  that pins old majors of both SDKs; Genkit, ADK Go, Eino and LangChainGo run
  the loop or keep state, do not stream a tool's input, or fail the license
  check; Bifrost does not build as a dependency.
- The official SDKs for the two formats: 20 modules, a binary of about 25
  MB, and keys and base URLs read from the environment unless passed.
- The MCP protocol written by hand, without the SDK: the protocol is
  others', and its versions move with Claude Code's releases.
- A gateway, LiteLLM or Bifrost: a second program to keep running for what
  the local runtimes already give.
- The Claude Agent SDK, or the ACP adapter for Claude built on it, with a
  subscription: under the Commercial Terms, which send products to API keys.
- Claude Code's `--bare`: it never reads the sign-in of a subscription.
- Gemini CLI with a Google sign-in: Google's terms.
- A file of settings for the choice: flags need no parser and keep nothing.
- Claude Code as the default only after its traffic is measured: the
  switches are documented, and the check by hand comes before the tutor is
  relied on.
- A fixed range of Claude Code versions: the learner updates Claude Code, not
  gradus, and the check of `init` refuses a release that loosens the lock.

**Not decided here.** Offering gradus to other learners with an engine
inside it is the Commercial Terms' case, "Can customers offer Claude Code in
their products?": the debt of the plan holds it. The numbers of the limits
on turns and time.
