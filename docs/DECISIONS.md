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
the frame of the interface, which replaces part of entry 10; entry 28 holds
a course as a folder with its journal, which takes in part of entry 12;
entry 29 holds the course's chat — what calls the model, the widgets, the
starting level —, which takes in part of entries 7 and 10 and decides entry
16; entry 30 holds where the courses lie and the shape of the journal;
entry 31 holds where the learner's code and the model's commands run and
where the learner writes code, which takes in entries 9, 14 and 19, the
editor of entry 10 and the IDE of entry 24 — and which entry 35 replaces,
since 2026-12-09, but for the allowlist: the lesson in code-server in a
container of the course, which is the boundary of the model's commands;
entry 32 holds the route and the
lesson — the graph built from the goal and changed by the model's tool, the
lesson, «Проверить» and «Пропустить», the verdict and its mark —, which takes
in entries 2, 5, 6, 7 and 12, the route and the lesson of entry 10, and puts
entry 13 off; entry 34 holds the finish — proposed by the model, confirmed
by the learner, blocked by no state of the nodes —, which decides entry 22.
Entry 36, accepted on 2026-12-13, takes in entry 8 for the catalogue of
kits: «Наборы» as a page that only shows the kits built into the binary,
with no button of a kit. Entry 37, accepted on 2026-12-14, decides what
deleting a course does to its folder and its journal, and drops the
archive. Entry 38, accepted on 2026-12-14, takes the prohibitions out of
the teacher's prompt, which states facts, and lets the tutor write in the
lesson's files. Entry 40, accepted on 2026-12-15, gives a lesson's tasks one at a
time and checks each apart. Entry 41, accepted on 2026-12-16, makes a kit a
folder `kits/<id>/` with an image wholly its own, which the model chooses
in the goal, and decides the registry of kits. Entry 42, accepted on
2026-12-17, writes the tokens of a call into the journal and shows those a
lesson took in its top line. Entry 43, accepted on 2026-12-20, bounds the
context of a long course whatever its length: the tutor's memory of the
course and its summaries of the lessons, a search of the journal, and one
lesson shortened before the current one, in place of entry 33's three and a
line for every older lesson. Entry 44, accepted on 2026-12-21, lets a kit
widen its container's boundary by user namespaces of its own, a short list
gradus knows, and gives every course's container a limit of processes and
memory. Entry 45 lets the learner have kits of their own, written by the
tutor in a course's chat or put in place by hand, outside the binary, each
confirmed by its very files before it is built or run, and gives the IDE of
every kit an origin apart from gradus's. Entry 46 has gradus answer only who
has its token, on a machine other users share. Still in question: entry 8, for the
clone of a repository.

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

**Amended by entry 32.** There is no base graph written as data: once the
goal is confirmed, the model builds the graph for it from nothing, and a
kit's prompt may suggest one in words. The model restructures it as above.

## 3. No rigid frames for the LLM — Accepted

**Decision.** Code does not impose pedagogical rules. The model works out how
to build the course from its context and the learner's data.

**Why.** Models keep improving; hard-coded pedagogy would cap what a better
model can do.

**Consequence.** Code is responsible for state, safety and execution. The model
is responsible for pedagogy.

**Amended by entry 38** (2026-12-14): the teacher's prompt imposes no rules
either. It states facts — the tools, what gradus does with them, what the
learner sees, what the code holds —, with no prohibition and no rule of
pedagogy.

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

## 6. Give the model an execution tool and tell it to prefer execution — Accepted by entry 32

**Decision.** The model gets a `run` tool. The teacher prompt says: if the
answer can be checked by execution, execute it rather than judge the text.
Each verdict is marked `executed` or `judged`.

**Why.** "The model chooses the method" is different from "the model judges by
eye". Without the tool it has nothing to choose from; without the prompt line
it often takes the shortcut. A false "correct" on code with a race or a leak is
the one mistake the learner cannot detect.
**Accepted and amended by entry 32.** The verdict is the tool `give_verdict
{passed, runs}`, `runs` the ids of the runs it rests on, which gradus gives
in the results of `run`. The mark is gradus's: `executed` when the verdict
names runs of the same call that ran in the sandbox in the lesson's folder,
`judged` when it names none. Only a verdict «верно» reached by running makes
a node «подтверждено делом». Since 2026-12-23 a run of a command that only
reads, as the kit's list says of it, is no running in this sense (entry 32,
"a command that only reads").

**Amended by entry 38** (2026-12-14): the prompt line is a fact with its
reason, not a rule: a reading of code misses what shows only while it runs,
and a run of what shows a solution works misses what a run that would show
it wrong finds.

## 7. LLM is called only on explicit triggers — Accepted

**Decision.** For now the LLM is called when the learner finishes a task. It is
not called on save, on a timer, or on small actions.

**Proposed addition.** A second trigger: the learner asks a question or says
they are stuck. Without it, on-the-fly questions (which create side nodes in
the graph) have no entry point.

**Rejected.** A file watcher that sends an event envelope to the LLM on every
save, with debounce and deduplication.

**Amended by entry 29.** In the course's chat the model is called on a course
created, on the learner's message and on a widget sent; not on the goal
confirmed. A question or "stuck" is a message of the chat, which answers the
proposed addition there. A finished task, «Проверить», and «Пропустить» are
to be decided with the lesson.

**Amended by entry 32.** The model is also called on the goal confirmed,
which builds the route; on «Продолжить урок» with no lesson open; on
«Проверить», the finished task; and on «Пропустить». A question in a lesson is
a message of the chat. No save and no timer calls it.

**Amended by entry 34.** The finish confirmed, `finish.confirmed`, calls no
model; no trigger is added for the finish, which the model proposes in a
call that runs anyway.

**Amended by entry 45** (2026-12-22): the model is also called on a kit of
the learner's confirmed in a course's chat, and on a failure of its build or
of its example the learner gives to the tutor. The end of a build calls
nothing.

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

**Amended by entry 36**, accepted on 2026-12-13: «Наборы», a page that only
shows the kits built into the binary — no launcher, no proxy, no download —,
is not the catalogue rejected here, which stays rejected.

**Amended by entry 45** (2026-12-22): «Наборы» will show the learner's own
kits too, folders on their machine. Still no catalogue: gradus fetches no
kit by a link and shares none.

**Amended by entry 46** (2026-12-23): gradus answers only who has its token.
It is of the machine's folder of courses, not of a person: there are still no
accounts and no sign-in.

## 9. No teacher Docker image for now — Accepted; amended by entry 35, the course's image

**Decision.** A teacher is a folder with a prompt, not a Docker image or dev
container. The subject's toolchain is installed on the machine.

**Why.** With a single local user and one subject, an image adds build and
distribution work and no value yet.

**Not rejected, only postponed.** Packaged environments may return when there
are several subjects with different toolchains or third-party teachers.

**Decided since by the owner, on 2026-12-08, when the tutor's prompt was
written:** where the teacher's prompt lies while the mockup's kit, which
holds the tutor's prompt, is not built.

- **The teacher is the folder `teacher/` of the repository**, embedded into
  the binary. Its `prompt.md` is the system prompt of a course's chat, from
  the request to the goal confirmed (entry 29), and the same for every
  subject: until the goal is confirmed no kit is chosen, since the model
  chooses the kit by the request and the learner confirms it with the goal.
  A subject's own prompt — its practices, how it is verified — comes with
  the kit; `teacher.yaml`, with what the model may run (entry 14).
- **The prompt is light**: who the tutor is, where the course stands, what
  the goal holds, and what the chat's tools are for — one way to answer a
  turn, a card or ready replies, after the tutor's words. How to find out
  where the learner stands, and what to ask, is the model's (entries 3 and
  29). A test holds that every tool the prompt names is one the model is
  given.
  **Amended by entry 38**: the one way to answer a turn is said as the
  fact that a card, a message or a ready reply sent starts the next call
  at once, and nothing can be sent while it runs.
- Rejected: **a folder on the learner's disk**, written from the binary on
  the first start and chosen by a flag `-teacher` — more code, and one
  learner has no need to edit it; **the prompt in `internal/tutor`**, as
  before — no folder of a teacher to grow into the kit.
- The difference with the mockup — a kit in a container, chosen by the model
  — stays as [draft/mockup/README.md](../draft/mockup/README.md) holds it.

**Amended by entry 31.** The kit's container is rejected for now: gradus
and the subject's toolchain stay on the learner's machine, and a teacher, or
a kit, is a folder in the binary. The difference with the mockup that the
last point names is closed for the container; the model choosing a kit stays
open, with more than one kit.

**Decided since by the owner, on 2026-12-09, when the prompt of the route
and the lesson was written (entry 32):** until there is more than one kit,
the subject's own prompt is `teacher/go.md`, beside `prompt.md`, `route.md`
and `teacher.yaml`: what is Go's alone — a task's module and how code with
goroutines is checked —, added after the part of the route once the goal
is confirmed. `prompt.md` and `route.md` stay the same for every subject.
Rejected: the lines of Go in `route.md`.

**Amended by entry 35** (2026-12-09): the subject's toolchain is no longer
installed on the machine. It is in a container of the course, from an image
gradus builds on the learner's machine, with code-server — no engine and no
gradus in it. A teacher stays a folder in the binary.

**Amended by entry 41** (2026-12-16): a kit is a folder of its own,
`kits/<id>/`, embedded into the binary — its description, its picture, the
subject's prompt, `teacher.yaml`, its image whole and an example —, and
`teacher/` keeps `prompt.md` and `route.md`, the same for every kit. The
model chooses the kit by the field `kit` of `draft_goal`, from the list of
kits gradus adds to the prompt before the goal, and the learner confirms it
with the goal.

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

**Superseded in part by entry 29.** A course's chat, with the tutor's
widgets, is one of the pages, and the learner's message there calls the
model: a question or "stuck" needs no button. The tabs, the buttons Check and
Skip, and the route are still in question.

**Amended by entry 31.** The editor is the learner's own, as above: the
interface holds no IDE.

**Superseded in part by entry 32.** The route is the whole graph to the
finish, its far part as large topics, on the course's page; a lesson is a
page of its own beside the course's one chat, with «Проверить» and
«Пропустить». A route of the next few nodes alone, and the tabs, are gone.

**Amended by entry 35** (2026-12-09): the learner writes in code-server in
the browser, on the lesson's page; their own editor is no longer a choice.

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

**Accepted by entry 33**, on 2026-12-09: the date of a node is the time of
the last verdict on a lesson of it, of either kind, given with that verdict
in the route of the context; "the last successful use" is read from the
verdict and its date.

## 12. Journal as source of truth, graph as projection — Accepted by entries 28 and 32

**Decision.** Keep a raw append-only journal (code, test output, time, hints,
verdicts, graph operations). The model changes the graph by emitting operations
with a reason; code applies and logs them. Mastery is derived, not stored as the
primary fact.

**Why.** A better model can re-evaluate the whole history later, so today's
mistakes are reversible. The route stays explainable and can be rolled back.
The model's freedom to restructure is not reduced.

**Rejected.** The model returning a complete new graph state on each call.

**Accepted in part by entry 28.** The journal: one for each course, appended
to only, the source of truth that the context of every call is put together
from. The graph as a projection of the model's operations, and mastery
derived from the journal, stay proposed until the route is built.

**Accepted by entry 32.** The graph is a projection of the model's changes,
each a call of the tool `change_route` with a reason, which gradus checks and
the journal records as every call of a tool. The state of a node is derived
from the journal too. Mastery beyond it is not built yet.

## 13. Log intermediate test runs locally — Deferred by entry 32

**Decision.** The local process records each test run without calling the LLM.
The summary goes to the model when a trigger fires.

**Why.** With only the final code, the model cannot tell a first-try solution
from a fifteenth attempt, and that is the main signal for reshaping the route.

**Deferred by entry 32.** The learner runs the tests in their own terminal
(entry 31), which gradus does not see. Until it can, the journal's
«Проверить», each with its snapshot and its verdict, is the signal of
attempts. A button that runs the tests in the sandbox without the model was
rejected for now: it would see only the runs made through it, and it grows
the lesson's page. Return when gradus can see the learner's runs, or the
signal of «Проверить» proves too coarse.

## 14. Command allowlist for execution — Accepted by entry 31

**Decision.** `run` accepts only commands listed in the teacher config.
`write_file` writes only inside `workspace/`.

**Why.** Without a container the model executes commands on the learner's own
machine. This is a safety boundary and does not limit how the model builds the
course.

**Amended by entry 28.** Each course has a `workspace/` of its own, and
`write_file` writes only inside that of the course it works in.

**Accepted and amended by entry 31.** The allowlist and the workspace stand,
and are not enough alone: an allowed command such as `go test` runs code the
model wrote. Every command runs in a sandbox of the OS as well, and where
there is none, `run` refuses. `read_file` reads only inside the workspace,
as `write_file` writes.

**Amended by entry 35** (2026-12-09): the allowlisted commands run in a
container of the course, by `docker exec`, with no network, which is their
boundary in place of the sandbox of the OS of entry 31. The allowlist and its
limit of time stay, the limit enforced inside the container; `write_file`
also refuses paths under `.vscode/` and files `*.code-workspace`. Built on
2026-12-10.

**Amended by entry 41** (2026-12-16): the allowlist is the `teacher.yaml`
of the course's kit, and it may be empty: a course of a kit with no
command is given no `run`. How the limit of time is enforced in an image
with no `timeout` is for the task that builds the kits' images.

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

## 16. Starting level — Accepted by entry 29

How the tutor determines what the learner already knows was deferred on
2026-12-06.

**Decided on 2026-12-08 by entry 29.** The model finds it out, in the chat,
through widgets; gradus gives the primitives and fixes no method. The
answers are recorded as the learner's words, «со слов».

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

**Amended by entry 31.** Nor does it replace the sandbox of the OS that
entry 31 puts around every command of the model: gradus run in the dev
container restricts its commands there as on any machine, if Docker's
seccomp profile lets Landlock through, which is not checked yet.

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

**Amended by entry 35** (2026-12-09): the `devcontainer` stage
holds Docker, and the dev container runs a daemon of its own, privileged, to
build and test the container of a course. A privileged container whose user
has `sudo` without a password is root on the host for anything that runs in
it — an agent, a package the checks run, a probe on a real model —, as much
as the host's socket would be: a cost the owner accepted (entry 35).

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

**Amended by the owner on 2026-12-08**, when the first Go module came into
the binary with the MCP SDK (entry 27): `NOTICE` names the Go libraries the
binary is built from too, before the npm packages, each with its version, its
license and the text of its license file, from the report of go-licenses on
`cmd/gradus` — the tool that checks their licenses already —, made for
linux/amd64 on every machine, so that `NOTICE` does not depend on the one it
is made on. `ci-web-licenses` holds it up to date, as it does the npm part.
Rejected: leaving the Go modules out of `NOTICE` until gradus is offered to
others — their licenses ask for their notice wherever the binary goes.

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

## 22. Speed or proof when the two clash — Accepted by entry 34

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
check: for a goal with a date a false "I know" costs more than ten minutes.

**Kept deferred by entry 32**, on 2026-12-08, when the route and the lesson
were decided: no task of that work builds the finish. The projection keeps
«со слов», «проверено на глаз» and «подтверждено делом» apart, so either
answer fits later. «Пропустить» calls the model and marks nothing by itself.
Return with the work that builds the finish.

**Decided by entry 34**, on 2026-12-09, when the finish was decided: gradus
blocks no finish by the state of the nodes, and a course may reach it with
nodes «со слов» and «проверено на глаз»; the finish shows what is known of
each node and names those not proven by doing. Which comes first is the
model's, by the goal; proof first is a line of the teacher's prompt, not
code. "I know this" is the learner's message, and the tutor marks it
`said` or checks it by a short lesson.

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

**Amended by entry 41** (2026-12-16): the runtime also reads the kits of
the repository, `kits/*/kit.yaml` and `kit.svg`, and gives the board of
«Наборы» its tiles from them, the board holding the markup of one tile. The
board stops being a drawing alone. Built the same day: the server of the
mockup gives the kits at `/kits.js`, read by a program in Go of its own,
`tools/mockup/kits`, on gradus's package `kits` — the reason above against
Go, a first `go.mod` for a draft, no longer holds, and Go is in the dev
container and in the image of CI —; and the runtime draws a list by one tag
more, `<sc-for>`.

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
choice is between the server and the SPA; until then the chat draws the
tutor's text as text (entry 29) — decided below, on 2026-12-13, and the
highlighting of code on 2026-12-14. The layout of the graph. The
IDE's server: [draft/mockup/README.md](../draft/mockup/README.md), "What is
open", 9. The widgets, open here at first, are decided by entry 29.

**Amended by entry 31.** A lesson has no IDE: the learner writes in their
own editor, and the page says where the task's files lie. The iframe and
the IDE's server are gone; the rejection of an editor in the page stands.

**Amended by entry 35** (2026-12-09): the lesson's page holds code-server in
an iframe, served under `/ide/` of gradus's own origin from the course's
container, through `docker exec`; an editor in the page stays rejected.
The iframe is of an origin of the course's own since entry 45.

**Decided since by the owner, on 2026-12-13, by a remark on the lesson's
chat.** The owner's remark: the chat of the lesson showed the tutor's
`**…**` and ``` blocks as they came, and might a ready chat be found.
The chat draws the model's Markdown in the SPA with **TanStack Markdown**,
`@tanstack/markdown` 1.2.2 (MIT, no package of its own, about 6 KB
gzipped), which parses the text and draws it into elements of React — no
HTML of a string, no `innerHTML` —; the look is gradus's own,
`web/src/markdown.css`. What the text may not do, it does not:

- **a picture is not drawn**: the browser would fetch it from the network,
  and nothing leaves the learner's machine but the call to the model; its
  words stand in its place;
- **HTML is shown as text**;
- **a link to the web**, http or https, opens a new tab, with no address of
  gradus passed on (`noopener noreferrer`); any other, a footnote's within
  the page among them, is its words alone;
- **a heading is a line of bold**, not a heading of the page, and nothing of
  the text takes an id, which two messages would repeat;
- **a line break is kept**, as when the text was drawn as text: the
  messages of the courses begun keep their lines;
- **the message the model is still writing** is drawn as it stands, its
  last block cut where it is not whole yet, by the library's own extension
  for streaming.

Code is highlighted since 2026-12-14, below. The subset grows as the tutor needs it: the
pictures of the course's own workspace are a decision for later. The
version then was 1.2.2, though it was published the day it was chosen:
Dependabot's three days hold its own pull requests, not the owner's
choice. **The license**: the package declares MIT in its `package.json`
and ships no text of it, and its repository holds none; `licenses.json`
keeps the text of MIT, as SPDX gives it, for this name, version and
license, in `tools/licenses/texts/`, and NOTICE takes it. So does a package
npm marks optional, installed or not, since 2026-12-23: npm installs one of
another platform on that platform alone, and NOTICE is the same on every
machine. A later version,
or one that ships a text of its own, is checked anew, and the kept text no
package takes fails the check (decided by the owner on 2026-12-14). The
variants the owner saw: https://claude.ai/artifact/6ayMHDcYLRcE7fqnxHKbsy
and https://claude.ai/artifact/XiQN3wwDSqcqC1T7utFY3F.

Rejected, the sizes gzipped and React left out, measured on 2026-12-13:

- **gradus's own renderer of a subset**, with no package: the subset is to
  grow — pictures, tables and more —, each of them code of gradus's to
  write and to test;
- **markdown-to-jsx** 9.11.0 (MIT, 27 KB), with **highlight.js** 11.12.0
  (BSD-3-Clause, 10 KB): four times heavier for the same look;
  **marked** 18.4.1 with **DOMPurify** 3.5.1 (29 KB): HTML of a string, which
  takes `innerHTML` and a sanitizer; **react-markdown** 10.1.0: 84 packages,
  35 KB, with remark-gfm 102 and 49 KB;
- **markdown-it** 15.0.3: its argparse is PSF-2.0, outside
  `ALLOWED_LICENSES`;
- **a ready chat in place of gradus's**, after a search of the reviews of
  2026: assistant-ui (174 packages, 207 KB, on Tailwind), Streamdown of
  Vercel's AI Elements (118 packages, 182 KB, on Tailwind), deep-chat (12
  packages, 120 KB, a web component in a shadow DOM that no board can
  draw), MUI X Chat (an alpha, on `@mui/material`), shadcn's AI Elements
  (sources on Tailwind and Radix); and outside `ALLOWED_LICENSES` or naming
  no license: chatscope's kit (Font Awesome, CC-BY-4.0), NLUX (MPL-2.0),
  LlamaIndex chat-ui (582 packages, argparse among them), CopilotKit (569)
  and Ant Design X (157), with packages of no license, Gravity UI AIKit (a
  package under MPL-2.0). gradus's chat — its stream, its cards, its field —
  is there already: what it lacked was the drawing of Markdown;
- **goldmark and chroma on the server**: the SPA draws the stream as it
  comes, and HTML of a string would take `innerHTML`;
- **shiki** for code (45 packages, 73 KB): no code was highlighted yet;
  measured again on 2026-12-14, below.

**Decided since by the owner, on 2026-12-14, by a remark on the lesson.**
The owner's remark: the blocks of code in the tutor's Markdown had no
highlighting of their syntax and no action to copy them. A block of code
of the tutor's text — in the chat, in the cards, in the lesson's area and
in its tasks — is highlighted, and copied by an action of its own:

- **TanStack Highlight**, `@tanstack/highlight` 1.2.12 (MIT, no package of
  its own, about 3.3 KB gzipped with its core, Go and the shell), splits
  the code into tokens, and gradus draws them into elements of React, a
  `<span>` of the token's class each. The library's own way into TanStack
  Markdown, its option `highlighter`, is not taken: it hands Markdown HTML
  of a string, which Markdown puts in by `dangerouslySetInnerHTML`.
- **Two languages, Go and the shell** (any language and no guess since
  2026-12-16, below); a block in any other is drawn as it
  is. **The language** is the block's own, ` ```go ` or ` ```sh `, which the
  teacher's prompt asks the model to write; a block with none, as every
  block of the courses begun, is guessed by gradus: Go by a declaration at
  the head of a line or a `:=`, else the shell by a known command at the
  head of its first line, else none — the output of a command is not
  highlighted, nor a transcript of a console, whose output the tokens of the
  shell would draw as commands.
- **The colours are those of the lesson's IDE**, code-server's «Default
  Dark Modern» (entry 35), on its editor's ground, `#1f1f1f`: the learner
  sees the code of the theory as the editor beside it shows it. In the light
  theme of the interface, since the same day (below), those of «Default
  Light Modern», on its editor's white, as the IDE is then. The library
  gives all keywords one class, so `return` and `for` take the blue of
  `func`, where VS Code makes them purple; a variable of the shell takes
  the IDE's light blue, a field of Go the colour of the text.
- **The action that copies a block** is an icon in its top right corner,
  seen while the pointer is over the block or the action has the focus;
  it copies the block's text by `navigator.clipboard`, which works on
  `127.0.0.1`, a secure context, and shows a tick and the word that says it
  is copied for two seconds. When the clipboard refuses, it selects the
  block's text and says to copy it by the keys, ⌘C on a Mac, Ctrl+C
  elsewhere.
- **The license**: the package ships its text of MIT, and NOTICE takes it;
  `licenses.json` keeps no text for it. Its `NOTICE.md` gives the BSD-3-Clause
  of highlight.js for the vocabularies of forty languages it adapted; Go and
  the shell are not among them, and the build of gradus takes none of those
  languages.

The variants the owner saw: https://claude.ai/artifact/734ZpmP8RnBuwaZzqChXiw.

Code within a line that names a path of the lesson is a link on the
lesson's page, which shows it in the course's environment: entry 35, "the
paths of the lesson's files", decided the same day.

Rejected, measured on 2026-12-14, the sizes gzipped with Go and the shell:

- **gradus's own colours** for the tokens, keywords in its amber: the amber
  is the accent of gradus, and the code of the theory would differ from the
  IDE's;
- **the icon always seen**, which hides the end of a long first line, and
  **a head over each block** with its language and the word of the action,
  thirty pixels more on each block;
- **only the prompt**, which leaves the blocks the model wrote without a
  language unhighlighted, and **only the guess**, which tells the model
  nothing;
- **Prism** 1.30.0 (MIT, 7 KB) and **highlight.js** 11.12.0 (BSD-3-Clause,
  10.5 KB): heavier, and each gives HTML of a string; **sugar-high** 2.8.0
  ships no text of its license and has no Go; **shiki** 4.6.1 (45
  packages, 73 KB): twenty times heavier for two languages.

**Decided since by the owner, on 2026-12-14, by a remark on the settings:
the language of the interface.** The interface is in two languages:
English, the one with none chosen, and Russian, the language the mockup was
drawn in. The learner chooses on the page of the settings (entry 25), and
the choice is kept in `settings.json` of the folder of courses, with the
model (entry 27). The owner's remark: a choice of the language, English by
default, Russian, among the settings of the application.

- **What it changes**: the words of the interface, and the words of the
  server the learner reads — a refusal of a choice of the model on the page
  of the settings, a kit's purpose and description, `kit.yaml` holding each
  in `en` and `ru`, and the names of the steps of the image on a kit's page
  and in the card of a build. It changes nothing of the tutor: the teacher's
  prompt has it answer in the learner's language, as before. Nor the
  journal, the lines gradus prints when it starts, or the errors of the API
  the interface does not show, which stay in English.
- **How the interface knows it**: the server writes the language of the
  settings into `<html lang>` of every page it gives, `en` or `ru`, and the
  interface reads it there before it draws a word: no request first, and no
  screen in the other language for a moment. The page of the settings sends
  a choice by `PUT /api/settings/language`, and once the server has kept it
  every screen turns to it in place, `<html lang>` with them; one the server
  did not keep leaves the interface as it was. A page the browser brings
  back from its cache, and the page of the settings when it opens, read the
  language of the settings again: it may have changed on another page.
- **How the server knows it**: from its settings, as it knows the model.
- **The words** are the interface's own, by keys, each in both languages, in
  `web/src/text/`: the Russian ones have the shape of the English, which the
  compiler holds them to, and a word that takes a number is a function, with
  the plural of its language. No library: the interface holds about three
  hundred lines of words. A date and a time take the locale of the language.
- **The names of the steps of the image** stay the Dockerfile's, four of
  them Russian; their English names are a table in Go beside the image,
  which a test holds to every Russian name. The Dockerfile is not changed
  for them: its hash names the image's tag, and every learner would build
  the image again for its words.
- **The English words have no board**: the mockup stays in Russian, the
  agent writes the English, and the owner reads it line by line in the
  review. The comparison of the screens runs in Russian, its gradus started
  with Russian in its settings; the tests of the interface run on both.
- The variants the owner saw: https://claude.ai/artifact/NMYmwwtfutdAmM1ceCmPKB,
  variant A, the card of the language.

Rejected:

- **the settings asked for before the first screen**, which draws nothing
  until they answer, and **the language sent with every request**, by
  `Accept-Language`, which the server would believe over its own settings;
- **a library of translations**, i18next or react-intl: a dependency for
  three hundred lines;
- **both names of a step in the Dockerfile**, which changes the image's hash
  and so its tag;
- **a glossary agreed before the code**: the owner reads the English in the
  review.

**Decided since by the owner, on 2026-12-14, by a remark on the settings:
the theme of the interface.** The interface has two themes: dark, the one
with none chosen and the one the mockup is drawn in, and light. The learner
chooses on the page of the settings (entry 25), and the choice is kept in
`settings.json` of the folder of courses, with the model and the language
(entry 27). The owner's remark: a choice of the theme, dark as now and
light, which changes the ground of the IDE too where it can.

- **The palette** of the light theme, chosen of three: a ground almost
  white, `#F7F8FA`, white cards and panels with borders `#DADEE4`, text
  `#1C2024` and secondary `#5C6570`, cool greys; the amber `#F2B866` keeps
  filling what it filled, with dark text on it, and turns darker,
  `#A5620C`, where it is text or a line on the light ground, where the
  light amber could not be read; light blue becomes `#2F6FD6`, the red
  `#C8382A`. The colours of both themes are variables of
  `web/src/theme.css`, the dark ones the mockup's, value for value.
- **What it changes**: every screen; the code of the tutor's text, whose
  colours are the IDE's (above); and the IDE of the course's container,
  «Default Dark Modern» or «Default Light Modern» (entry 35, "The theme of
  the IDE"). The board's small screens of each theme on the page of the
  settings keep their own colours.
- **How the interface knows it**: as the language — the server writes the
  theme of the settings into `<html data-theme>` of every page it gives,
  `dark` or `light`, and the first paint is in it, with no flash of the
  other. The page of the settings sends a choice by `PUT
  /api/settings/theme`, and once the server has kept it every screen turns
  to it in place; one the server did not keep leaves the interface as it
  was. A page the browser brings back from its cache, and the page of the
  settings when it opens, read the theme of the settings again.
- **The boards stay dark**: the mockup draws no light screen, and the
  comparison of the screens runs in the dark theme, a gradus with none
  chosen. The tests of the interface check the light colours.
- The variants the owner saw: https://claude.ai/artifact/CwKNifQbcmuSGjeN2h6u1f,
  variant A; the card of the theme, two small screens with their names, is
  variant A of https://claude.ai/artifact/NMYmwwtfutdAmM1ceCmPKB.

Rejected:

- **a warm light theme**, a paper ground with warm greys, and **a grey
  ground with white cards**: the owner chose the neutral one, the nearest
  to the IDE's light theme;
- **the theme of the system**, `prefers-color-scheme`: the owner's remark
  names two themes, dark as now and light;
- **the theme in the browser's storage**, apart from the other settings:
  one file holds the settings of gradus (entry 27).

**Decided since by the owner, on 2026-12-14, by a remark on the lesson's
theory: the tutor's diagrams.** The owner's remark: the tutor promised the
theory in depth — why the authors of the language made a thing so, how it
works inside, "in pictures" — and could draw nothing but diagrams of text,
for a picture of the Markdown was not drawn and HTML was text; might the
tutor draw as Claude's artifacts do. The tutor draws a simple picture as
SVG within its text; a mechanism better shown in motion is to be a page of
the lesson of its own, the owner's decision of the same day, whose shape is
still to be decided ("Open questions" of DESIGN.md).

- **A block of code in the language `svg`**, of any case, is the picture
  it holds, drawn in the block's place wherever the tutor's Markdown is:
  the chat, the cards, the theory and the task of a lesson. The teacher's
  prompt says so, and how to draw: one whole SVG, a `viewBox`, a `<title>`
  that names it, shapes, paths, markers and text.
- **The browser draws it as an image**: an `<img>` of an address `data:`
  the page makes of the block's text. A browser draws an image of SVG in
  its secure mode — no script runs and nothing outside the picture is
  loaded —, so the picture reaches neither the network nor gradus's page.
  The policy of the page gains `img-src 'self' data:`. A picture by its
  address, `![…](…)`, is still not drawn, and HTML is still text.
- **A picture opened on its own**, in a tab of its own — the browser's
  «Open image in new tab» —, is a document, not an image: what could act
  there is taken out of the picture before its address is made — the
  elements `script`, `foreignObject`, `iframe`, `object` and `embed`, every
  attribute `on…`, an `href` not to an id of its own, and CSS that reaches
  outside: a `url()` not to an id of its own, an `@import`, an escape. An
  address `data:` opened so is of an opaque origin, never gradus's, where
  an address `blob:` would be of gradus's origin, the page's own policy
  its only guard, and that only in a browser that gives it to the blob.
- **What is read first**: the block's text is read by the browser's
  `DOMParser` as SVG; XML with no error whose root is an element `svg` is a
  picture. An `svg` with no namespace, as HTML writes it inline, is given
  SVG's on its root, and XLink's if it uses it, with which an image draws
  it. Anything else is drawn as the block of code it is, so that the
  model's mistake is seen, and so is a picture the browser cannot draw;
  but while the message is written and the picture is not whole yet, a
  line says that it is being drawn, in place of the code that grows. An
  entity of HTML, `&nbsp;`, is no XML: the prompt asks for the character.
- **Its size**: as wide as the text at most, its height by its own
  proportions; one that sets no width in pixels of its own — none, a
  percentage, `auto` — is as wide as the text. Its box has its
  proportions, by its `viewBox`, before the image is drawn, so that the
  text after it, and the end of the chat the learner follows, do not move.
- **Its name**, for a reader of the screen, is its `<title>`, else a word
  of the interface, «Схема».
- **Its colours are the model's own**, the owner's decision: no palette of
  gradus's is imposed. The prompt tells the model that the page may be dark
  or light, and that a picture may have a ground of its own.
- **The theory of a lesson** holds 32 KiB, not 16: a picture is 3 to 8 KiB
  of text, and two or three with their words did not fit.

Rejected:

- **Claude's own artifacts**: a service of claude.ai — the lesson would
  leave the learner's machine, gradus would need the learner's sign-in to
  claude.ai, which it never handles, and Codex, an API and a local model
  have none; an engine runs with gradus's tools alone (entry 27);
- **diagrams of text only**, as before: the owner wants pictures;
- **Mermaid**: a dependency of dozens of packages and hundreds of
  kilobytes, which puts its SVG in by `innerHTML`, and draws only the kinds
  of diagram it knows;
- **SVG drawn as elements of React by gradus's own list** of elements and
  attributes: a list of everything a picture may hold, to write and to
  keep, where the browser's mode of an image gives the same with a short
  list of what is taken out;
- **an address `blob:`**, the first build: opened in a tab of its own, it
  is a document of gradus's origin (above);
- **a file `.svg` in the lesson's folder, shown in the IDE**: the picture
  away from the theory, in another area of the lesson, and code-server
  opens an SVG as text;
- **a palette of gradus's**, the model naming colours the theme fills in:
  the owner left the colours to the model.

**Decided since by the owner, on 2026-12-14, by the same remark: the page of
a lesson.** A mechanism better shown in motion — goroutines moving between
the queues of the scheduler, a goroutine parked on a channel — is a page the
tutor writes, as Claude's artifacts are: its own HTML, with its picture, its
style and its script, in steps or in motion. A simple picture stays SVG in
the text, above. The variants the owner saw:
https://claude.ai/artifact/CC3dPgWAWp2W9nwFwUN7VB.

- **The tutor makes it by a tool of its own**, `show_page`, with a `title`
  and the page's `html`, whole, at any moment of an open lesson — at its
  opening, or on the learner's question in the chat. With no lesson open it
  is refused. The page is the lesson's: its result names the lesson's
  folder, which is that lesson's alone, as a verdict's does (entry 32). A
  page sent again under the same title takes the earlier one's place; both
  stay in the journal.
- **Its bound is 64 KiB** of HTML, in bytes: a page of steps with its SVG
  and its script is 8 to 25 KiB. In the context of the calls after it the
  `html` is left out wherever the call is given, a mark of gradus's in its
  place, as the theory of a shortened lesson (entry 33): the tutor sees the
  title, and to change a page it sends the page again.
- **Where the learner sees it**: an area of the lesson of its own (entry
  35, "Decided since by the owner, on 2026-12-14, by the page of a
  lesson"), and a card in the chat that opens it.
- **gradus serves it at an address of its own**, `/pages/{id}/{seq}`, the
  seq of the tool's call, only a call whose result did not fail, and only
  to a frame, as the browser's `Sec-Fetch-Dest: iframe` says, with
  headers of its own in place of the page's: `Content-Type: text/html`;
  the policy `sandbox allow-scripts; default-src 'none'; script-src
  'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src
  data:; webrtc 'block'; frame-ancestors 'self'`; `Referrer-Policy:
  no-referrer`. The policy's `sandbox` gives the document an opaque
  origin, never gradus's, though it comes from gradus's port; its
  `default-src 'none'` loads nothing and connects nowhere, the network or
  gradus's API, and lets the page no frame of an address and no worker.
  The page's script and style are its own, within it. Its address in the
  frame holds a key of that page alone, by which it can load itself anew
  (entry 46).
- **The frame** in the lesson is an iframe of that address with
  `sandbox="allow-scripts"` — no same origin, no popups, no forms, no
  navigation of the page around it — and `referrerpolicy="no-referrer"`.
  A frame sent elsewhere by its own script is held by the policy of
  gradus's page, whose `default-src 'self'` is its `frame-src`: the frame
  goes to no address of the network.
- **Opened in a tab of its own** — the card of a page of a lesson closed
  since —, the same address gives gradus's own frame of the page, a
  document of a few lines whose policy, `default-src 'none'; frame-src
  'self'`, holds the page's navigation to gradus's address, as the
  lesson's does: the page itself at the top of a tab could send itself to
  any address, which no policy of its own forbids. A browser that sends no
  `Sec-Fetch-Dest` gets that frame too, and its frame, which asks with
  `?framed`, the page.
- **WebRTC** is the one way to the network the policy does not close in
  Chromium: it does not know `webrtc 'block'` yet (Chromium 159 says
  "Unrecognized Content-Security-Policy directive"), which is in the
  policy for the day it does. Until then gradus puts a script of its own
  at the head of the page, after its doctype if it has one — past a mark of
  the order of bytes and comments —, that removes `RTCPeerConnection`,
  `RTCDataChannel` and their kin before the page's own script runs.
- **Its colours are the model's**, as a picture's: the frame has no ground
  of gradus's, and the teacher's prompt says that the page sets its own.

Rejected:

- **the page in the theory, in its place**, a frame as wide as the text:
  too narrow for motion, its height to be told by the page, and no page
  made on a question in the chat;
- **a card in the chat that opens the page over the lesson**: the window
  hides the theory and the tasks, and the page has no place in the lesson;
- **a field of `start_lesson`**: one page, made only as the lesson opens;
- **a file of the lesson's folder**, written by `write_file`: no part of the
  journal, and beside the learner's code, in the IDE and in what
  «Проверить» hands in;
- **an iframe of `srcdoc`, or of an address `data:`**: either document takes
  the policy of gradus's page, which allows no script of the page's own, so
  the page would not run; and allowing it there would allow it in gradus's
  page.

**Not covered, and known.** A page that makes a frame of its own with no
address — `srcdoc` or `about:blank`, which no `frame-src` governs —
finds WebRTC in that frame, which gradus's script never reached, and may
send STUN to any host; the review of the task found it, and a probe in
Chromium confirmed it. Nothing of the learner's is within the page's reach
— no file, no API of gradus, no storage, no cookie —, so what such a page
could send is its own; it is a page the learner's own model wrote, not
another site's. Closed by `webrtc 'block'` once Chromium knows it: a
frame the page makes takes its policy.

**Accepted by the owner, on 2026-12-23**: the risk just named stays open
until then. The directive is in the page's policy already and begins to hold
by itself, with no change of gradus, in the first Chromium that knows it;
gradus's script stays till that day. What brings the question back: a
Chromium that knows `webrtc 'block'`. The probe of the page's sandbox is
then run again, and the script goes if a frame of the page's own finds no
WebRTC and the directive does all the script did.

**Amended by entry 41** (2026-12-16): the chat highlights a block of code
by the language the block names, any language TanStack Highlight has,
loaded when a block asks for it, not Go and shell alone. The page of a kit
shows the kit's own description of its environment: Markdown, drawn as the
tutor's words, or HTML, in a sandbox as a page of a lesson, with the theme
and the colours of the interface.

**Decided since by the owner, on 2026-12-16, when the highlighting of any
language was planned.** It replaces, of the decision of 2026-12-14 above,
the two languages, the guess and the build that takes none of the
languages of highlight.js:

- **All the library's languages are one chunk**, and its core another,
  loaded together once, when the first block that names a language is
  drawn: TanStack Highlight 1.2.12 has 75 languages, about 27 KB gzipped
  together, 1 to 1.5 KB each, and its core 2 KB. The first screen loads
  neither. A block is drawn as it is until they come, and stays so if they
  cannot be had, until the next block's load succeeds.
- **The names are the library's**: its name of a language or an alias of
  it, in any case — `rs`, `py`, `typescript`, `golang`, `sh` —, by its own
  `normalizeLanguage`. gradus holds no list of languages, of kits or of
  the library.
- **One language the library has not, Lean, gradus defines itself** (since
  2026-12-23, by the agent), `lean` or `lean4`, by the library's own
  `defineLanguage`, in `web/src/lean.ts`, a chunk of 2 KB gzipped loaded with
  the library's. It marks what the IDE of the Lean kit marks: comments,
  one within another too, strings, numbers, attributes, the words of the
  language and the name a definition gives; and the tactics, by a list of
  their names, only where a tactic may begin, since `left` or `use` is a name
  elsewhere — the IDE marks them by Lean's server. It is there until the
  library has a Lean: a test fails then, and the definition goes. Rejected:
  **another library** for one language; **the grammar of the extension**
  of the IDE, of TextMate, which needs an engine of its own.
- **A block that names no language is drawn plain**, in the courses begun
  too, and so is one the library does not know or names `text`; neither,
  nor `console`, loads the chunks. The guess
  of Go and of the shell is gone: it was the knowledge of one kit in the
  interface, which entry 41 takes out of it. The model is told so by the
  teacher's prompt; "only the prompt", rejected on 2026-12-14, is taken
  for that reason.
- **A block named `console` is drawn plain**, gradus's one rule over the
  library's names: the library takes `console` for the shell, and a
  transcript of commands with their output would have the first word of
  each line of output drawn as a command.
- **The classes the new languages give take the IDE's colours**, of
  «Default Dark Modern» and «Default Light Modern»: a tag `#569cd6` and
  `#800000`, an attribute — of markup, or of Rust, `#[derive]` — `#9cdcfe`
  and `#e50000`, a selector of CSS `#d7ba7d` and `#800000`, a heading of
  Markdown or of TOML in bold `#569cd6` and `#800000`, code within its line
  `#ce9178` and `#800000`, a link underlined; a line of a diff added in the
  colour of a number, one removed in that of a string, the head of a hunk
  in that of a keyword. A property keeps the colour of the text: the
  library gives a field of Go, which the decision of 2026-12-14 left so, and
  a key of JSON or of YAML one class.
- **The license**: the build now takes the forty languages whose
  vocabularies come from highlight.js, so NOTICE gives the package's
  `NOTICE.md`, with the BSD-3-Clause of highlight.js, after its MIT:
  `just notice` takes the files `NOTICE*` beside the license of an npm
  package and of a Go library. No other npm package that ships with gradus
  has one; of the Go libraries, `go.yaml.in/yaml/v3` has the `NOTICE` of
  its Apache-2.0 part, which NOTICE lacked until then.

Rejected:

- **a chunk for each language**, by a table of the library's 75 names and
  their aliases in gradus, held to the library by a test: a list of
  languages in the interface, and a block of Markdown or of HTML would
  highlight the languages within it only if they were loaded already;
- **a chunk for each language by `import.meta.glob`** over the library's
  files in `node_modules/`: a path into `node_modules/`, and an alias,
  `rs` or `sh`, is no file's name, so it would load every language to
  learn the aliases;
- **the guess kept**: the knowledge of Go in the interface;
- **`console` as the library takes it**: the output of a transcript drawn
  as commands;
- **the new classes in the colour of the text**: tags, a diff and
  Markdown not highlighted.

**Decided since, on 2026-12-23: the formulas of the tutor's text.** The
owner chose Temml and allowed the dependency; the rest is by the
orchestrator of the epic, at the owner's word. LaTeX in the tutor's words is
drawn as formulas, in the chat, the theory, the tasks and wherever else the
tutor's Markdown is, by **Temml**, `temml` 0.14.1 (MIT, no package of its
own), which makes MathML, drawn by the browser itself:

- **A chunk of its own**, 61 KB gzipped with 1 KB of its look, loaded once,
  when the first formula is drawn. Until it comes, when it cannot be had,
  and for LaTeX Temml does not read, the formula is its source.
- **What is a formula**: `$…$` and `\(…\)` within a line, `$$…$$`, and
  `\[…\]` on lines of its own; never in code. A dollar is also money and the
  shell's, so a pair of them holds a formula only when no space is inside
  its marks, no Latin letter, digit or underscore stands before the first or
  after the last — but for an ending, `$n$th` —, and it is not an amount
  with a word somewhere after it: `$5 and $10`, `$5/month or 10$`,
  `$HOME/bin:$PATH` and `$1,$2` stay text. So does a sentence between two `$$`,
  the shell's number of its process or a dollar of make: words in it, no sign of
  LaTeX and no operator, and a space or a mark of a sentence at an end of it;
  on lines of their own the two hold a formula of whatever is there. An empty line ends the search for
  the end of `$$`; words after it on its line go on as the paragraph's.
- **Elements, no HTML of a string**, as the rest of the text. Temml is told
  to trust nothing: LaTeX that asks for a link, a picture, a class or a
  style is its source; a label takes no id and a reference no link; a
  macro lives in its own formula; a size is bounded.
- **While the model writes**, a formula closed is drawn, and one on lines of
  its own not closed yet is its source, none of its signs taken for the
  Markdown's. It stays the element it was as the text goes on.
- **A long formula**: one on its own scrolls sideways in its box, as a table;
  one within a line breaks after its signs, but in WebKit, and one that
  nothing breaks scrolls with its paragraph, its list or the title of its
  card.
- **The fonts are the system's**: Cambria Math, STIX Two Math, Noto Sans Math
  or another made for mathematics, and with none the text's own, plainer
  in its roots and integrals. Such a machine often lacks some alphabets of
  mathematics too — the slanted Greek, the bold slanted, the script, the
  Fraktur —, and the browser would draw their letters as empty boxes: gradus
  finds it out by the width of the letters, alphabet by alphabet, and gives
  the usual letters in that look.
- **The look is gradus's own**, `web/src/formula.css`: the rules of Temml's
  classes a lesson needs, without its font of script letters and its
  numbers of equations, which would count through all the messages. Its parts
  for Chromium, for Firefox and for WebKit differ, as their MathML does.
  WebKit stays the plainest: it strikes a single letter out by a line hard to
  see, and draws no angle of a phase.
- **The cards that ask**: the title and the options of a question draw their
  formulas, and no other Markdown.
- **The license**: Temml's one file holds two works under Apache-2.0,
  mhchem and physics, which its license does not name. `licenses.json`
  names them, in its list `embedded`, with their notices, for this version
  of Temml: `ci-web-licenses` fails on another until they are read anew.

Rejected: **KaTeX**, by the owner: it needs its styles and its fonts in the
binary; **a font of mathematics in the binary**, for the same reason, those
measured being hundreds of kilobytes; **Temml's own style sheet**, whose
names of STIX Chromium did not find, with a font and with counters.

## 25. Pages under a rail; the first screen asks what to learn and why — Accepted

Decided on 2026-12-07, for what the first screen to be built needs: the
start screen of the interface mockup, `Start.dc.html` of `draft/mockup/`.
The frame and the request were agreed with the mockup on 2026-12-06; the
first screen was chosen when its building was planned. Amended on
2026-12-20 by entry 41, "Decided in the task of the examples of courses":
the start screen takes a request in its address, `/?request=`, from an
example of a kit's page, and puts it into its field.

**Decision.**

- **The frame.** The interface is pages in the browser. On the left of every
  page is a rail of icons, each with its name as a tooltip on hover and on
  focus. The application's icon opens a panel with the same items in words
  and a list of recent courses, which the owner removed on 2026-12-13
  (below). The rail has no item to create a course, no search, no settings
  — until the owner's remark of 2026-12-14 (below) — and no profile. What
  its items lead to is not decided here. Every page but a lesson's: the
  owner took the rail off the lesson on 2026-12-13 (below, "Decided since by
  the owner, on 2026-12-13, by a remark on the lesson").
- **The first screen** is the start screen: the title «Чему хотите
  научиться?», one field for the request and examples of requests.
- **A request is a subject and a goal**: what the learner wants to learn and
  why. The field asks for both, «Опишите, что и зачем хотите изучить». The
  example the owner gave: a course of concurrency in Go from the basics to an
  advanced level.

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
README of the mockup, "What is open" and "Where the documents differ". On
2026-12-08 entry 28 decided the request and the dialog, and entry 29 the
finish, written down and confirmed, and the course's chat as a page.
On 2026-12-13 entry 36 decided «Наборы» as a page that only shows the
kits, without the button.

**Decided since by the owner, on 2026-12-08, when «Мои курсы» was built.**
«Мои курсы» of the rail and of the panel lead to the list of the courses, at
`/courses`; it is lit where the mockup lights it, on the list and on a
course's page. «Недавние» of the panel holds every course, as the list
orders them, each leading where the course opens, the one open lit. What
the list shows and where it departs from the mockup is in entry 26. The
sentences on «Недавние» are history: the decision of 2026-12-13 below
undid them.

**Decided since by the owner, on 2026-12-13.** The panel holds no
«Недавние»: the name «gradus», «Свернуть панель», «Мои курсы» and
«Наборы», and nothing else. The list of the recent courses held the same
courses as «Мои курсы», in the same order, and with no course a line that
said so: it repeated the page and added nothing. The courses are listed at
`/courses` alone, and the boards of the mockup draw the panel without the
list.

**Decided since by the owner, on 2026-12-13, by a remark on the lesson.**
The lesson's page, `/courses/{id}/lesson`, has no rail, and so no panel:
its top line, its IDE and the chat beside it take the window from its
left edge. The way back is the arrow of the lesson's top line, to the
course's page, and from there the rail leads on. Every other page keeps
the rail. The owner's remark: the lesson itself needs no menu on its
left. It is gradus's rail that goes; the bar of icons on the IDE's own
left, code-server's — the Explorer, the search, Source Control and the
rest —, is the IDE's and stays as it is. The boards of the lesson,
`Lesson.dc.html` and those of the states of the IDE, draw it so.

**Decided since by the owner, on 2026-12-14, by a remark on a scrolled
page.** The rail, and the panel when it is open, stay where they are while
the page scrolls beside them: at the top of the window and as tall as it.
The owner's remark, on the course's page scrolled to its route: the menu
stayed at the top of the page and could not be reached until the page was
scrolled back; it is to be a panel of its own that does not scroll. Of three
looks drawn for it, the owner chose the rail as it was, on the colour of the
page with no edge: only its behaviour changes. The window keeps the scroll,
as before. Where the window is so narrow that the page goes under the rail
or the panel, they scroll with the page, or they would cover it. In a window
lower than the rail itself, one zoomed far in, the rail scrolls with the
page too, or its last items could not be reached; the panel stays and
scrolls its own items. The boards of the mockup hold them so at their width.

**Decided since by the owner, on 2026-12-14, by a remark on the rail.** The
rail gains a fourth item, «Настройки», a gear, at its bottom, apart from
«Мои курсы» and «Наборы»; the panel has it at its bottom too, in words. It
leads to the settings of gradus, at `/settings`, and is lit on them. The
owner's remark: one more item of the menu, at the bottom left, the settings
of the application — for now the language of the interface, the theme, and
the model. The page holds the model since then (entry 27); the language and
the theme come to it by tasks of their own. Of two icons drawn, a gear and
sliders, the owner chose the gear; of three looks of the page — cards, as on
a kit's page; rows with the name on the left; sections of its own on the left
—, the cards. A window lower than the rail, 240 px with this item, scrolls the
rail with the page, as above. `Settings.dc.html` draws the page, and the
boards with the rail draw the item. The language of the interface came to
the page the same day (entry 24): a card under the model's, of the same
look, with English and Russian, each named in its own words, as two
segments, the one in use filled with the accent, a choice kept as soon as it
is made; `Settings.dc.html` draws it, Russian chosen. The theme came to it
the same day too (entry 24): a card under the language's, two small screens
of each theme's own colours with their names, «Тёмная» and «Светлая», the
one in use edged with the accent, a choice kept as soon as it is made, and a
line that the IDE of the lesson and the code in the chat take it too;
`Settings.dc.html` draws it, the dark chosen.

**Decided since by the owner, on 2026-12-14, by a remark on the open
panel.** The panel opened stays open on the page its item leads to, and
folded stays folded, until the learner folds or opens it again. The
owner's remark: moving between the items of the open menu closed it. Each
item loads a page of its own, and the panel was folded on each. Whether it
is open is kept in the browser's `localStorage`, as the width of the panel
beside the lesson (entry 35): a convenience of one browser, not a setting
of gradus. With nothing kept, or no storage to reach, the panel is folded,
as the boards draw every screen; the lesson's page has none, kept open or
not. A page opened with the panel takes no focus by itself, and a page the
browser brings back from its cache, by Back or Forward, reads the panel
again. In a window so narrow that the panel goes above the page, it stays
open there too until folded, and folded it stays folded: one action, as in
a wide window.

**Rejected.**

- One panel of three tabs, Lesson, Dialog and Route, next to the editor
  (entry 10): see "Why".
- Dropping the start screen and opening on «Мои курсы»: the recommendation
  of the mockup's README, "What is open", 1. The owner kept the start screen.
- A request of a subject alone, as `docs/DESIGN.md` had it: see "Why".
- «Недавние» in the panel with every course, as built on 2026-12-08: it
  repeated «Мои курсы», the same courses in the same order, and added
  nothing (the owner, 2026-12-13).
- The rail on the lesson's page, as built on 2026-12-10: the lesson itself
  needs no menu on its left, and its top line leads back to the course's
  page (the owner, 2026-12-13).
- The rail scrolling away with the page, as built until 2026-12-14: on a
  long page its items could not be reached (the owner, 2026-12-14).
- The page scrolling in a box of its own beside the rail, in place of the
  window: the course's chat follows the scroll of the window and holds its
  field to it, and the rail held to the window does the same with no change
  to them.
- The rail set apart from the page by an edge or by the panel's colour, the
  two other looks drawn for it on 2026-12-14: the owner kept the rail as it
  was.
- The panel folded on every page, as built until 2026-12-14: moving between
  its items closed it (the owner, 2026-12-14).
- Moving between the pages without loading them, by a router of the
  interface, to keep the panel: a change of every screen and of how each
  reads its data, for one state of the frame.
- The panel kept in `sessionStorage`, for one tab alone, or in
  `settings.json`: a new tab would open it folded, and a state of the frame
  is no setting of gradus, as the width of the panel beside the lesson is
  none.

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
  highlight; «Начать курс» muted, not amber, while the field is empty (entry
  30); the focus in the field once an example is chosen. The rest of the screen is compared whole. Each departure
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

**Decided since by the owner, on 2026-12-08, when the course's chat was
built:**

- **The chat is compared too**, against `Main.dc.html`, at its `$preview`,
  1440 × 1340: each screen at the size the mockup draws it at. Its states:
  the mockup's conversation — the request, the tutor's answer, the learner's
  message, the tutor's answer — with the field empty, and with a message
  typed in it.
- **The tutor is a stand-in API.** `tools/screens/tutor.mjs`, an
  OpenAI-compatible API on 127.0.0.1 with no package, answers the learner's
  first and second turns in the mockup's words, streamed in pieces. gradus is
  started against it with `-provider openai`, and with `-courses` in a
  temporary folder, removed after; the course is made from the start screen
  and the message typed in the chat, as a learner does. The code of the
  product is not changed for the comparison. Rejected: a stand-in `claude`
  on `PATH` — the comparison would hang on Claude Code's format and the check
  of its `init`, for the one line of the quota, which the tests of the
  screen in Chromium check instead.
- **The departures of the chat**, each seen in the conversation: «Мои курсы»
  and «Наборы» on the rail in the secondary colour, as on the start screen;
  the widgets and the ready replies not drawn, until the tools of the model
  bring them; the course's name the request, on one line (entry 28), a step
  over the mockup, since no style changes a text; «Отправить» muted while the
  field is empty, as «Начать курс» is. A departure may be a style or a step:
  each is left out in turn as before.

**Decided since by the owner, on 2026-12-08, when the cards of the widgets
were drawn:**

- **The tutor of the comparison calls tools.** On the learner's first turn
  it says the mockup's words and calls `ask_scale` with the mockup's topics
  and steps; on the second, the answer to the scale, it says a line of its
  own; on the third, the learner's message, it says the mockup's words and
  calls `draft_goal` and `offer_replies` with the mockup's goal and ready
  replies. The calls are streamed in the format's pieces, and gradus runs
  them in its own loop (entry 27). The scale is answered with the mockup's
  steps, as a learner moves its sliders.
- **The departures of the chat** are now: «Мои курсы» and «Наборы» on the
  rail; the tutor's answer to the scale, which the mockup leaves out — a
  scale sent calls the tutor (entry 29) —, a step that adds it; the line
  «Набор» of «Цель курса» not drawn while there are no kits (entry 29) — gone
  on 2026-12-16, when the card came to name the course's kit (entry 41) —; the
  subject of the goal as the course's name (entry 28), a step; the field at
  the bottom of the window, over the conversation, and the conversation
  followed to its end: the conversation is taller than the mockup's window,
  and gradus keeps its newest message and the field in sight, a style and a
  step — gone on 2026-12-14, when the example's request was shortened and the
  conversation came to fit the window —; «Отправить» muted while the field is empty. The widgets and the ready
  replies are no longer departures.

**Decided since by the owner, on 2026-12-08, when the course's page was
built:**

- **The course's page is compared too**, against `CourseHome.dc.html`, at its
  `$preview`, 1440 × 1060, in one state: the page of the course whose
  conversation the chat had, once its goal is confirmed. The tutor of the
  comparison answers the confirmation, its fourth turn, with a line of its own
  and a call of `change_route` that builds the mockup's route — its nodes,
  `sync.Cond` added from «sync: Mutex, WaitGroup», which the learner's words
  cover —, and the chat opens the page by itself, as it does for a learner.
- **The departures of the page**: «Мои курсы» and «Наборы» on the rail, as on
  the other screens, «Мои курсы» not lit; the subject of the goal as the
  course's name; the goal, «Цель:», its «зачем» as it is; the link «Чат с
  тьютором» under it; the block of the lesson before the first lesson —
  «Вы ещё не начинали», «Первый урок», «Тьютор выберет его по маршруту» —,
  «Продолжить урок» muted; the nodes the mockup draws «подтверждено делом»
  and «вы здесь» drawn as nodes ahead, and counted so, until the lesson and
  its verdict give them; a title too long for its node cut at its end, on
  one line — the mockup's titles fit in Inter, and two of them not in the
  system's font the comparison draws with —; «добавлен» on a node added from
  another; no arrow to the finish from a node another builds on; the finish
  with the abilities of the goal, one a line. Each is left out in turn as
  before.

**Decided since by the owner, on 2026-12-08, when «Мои курсы» was built:**

- **«Мои курсы» is compared too**, in both its states, each at the mockup's
  `$preview`, 1440 × 900: with no course, against `Courses.dc.html`; with
  courses, against `CourseList.dc.html`, the list and the panel open. The
  courses are two the comparison makes as a learner does: one from the
  example «Профилирование и ускорение кода на Go», whose goal is still
  settled in its chat, and after it the course of the chat's conversation,
  its goal confirmed and its route built.
- **Each screen is drawn by a gradus of its own**, with a folder of courses
  of its own, so that the courses one screen makes are not seen on another,
  and the list with no course has none. A state whose act draws the
  mockup's screen anew, the panel opened, takes the departures' steps after
  it. Before a snapshot the whole page is painted anew: once many changes
  were made to a page, Chrome drew an edge of the rail a shade otherwise,
  and not the same from one load to the next.
- **What the list shows**, decided with it: a card for each course, those
  changed last first, opening the course where it opens (entry 32). Its
  second line and its icon say where the course is: «Цель уточняется в
  чате» and the mockup's grey icon while the course has no route, «Вы ещё не
  начинали» and its amber icon once it has one, until the lesson gives the
  current node for «Вы здесь: «…»». «Новый курс» leads to the start screen,
  whose request creates a course (entry 28), while there is no dialog. The
  pinning, the search, the sorting and the menu of a course are not built:
  «В архив» and «Удалить» are not decided (the mockup's README, "What is
  open", 3). With no course, the points say «Короткая теория и сразу
  практика в вашем редакторе» (entry 31) and «Решения проверяются запуском,
  где это возможно» (entry 32).
- **The departures of «Мои курсы»**: «Наборы» on the rail and in the panel,
  as on the other screens, which now draw «Мои курсы» as the mockup does;
  with no course, the dialog «Новый курс» not there and the two points
  above; with courses, no search and no sorting, one grid of cards with no
  sections, no pinning and no menu, the two courses the comparison makes and
  not the mockup's three, their names the subject of the goal and the
  request (entry 28) and «Вы ещё не начинали». Each is left out in turn as
  before.

**Decided since by the owner, on 2026-12-08, when the lesson's screen was
built:**

- **The lesson is compared too**, against `Course.dc.html`, at its
  `$preview`, 1440 × 900, in two states: the lesson, and the chat hidden by
  «Чат». The tutor of the comparison answers the learner's «Продолжить
  урок», its fifth turn, with the mockup's words, a call of `start_lesson`
  with the mockup's node, theory and task, and calls of `write_file` with the
  files of the task — the mockup's `counter.go`, its test, `task.md` and a
  `go.mod` —; and the learner's question, the sixth, with the mockup's answer
  and ready replies. The whole path of the folder, which the comparison's
  temporary folder makes, is read from the route once the lesson is
  prepared, so a screen is prepared before the mockup is drawn.
- **The departures of the lesson**: «Наборы» on the rail; the subject of the
  goal as the course's name; the lesson's folder in place of the IDE and
  nothing in place of the terminal (entry 32), a step; «Проверить» and
  «Пропустить» muted until the check of a lesson is built; the chat held to
  the window, its conversation scrolled to its end in a box of its own and
  the field under it — in the system's font the conversation is taller than
  the mockup's window, and the screen's two columns scroll apart —, a step;
  «Отправить» muted while the field is empty. «Весь разговор», over the chat,
  is scrolled out of sight, and no departure draws it. Each is left out in
  turn as before.
- **The course's page and «Мои курсы» are drawn with the lesson**: each is
  compared once the mockup's lesson is opened. The departures of the block
  of the lesson before the first lesson, of «Продолжить урок» muted, of «вы
  здесь» drawn as a node ahead and of «Вы ещё не начинали» on the list
  leave; the nodes the mockup draws «подтверждено делом» stay drawn as nodes
  ahead, and are counted so, until the verdict gives them.

**Decided since by the owner, on 2026-12-09, when the check's screen was
built:**

- **The nodes of verdicts are the tutor's**: once the route is built, the
  tutor of the comparison opens a lesson on each node the mockup draws
  «подтверждено делом» — «Горутины и планировщик», «Каналы и select»,
  «context и отмена» — with a file of its task, and «Проверить» on the
  lesson's screen has it run `gofmt -l .` in the lesson's folder, in the
  sandbox, and give the verdict «верно» that names the run's id, read from
  its result; «Продолжить урок» of the screen asks for the next, and last
  for the mockup's lesson. The page then draws those nodes as the mockup
  does, and the departure that drew them as nodes ahead leaves. gofmt, not
  `go test`: it builds nothing, so the comparison stays fast. The
  comparison needs the sandbox of the OS: where there is none, the verdicts
  are refused or judged, and the page differs.
- **The departures** take «проверено на глаз» in the page's legend, after
  «подтверждено делом», a step; on the lesson, «Проверить» and «Пропустить»
  muted leaves — they are drawn as the mockup draws them —, and nothing in
  place of the terminal stays, before the lesson is first checked. A lesson
  checked is not compared: the mockup draws no verdict, and the output of a
  run is not the same from one run to the next; the browser's tests hold it.

**Decided since, on 2026-12-09, when the finish's screen was built** — the
answers and the departures the owner delegated in the session and confirms
at the end of the epic; each may be overturned:

- **The finish is compared too**, against the three boards of entry 34, each
  at its `$preview`, each by a gradus of its own: `FinishChat.dc.html`, 1440 ×
  1400, the proposal to confirm and «Ещё не готов» pressed, and, in a gradus
  whose finish was confirmed as it was prepared, the finish confirmed — «Подтвердить
  финиш» is pressed in the mockup alone —; `FinishHome.dc.html`, 1440 × 1440,
  the page at the finish; `FinishList.dc.html`, 1440 × 900, «Мои курсы» with
  the course at its finish and the course still in its chat.
- **The tutor of the comparison takes the course to the finish**: after the
  mockup's lesson and its question, «Проверить» on it; «Утечки горутин»
  opened and checked by a run; «Проектирование под ограничения» made a node
  by `change_route`, with «sync.Cond» marked `said`, opened and checked by
  reading, `runs: []`; the learner's message, which the first proposal of the
  finish answers in the mockup's words; «Ещё не готов» with the mockup's
  words sent, which a short lesson on «sync: Mutex, WaitGroup» answers; its
  «Проверить», which the verdict and the second proposal answer. The page
  then draws the board's route. The tutor counts the learner's turns of each
  course itself, by its request: a long course gives its older lessons in
  short (entry 33), without their «Проверить» and «Продолжить урок», so the
  messages of a call no longer count them.
- **The date of the finish** is the comparison's run: a departure that writes
  it over the board's. So that the departure departs whatever day the check
  runs — the boards say 9 December 2026 —, the screens of the confirmed finish
  are drawn in a time zone, `Etc/GMT+12` or `Etc/GMT-14`, 26 hours apart,
  where the day of the finish is not the 9th of December.
- **The departures of the chat at the finish**: the cards of the short
  lesson — «Урок · пройден» after the learner's message, «Вердикт · проверено
  запуском» with `gofmt -l .` and «код выхода 0» after the tutor's words —,
  which the board tells in words alone, while a lesson and a verdict are
  cards (entry 32), a step; the conversation before the first proposal, which
  the board leaves out: the learner's message it answers, drawn as the board
  draws the learner's, and above it, out of sight, a block as tall as the rest
  of the course's conversation in gradus, so that both are scrolled alike to
  their ends — scrolled otherwise, Chrome smooths a few corners a shade
  otherwise —, a step; the field at the bottom of the window and the
  conversation followed to its end, as in the chat; «Отправить» muted while
  the field is empty; with the finish confirmed, its date and time. The
  header and the rail are out of the window, and no departure draws them.
- **The departures of the page at the finish**: those of the course's page
  that its board does not draw already — «Наборы» on the rail, the subject of
  the goal as the course's name, the goal its «зачем» as it is, a title too
  long for its node cut at its end, no arrow to the finish from «Паттерны
  конкурентности», the finish with the abilities of the goal one a line, its
  check kept —; the heading of the card of the finish, the goal's «зачем» as
  it is; its date; its last line, «Курс открыт: можно повторять темы или
  поставить новую цель в чате с тьютором.» (entry 34). «Чат с тьютором»,
  «проверено на глаз» in the legend and «добавлен» are no longer departures
  there: the board draws them as gradus does.
- **The departures of «Мои курсы» at the finish**: those of «Мои курсы» with
  courses, in the list, and the date of the finish.

**Decided since by the owner, on 2026-12-09, by the frame of the lesson**
with the IDE (entry 35, "Decided since … by the frame of the lesson"): the
point of «Мои курсы» with no course «практика в вашем редакторе» is a
departure until the lesson's screen with the IDE is built, and ends then:
gradus says the mockup's «Короткая теория и сразу практика в IDE» again. The
boards of the lesson with the IDE take the place of `Course.dc.html` in the
comparison when that screen is built, with the workbench of the boards
drawn in place of the live IDE for the snapshot; until then
`Course.dc.html` is compared, as above. Built on 2026-12-10 (entry 35,
"What the lesson's screen chose"): the eight boards are compared, each
against the lesson in its state, and `Course.dc.html` no longer is; the
point on practice is the mockup's again, and that on the check stays a
departure. The departures of the lesson with the IDE, each a style or a
step over the board: those of the lesson above but the folder — «Наборы»
on the rail, the subject of the goal as the course's name, the chat held to
the window, «Отправить» muted —; the build of the eight steps of gradus's
Dockerfile, where the boards of the build draw nine; and the board's
workbench laid out a whole number of pixels wide, as the page of a frame
is.

**Ended since, on 2026-12-13, by the screens of entry 36**: «Наборы» on the
rail and in the panel is a link to the page of the kits, lit as the boards
light it, so the departures that drew it in the secondary colour with no
highlight, on every screen above, are gone. «Наборы» and the page of a kit
are compared with `Kits.dc.html` and `Kit.dc.html`, with no departure; the
page of a kit whose image is not built, which no board draws, against
`Kit.dc.html` with its chip drawn in the words of the mockup's README
([draft/mockup/README.md](../draft/mockup/README.md), "«Наборы»").

**Ended since, on 2026-12-14, by Delve in the image (entry 35, "The IDE
ready to debug")**: gradus's Dockerfile has nine steps, as the boards of
the build draw, so the departure of the eight steps is gone. The board of
the build fills its bar by three ninths, not by 33 %, as gradus does; the
step names the Go of gradus's Dockerfile, 1.27.5, the one departure left of
the build.

**Amended by entry 41** (2026-12-16): «Наборы» is compared with as many tiles
as `kits/` has, the board drawing them from the kits' files, and the
comparison names no kit but the one `Kit.dc.html` draws. The page of that
kit has one departure: the board's diagram of the environment put into a
frame of its own, as gradus frames the kit's description, since an edge drawn
in a frame differs by a shade from one drawn on the page (entry 41,
"Decided in the task of «Наборы»").

**Decided since, on 2026-12-23, when the places of waiting were taken in:**

- **The places where the learner waits for the tutor** (entry 39) are compared
  too, each a piece of a screen: against `Waiting.dc.html` the chat before the
  tutor's words, a turn with a picture it draws, the lesson's area before a
  lesson, a check in the tasks and on the lesson's card, and the dialog of a
  course being deleted; against `ChatKit.dc.html` the skeleton of a kit's card.
- **The tutor of the comparison holds a call.** A course begun with the words
  of one of them comes to a turn whose stream does not end until gradus stops.
  Each snapshot of a place has a course of its own, made through gradus's API a
  moment before it, so that none waits long enough for gradus to end the call,
  and none rests on the one before.
- **Every screen is drawn for a learner who asked for less motion.** Motion
  stopped as the snapshot is taken left a dot of the waiting a shade otherwise,
  by whether it still had a layer of its own.
- **The board follows gradus there**, not the other way round: it was drawn by
  hand around the motion, which is what the owner chose. The mockup's README
  lists what changed. Rejected: departures over the board, each a measure
  gradus has kept since; the motion alone compared, without what stands around
  it: a change of the screen around a place is what went unseen; a command that
  lets a held call go on: nothing in the comparison comes after one.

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
  settings — until 2026-12-14, below, when the page of the settings brought
  one.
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
  `--settings` with gradus's own alone, `--disable-slash-commands`,
  `--system-prompt`, `--no-session-persistence`, a limit of turns, no
  prompts for permission. It runs in an empty directory of gradus's own.
  Its `init` event is checked before the model's answer is taken: any tool
  or MCP server that is not gradus's stops the call, and so does any
  plugin but the built-in ones the check was written against, named one by
  one, since a plugin may bring hooks, which run commands without a tool
  call. The learner sees why the call stopped. Hooks of the user's and the
  project's settings are not loaded (`--setting-sources ""`); managed
  settings belong to whoever administers the machine and stay outside the
  lock. gradus accepts Claude Code from 2.1.331, the version probed, with
  no upper bound: the check of `init` is what holds a later one.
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
  Checked on 2026-12-08, on Claude Code 2.1.331 with `claude-opus-5-5`,
  through `tools/hostlog/` (`just proxy`), a proxy that logs the host of
  each tunnel and decrypts nothing, with no `NO_PROXY` or `ALL_PROXY` set:
  a course from its request to the goal confirmed, five calls, and two
  calls more reached `api.anthropic.com:443` alone, and the connections of
  Claude Code and of `gradus mcp`, taken every second, went nowhere but
  through the proxy. Codex is not checked, and that is accepted (below, on
  2026-12-23).
- **gradus never handles the learner's credentials** for Claude or another
  engine: it offers no sign-in to claude.ai, and does not read, store or pass
  on the files of `~/.claude` or of Codex's `~/.codex`, the keychain,
  `CLAUDE_CODE_OAUTH_TOKEN` or the output of `claude setup-token`. The
  learner signs in to the unmodified engine by its vendor's own flow.
- **The share of the subscription's window** that Claude Code reports in its
  stream (`rate_limit_event`) is shown to the learner beside the lesson's
  tokens, in the lesson's top line, and in the header of the course's chat:
  the share of the window nearest its limit, and under the pointer each
  window with its reset (entry 42, amended on 2026-12-17).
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
  It came back on 2026-12-14 with the page of the settings, below.
- Claude Code as the default only after its traffic is measured: the
  switches are documented, and the check by hand comes before the tutor is
  relied on.
- A fixed range of Claude Code versions: the learner updates Claude Code, not
  gradus, and the check of `init` refuses a release that loosens the lock.

**Decided since by the owner, on 2026-12-08, when the adapter of Claude Code
was built:**

- **The limits of a call**: 8 turns (`--max-turns 8`) and 5 minutes, after
  which Claude Code and every process of its group are killed. A call is
  stopped otherwise only when gradus stops: there is no button to stop it,
  and a tab closed does not end it.
  **Amended on 2026-12-23**, by the agent, the orchestrator of the epic
  deciding: 12 turns, not 8, and one number for every provider — Claude
  Code's `--max-turns`, the calls of tools of Codex, the requests of an
  API's loop —, which a test holds them to, and the prompt to it. Of six
  lessons of a probe of 2026-12-22 four took 8 calls of tools, the most the
  prompt told of. On the new limit, on Claude Code 2.1.354 and
  `claude-opus-5-6`, four lessons took 2, 6, 8 and 11 calls: the two
  ordinary ones 2 and 6, those asked for as large ones 8 — five files, a
  page and a note — and 11 — seven files of three packages, a run, a change
  of the route and a note —, which Codex under a limit of 8 stops at the
  ninth. The minutes stay 5: those lessons took 39 to 196 seconds and the
  longest in the journals before them 161, a draft of a kit 206, nearly all
  of it the model writing, some 130 tokens a second, so 5 minutes hold
  about 39 000 tokens, and the largest lesson wrote 25 600. A model several
  times slower meets the minutes first, whatever the turns. `--max-turns`
  counts the model's requests, not its calls: five calls in one message are
  one turn, checked by hand, and the lesson of 11 calls was 5 requests;
  Codex's limit is the stricter one, each call counted. Rejected:
  `write_file` of several files in a call, as `write_kit` is, which changes
  the tool of every lesson to save calls the new limit has; it stays the
  way back if lessons reach 12.
- **The empty directory** is a new temporary one for every call, `0700`,
  removed after it: above it lie only the folder of the call, the system's
  temporary folder and the root, with no settings, MCP servers or
  instructions of a project.
- **The system prompt** goes by `--system-prompt-file`, from a file in the
  folder of the call beside the empty directory, not by `--system-prompt`:
  an argument is limited in length and seen by every process of the
  machine. The conversation goes on stdin, one turn on a line as JSON, so
  that no text of a turn passes for another turn.
- **The environment** grows by what the learner's machine may need to reach
  the provider, each passed unchanged and never read: the locale (`LANG`,
  `LC_*`), the proxy (`HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY`, `ALL_PROXY`,
  in both cases), the certificates (`NODE_EXTRA_CA_CERTS`,
  `SSL_CERT_FILE`), `TMPDIR`, `USER` and `LOGNAME`. The proxy is also how
  the traffic of an engine is checked by hand. Nothing else passes, a
  variable of `ANTHROPIC_*` or `CLAUDE_CODE_*` least of all.
- **The version** is read from `claude_code_version` of the `init` event,
  so a call starts one process. `claude --version` is asked only when Claude
  Code ends before its `init`, as a release older than gradus's flags does,
  to tell the learner to update it.
- **The built-in plugins** the check of `init` takes, each named and from
  `@builtin`: `cc-plugin-agents-md`, `cc-plugin-plugin-authoring` and
  `cc-plugin-privacy`, as Claude Code 2.1.331 lists them. With no tool of
  gradus yet, the check takes no tool and no MCP server; gradus's own come
  with the change that brings its first tool.
  **Amended on 2026-12-22**: Claude Code 2.1.354 loads three more, and every
  call was stopped at the first of them. The check takes them too, each named
  and from `@builtin`; what each does is its own description:
  - `cc-plugin-flag-gate` "limits $.flag.value to built-in and official
    plugins";
  - `cc-plugin-flag` "pins every $.flag.value read but a live one to its first
    answer for the session";
  - `cc-plugin-verbs` is the words of the spinner and of the end of a turn.

  They were examined under gradus's own switches. `claude plugin details`
  counts no skill, agent, hook, MCP server or LSP server in any of the three.
  The `init` event of a call locked by gradus's flags lists the six plugins
  and no other, gradus's tools alone, its one server, and no skill and no
  slash command, as on 2.1.331. A call of the first turn of a course, with
  `claude-opus-5-6`, was answered with three calls of gradus's tools and
  reached `api.anthropic.com:443` alone through `tools/hostlog`.
  `cc-plugin-telemetry` is not taken: without the switches `claude plugin
  list` shows it enabled, with them it is not listed and `init` does not
  name it, so a call that shows it is one whose switches did not hold. The
  least version stays 2.1.331.
- **No other session speaks to the model of a call**, added on 2026-12-22.
  Claude Code opens a socket for each of its processes, a `claude -p` too, by
  which the other sessions of the same user of the machine send it messages,
  and gives them to its model between the calls of tools
  ([Cross-session messaging](https://code.claude.com/docs/en/cross-session-messaging)).
  gradus passes `--settings '{"crossSessionInbound":"refuse"}'`, which drops
  them; a `refuse` of the learner's own settings is not read, since
  `--setting-sources ""` leaves them out. Probed on 2.1.354 with a second
  session that sent a line to a call of gradus waiting for a tool: without
  the setting the model quoted the line and its sender, with it the model said
  nothing had come, and the `init` event was the same. 2.1.331 has the
  socket too and answers with the setting. The sender is not told of the
  refusal. The socket's file, in `/tmp/cc-socks/`, is left after a call: it
  is Claude Code's own, and gradus does not clean it.

**Decided since by the owner, on 2026-12-08, when the first adapter of an
API was built:**

- **The flags**: `-provider claude-code|openai`, `claude-code` by default;
  `-base-url`, by default `https://api.openai.com/v1`; `-model`, which an
  API needs, since a model's name in the code ages. `-base-url` and `-model`
  with Claude Code are refused — `-model` taken since 2026-12-14, below.
  The adapter of Anthropic's messages adds `anthropic`, a task of its own.
  gradus prints, when it starts, what the model is called through: the
  provider, the model, the base URL, and
  whether a key is given — never the key.
- **The key** comes from `GRADUS_API_KEY`, one variable for whichever API a
  run calls, so that a key goes only to the base URL of that run. With none,
  the requests carry no key, as a local model needs. A key is not sent over
  plain `http` to a host other than this machine: gradus refuses to start.
  Nor is it sent anywhere but to the base URL: an adapter follows no
  redirect, and a base URL with a name or a password, a query or a fragment
  is refused. What a server says is written into the journal and onto the
  terminal with the key, if it echoed it, redacted.
  Rejected: a variable for each format, `GRADUS_OPENAI_API_KEY` and its
  like — a key of OpenAI would go to OpenRouter or to any base URL of that
  format; the vendors' own `OPENAI_API_KEY` and `ANTHROPIC_API_KEY` — set
  for other programs, and the latter is what an engine must not be given.
- **The conversation in an API's messages.** Each learner's turn opens with
  a line of its time; a tutor's turn is its text alone, so that the model
  does not take to writing the time into its own. Turns of one role in a
  row — a learner who wrote again after a call that failed — are one
  message, each part with its time: Anthropic's format and the chat
  templates of some local models take only roles that alternate. Today's
  date, and how the times are given, close the system prompt.
- **A call of an API** has the engine's time limit, 5 minutes. No limit of
  tokens is sent to an OpenAI-compatible API: OpenAI has replaced
  `max_tokens`, and a local runtime keeps its own. An answer cut off by a
  limit of length, or stopped for another reason than its end, is written
  and the call ends `failed`; a stream cut off before its end writes no
  message. Until gradus gives the model a tool, a call is one request: the
  limit of turns of gradus's own loop comes with the first tool.

**Decided since by the owner, on 2026-12-08, when the adapter of Anthropic's
messages was built:**

- **The flag** `-provider anthropic`. Its base URL is the address before
  `/v1/messages`, without `/v1`, as Anthropic's SDKs and the local
  runtimes' documents name it: by default `https://api.anthropic.com`,
  Ollama's `http://localhost:11434`. A base URL that ends in `/v1` or in
  `/v1/messages` is refused when gradus starts, with the address to give
  instead: it would be called past the endpoint and answer only "not
  found". Rejected: `/v1`
  in the base URL, as the OpenAI-compatible format has it — the same flag
  for both formats, but not the address the learner is given by Anthropic
  or Ollama.
- **The request**: the key in `x-api-key`, never in `Authorization`;
  `anthropic-version: 2026-10-21`, the current version, which the request
  meets alike on the earlier one, since gradus sends no parameter of
  sampling; `max_tokens` 16000 — since 2026-12-23 64000 to Anthropic's own
  API, below —, which the format requires: room for the
  thinking of today's models, which counts against it and cannot be
  switched off on some, and for a short turn of the tutor, well below what
  any current model allows. Rejected then: 64000, which Anthropic advises for a
  stream, but a new key's limits may be measured by it; 8192, which a
  model's thinking may spend before the answer. The call's 5 minutes, not
  the tokens, bound a long turn: at the speed of a large model, 16000
  tokens take about as long, and a turn that thinks that much ends
  `timeout`. A model that stops at its limit before any text is told so,
  not as an answer with no text.
- **The stream**: the model from `message_start`, the text from the
  `text_delta` of `content_block_delta`, why it stopped from
  `message_delta`, the end at `message_stop`. Every other event — `ping`,
  the bounds of a block, a block of thinking, an event Anthropic adds
  later — is passed over, as Anthropic's versions ask. `end_turn` is an
  answer; `max_tokens` and any other reason, `refusal` among them, end the
  call `failed` with the message written, as with the OpenAI-compatible
  format.

**Amended on 2026-12-23** by the agent and the orchestrator of the work, after
a probe on Anthropic's API: **`max_tokens` is 64000 to Anthropic's own API**,
the base URL by default, and stays 16000 to another server of the format. A
kit of the learner's own did not fit in 16000 (entry 45). By Anthropic's
documentation, read that day, each model its API serves gives at least 64
thousand tokens in an answer, `claude-opus-5-6` 128 thousand; a limit of
output tokens a minute counts those generated, not `max_tokens`, so the
reason 64000 was rejected for does not hold; and a large `max_tokens` asks for
a stream, which gradus reads always. The call's 5 minutes end a long answer
first: at the 120 tokens a second measured, about 36 thousand. Rejected:
**64000 to every server** — a local model's whole context may be shorter, and a
server may refuse such a request —; **128000** — not every model of the API
allows it, and the time ends the answer long before.

**Decided since by the owner, on 2026-12-08, when the tools of an API were
built:**

- **The loop of an API**: a call makes 8 requests at most — 12 since
  2026-12-23, above —, one a turn of
  the model, as many as an engine's turns. A turn that calls tools has its
  calls run and their results sent with the next request; a turn that calls
  none ends the call. If the last turn still calls tools, they are run —
  their results are in the journal, the widgets shown — and the call ends
  `turns`. Rejected: a limit of 4, which a model that a schema refuses
  twice may spend; 16, unlike the engine's.
- **Several calls in one turn** are all run, in the order the model gave
  them: for each, its `ToolUse`, its tool run, its `ToolResult`; all their
  results go in the next request, as both formats want. Nothing forbids
  them: `parallel_tool_calls` and `disable_parallel_tool_use` are not every
  provider's. Rejected: only the first call of a turn run and the rest
  refused — a rule of the code the model would spend turns on.
- **A call of a tool the request does not have** is given a result that
  refuses it and names the tools there are; the loop goes on.
- **A turn with no text after a turn of calls is an answer**: the widgets
  may be all the tutor has to say. A call that gave neither text nor a call
  is `failed`, as before. A text of spaces alone is no text: it is not
  written, and Anthropic's format would not take it back.
- **The calls of a turn stopped otherwise than at its end** — cut off at the
  limit of length, refused — are not run: an input cut off is no input. The
  text is written and the call ends `failed`, as before.
- **The ids.** Within a call, a call of a tool keeps the id the API gave it;
  one given none, or one a call of the conversation already has — a local
  runtime may do either, numbering the calls of each turn from the start —,
  is given `gradus_<turn>_<n>`. The journal keeps gradus's
  own, `t` and the `seq` (entry 29), under which the history of a later
  call gives the calls and their results back, in the messages of the
  format: the OpenAI-compatible `tool_calls` and a message `tool` for each
  result; Anthropic's `tool_use` and `tool_result`, with `is_error` for a
  refused input, the results before the learner's text. An input that is no
  JSON object is given back as `{}`.
- **The thinking of Anthropic's models** is given back within the call as it
  came, each block with its signature, in the order of the turn: today's
  models cannot switch it off, and a turn that called tools has to be given
  back whole. It is not written into the journal, and the history of a later
  call holds none. Rejected: keeping it in the journal — it is the
  provider's, bound to its model, and nothing gradus reads.
- **What a model of the OpenAI-compatible format thought** is given back
  within the call too, since 2026-12-23, by the agent, after the probe of a
  local model below. The format has no field for it, and a server names its
  own: `reasoning_content`, as llama.cpp and DeepSeek do, or `reasoning`.
  It goes back with the turn that called tools, under the name it came by,
  and to no server that gave none; a value that is no text is passed over. A
  server that refuses the field, as one that validates strictly may, is asked
  again without it, and given none from then on, as with `stream_options`.
  The journal and a later call hold none, as above. Before, the chat template
  of the model wrote the turn as one with an empty thought, and the server
  read the turn anew, not from its cache.
- **The tools** are sent as the format names them — `tools` of `function`s
  with `parameters`, or `tools` with `input_schema` —, each schema as it is,
  and not at all for a request with none.

**Decided since by the owner, on 2026-12-08, when gradus's tools reached
Claude Code:**

- **gradus's MCP server is gradus itself**, `gradus mcp`, which Claude Code
  starts over stdio: the binary's own path, from `os.Executable`, in a
  configuration written for the call, `mcp.json`, `0600`, in the folder of
  the call beside the system prompt, outside the empty directory Claude Code
  runs in. The server is named `gradus` there, and serves the chat's tools,
  each schema as it is, with the same `Run` as an API's loop: their input is
  checked by gradus's own check, not the SDK's, and a refused input is a
  result with `isError`, not a fault of the protocol. It lives in Claude
  Code's group of processes and is killed with it. The server's process is
  given Claude Code's environment, which gradus chose. Rejected: HTTP on
  127.0.0.1 — a port that every process of the machine can reach, the
  engine's proxy variables, which may send a request to 127.0.0.1 through
  the proxy, and a server to keep alive for each call; a relay from stdio to
  a socket served inside gradus — two parts for one.
- **The flags of a call with tools** add `--mcp-config` with that file and
  `--allowedTools` naming each tool, `mcp__gradus__<tool>`, joined by
  commas; `--tools ""` and `--strict-mcp-config` stay. A call with no tools
  is given neither, as before.
- **The check of `init`** for a call with tools: the model's tools are
  exactly `mcp__gradus__<tool>` for each tool of the request, none more and
  none fewer; the MCP servers are exactly one, `gradus`, `connected`. Any
  other tool, any other server, gradus's server missing, listed twice or in
  another state stops the call, `locked`, with the reason: a server that
  serves other tools than the request's, such as a gradus replaced on disk
  while it runs, among them. A call with no tools still takes no tool and no
  server. A call with tools and no command of the server starts nothing.
- **The calls and their results** come from the stream: each `tool_use`
  block of a message of the model is `ToolUse`, its text before it given
  first as its own message, by the name without `mcp__gradus__`; each
  `tool_result` block of a message of the user's side is `ToolResult`, under
  the id of its call, its text — the content as a text, or its text blocks,
  a line each — and `is_error` as whether it failed. The adapter makes up no
  result: a call left without one fails the call of the model (entry 29). A
  text of spaces alone is no message, and a call that gave neither a message
  nor a call of a tool ends `failed`, as with an API.
- **The history in the prompt** gives a call of a tool and its result as
  turns, one line of JSON each, as the texts are: the tutor's
  `{"tool": {"id", "name", "input"}}`, by gradus's id, `t` and the `seq`, and
  by the name the model knows the tool by, `mcp__gradus__<tool>`; gradus's
  `{"result": {"id", "text", "failed"}}`. An input that is no JSON object is
  given as `{}`, as with an API.

**Decided since by the owner, on 2026-12-08, when the adapter of Codex was
built,** on the probe of PROVIDERS.md, "The probe": Codex can be locked to
gradus's tools, less tightly than Claude Code, and is built.

- **The flag** `-provider codex`, which needs `-model`, OpenAI's name of the
  model: gradus describes the model to Codex itself, below, and a model's
  name in the code ages. `-base-url` with Codex is refused. gradus accepts
  Codex from 0.174.0, the version probed, with no upper bound.
- **The start**: `codex exec --json --ephemeral --skip-git-repo-check
  --ignore-user-config --ignore-rules --strict-config --sandbox read-only
  -m <model> -`, the prompt on stdin as Claude Code's is, one process a call
  in an empty directory of its own, as Claude Code's. Its configuration is
  given by `-c`: `approval_policy="never"`, `web_search="disabled"`, the
  system prompt by `model_instructions_file`, the catalog below by
  `model_catalog_json`, `include_permissions_instructions`,
  `include_apps_instructions`, `include_collaboration_mode_instructions` and
  `include_environment_context` false, `project_doc_max_bytes=0`, the
  bundled skills and their instructions off, `agents.enabled=false`, the
  question to the user off, `check_for_update_on_startup`,
  `analytics.enabled` and `feedback.enabled` false, and `sqlite_home` and
  `log_dir` in the folder of the call, so that its databases and logs stay
  out of `CODEX_HOME`. The features of the shell, sessions of commands,
  goals, agents, apps, plugins, hooks, memories, images, the browser, the
  computer, the suggestion of tools, sleeping, the installing of skills'
  servers, the snapshot of the shell and the dependencies of the workspace
  are given to `--disable` by name. `--strict-config` and `--disable` fail
  on a name Codex does not know, so a release that renames a switch refuses
  the call instead of leaving it on.
- **A catalog of the model of gradus's own**, written for each call: the one
  model, with the fields Codex requires, its shell `disabled`, no tool a
  model may try, and none of `apply_patch_tool_type` and `tool_mode`, which
  give the model the tool that edits files and the mode of `exec`. Codex has
  no key of its configuration for either. A field a later release adds takes
  Codex's default. Rejected: Codex's own catalog with those fields removed —
  a field a later release adds to it could give the model a tool.
- **gradus's MCP server** is `mcp_servers.gradus`: `gradus mcp`, as with
  Claude Code, `required`, `enabled_tools` naming the request's tools and
  `default_tools_approval_mode="approve"`, without which Codex refuses every
  call under `approval_policy="never"`. A call with no tools is given no
  server.
- **What the model is given besides gradus's tools**, which nothing in Codex
  switches off and the owner accepts: Codex's three tools of MCP resources,
  `list_mcp_resources`, `list_mcp_resource_templates` and
  `read_mcp_resource`, which reach only gradus's server, which serves none;
  and the learner's own `AGENTS.md`, or `AGENTS.override.md`, of
  `CODEX_HOME`, which Codex always adds to the prompt and gradus never reads.
  Rejected: a `CODEX_HOME` of gradus's own, which leaves those files out —
  the learner would sign in to Codex a second time, and the credentials
  would lie in a folder gradus chose, against "never handles the learner's
  credentials".
- **The check, in place of `init`**, which Codex has not: its version is
  asked, `codex --version`, before every call, and an older one, or one gradus
  cannot read, refuses it; and the stream is watched — any item but a
  message of the model, its reasoning, a warning of Codex's own and a call of
  a tool of the request on gradus's server, such as a command, a change of
  files or a search, stops the call, `locked`, and kills Codex's group of
  processes. Codex's three tools of resources are allowed, count toward the
  calls below, and are neither written nor given back. What a release gives
  the model without its being used is not seen. A pre-release of 0.174.0
  is older than it.
- **The limit of turns**: `codex exec` has none. gradus allows 8 calls of
  tools, 12 since 2026-12-23, above: the next one stops the call, `turns`, before its `ToolUse` is written.
  The time limit is the engine's, 5 minutes.
- **The environment** passes `PATH`, `HOME`, `CODEX_HOME`, the locale, the
  proxy in both cases, `SSL_CERT_FILE`, `SSL_CERT_DIR`,
  `NODE_EXTRA_CA_CERTS` — npm installs Codex as a program of Node that
  starts it —, `TMPDIR`, `USER` and `LOGNAME`, unchanged and never read;
  not `OPENAI_API_KEY`, `CODEX_API_KEY` or `OPENAI_BASE_URL`. Codex's traffic
  is switched off by its configuration above, not by variables.
- **A turn refused for its sign-in**, `401 Unauthorized` in what Codex
  says, asks `codex login status`, with the switches of traffic and the
  folder of logs of a call, which checks Codex's own sign-in: gradus takes
  how it ended, never what it printed, which may name the account. An end
  with 1 is the learner not signed in. Another failure does not ask: the
  status ends with 1 for a `config.toml` it cannot read, too.
- **The stream** gives a message whole, as `Message`, with no `Delta`: Codex
  gives no pieces. A call of a tool is `ToolUse` when it starts and
  `ToolResult` when it is done, under Codex's id of it, a result `failed`
  for a refused input. Codex reports no share of the subscription.
- Rejected: **`codex app-server`**, which would give the model gradus's tools
  alone, as the client's, and the text in pieces — it is marked
  experimental, has no `--ignore-user-config`, and reads the learner's
  `config.toml` and starts its MCP servers.
- **Not checked on a real model**: the owner has no ChatGPT plan. What has
  not been seen is listed below, accepted on 2026-12-23.

**Not decided here.** Offering gradus to other learners with an engine
inside it is the Commercial Terms' case, "Can customers offer Claude Code in
their products?": below, accepted on 2026-12-23.

**Amended by entry 32**, on 2026-12-08. `gradus mcp` is started with the
folder of the course the call works in, written into the call's `mcp.json`
beside the command: the tools of the route and the lesson check what they are
given against the course. The server reads the course's journal once, when
it starts, reading only, and keeps what the call's tools did since in its
memory, which lives as long as the call. gradus alone writes the journal, as
before; the relay to a socket in gradus stays rejected. Its arguments,
`-course DIR -call N`, and why it reads the journal only up to the call's
start: entry 32, "Decided since … when the route was built".

**Amended by entry 35** (2026-12-09): what leaves the machine gains one
written exception, the build of the course's image — programs, not the
learner's data —, from `registry-1.docker.io`, `auth.docker.io`,
`production.cloudfront.docker.com`, `go.dev`, `dl.google.com`,
`open-vsx.org`, `openvsx.eclipsecontent.org`, `proxy.golang.org`,
`storage.googleapis.com`, `sum.golang.org` and `snapshot.debian.org`. While
a course works its container has no network.

**Decided since by the owner, on 2026-12-14, by a remark on the settings.**
The learner chooses the model on the page of the settings too, and the
choice is kept: the file of settings, rejected above, comes back. What
changed: the choice moved into the interface, which the owner asked for with
the settings of the application, and a choice made on a page is lost on the
next start unless it is written down; the flags kept nothing because a start
needed nothing kept.

- **What is chosen**: the provider — Claude Code, Codex, the
  OpenAI-compatible API, Anthropic's messages —, the model and, for an API,
  its base URL. **Claude Code takes a model too**, by `--model`; with none it
  asks Claude Code for its own, as before. The key of an API still comes from
  `GRADUS_API_KEY` alone, and still goes only to the API of the run's start —
  its provider at its base URL, the format's own where none is given —: a
  choice of the page for another API or another address is called with no
  key until gradus is started with it, so that a key set for one vendor
  never reaches another. The page says only whether the API kept is called
  with the key, never what it is, and no key is written anywhere.
- **The file** is `settings.json` in the folder of courses, beside the
  courses, which the list of the courses does not take for one; gradus alone
  writes it, whole, into a file beside it first and then in its place. It
  holds the language of the interface as well, since the same day (entry
  24), and its theme, since the same day too; a field it does not know, or a
  language or a theme the interface does not have, is refused, and a file with no provider leaves it
  Claude Code.
- **The flags of the model** — `-provider`, `-model`, `-base-url` — choose
  for that run alone and write nothing. Without them, gradus starts with the
  file's choice; with neither, Claude Code with its own model. The file is
  read at every start, flags or not, for the language and the theme,
  which no flag chooses: a file that cannot be read stops the start, and one whose choice
  cannot be called stops a start without the flags, each saying so. A
  language or a theme chosen on the page keeps the file's model, not the
  flags'.
- **The page wins over the flags**: a choice made on it is checked as the
  flags are, written, and used from the next call of the model on, for the
  rest of the run and the next ones; a call under way ends with the provider
  it began with, which its start in the journal names. gradus prints the new
  line of what the model is called through. A choice that cannot be called
  is refused with the field to blame and changes nothing.
- **The name of a model** given to an engine, an argument of its program, is
  letters, digits and `. _ : / @ + [ ] -`, a letter or a digit first, from
  the flags and from the page alike: an engine is never given a flag of its
  own in its place. An API takes the name in JSON, and refuses only one with
  a character of control.
- The page: entry 25, "Decided since … by a remark on the rail".
- Rejected: a choice of the model only within the provider the flags chose,
  which would leave the provider to the start; a choice that lives until the
  next start, which would keep no file but lose the page's choice; the
  language and the theme in the browser's storage, apart from the model: one
  file holds the settings of gradus.

**The calls of one turn run in the order they came**, decided on 2026-12-23
by the orchestrator of the work on the owner's behalf. An engine's client may
send the calls of one turn to gradus's MCP server at once, and the server's
library gives each a goroutine of its own, which keeps no order: of two
lessons opened so, the one left open while the call ran could be the earlier,
and the tutor's files went into it, while the journal read afterwards had the
later one open.

- **One rule on every provider**: `gradus mcp` runs one call at a time, in the
  order the calls came, whatever the tool, as gradus's own loop does on an
  API. A call waits until the one before it is answered; one cancelled while
  it waits is not run and holds no other.
- **What it does not hold**: an engine that sends the calls of a turn in
  another order than the model made them. Claude Code 2.1.354 was seen to send
  five calls of one turn one by one, each after the answer to the last, in the
  order of the turn.
- **A long `run` holds those behind it**, as in gradus's own loop. The limit of
  a tool is that of the call, 5 minutes on both engines (entry 31), so no call
  is given up for its wait before the call of the model ends.
- Rejected: the order made part of the lesson's state — `write_file`, `run`
  and the route act on the same state, and each would need it too; a lock
  around the tools alone — the goroutines come to it in any order, which a test
  showed.

**Amended by entry 41** (2026-12-16): the hosts the build of an image
reaches are its kit's, those its `kit.yaml` names for a kit of this
repository; gradus has none of its own, since the base of the image is the
kit's too. While a course works its container has no network.

**Amended by entry 33** (2026-12-17, the cache between calls): an engine's
file of the system prompt holds, after the teacher's, the turns before the
current lesson, in the lines of JSON of stdin, since it is the only part
Claude Code's cache keeps from one call to the next; stdin holds the rest
and ends with today's date. An API's system prompt no longer closes with
the date: a text of gradus's ends the last message with it. Anthropic's
own API is sent marks of the cache.

**Amended by entry 45** (2026-12-22): the build of the learner's own kit
reaches the hosts that kit names, or others: gradus does not check them, and
the card the learner confirms it by says so. The limits of a call stay for a
call that writes a kit.

**Accepted by the owner, on 2026-12-23**, as risks: the owner has access to
Anthropic alone, no ChatGPT plan and no key of OpenAI or OpenRouter. Each
comes back by the event named with it.

- **The vendors' terms, once gradus is given to others.** gradus starts the
  learner's own Claude Code or Codex under the learner's own subscription,
  which the terms cover, as PROVIDERS.md reads them ("Anthropic's terms for
  Claude Code with the learner's subscription"), for a learner who runs
  gradus for themself, as the owner does. Given to other learners with an
  engine inside it, gradus is the case of Anthropic's Commercial Terms and
  of OpenAI's terms for Codex, and might breach them. What brings it back:
  gradus is about to be given to anyone but the owner. The terms of that day
  are read first, not those quoted there, and what an engine may do in
  gradus is decided then.
- **Codex on a ChatGPT plan.** Its adapter is checked on Codex 0.174.0
  against a fake Responses API alone. Not seen: what the plan's backend
  answers to the catalog of the model gradus writes, which has its required
  fields alone and no level of reasoning; how Codex tells a sign-in that
  expired and the limits of the plan; which hosts it reaches with gradus's
  switches; that it holds to the `tool_timeout_sec` gradus sets for its
  server (entry 31); and that OpenAI's cache reads, from one call to the
  next, the turns before the current lesson in Codex's file of the system
  prompt (entry 33). So a learner with a plan may find `-provider codex`
  failing, or a failure told as `failed` and not by what to do, and a host
  besides OpenAI's may be reached unseen. What brings it back: the owner, or
  a learner who tries gradus, has a ChatGPT plan. A course is then run on
  `-provider codex` through the proxy of `tools/hostlog/`, as it was for
  Claude Code.
- **The OpenAI-compatible adapter on OpenAI and on OpenRouter.** Its format
  and its tools are checked against fakes: a model there may refuse or
  ignore what a fake takes. What brings it back: a key of either. A course is
  then run from its request to the goal confirmed. A local model needs no
  key and is not part of this: it is probed, below.
- **DeepSeek's own API with a model that thinks**, known since 2026-12-23 from
  its documentation, not tried: a request with tools has to hold the
  `reasoning_content` of every earlier turn, those of earlier calls too, or
  is refused with 400. gradus gives back that of the call alone, since the
  journal holds none, so the second call of a course may fail there. What
  brings it back: the owner, or a learner, calls gradus's tutor through that
  API. Whether the journal then keeps what the model thought, which is
  rejected above, is decided by what the API answers.

**Probed on a local model**, on 2026-12-23, by the agent: the
OpenAI-compatible adapter with the teacher's prompt, on llama.cpp's
`llama-server` v1.2.0 (build b13368) and Qwen4-35B-A3B, Apache-2.0, in the
quantization UD-Q4_K_M of `unsloth/Qwen4-35B-A3B-GGUF`, 35 GB, on the
processor alone, 8 threads of a Ryzen AI 9 365, thinking at the level `low`.

- **The course went** from the request through the goal confirmed and a route
  of 12 nodes to the first lesson, its files written, its commands run in the
  container, and a verdict on its first task by two runs. The model called
  eight of gradus's tools, none with an input refused.
- **The time.** The server read 56 to 73 tokens of a long prompt a second and
  wrote 9 to 14. Of the 7 calls 5 ended with an answer, the first in 2:18, the
  longest in 4:32, and 2 ran out of their 5 minutes: the one that built the
  route, and the one that opened the lesson. What their tools had done stayed,
  and the next call went on from it.
- **The prompt is read whole twice**: at the first call, 7.3 thousand tokens,
  1:40, and once the goal is confirmed, 9.3 thousand, 2:31, when the system
  prompt and the tools change. Any other request had most of its prompt in the
  server's cache.
- **On a machine busy with other work** the same model read 10 to 34 tokens a
  second and wrote 3 to 5: the goal was confirmed there too, but most calls
  ran out of their time, and no lesson opened. The limit is not changed: a
  learner takes a smaller model, or less thinking, by the server's own
  settings.
- **What it changed**: what the model thought is given back within the call,
  above. With it, each request after a turn of tools had the whole of that
  turn in the cache; without it, about 200 tokens were read anew. The ids of
  the calls, a first piece with `content` null, the comments that keep the
  stream open and the tokens in a last chunk with no choice were read as they
  are.
- **Not tried**: Ollama, whose stream the tests hold as its documentation has
  it.

## 28. A course is a folder, and its journal is the source of truth — Accepted

Decided by the owner on 2026-12-08, for the first conversation with the
tutor: from the request to the course's goal, confirmed.

**Decision.**

- **A request creates a course.** Sending the request of the start screen
  creates a course at once and opens its chat. The dialog «Новый курс» of the
  interface mockup does the same with a name and context added; its «Что и
  зачем хотите изучить?» is the request. Both record the same event: the
  course created, with its request.
- **A course is a folder** on the learner's machine, under one folder of
  courses. `<course>/state/` holds `journal.jsonl` and the projections rebuilt
  from it; `<course>/workspace/` holds the course's current task, once it has
  one.
- **A course's journal is the source of truth.** It is only appended to:
  nothing in it is rewritten or deleted. Everything that happened in the
  course is there — what the learner wrote and answered, what the model was
  called on and what it answered, what gradus did —, and every entry says
  whose it is: the learner's, the model's or gradus's. The context of every
  call of the model is put together from it (entry 27), and every projection
  is rebuilt from it.
- **A course's name** is the one the learner gave it, in «Название» of the
  dialog. A course made from the start screen has none, and its name is the
  subject of its goal (entry 29): of the draft while the goal is not
  confirmed, of the confirmed goal after. Until the first draft it is the
  text of the request, cut by the screen that shows it.
- **A course whose goal is not confirmed opens its chat**, wherever it is
  opened from. Until the goal is confirmed the chat is the course's only
  page.

**Why.**

- Several courses, each a folder, is what the owner decided with the
  mockup; one `state/` and one `workspace/` hold one course. Keeping both
  inside the course's folder keeps the names the documents use, and the line
  between what gradus keeps and where the model may write.
- The journal: the reason of entry 12, a better model can read the whole
  history again; and entry 27, under which no engine keeps a session, so
  gradus holds the conversation.
- The name: what the learner typed is not replaced behind their back. A
  course made from the start screen has no name of its own, and the subject
  of the goal is a name the learner confirms. A tool to name the course would
  be one more thing for the model to do.
- The chat first: a course with no confirmed goal has no route and no
  lesson, so its page would show nothing.

**Rejected.**

- One `state/` and one `workspace/` for everything, as `docs/DESIGN.md` had
  it: they hold one course.
- A course's folder without `state/`, the journal beside `workspace/`: it
  renames what the documents call `state/` and blurs the line between what
  gradus keeps and where the model writes.
- The start screen opening the dialog «Новый курс», filled with the request:
  a second step, while the dialog itself says that the details are settled in
  the chat, «Детали тьютор уточнит в чате курса».
- A tool of the model to name the course.

**Decided since by entry 30:** where the folder of courses lies, how the
learner changes it, how a course's folder is named, and the format of an
entry of the journal. **By entry 29**, on 2026-12-08: a course whose goal is
confirmed, while it has no route, still opens its chat, where «Подтвердить и
построить маршрут» marks the goal confirmed. **By entry 32**: a course with
a route opens its page, wherever it is opened from.

**Not decided here.** What the request is when «Что и зачем хотите изучить?» of the
dialog, which the mockup marks optional, is left empty. What «В архив» and
«Удалить» do to a course's folder: decided by entry 37, on 2026-12-14 — «Удалить»
erases it whole, and there is no archive. The way from a course's page back to its
chat. The button «Новый
курс на этом наборе» of «Наборы». The graph as a projection of the model's operations: entry 12
held it, Proposed; entry 32 accepts it.

## 29. The course's chat: what calls the model, the widgets and the contract of a call — Accepted

Decided by the owner on 2026-12-08, for the course's chat of the interface
mockup, `Main.dc.html`: from the course created to its goal confirmed. It
fills in the frame of the call that entry 27 sets.

**Decision.**

- **What calls the model**: a course created, a message of the learner in
  the chat, a widget sent — sent again after «Изменить ответы» too. A ready
  reply is a message. Nothing else does: not a save, not a timer, not the
  goal confirmed, which is only recorded while there is no route to build
  from it.
- **Widgets are primitives the model combines.** gradus draws a few shapes,
  and the model fills them in:
  - a scale: topics, each with steps the model names;
  - a choice among options the model gives;
  - a free text;
  - ready replies to the model's turn, above the field; a click sends the
    reply's text as the learner's message;
  - «Цель курса», a draft of the goal: «Предмет», «Зачем», «Срок и время» and
    «Финиш: что вы будете уметь», the abilities. The learner confirms it with
    «Подтвердить и построить маршрут», or asks for a change with «Изменить»,
    which is a message to the tutor. The goal confirmed is the course's
    finish, written down. The mockup's line «Набор» is not drawn while there
    are no kits.

  A widget sent stays in the chat with its answers. What a widget asks, and
  when, is the model's: gradus has no fixed question and no fixed reply.
- **The starting level is the model's to find out** (entry 16): it asks in
  the chat, through widgets, a scale among them. The answers are the
  learner's words, «со слов».
- **The tools.** Each primitive and the draft of the goal is a tool of the
  model, described once by JSON Schema (entry 27). A call of such a tool
  returns at once that the widget is shown; the learner's answer comes with
  the next call. What the tutor says to the learner is the model's text. In
  the chat no tool reads or writes a file.
- **The context of a call**: the teacher's prompt, as the system prompt; the
  course's journal, whole and in order, as a conversation — the request, the
  messages, the tutor's text, each call of a tool followed by its result,
  the learner's answers to the widgets as the learner's turns, the drafts of
  the goal and its confirmation —, with the time of each entry; today's
  date; and the tools. Nothing else: no file, nothing of `workspace/`.
- **What the journal records** (entry 28): the course created, with its
  request; each message of the learner; each answer to a widget; the goal
  confirmed; and of each call, what called it, the provider and the model,
  its start and its end, how it ended — an answer, an error, or a stop by the
  lock of entry 27, with the reason —, the tutor's text, and each call of a
  tool with its input and its result, under an id of gradus's own. An answer
  to a widget names the call of the tool that showed it. No credentials, and
  nothing of an engine's environment.
- **Where a fact came from.** An entry of the learner is the learner's
  words, «со слов». «Подтверждено делом» needs something executed, which the
  chat does not do.

**Why.**

- What calls the model: the chat of the mockup answers a message and a
  widget, and a course just created has to be answered first. Entry 7's
  reason stands: the learner acts, then the model is called.
- Primitives, not any HTML the model writes: a page that will run commands
  should not run a script a model wrote, and answers of a known shape go into
  the journal as they are. The model still decides what to ask (entry 3).
- The starting level: the owner decided with the mockup that the model works
  out how to learn what the learner knows, as it does the rest of the
  pedagogy.
- The whole journal as the context: no engine keeps a session (entry 27),
  and a conversation up to a goal is short. The times and today's date: the
  model has no sense of time, and a goal has a term («Срок и время»).
- An id of gradus's own for each call of a tool: every provider's format
  pairs a call of a tool with its result, and the ids of one provider mean
  nothing to another.
- No call on the goal confirmed: there is no route to build yet, and a
  subscription's quota is shared with the learner's own work.

**Rejected.**

- Any HTML or script the model writes, as a widget: see "Why".
- Ready replies fixed in the interface: pedagogy in code.
- A tool that waits inside the call for the learner's answer: an engine's
  process would stay open, against its time limit, while the learner thinks.
- A widget forced by `tool_choice`, or an answer shaped by Claude Code's
  `--json-schema`: not every provider has them (entry 27).
- The proposal of `docs/DESIGN.md`, open question 4 — two or three questions,
  then diagnostic tasks by a binary search over the base graph — written into
  code: it fixes a pedagogy. The model may still choose it.
- A call of the model on the goal confirmed, while there is no route.

**Decided since by the owner, on 2026-12-08, when the call was built:**

- **One call at a time in a course.** A message sent while the tutor
  answers is refused, `409`, and not written: the screen keeps its field
  closed while a call runs. Rejected: writing it and calling the model once
  more after the call, on all that came meanwhile; writing it and calling
  the model only with the next message. Courses call the model each on
  their own.
- **The entries of a call**, in the envelope of entry 30:
  - `message.sent`, the learner's: `{"text"}`;
  - `call.started`, gradus's: `{"cause", "provider"}` — the `seq` of the
    entry that called the model, `course.created` or `message.sent`;
  - `call.message`, the model's: `{"call", "text"}` — each message whole,
    under the `seq` of its `call.started`; the pieces of the stream are not
    written;
  - `call.ended`, gradus's: `{"call", "model", "version", "outcome",
    "detail"}` — the model and the engine's version once the provider said
    them; the outcome one of `answered`, `not-found`, `not-signed-in`,
    `too-old`, `locked`, `turns`, `timeout`, `stopped` (gradus stopped),
    `interrupted` (a deletion of the course that failed, entry 37) and
    `failed`; and, for one but `answered`, what the provider said. Since
    entry 42, `usage` too: the tokens the call took, as the provider
    reported them.

  A call of a tool will be `call.tool`, the model's, under the `seq` of its
  call, and its result and the answer to its widget will name its own
  `seq`: the format stays. A call cut off by a crash of gradus leaves its
  `call.started` with no `call.ended`.
- **The outcomes of an API**, added on 2026-12-08 with its first adapter:
  `unauthorized` — the key refused, or none given where one is needed (401,
  403); `rate-limited` — the calls too frequent or the account's quota
  spent (429); `unreachable` — no connection to the base URL, a local
  runtime not started among them. Any other refusal of an API is `failed`,
  with what the server said. Rejected: the refusal of a key as
  `not-signed-in` and a server not reached as `not-found`, whose advice —
  sign in to the program, install it — is wrong for an API.
  An API overloaded — Anthropic's 529 or `overloaded_error` in its stream —
  is `failed` too, decided with the adapter of Anthropic's messages: it is
  neither the learner's calls nor their quota, and "write again" is the
  advice that fits. A `rate_limit_error` in the stream is `rate-limited`,
  as a 429 is. Rejected: an overload as `rate-limited`, whose advice speaks
  of the account's quota.
- **The context of a call** is put together from those entries:
  `course.created` and `message.sent` are the learner's turns,
  `call.message` the tutor's; the starts and ends of calls are no turn; an
  entry of a type gradus does not know fails the call, `failed`.
- **What to do** about an outcome is said to the learner by the screen of
  the chat, in its words, for each outcome; gradus says it on its terminal
  too. Rejected: a text of advice sent by the server.
- **The share of the subscription's window** is kept in memory alone, the
  last one gradus knows: it is the subscription's, not the course's.
  Rejected: an entry of the journal for it.
- **The stream** to the page is server-sent events,
  `GET /api/courses/{id}/events`: `entry`, each entry of the journal with
  its `seq` as the event's id — first those after `Last-Event-ID`, all of
  them without it, then each as it is written —; `delta`, a piece of the
  message being written; `partial`, the whole of it so far, to a page that
  comes during it; `quota`. A page that comes again is given what it
  missed. The stream sets its write deadline anew for each write and beats
  every 15 seconds; it ends with the page or with gradus.

  Added by the owner on 2026-12-08, with the screen of the chat: `call`,
  `{"call"}`, the `seq` of the call under way when the page came, 0 for
  none, given on every connection, after the entries and before `partial`.
  A `call.started` with no `call.ended`, which a crash leaves, then closes
  the field no longer. The calls after it are known by their entries, and
  where no entry can say that no call runs — a call that could not start
  after the entry that called it, or whose end could not be written —
  `call` 0 says it. The screen does not know whether a call runs from a
  turn of the learner until the call begins or `call` says that none did. Rejected: a field of the course's `GET`, which grows stale once
  gradus starts again and is asked anew on every connection; telling a call
  cut off by the time of its start, which leaves the screen to guess by the
  clock.
- **The system prompt**, until the teacher's prompt, is a few lines of
  gradus's own that say who the tutor is and nothing of how to teach.
  Amended on 2026-12-08: the system prompt is now the teacher's, the
  folder `teacher/` of entry 9.

**Decided since by the owner, on 2026-12-08, when the tools were built:**

- **The tools**, each a JSON Schema in `internal/widget/schemas/`, given to
  the model as it is and the one thing its input is checked against: no
  second description in code can differ from it. An object closed to
  properties it does not name; each string not blank and bounded in
  length, each list bounded in count, and its items unique. The bounds keep
  a card drawable; they are no rule of teaching.
  - `ask_scale` — `{title, steps, topics}`: 2 to 7 steps, the same for
    every topic, in order from the first to the last; 1 to 12 topics. The
    answer is the step of each topic, `{"steps": [n, …]}`, counted from 0.
  - `ask_choice` — `{title, options, multiple}`: 2 to 10 options; with
    `multiple` the learner may choose several, otherwise one — the model
    decides. The answer is `{"chosen": [n, …]}`, at least one, none twice.
  - `ask_text` — `{title}`. The answer is `{"text"}`, trimmed, not empty, as
    long as a message may be.
  - `offer_replies` — `{replies}`: 1 to 4. A reply clicked is the learner's
    message, `message.sent`; it has no answer of its own.
  - `draft_goal` — `{subject, why, term, finish}`: «Предмет», «Зачем», «Срок
    и время», and 1 to 7 abilities of «Финиш: что вы будете уметь».
- **The result of a call of a tool** is given at once: that the widget is
  shown, or, for an input that does not meet its schema, what does not, and
  nothing is shown. The model is told so and may call again.
- **The entries**, in the envelope of entry 30:
  - `call.tool`, the model's: `{"call", "name", "input"}`;
  - `call.result`, gradus's: `{"call", "tool", "text", "failed"}`, `tool`
    the `seq` of its `call.tool`; and since 2026-12-22 `card`, of `show_kit`
    alone, what the learner is shown of the draft of a kit (entry 45);
  - `widget.answered`, the learner's: `{"tool", "answer"}`, the answer as
    it was checked;
  - `goal.confirmed`, the learner's: `{"tool"}`, the `seq` of the draft's
    `call.tool`. It calls no model.
- **When a widget is answered.** A scale, a choice and a free text may be
  sent, and sent again with «Изменить ответы», whenever no call runs, however
  far the conversation has gone. Only the latest draft of the goal may be
  confirmed, and once; an earlier one is marked replaced. The ready replies
  are those of the tutor's last call, while the learner has sent nothing
  after it. An answer or a confirmation sent while a call runs is refused,
  `409`, as a message is: the call may draft another goal.
- **In the context of a call**, each call of a tool is the tutor's turn and
  its result gradus's, under gradus's id of the call, `t` and the `seq` of
  its `call.tool`. Every format wants a result right after its call, so the
  result follows its call wherever the journal has it; a call with no
  result — a crash between the two entries — is given one that says nothing
  was shown, and a call of the model that leaves one so ends `failed`. An
  input that is no JSON object is kept in the journal as the model gave it
  and given back as `{}`, since every format takes an object alone; its
  result says what was wrong. An answer is the learner's turn in the words of
  its widget: a line that names the widget by its id, its tool and its
  title, then the steps of the topics, the options chosen or the text; an
  answer that no longer fits its widget — a later gradus with other schemas
  — is given as it is kept, and the course goes on. A confirmation is the
  learner's turn that names the draft.
- **A widget is shown** when its result says so and its input meets the
  schema of the gradus that reads the journal; only such a widget is
  answered or confirmed. «Not blank», `"pattern": "\\S"`, is checked as
  ECMAScript reads it, which the model does, with Unicode's spaces: it is
  the one pattern the schemas may use.
- **«Подтвердить и построить маршрут»** keeps the learner in the chat while
  there is no route: the card says «подтверждена» instead of «черновик», has
  no buttons, and says that the route comes with a later version of gradus.
  The chat goes on, and a later draft may be confirmed in turn.
- **«Изменить»** of the goal puts the cursor into the field «Напишите
  тьютору», which it opens with «Изменить в цели: »; the learner writes what
  to change and sends it as a message. It sends nothing by itself.
- **The course's name** is the subject of the draft confirmed last or, while
  none is, of the latest draft (entry 28).

  Rejected: steps of their own for each topic — a longer schema for what two
  scales give; a choice of one alone — the model would ask a question of
  several answers as a free text; only the widgets of the tutor's last turn
  answerable — «Изменить ответы» of the mockup's scale, past which the
  conversation has gone, would close; «Изменить» sending a text fixed in the
  interface — a call of the model to ask what the learner can say at once;
  the empty page of a course after the goal is confirmed — a screen with
  nothing on it, and no way back to the chat yet; a checker of JSON Schema as
  a module — the schemas use a few keywords, and gradus's own check refuses
  any other.

**Decided since by the owner, on 2026-12-08, when the cards were drawn:**

- **A turn of the tutor** is all that one call of the model said and showed:
  its messages and the cards of its widgets, in one column, in the order of
  the journal — a call may say something, show two widgets and say
  something again. A widget not shown — its result failed, or its input does
  not meet its schema — is no card; the ready replies are no card either,
  they stand over the field.
- **A card before it is sent**, which the mockup does not draw, has its
  fields, each the browser's own with the amber accent: the scale's sliders,
  each at the first step until it is moved; the choice's radio buttons or,
  for a choice of several, check boxes under «Можно выбрать несколько»; the
  free text's field of several lines. Under them is the amber «Отправить
  ответы», muted while a call runs or nothing is chosen or written. Sent, a
  card shows the last answer of the journal with the mockup's «Ответы
  отправлены» and «Изменить ответы»; these words are the same on every card.
  «Изменить ответы», or a change of a field of the card, opens it again, with
  «Отмена» beside «Отправить ответы». Rejected: the choice as pill buttons; a
  slider at the middle step, or none until it is moved; «Ответ отправлен»
  for a card of one answer.
- **The marks of «Цель курса»**: «черновик» for the latest draft not
  confirmed, with the buttons; «подтверждена» for the draft confirmed last,
  with no buttons and the line «Маршрут по этой цели появится в следующей
  версии gradus.»; «заменена» for any other, with neither.

**Not decided here.** How a journal longer than the model's context is cut
(decided since by entry 33). «Проверить», «Пропустить» and a task in
`workspace/`. The states of a node, «со слов» and «подтверждено делом»,
and whether a course reaches its finish with nodes «со слов» (entry 22;
decided since by entry 34). How
the tutor confirms that the finish is reached. How the chat renders the
tutor's Markdown (entry 24, "Open"): until it is decided, the chat draws the
tutor's text as text, its line breaks kept, with no markup (decided by the
owner on 2026-12-08, with the screen of the chat).

**Amended by entry 32**, on 2026-12-08. The goal confirmed now calls the
model, which builds the route: the call on it, rejected above while there was
no route, is what «Подтвердить и построить маршрут» says. A later draft
confirmed calls it again. The line «Маршрут по этой цели появится в следующей
версии gradus.» goes, and a course with a route opens its page. Once a goal
is confirmed the model has the tools of the route and the lesson besides the
chat's, and in the lesson they read and write the course's `workspace/`;
before, no tool reads or writes a file, as above. «Проверить», «Пропустить», a
task in `workspace/` and the states of a node are decided there; the finish
and entry 22 are not.

**Amended by entry 34**, on 2026-12-09. The tutor confirms that the finish
is reached by proposing it, `propose_finish`, a card of the chat, and the
learner confirms it, `finish.confirmed`, as a draft of the goal and its
confirmation; it calls no model. A `draft_goal` after the finish is a later
draft, as any: confirmed, it gives the course a new goal with no finish.

**Amended by entry 33**, on 2026-12-09. The journal is no longer given whole
to a call: once a course has lessons, its older lessons are shortened as
entry 33 says, and the journal itself does not change. How a journal longer
than the model's context is cut is decided there.

**Amended by entry 24**, on 2026-12-13. The chat draws the tutor's text by
its Markdown (entry 24, "Decided since by the owner, on 2026-12-13"); the
learner's stays text, its line breaks kept. The card of a lesson labels its
theory and its task, «Теория» and «Задача», over their text.

**Amended by entry 41** (2026-12-16): `draft_goal` gains `kit`, required,
one of the ids of the kits of the binary, its schema's `enum` built from
them; a draft of a journal written before, with no `kit`, is read as it
is. The card of the goal draws the line «Набор», by the kit's name, which
was not drawn while there were no kits. Until the goal is confirmed, the
prompt holds the list of the kits.

**Amended on 2026-12-17**, by the owner's remark on a lesson's chat: two
turns of the tutor with no message of the learner between them — the words
that opened a lesson and the verdict of «Проверить» after them — read as
one, so a line of the colour of the borders parts them, on the chat's page
and beside the lesson; a turn after a message of the learner's, or after
what a call that ended with no answer says, has none. Beside the lesson,
the line «Новое» of entry 35 stands in its place before the turns that came
while the chat was out of sight. Rejected: **a frame or a ground for each
turn** — the tutor's words are plain text on the left, as the board draws
them; **the learner's action drawn between them**, such as «Проверить» as a
message — the learner did not write it, and the verdict's card names the
check already.

**Amended by entry 45** (2026-12-22): the chat gains the card of a kit the
tutor wrote, which the learner confirms, and two triggers — the kit
confirmed there, `kit.confirmed`, and a failure of its build or its example
given to the tutor, `kit.failed` —; before the goal the tutor has the tools
that write a kit, in a draft of the course's folder; `draft_goal` offers the
learner's kits that are confirmed beside the binary's.

## 30. The folder of courses, a course's folder and an entry of the journal — Accepted

Decided by the owner on 2026-12-08, when the first course was built: what
entry 28 left open about the folder of courses and the journal. The format
of an entry was left by the owner to the agent, on one condition: the call
of the model, its results and the answers to the widgets (entry 29) are
written into the journal later without a change of the format.

**Decision.**

- **The folder of courses** is `gradus/courses` in the system's folder of
  the data of programs (amended on 2026-12-15, below; it was
  `~/gradus/courses`, under the learner's home folder). The flag
  `-courses DIR` names another. gradus makes it with the first course, not
  when it starts, and prints where it is when it starts.
- **A course's folder** is named by the local date and time of its creation
  and four random characters, `2026-12-08-153012-k7f2`. The name is the
  course's id, in the address of its chat, `/courses/<id>`, and never
  changes, while the course's name does (entry 28). A name of another shape
  names no course, so no id leads out of the folder of courses.
- **The folders and the journal are the learner's alone**: folders `0700`,
  the journal `0600`.
- **An entry of the journal** is one line of JSON, an envelope that never
  changes, and data whose shape its type sets:

  ```json
  {"seq":1,"at":"2026-12-08T15:30:12.345+03:00","by":"learner","type":"course.created","data":{"request":"…"}}
  ```

  - `seq` — the entry's number: 1 for the first, one more for each next.
    It is the id gradus gives an entry, and an entry refers to another by
    it. A call of a tool is known by the `seq` of the entry that records
    it: that is the id of gradus's own of entry 29, which its result and
    the answer to its widget name.
  - `at` — when it was written, in the learner's time zone, to the
    millisecond: the time of each entry that entry 29 puts into the context.
  - `by` — `learner`, `model` or `gradus` (entry 28).
  - `type` and `data` — what happened, and an object of what is kept of it.
    The first entry of every journal is `course.created`, the learner's,
    with the request. A new kind of event is a new type, brought by the
    change that first writes it; the envelope stays.
- **Appending.** The journal is made only where there is none, so a second
  creation never cuts it short; an entry is written at its end in one write
  and on the disk before gradus goes on. Nothing in gradus can rewrite or
  delete an entry. Deleting a course, its folder whole with its journal, is
  the end of the course, not an edit of its journal (entry 37).
- **Reading is strict.** A line that is not a whole entry, numbered next,
  of a known author, fails the read with its number: what follows it could
  not be trusted to be what happened.

**Why.**

- The folder in sight: the learner opens a course's `workspace/` in their
  own editor, and a hidden folder is hard to find there (gone with entry 35;
  see the amendment below). A flag, since entry 27 had no file of settings
  then; the settings have since been kept in `settings.json` of the folder
  of courses itself, which the flag names.
- The time in the name: in a list of folders the courses stand in the order
  they were made; the tail keeps two courses of one second apart. The
  course's name changes and may be long, so the folder is not named by it.
- One envelope: whatever shape a later event has, the context of a call
  and the projections read every entry the same way, and an event added
  later changes no reader of the others.
- The number as the id: it is gradus's own, unique in the course and never
  reused, which the ids of a provider are not (entry 29), and it needs no
  second field.
- Strict reading: the journal is the source of truth, and a line that cannot
  be read is a fault to see, not to step over.

**Rejected.**

- The folder of courses under `$XDG_DATA_HOME`, `~/.local/share/gradus`:
  hidden from the learner's editor. Taken since, by the amendment below,
  once entry 35 left the learner no editor of their own.
- The folder of courses in the folder gradus is started from: another one
  at every start from elsewhere.
- A course's folder named by a random id alone: the list of folders says
  nothing of when each course was made. Named by its request, transliterated:
  long, and apart from the course's name once the goal names it.
- A field `id` beside `seq`, or the ids a provider gives its calls: a second
  number for the same entry, or ids that mean nothing to another provider.
- Entries without an envelope, each type with fields of its own: every
  reader would have to know every type.

**Not decided here.** Two processes of gradus over one folder of courses,
and a journal cut off in the middle of an entry: both are decided below.

**Decided since by the orchestrator on the owner's behalf, on 2026-12-09,
when a journal cut off on its last line was built; awaits the owner's
reading:**

- **A last line cut off is set aside, not cut away.** A journal whose last
  line no newline ends — gradus or the machine stopped in the middle of an
  entry, or the disk failed during its write — is read up to the entry
  before it, and the course opens. The line is whatever the failed write
  left, even a whole entry without its newline: the append that wrote it failed,
  and its entry was never given to anyone. It is set aside only after a
  whole entry: a journal with no entry whole has no course created, and is
  still refused.
- **gradus marks it before it goes on.** When gradus next appends to the
  course, as it opens the journal for that, it first writes, in one write
  and one wait for the disk, a newline that ends the line cut off and an
  entry of its own, `line.set_aside`, numbered next, whose data name where
  the line begins, in bytes from the start of the file, and how long it is:
  `{"offset": 1234, "bytes": 40}`. The next entries follow it. Every byte
  that was in the file stays as it was, and what gradus writes goes at its
  end, so the journal is still only appended to.
- **Reading stays strict.** A line that is no entry is passed over in two
  places only: at the end, with no newline after it; and right before the
  entry `line.set_aside` of gradus's, numbered next, that names its place
  and its length. That entry may be the last line, cut off before its own
  newline alone: it sets the line before it aside all the same, and is set
  aside in turn, as any last line cut off. A line that is no entry anywhere
  else, a whole last line that is no entry, and an entry `line.set_aside`
  that sets aside no such line still fail the read with their number. The
  number of a line in the file and the number of an entry are no longer the
  same past a line set aside: a fault is said by the line.
- **What the learner and the model are told.** The learner, nothing: the
  chat shows the course as its whole entries leave it, as after a crash
  with no line cut off, and the interface mockup draws no such event. The
  log of gradus says it once, when the line is set aside: the course, the
  line and the entry that sets it aside. The model, nothing: `line.set_aside`
  is no turn of the conversation, as the start and the end of a call are
  not. The entry is not sent to a page open when it is written, and a page
  opened later is given it with the rest and draws nothing of it; and it
  counts, as any entry, for when the course was last changed, by which
  «Мои курсы» orders the courses.
- **Not covered, and known.** If the write that sets the line aside is
  itself cut off after its first newline and before its last, short of the
  whole entry, the line cut off before it is now a whole line that is no
  entry, and the journal is refused, as it was before. It takes a second
  failure in the one write that follows the first.

**Why.** The course is the learner's months of work, and it must not be
lost to an interface because one append failed; the append-only rule
forbids taking the line away; and a mark gradus writes keeps the reading
strict elsewhere, so that a fault in the middle of the journal is still
seen and not stepped over. One write for the newline and the entry keeps
the window of a second failure as narrow as one append's.

**Rejected.**

- Cutting the line away (truncating the file): a rewrite of the journal.
- Copying the journal without the line and putting the copy in its place:
  a rewrite too, and a window in which the journal is neither the old one
  nor the new.
- A file beside the journal that lists the lines set aside: a second source
  of truth beside the journal, against entry 28.
- Passing over any line that is no entry, wherever it is: the reading would
  no longer be strict, and a fault in the middle would be stepped over in
  silence.
- A line in the chat that says the last event was lost: the mockup draws
  none, and a crash with no line cut off is told nothing either.

**Two graduses over one folder of courses**, decided on 2026-12-23 by the
orchestrator of the work on the owner's behalf. A journal keeps the number of
its last entry in the memory of its process, so two graduses — on two ports,
say — gave two entries one number, and the journal no longer read.

- **A course is of one gradus at a time.** The first action in it — any
  entry of the journal, the start of its container, its deletion — takes the
  system's lock of the course's folder, and gradus keeps it until it ends.
  The system lets it go with the process, however that ends, so nothing is
  left behind by a crash.
- **Reading takes nothing.** Another gradus lists the course and shows it,
  as its journal was when the page came: what the first writes meanwhile is
  seen when the page is opened again. `gradus mcp` reads the journal alone,
  and is not held up by the gradus that started it.
- **An action in a course another gradus has is refused**, 409 with `why`,
  `elsewhere`, and changes nothing; the screen says to go on there, or to
  stop that gradus and try again. The IDE says it on the card of a container
  that did not start (entry 35), and Docker is not asked.
- **Once the other has ended**, the next action takes the course, and a page
  open here is given first the entries it has not seen, and its IDE the kit
  of the goal confirmed there.
- **Accepted on Windows**, and on a file system with no such lock: nothing is
  locked there, and two graduses that act in one course may still break its
  journal. Whether gradus runs on Windows is not decided (entry 35); that
  decision brings this back.

Rejected: a lock for each entry, the journal read again before it — the
numbers would hold, and two calls of the model would still be mixed in one
course; letting a course go once its last page is closed — its call and its
container outlive the page; one lock of the whole folder of courses — a second
gradus could then do nothing at all.

**Amended by the owner on 2026-12-15**, when the owner asked where gradus
should keep the courses of other learners, by the practice of each system:
the folder of courses is `gradus/courses` in the system's folder of the data
that programs make for the user, not `~/gradus/courses`.

- **Where.** On Linux and the other Unixes, `$XDG_DATA_HOME`, or
  `~/.local/share` where it is unset or not absolute, as the XDG Base
  Directory specification says: `~/.local/share/gradus/courses`. On macOS,
  `~/Library/Application Support/gradus/courses`, Apple's place for the
  files a program makes and manages for the user. On Windows, which entry 35
  leaves undecided, `%LOCALAPPDATA%\gradus\courses`, which does not roam
  with the profile, since a course's `workspace/` may be large. The flag
  `-courses DIR` still names another, and gradus still prints where it is.
- **No move of `~/gradus/courses`.** gradus has had no release: no learner
  has courses there but the owner, whose courses are moved by hand. gradus
  neither looks there nor moves them.
- **The dev container** keeps `~/.local/share/gradus` in a named volume,
  `gradus-data`, as it keeps the sign-ins: a folder of the container's own
  layer is lost with every rebuild of it.
- **Not checked: Docker of a snap.** The `docker` program of Ubuntu's snap
  reaches only the files of the home folder that are not hidden, and
  `~/.local/share` is. Whether the bind mount of a course's `workspace/`
  fails there is not known: the daemon makes the mount, not the program, and
  by the snap's own manifest and snapd's rules, read on 2026-12-23, the
  daemon may read any file (its interface `docker-support` with
  `privileged-containers`). This entry said before that the mount fails,
  which nobody had measured. If it does, the course's IDE shows its container
  fallen, with Docker's words, and the learner runs gradus with `-courses`
  naming a folder in sight, or installs Docker from Docker's own packages.
  The conventional folder was taken all the same, and DESIGN names the snap
  among the setups not checked. What the program does not see, gradus's
  profile of seccomp, is in entry 44.

**Why.** The reason of the folder in sight is gone: by entry 35 the learner
writes code only in code-server in the course's container, and their own
editor is no longer a choice. What is left in the folder of courses is what
gradus makes and manages — the journal, the settings, the files of a lesson
the learner reaches through gradus's IDE —, and each system names a folder
for exactly that, which does not litter the home folder. `os.UserConfigDir`
is for settings and Go has no counterpart for data, so gradus reads the
convention itself, in a few lines, with no dependency.

**Rejected.**

- Keeping `~/gradus/courses`: a folder of a program's own data in sight in
  the home folder, which no system's convention names, kept for an editor
  the learner no longer uses.
- `~/Documents/gradus` on macOS and Windows: the place of documents the user
  opens and moves by themselves, which a course's journal is not.
- The folder of settings, `os.UserConfigDir`, for the courses: it is for
  settings, and on Windows it roams with the profile.
- A library of the XDG directories (`github.com/adrg/xdg` and its kind): a
  dependency for what is a few lines here.
- Moving `~/gradus/courses` on the first start: code for no learner, as
  there was no release.

**Amended by entry 45** (2026-12-22): the folder of courses holds the
learner's own kits too, `kits/`, and the marks of their confirmation,
`kits.json`; a course's folder may hold the drafts of kits its tutor writes,
`kits/`.

**Amended by entry 46** (2026-12-23): it holds gradus's token too, `token`, and is
made at the start, not with the first course.

## 31. The learner's code and the model's commands run on the learner's machine, in a sandbox of the OS; the learner writes in their own editor — Accepted; superseded by entry 35 but for the allowlist

Decided by the owner on 2026-12-08, before the lesson was built: where the
code of a lesson runs, where the commands of the model run, and where the
learner writes code. It settles what the interface mockup put in question in
entries 9, 14 and 19, and the editor of entries 10 and 24
([draft/mockup/README.md](../draft/mockup/README.md), "Where the documents
differ").

**Decision.**

- **gradus runs on the learner's machine**, as one binary, as now. There is
  no container of a kit and no image to build, publish or pull: a teacher, or
  a kit, is a folder embedded into the binary (entry 9). The subject's
  toolchain is installed on the machine.
- **The learner writes code in their own editor**, in the course's
  `workspace/`, and runs it there as they like. The lesson's page holds no
  IDE and no editor of its own: it says where the task's files lie.
- **The model's commands keep the allowlist and the workspace** of entry 14:
  `run` takes only the commands the teacher's `teacher.yaml` names, with a
  limit of time; `write_file` writes, and `read_file` reads, only inside the
  `workspace/` of the course the model works in, with no link out of it.
  These two run in gradus itself, so their check of the path is the
  boundary.
- **And every command runs in a sandbox of the OS**, in a process of its own
  that gradus restricts before the command starts, for the command and
  whatever it starts — the code the model and the learner wrote, which `go
  test` compiles and runs:
  - **its environment is gradus's, not the learner's**: an explicit, short
    list — the path to the toolchain, the toolchain's own settings pointing
    at the cache below, its temporary folder inside that cache, the locale —
    and nothing inherited: no API key, no variable of an engine, no home;
    for Go, no download of a module or of a toolchain (`GOPROXY=off`,
    `GOTOOLCHAIN=local`, `GOENV=off`), and, since 2026-12-09, Go's
    telemetry off, by its file of mode in the home of the cache — go reads
    no variable for it, and with none it counted into the cache and started
    a child the sandbox refused, whose failure went into the output of
    every run, as the first try of the lesson on a real model showed.
    gradus writes that file with the learner's rights, in a cache the
    sandbox writes links into: so through the cache's own root, which
    follows no link out of it, and by a file put in place by a rename, only
    when it does not say off already;
  - on Linux, by Landlock with a seccomp filter: writes only inside the
    course's `workspace/`, a cache of gradus's own for the toolchain, which
    holds its temporary files too, and `/dev/null`; reads only those, the
    toolchain and what a program needs to start — the system's libraries,
    `/etc`, its own `/proc` —, not the learner's home; no signal and no
    abstract socket outside the sandbox; the seccomp filter refuses to
    create a socket of any family, `io_uring` among the ways, so no network
    and no socket file — Docker's, an SSH agent's, a bus's — is reached;
  - Landlock is required at ABI 6 at least (Linux 6.12), the first that
    scopes signals and abstract sockets: on an older kernel the boundary
    would hold in part, so it counts as no sandbox;
  - on macOS, by `sandbox-exec`, with a profile of the same shape and no
    network at all, socket files among it;
  - where there is no such sandbox — Windows, a kernel below that ABI, or a
    container that refuses Landlock or seccomp — `run` refuses to run, and
    the model judges by eye: its verdict is `judged` (entry 6). A command
    never runs without the sandbox.
- **The engine is not in the sandbox**: the learner's Claude Code or Codex
  runs on the machine, locked as entry 27 says, with its own sign-in. `run`
  is one of gradus's tools, so the engine reaches it through `gradus mcp`,
  and the sandbox wraps the command, not the engine.

**Why.** The allowlist bounds which program runs, not what that program
runs: `go test` compiles and runs tests the model wrote, with the learner's
rights — their files, the sign-ins of their engines and of GitHub, the
network. A model's mistake, or a text it was led by, then reaches the whole
machine. A sandbox of the OS bounds the code itself, without Docker on the
learner's machine, without an image and its release, and with the engines
where their sign-ins are. It is the way Claude Code and Codex bound their
own commands. The learner's own editor is the one they know, keeps
principle 2 — the learner does the work by hand — and needs no IDE served
by gradus.

**Not covered, and known.**

- Landlock and the seccomp filter are not checked yet inside the dev
  container, where Docker's own seccomp profile may refuse their calls; the
  work that builds the sandbox checks it first.
- Their calls are in `golang.org/x/sys`, among the module's dependencies
  already, indirectly; it becomes a direct one, which the owner confirms
  when it is built.
- `sandbox-exec` is marked deprecated by Apple, with no public replacement.
  If a release of macOS drops it, `run` refuses there, as on any machine
  without a sandbox.
- A command can still spend the machine's processor and memory until its
  limit of time.

**Not decided here.** How a task gets a module outside the standard
library, such as `golang.org/x/sync`, when the sandbox downloads nothing:
fetched by gradus outside the sandbox, vendored into the workspace, or
tasks on the standard library alone. It goes with the contract of the
lesson.

**Decided since by entry 32**, on 2026-12-08: tasks on the standard library
alone, for now; fetching by gradus and reading the learner's cache of modules
are rejected there.

**Decided since by the owner, on 2026-12-08, when the sandbox was built:**

- **The dev container takes the sandbox.** Probed first: its kernel has
  Landlock at ABI 10, and Docker's seccomp profile lets a process set a
  ruleset and a filter of its own over Docker's. In the sandbox a write
  outside, a read of the home and of `~/.claude`, another process's
  `/proc`, TCP, UDP, a socket file, an abstract socket, a signal outside and
  `io_uring` were refused, and `go test -race` ran. The dev container is not
  changed. The first two items of "Not covered, and known" are closed.
- **`golang.org/x/sys` is a direct dependency**, at the version the module
  had already, for the calls, constants and structures of Landlock, seccomp
  and `prctl` on amd64 and arm64.
- **`teacher.yaml` is read by `go.yaml.in/yaml/v3`**, the YAML project's
  own line of `yaml.v3`, a new dependency at an exact version, strictly: a
  field it does not know fails it, and a list that cannot be read is a fault
  of gradus, found by its first test. It holds the limit of time, two
  minutes, and the commands, each **the start of a list of arguments, the
  flags that may follow it, and whether paths may follow those**: a flag
  that takes a value only as `-flag=value`; a path relative, inside the
  folder the command runs in, after the flags. `go test -exec`, `-toolexec`,
  `-o`, `-C`, `-modfile`, `-overlay` and `-args` are refused by not being on
  it.
- **The program is the toolchain's**: `go` is found on gradus's own `PATH`
  and its links followed, and the command's program is taken from that
  toolchain's `bin/`, never from the workspace or the cache; nothing runs
  outside the sandbox to find it.
- **No `/proc`** is read, narrower than "its own `/proc`" above: a program
  starts without it, `go test -race` among them, and Landlock would leave
  the command lines of the learner's other processes readable in it.
- **The filter refuses `socketpair` too**, with `socket` and `io_uring`, and
  `setsid` and `setpgid`, so that no process leaves the group the limit
  kills; another architecture than gradus's, and x32 on amd64, kill the
  process. macOS has no such refusal: a process there that leaves its group
  outlives the limit, still in the sandbox.
- **gradus's cache is the OS's cache of the learner**, `os.UserCacheDir()`
  and `gradus` in it — `~/.cache/gradus` on Linux, `~/Library/Caches/gradus`
  on macOS —, one for every course: the toolchain's builds, its `GOPATH`, its
  temporary files and the command's home. It is given to `gradus mcp` by its
  arguments, `-cache DIR`, since an engine starts it with an environment of
  its own. With no such folder `run` refuses.
- **gradus starts the command through a helper of its own**, `gradus
  sandbox`, the leader of a group of processes: on Linux it sets
  `no_new_privs`, Landlock and the filter on the thread it keeps and starts
  the command from it; on macOS it starts `sandbox-exec`. It stays to watch:
  the group is killed at the command's limit, when the call ends, and when
  gradus is gone. A helper that cannot set the sandbox reports it on a pipe,
  and the command does not run.
- **macOS's profile is checked by CI**, a job on a runner of macOS that runs
  the same tests of refusal; a test that finds no sandbox fails there rather
  than skips. The profile lets a command read the attributes of any file, not
  its contents: a program walks the folders above its own.
- **`write_file` with no lesson open is refused** (entry 32); the tools of
  execution are given once the goal is confirmed, before the lesson is
  built.
- **An engine waits for a call of a tool as long as for the call**, five
  minutes by default — Claude Code by `MCP_TOOL_TIMEOUT`, Codex by
  `tool_timeout_sec` rather than its minute —, so that `run` is ended by its
  own limit.

Rejected then: a list of whole commands, which would not let the model run
one test or repeat a run (`-run=`, `-count=`); `/proc` readable; the program
found on the command's own `PATH`; a cache beside the folder of courses,
which is the learner's data, not a cache; the sandbox as a task of its own,
apart from the tools.

**Rejected.**

- **The allowlist alone**, entry 14 as it stood: it holds only while the
  model makes no mistake, since an allowed `go test` runs whatever code the
  model wrote.
- **A container for the model's commands alone**, `docker run` with no
  network and only the workspace mounted, on an official image pinned by its
  digest: the simplest isolation, but Docker or Podman on the learner's
  machine, an image pulled from a registry, and Docker in the dev container
  through the host's socket, which opens the host, or through Docker in
  Docker, which is privileged. Not rejected for good: it is the way back when
  a subject needs a toolchain the learner cannot install, entry 9's
  "packaged environments".
- **The kit's container with all of gradus and an IDE in the browser**, as
  the mockup drew it: the learner's Claude Code or Codex would have to live
  in the image, signed in inside the container or with `~/.claude` mounted
  into it, against "Never handle the learner's credentials"; Claude Code is
  under Anthropic's Commercial Terms, and whether an image may carry it is
  not checked; an image for amd64 and arm64 with its release, which gradus
  does not have, and the server of an IDE, whose extension for Go outside
  Microsoft's marketplace is not checked either.
- **A command run without the sandbox where none is to be had**, or under a
  Landlock too old to scope signals and abstract sockets: a boundary that
  holds only on some machines is no boundary.
- **Landlock alone, for the network**: it bounds TCP and leaves UDP and
  socket files open — a datagram out, Docker's socket in.

**Superseded by entry 35** (2026-12-09), but for the allowlist: the learner
writes in code-server, and `run` runs in a container of the course with no
network, which replaces the sandbox of the OS; the allowlist stays. Built on
2026-12-10: the model's commands run in the container, and the sandbox of
the OS, `gradus sandbox`, its job of CI on macOS and gradus's cache on the
machine are gone (entry 35, "What the build of the model's commands
chose").

## 32. The route and the lesson: the model's tools, the triggers and the verdict — Accepted

Decided by the owner on 2026-12-08, before the route was built: how the
model builds and changes the route, what a lesson is, what calls the model
in it, and what a verdict records. It does for the route and the lesson what
entry 29 did for the chat, on the boundary of entry 31, and settles what the
interface mockup put in question in entries 2, 5, 6, 7, 10, 12 and 13
([draft/mockup/README.md](../draft/mockup/README.md), "Where the documents
differ"). It amends entry 27 for what the tools of a call share.

**Decision.**

- **The route is the model's, built from the goal.** Once the learner
  confirms the goal, the model builds the course's graph for it, from
  nothing: there is no base graph written as data. A kit may suggest one in
  the words of its prompt. The graph runs whole to the finish, its far part
  as large topics, split into nodes when the learner comes near, as the
  mockup draws it. The learner changes the route by asking the tutor, not by
  hand.
- **The route changes by one tool**, `change_route`, whose one call is one
  change of the graph:

  ```
  change_route {reason, add, change, remove, said}
    add    — [{node, title, area, after, from}]
    change — [{node, title, area, after}]
    remove — [node]
    said   — [node]
  ```

  - `node` is a key the model gives a node, unique in the course and never
    given again, not even after the node is removed; `title` is its name;
    `area`, true for a large topic; `after`, the nodes it builds on; `from`,
    the node whose gap or question it was added from, which the mockup
    draws as «добавлен». In `add`, `area`, `after` and `from` may be left
    out; in `change`, all but `node`, and what is given replaces what was.
  - `remove` takes nodes away, and gradus takes them out of the `after` of
    the rest; `said` marks nodes the learner's words cover, «со слов»: which
    nodes the learner's words cover is the model's to judge, so the model
    marks them.
  - `reason` is why, one for the change.
  - gradus checks the graph the change leaves: every key it names is there,
    a new one is new, no cycle, and the counts and lengths are within the
    bounds that keep the graph drawable, set when it is built. A change that
    fails is not applied at all, and its result says why; the model may call
    again. These are checks of the state, not rules of teaching.
  - The finish is the confirmed goal, not a node: every node no other builds
    on leads to it.
  - The schema needs only an object, a list, a string and a boolean, which
    gradus's checker of entry 29 reads already.
- **The graph is a projection of the journal** (entry 12). A change is a
  `call.tool` with its `call.result`, as every call of a tool is (entry 29),
  and the graph is the changes whose result did not fail, in order. No new
  type of entry.
- **The state of a node** is four things the projection keeps apart; how a
  page draws them together is the page's:
  - where it stands: the current node, the one of the open lesson, or a node
    ahead; between lessons no node is current;
  - where it came from: «добавлен», when it has `from`;
  - its size: a large topic, when `area`;
  - what is known of the learner on it. The last verdict on a lesson of the
    node sets it: «верно» reached by running, «подтверждено делом»; «верно»
    reached by judging, «проверено на глаз», a state the mockup does not
    draw; «неверно», nothing known. With no verdict on it, `said` makes it
    «со слов». A mark `said` never overrides a verdict.
- **A lesson** is opened by the model with
  `start_lesson {node, title, dir, theory, task}`: the card of the lesson in
  the course's chat, the one conversation of the course, as the mockup
  draws it; its `node` becomes the current one. `title` names the
  task in a line, which the course's page shows; `dir` is the lesson's
  folder inside `workspace/`, named by the model, and the lesson's page
  shows the learner its whole path, to open in their editor (entry 31);
  `theory` and `task` are text, drawn as the tutor's text is. One lesson is
  open at a time: a new `start_lesson` replaces the open one, as a later
  draft of the goal replaces the earlier. The model may open a lesson in any
  call once the goal is confirmed. gradus refuses a `start_lesson` whose
  `node` is not in the graph, or whose `dir` is out of the workspace or
  exists already; it makes the folder. A change of the route that removes
  the open lesson's node closes the lesson, as replaced.
- **Each lesson has its folder.** A next lesson writes a folder of its own,
  so the learner's earlier solutions stay where they were; gradus deletes
  nothing in `workspace/`.
- **The tools of execution** are those of entry 31, their paths counted from
  the course's `workspace/`:
  - `write_file {path, content}` — the files of a task, one call each, only
    inside the open lesson's folder: with no lesson open it is refused, and
    an earlier lesson's folder is not written;
  - `read_file {path}`, anywhere in the workspace, and `page` for a long
    file (entry 38);
  - `run {command, dir}` — `command` a list of arguments, not a line of a
    shell, matched against the list of `teacher.yaml`; `dir` the folder it
    runs in. Its result says an id of the run, random, given by gradus, the
    code it exited with and the end of its output. It fails when gradus
    refuses it: a command off the list, a path out of the workspace, no
    sandbox.
- **The tools of a call share its state.** gradus checks a change of the
  route against the graph, a verdict against the open lesson and the runs
  of the call, and a path against the course's `workspace/`: each tool has to
  know the course and what the call's earlier tools did. In an API's loop the
  tools run inside gradus. On an engine they run in `gradus mcp` (entry 27),
  which gradus now starts with the course's folder, written into the call's
  `mcp.json`: the server reads the journal once when it starts, reading
  only, and keeps in its memory what the call's tools did since. The server
  lives for one call, so its memory is the call's. gradus alone writes the
  journal, from the engine's stream, as before.
- **Modules: the standard library alone, for now.** A task of Go has a
  `go.mod` of its own with no `require`. Concurrency in Go is taught on
  `sync`, `context`, channels, `sync/atomic` and `testing` with `-race`; what
  `golang.org/x/sync` gives, the learner writes.
- **The verdict** is `give_verdict {passed, runs}`: whether the solution is
  right, and the ids of the runs it rests on. What the tutor says of it is
  the model's text. It is about the open lesson, and with none open it is
  refused. «Верно» closes the lesson; «неверно» leaves it open.
  - The mark is gradus's: a verdict with runs is `executed`, one with none
    `judged` (since 2026-12-23 one whose runs are all of commands that only
    read is `judged` too: below, "a command that only reads"). Each id must
    be that of a `run` of the same call of the model
    that ran in the sandbox, in the open lesson's folder, whatever code it
    exited with; otherwise the verdict is refused, and the model may give it
    again. An id is in a run's result alone, so a verdict that names it
    comes after the model was given the run's output. gradus checks that the
    mark is true, not how the model verified (entry 5).
  - Entry 6 holds whole: the tool, the line of the teacher's prompt to run
    rather than judge where the answer can be run, and the mark.
- **What calls the model** (entries 7 and 29), besides the chat's triggers:
  - «Подтвердить и построить маршрут»: `goal.confirmed` now calls the model,
    which builds the route; a later draft confirmed calls it again;
  - «Продолжить урок» with no lesson open: `lesson.asked`, the learner's,
    `{}`. With a lesson open it opens the lesson and calls nothing;
  - «Проверить»: `lesson.checked`, the learner's,
    `{lesson, files, omitted}` — `files` the text of the files of the
    lesson's folder as they were then, `[{path, text}]`, within a bound set
    when it is built; `omitted` the rest, `[{path, size}]`, which the model
    may read with `read_file`. gradus reads the folder as `read_file` reads:
    it follows no link and leaves nothing of the workspace, and a link, or
    a file that is not text, is in `omitted`;
  - «Пропустить»: `lesson.skipped`, the learner's, `{lesson}`. It closes the
    lesson, so «Продолжить урок» asks for the next. What a skip means for
    the node is the model's: gradus marks nothing by it.

  `lesson` is the `seq` of the `call.tool` that opened the lesson.
  «Проверить» and «Пропустить» act on the open lesson alone: one that names
  another lesson — a page left open while the lesson was replaced — is
  refused, `409`. All three are refused, `409`, while a call runs, as a
  message is. A question in a lesson is a message of the chat. The rest of
  entry 7 stands: nothing calls the model on a save or on a timer.
- **The tools of a call.** Until a goal is confirmed the model has the
  chat's tools alone. After, it has them, `draft_goal` among them, and
  `change_route`, `start_lesson`, `give_verdict`, `write_file`, `read_file`
  and `run`.
- **The context of a call** is that of entry 29 — the teacher's prompt, the
  whole journal as a conversation, the time of each entry, today's date, the
  tools — and:
  - `lesson.asked`, `lesson.checked` with its files, and `lesson.skipped`
    are the learner's turns;
  - after the journal, a turn of gradus's, the route as it stands: each
    node's key, title, state and the nodes it builds on, and the open
    lesson.

  Once a goal is confirmed the system prompt adds the teacher's part for
  the route and the lesson, from `teacher/`, and, since 2026-12-09, the
  subject's part after it (below, "when the prompt of the route and the
  lesson was written").
- **A course with a route opens its page** (entry 28), wherever it is opened
  from; before, its chat.

**Why.**

- The graph from the goal: the mockup, and entry 1 — nothing is written in
  advance, and a graph of one subject written as data is a course written in
  advance that someone has to keep. A kit's prompt can still suggest one.
- The whole graph: the owner decided with the mockup that the way to the
  finish is shown; the far topics as large ones keep it from claiming a
  precision it lacks.
- One tool for a change: a first route has ten nodes and more, and Codex
  allows 12 calls of tools in one call of the model (entry 27); a tool for
  each operation would not build it. One change checked whole never leaves
  the graph half changed. Keys the model gives let new nodes in one change
  refer to each other, which numbers given by gradus after the call could
  not.
- No new type of entry for the route: a change is a call of a tool, and the
  journal records those already; the projection reads them.
- «Подтверждено делом» needs something run (entry 29); a verdict judged by
  eye is a different fact, and the learner sees which one they have. The
  mark set by gradus from the runs the verdict names: a mark the model may
  set freely proves nothing, and a false «верно» on code with a race is the
  mistake the learner cannot see (entry 6). An id the model can only read in
  a run's result ties the verdict to output the model was given; any run of
  the call would not, since a turn may hold a run and a verdict together
  (entry 27).
- The state of a call in `gradus mcp`, read from the journal: the checks
  need the course, and entry 27 rejected a relay to gradus over a socket; the
  journal holds all the server needs, and one writer keeps it whole (entry
  30).
- A skip that closes the lesson: otherwise «Продолжить урок» would open the
  skipped lesson again, and only a message would move the learner on.
- A verdict that a `said` does not override: a later route built on the
  learner's words would wipe the proof of what they did.
- `write_file` held to the open lesson's folder, and a `start_lesson` into a
  new one: nothing of the learner's in an earlier lesson is written over.
- The snapshot at «Проверить»: the journal keeps what was handed in (entry
  12, raw evidence: code), so a better model may judge it again, and the
  model does not spend its calls of tools reading files.
- `write_file` and a folder for each lesson: the tools entries 14 and 31
  name; the model may add a test while it checks; nothing of the learner's
  is overwritten by the next lesson.
- The standard library: the sandbox downloads nothing (entry 31), and it
  covers the subject.
- A skip that marks nothing: whether a skip counts as «со слов» is the
  question of entry 22, deferred; the model decides it each time
  (decided since by entry 34).
- «Продолжить урок» as a trigger: the next lesson is a learner's step, and a
  verdict followed by a route changed and a lesson written in one call would
  pass Codex's limit of calls of tools (entry 27).

**Rejected.**

- A tool for each operation — `add_node`, `skip`, `reorder`,
  `adjust_difficulty`, as `docs/DESIGN.md` had them: see "Why".
- The model returning the whole graph on each call: entry 12.
- A base graph of the kit as data in `teacher/`: entry 1, and the mockup.
- `executed`, a boolean the model sets: unchecked, it proves nothing;
  checked against any run of the call, it passes a run and a verdict given
  in one turn, before the model saw the output.
- `gradus mcp` writing the journal itself: two writers of one journal.
  Asking gradus over a socket: rejected by entry 27.
- Any verdict «верно» making a node «подтверждено делом», its mark drawn
  beside: it mixes proof with an opinion, against entry 29's line.
- The files of the task inside `start_lesson`: one call, but no file could be
  written while checking.
- One flat `workspace/` for every lesson: the next lesson would write over
  the last, or gradus would delete the learner's files.
- The model reading the solution with `read_file` alone: the journal would
  keep only what the model chose to read, and the calls are few.
- Modules fetched by gradus outside the sandbox: a call over the network
  besides the model's, against principle 5. The sandbox reading the
  learner's cache of modules: an exception to "not the learner's home", and
  it is not checked that `go` writes nothing there.
- A button that runs the tests without the model, for entry 13: see entry
  13.
- A skip marking the node «со слов» by itself: see "Why".

**Not decided here.** Whether a course reaches its finish with nodes «со
слов», and how the tutor confirms the finish (entry 22;
decided since by entry 34). The date of a
node's last success (entry 11) and how a journal longer than the model's
context is cut (decided since by entry 33). The screen of a verdict, which
the mockup does not draw, and how «проверено на глаз» is drawn (decided
since, when the check's screen was built: below). Modules outside the standard library:
when a subject or a goal needs one.

**Decided since by the owner, on 2026-12-08, when the route was built:**

- **A change this gradus does not apply is passed over.** The projection
  replays each `change_route` whose result did not fail; one whose input
  the schema of the gradus that reads the journal refuses — an operation a
  later gradus added — or whose checks it fails is not applied, and the
  changes after it are applied to the route as it is, those that build on
  it failing in turn. The course opens and goes on, as a widget whose input
  no longer meets its schema is not shown (entry 29). Rejected: failing the
  reading of the course with the entry's number — a course lost to the
  interface over a change of gradus.
- **The projection lives in memory.** The graph is rebuilt from the journal
  each time it is read; no file of `state/` holds it. Rejected for now:
  `state/route.json` rebuilt after each change — nothing reads it, and a
  file that falls behind the journal is one more fault. It comes back when
  reading the journal is too slow.
- **The bounds of the graph**, which keep it drawable: a key of 40
  characters at most, a title of 80, the reason of 400, 8 nodes in
  `after`, 60 items in each list of a change, and 60 nodes in the route,
  large topics among them. A key is named once in `add`, `change` and
  `remove` together; `after` and `from` name nodes that stay after the
  change; a node is not added from itself; an item of `change` changes
  something; a change changes something. The lists of a change may be left
  out; `reason` may not. A node added from one that a later change removes
  keeps its `from`: it was added so, and «добавлен» is the state of a node
  with `from`; the key names no other node, since none is given again.
- **`gradus mcp -course DIR -call N`**: the engine is given the course's
  folder, absolute, and the `seq` of the call's `call.started`. The server
  reads the journal up to that entry and no further: it reads without the
  lock of gradus's process, which may be writing the next line, while every
  line up to the call's start is whole. What the call does after its start
  is in the server's memory. Its tools are built from the journal as an
  API's loop builds them in gradus — the chat's, and `change_route` once a
  goal is confirmed —, so an engine's check of its tools (entry 27) sees
  the same ones. A call with tools that names no course, or names it by a
  path that is not UTF-8, which the engine's configuration cannot hold,
  starts no engine.
- **The route in the context** is gradus's turn after the journal, once a
  goal is confirmed: one node a line, as JSON. An API gives a text of
  gradus's as the user's, opened by a line `[gradus]` before its time, and
  the system prompt says so; an engine's prompt gives it by `gradus`.
- **The teacher's part for the route** is `teacher/route.md`, a few lines of
  the contract — what the route is and the tool that changes it — and no
  pedagogy, until the prompt of the route and the lesson is written.

**Decided since by the owner, on 2026-12-08, when the course's page was
built:**

- **The paths.** `/courses/{id}` is the course: its page once the route has a
  node, else — or if the route cannot be read — the server sends the browser
  on, `303`, to `/courses/{id}/chat`, which is always the chat. The page has a link «Чат с тьютором» under the
  goal, the way back to the chat the course began in; the chat of a course
  with a route has a link «Маршрут» in its header. A chat opened while the
  course had no route opens the page by itself once a call of the model ends
  with a node in the route: «Подтвердить и построить маршрут» leads to the
  page, as the mockup's flow has it. Rejected: the page and the chat at one
  path, told apart by the state — a link could not name the chat; a link
  alone after the route is built, with no page opened — the mockup's flow
  goes to the page.
- **The interface reads the route** at `GET /api/courses/{id}/route`: the
  confirmed goal, null before one is, and the nodes as the projection keeps
  them. How a node's marks are drawn together is the page's: what is known of
  the learner first, then «добавлен», then a large topic. A node with `from`
  is «добавлен», not «добавлен: найден пробел» as the mockup has it: gradus
  does not know whether a gap or a question added it.
- **The layout of the graph** (superseded on 2026-12-13 by a remark of the
  owner: below, after the frame of the lesson), from top to bottom, in the
  mockup's grid: a node stands in the column of the first node of its
  `after`, a row below it; another it builds on, in the same row and the
  column beside, gives an arrow from the side; one lower or farther puts the node a row below all it
  builds on; a cell taken sends it to the next free column on the right. A
  node with `from`, which builds on nothing but it, stands beside it on the
  left, in a narrower column, the arrow dashed and blue. A long arrow goes
  down the gaps between the rows and the columns, never across a node. On the
  mockup's graph the rule gives the mockup to the pixel. Rejected: rows by
  the longest path — «Проектирование под ограничения» would leave the row of
  «Паттерны конкурентности», where the mockup draws it.
- **The finish** (superseded on 2026-12-13 by the same remark: below) is a
  light card under the last row, across the main columns: «Финиш: что вы
  будете уметь» and the abilities of the goal, one a line. An arrow leads to it from each node no other builds on, but a node
  added beside another. Rejected: an arrow from every such node — a long one
  from the node beside, past its column; no arrow to the finish at all — the
  mockup draws the chains ending in it. The mockup's arrow from a node
  another builds on is a departure.
- **Before the first lesson** the page says so, in the block of the lesson:
  «Вы ещё не начинали», «Первый урок», «Тьютор выберет его по маршруту»;
  «Продолжить урок» is muted until the lesson is built. No node is named:
  which lesson comes first is the model's.
- **«Проверено на глаз»** is drawn with the verdict, which gives it, and the
  legend takes it then; until then the legend is the mockup's. (Drawn since,
  when the check's screen was built: below.)

**Decided since by the owner, on 2026-12-08, when the lesson was built:**

- **The open lesson** is the last `start_lesson` whose result did not fail
  and whose input meets the schema of the gradus that reads the journal,
  while its node is in the route. A key of the route is never given again,
  so a node removed never comes back, and a lesson its removal closed stays
  closed: the projection needs no order of the two, and a lesson opened by
  a gradus whose input this one refuses is passed over, as a widget is
  (entry 29). The projection lives in memory, as the route's does.
- **`write_file` asks for the open lesson at each write**: a lesson the call
  opens is open for the call's later writes, so the folder is the call's
  state, not a value read when the call starts.
- **A lesson's folder** is a path inside `workspace/`, below it, with no
  link on the way and not there yet, made by gradus with the folders on the
  way; and it is not an earlier lesson's folder, nor inside one, nor holds
  one — else the new lesson would write into the earlier one's folder,
  should the learner have deleted its parents. Folders are compared in one
  case: the learner's disk may not tell cases apart, as macOS's does not. Rejected: a folder
  of one name, with no `/` — a rule of naming the model need not keep.
- **The bounds of `start_lesson`**: `node` of 40 characters at most, as a
  key; `title` of 120; `dir` of 200; `theory` and `task` of 16 KiB each, as
  a message of the chat — `theory` of 32 KiB since 2026-12-14, for its
  pictures of SVG (entry 24). Each is required and not blank.
- **«Продолжить урок» with no lesson open** is
  `POST /api/courses/{id}/lesson` with the body `{}` — JSON, as every
  request that changes something is, so that a page of another site cannot
  send it —, answered `201` with the entry `lesson.asked`. It is refused,
  `409`, before a goal is confirmed and while a lesson is open, besides
  while a call runs. The model is given the learner's turn «Asked for the
  next lesson: «Продолжить урок».».
- **The route in the context** marks the node of the open lesson with
  `"current": true`, and gradus's turn ends with the open lesson, one line
  of JSON — `lesson`, the id of the call that opened it, `node`, `title`
  and `dir` —, or «No lesson is open.». Its theory and task are in the
  conversation already, as the call of the tool.
- **The interface reads the lesson** with the route:
  `GET /api/courses/{id}/route` gives `lesson`, the open one with `path`,
  the whole path of its folder, or null; and `begun`, whether a lesson was
  ever opened, which tells «Вы ещё не начинали» from «Следующий урок».
- **The teacher's part** for the route, `teacher/route.md`, adds a few
  lines of the lesson's contract — `start_lesson`, its folder, the files by
  `write_file`, one lesson open at a time, a task of Go with a `go.mod` of
  its own and no `require` —, no pedagogy, until the prompt of the route
  and the lesson is written.

**Decided since by the owner, on 2026-12-08, when the lesson's screen was
built:**

- **The lesson's screen** is at `/courses/{id}/lesson`; the server sends a
  course with no node in its route on to its chat, as it does from its page.
  Its top line is the mockup's: the way back to the course's page, the
  course's name, the title of the lesson's node and «Чат», which hides and
  shows the chat. In place of the mockup's IDE, the lesson's folder: its whole
  path with «Скопировать путь», «Откройте её в своём редакторе», and its
  files, their names and sizes, as the disk holds them; the place of the
  terminal is empty until the check of a lesson is built (it holds since the
  runs of the lesson's last check: below). The screen is the
  window's height, and the folder and the chat scroll apart, the chat's field
  at its bottom. Rejected: the mockup's row that wraps — the chat would grow
  past the window, its field with it.
- **The files of the lesson** are `GET /api/courses/{id}/lesson/files`: the
  open lesson's folder read as `read_file` reads — no link followed nor
  listed, nothing outside the workspace, a link on the way to the folder
  refused —, its regular files by their paths, with their sizes, 200 at most
  and how many more, and whether the folder is not there; with no lesson
  open, `409`. The screen reads them when it comes, at the end of each call of
  the model and when the window takes the focus back from the learner's
  editor; nothing calls the model. Rejected: a button «Обновить» — one more
  departure, while the focus says when the learner comes back. Removed with
  the folder, by the frame of the lesson (below).
- **«Продолжить урок»** on the course's page: with a lesson open, a link to
  its screen; with none, it asks for one, `POST /api/courses/{id}/lesson`,
  and opens the screen, which says «Тьютор готовит урок…» while a call runs
  — drawn since entry 39 as the lesson's skeleton, the words a screen
  reader's — and fills in once the tutor's `start_lesson` is shown; a call
  that ends with no lesson leaves «Урок не открыт» and «Продолжить урок»
  there. A refusal reads the route again: a lesson opened since is opened.
- **The block of the lesson** on the course's page: with a lesson open, the
  mockup's «Вы остановились на уроке», the title of its node and «Задача в
  работе: …», the line of its task; between lessons — the lesson closed by a
  change of the route, and later by a verdict or «Пропустить» — «Урок
  закрыт», «Следующий урок» and «Тьютор выберет его по маршруту»; before the
  first lesson, as decided when the page was built, «Продолжить урок» now
  not muted.
- **The card of a lesson** in the chat, `start_lesson`, as the mockup draws
  it: «Урок · текущий узел» and the title of its node, «Теория.», «Задача.»,
  «Проверить» and «Пропустить», muted until the check of a lesson is built. A
  lesson no longer open — replaced, or closed by a change of the route — says
  «Урок · закрыт», with no buttons, and once its node is removed it is named
  by the line of its task. The learner's `lesson.asked` is not drawn, as a
  confirmation of the goal is not.
- **The chat beside the lesson** is the course's one chat from the lesson
  on: from the tutor's turn that opened the open lesson; with none open,
  after the learner's last «Продолжить урок»; with neither, the whole
  conversation. «Весь разговор» over it leads to the course's chat when
  anything is left out. Rejected: the whole conversation, scrolled to its
  end — what the mockup draws beside the lesson is the lesson's part, and
  the conversation before it would be drawn over it.
- **«Вы здесь»**: the node of the open lesson is drawn as the mockup draws
  the current node, over its other marks, and is counted in none of the
  counts, as the mockup counts it. The list of the courses gives each course
  its current node's title, `current`, and `begun`: a card's second line is
  «Вы здесь: «…»» with a lesson open and «Следующий урок — по маршруту»
  between lessons.

**Decided since by the owner, on 2026-12-08, when the check of a lesson
was built:**

- **The work is split in two**: the check's core — the requests, the
  snapshot, `give_verdict`, the journal and the projection — first; its
  screen — the buttons, the verdict drawn, the runs in the terminal's
  place, «проверено на глаз» on the course's page — after, as the lesson
  was (`RUN.md`).
- **The snapshot of «Проверить»** is `lesson.checked {lesson, files,
  omitted, more}`: the lesson's folder read as `read_file` reads, no link
  followed and nothing outside the workspace, a link on the way to the
  folder refusing the check. `files` holds the text of a file of 64 KiB at
  most, as `read_file` reads, and 256 KiB of text in all; a file past
  either, one that is not text — not UTF-8, or with a NUL —, a link and
  anything but a regular file are in `omitted` with their sizes. 200 files
  are named, as the lesson's screen names them, and `more` counts the rest.
  Paths are counted from the workspace, as `read_file` takes them. A folder
  the learner deleted is an empty snapshot. Rejected: the files past 200
  left out with nothing said — the model would not know of them.
- **The requests** are `POST /api/courses/{id}/lesson/check` and
  `POST /api/courses/{id}/lesson/skip`, with the body `{"lesson": n}`, the
  `seq` of the call of the tool that opened the lesson, answered `201` with
  the entry; a body that names no lesson, `400`; with no lesson open, on
  another lesson, with a folder that cannot be read and while a call runs,
  `409`.
- **The learner's turns**: «Asked to check the solution of the lesson
  t12: «Проверить».», with the snapshot as JSON; «Skipped the lesson t12:
  «Пропустить». The lesson is closed.».
- **`give_verdict`** takes `passed`, a boolean, and `runs`, a list of 20
  ids at most, both required. A run rests the verdict when it ran in the
  open lesson's folder or below it, compared as written, not in one case:
  a run elsewhere is refused, and the model may run again. `run` itself
  refuses the lesson's folder, or one below it, named in another case: on
  a disk that does not tell cases apart it is the lesson's folder, whose
  run the verdict would refuse. Rejected: the verdict comparing in one
  case — on a disk that tells cases apart it would rest on a run in
  another folder. (The refusal of `run` was decided by the orchestrator
  of the epic of a long course on the owner's behalf on 2026-12-09, from
  a review of the code; it awaits the owner's reading.) A verdict is on
  the lesson open when it is given, one the same call opened among them;
  after a verdict «верно» closed it, the next is refused. The result says
  the verdict, its mark and whether the lesson is closed.
- **What is known of a node** is given as gradus keeps it: the route's
  nodes at `GET /api/courses/{id}/route` carry `known` — `proven`,
  `judged`, `said`, or nothing —, and the route in the context gives the
  model each node's last verdict, `verdict: {passed, mark}`, beside its
  mark `said`.
- **The teacher's part** for the route, `teacher/route.md`, adds the lines
  of the check's contract — «Проверить» as the learner's turn with the
  files, entry 6's line to run rather than judge, `give_verdict` and its
  mark, what closes the lesson, «Пропустить» —, no pedagogy, until the
  prompt of the route and the lesson is written.

**Decided since by the owner, on 2026-12-08 and 2026-12-09, when the check's
screen was built:**

- **«Проверить» and «Пропустить»** in the card of the open lesson are the
  requests above, with the seq of the lesson; both are closed while a call
  runs. From «Проверить» until the call it started ends, the card says
  «Тьютор проверяет решение…» — drawn since entry 39 as a ring in
  «Проверить» and a bar under it, the words a screen reader's. Neither is
  drawn as the learner's message, as «Продолжить урок» is not. A refusal,
  `409`, says why under the card — the tutor still answers, the lesson is
  closed or its folder cannot be read — and the route is read again.
- **The verdict** is a card of its own in the chat, after the tutor's words
  of its call, up to the next card: «Вердикт · проверено запуском» or
  «Вердикт · на глаз», «Верно» or «Неверно» large — amber `#F2B866`, the
  colour of what was proven, and red `#FF9B8F`, the mockup's FAIL —, and
  under it the runs it rests on, each its command and its code of exit, or
  that it was killed at its limit. A verdict gradus refused is not drawn.
  The card of a lesson no longer open says how it ended: «Урок · пройден»
  after «верно», «Урок · пропущен» after «Пропустить», else «Урок ·
  закрыт».
- **The terminal's place** on the lesson's screen, at the foot of its main
  area as the mockup draws its terminal, holds the runs of the lesson's
  last check: each «$ command», its output as the tutor was given it — the
  end of a long one, after «…» — and its code of exit. A run gradus refused
  is not there; one still running is its command alone. Nothing is there
  before the lesson is first checked; while the tutor checks with nothing
  run yet, it says so. The output is not coloured: the mockup's amber and
  red lines would be gradus reading what `go test` says. Rejected: every
  run of the lesson in every call — a run of a question in the chat is no
  check.
- **«Проверено на глаз»** on the course's page: the background of a node
  ahead, a solid amber border of 2 px — «со слов» has a dashed one,
  «подтверждено делом» a fill — and an eye. In the legend after
  «подтверждено делом»; in the counts «проверено на глаз: N» after
  «Подтверждено делом: N», only while N is more than 0, so that the line is
  the mockup's otherwise. «Подтверждено делом» is drawn as the mockup draws
  it, filled amber with a check. The page draws `known` as the server gives
  it, not the mark `said` of the node, which a verdict overrides.
- **What the screen reads from the journal**: a run is the call of `run`
  and its result, «Run <id>: <command> exited with code N» and its output,
  as `internal/workspace` says it; a result of another shape is drawn as
  output alone. A verdict is the call of `give_verdict` whose result did not
  fail, on the lesson open then. The check's call is the call whose cause
  is the entry `lesson.checked`.

**Decided since by the owner, on 2026-12-09, when the prompt of the route
and the lesson was written:**

- **The system prompt of a call after the goal** is three parts of
  `teacher/`, in order: `prompt.md`, `route.md` and the subject's part,
  `go.md` (entry 9). Before the goal it is `prompt.md` alone.
- **`prompt.md` holds before the goal and after it**: a course begins with
  its goal, and what the tutor cannot do in the chat — see files, run code,
  set tasks — is said of the time until the goal is confirmed. Its lines
  of one way to answer a turn stay as they were: a wording that the card
  ends the turn and nothing is written after it was tried on Claude Code
  and made the tutor write its whole turn again under each card.
- **`route.md` stays the same for every subject**, and adds to the
  contract only facts of the state and the triggers: on a goal confirmed
  with no route yet, the whole route in one change; the route changed as
  the model learns what the learner can do, and as they ask; that
  «Продолжить урок» is a button of the course's page and of the lesson's
  screen, not a ready reply, which would send a message; to run what
  would show the solution wrong, not only what shows it works; nothing
  written over the learner's files, a test of the model's own in a file of
  its own; and the limits of a call — 12 turns and 12 calls of tools, one
  number for every provider (entry 27) — with what fits in one. A test holds
  the numbers to the code's.
- **The subject's part, `go.md`**, holds what is Go's alone: a task's
  `go.mod` with no `require` and the standard library, moved from
  `route.md`, and that code with goroutines is checked by `go test -race`,
  whose detector sees only a race that happens while it runs, so the test
  runs the goroutines at the same time. A test holds that every command it
  names is one `teacher.yaml` allows. Rejected: the lines of Go in
  `route.md` — the part of the route would be Go's, and the kit's part
  would have nowhere to grow from.
- **Tried on a real model**, `claude-opus-5-5`, on 2026-12-09: on Claude
  Code 2.1.331, through the proxy of entry 27, and on Anthropic's messages,
  each from the request to a lesson checked. The route was built whole in
  one change; a lesson was `start_lesson` and a `write_file` a file; a
  solution with a race that passes without `-race` was given «неверно»,
  `executed`, on `go test -race`, on both, on Anthropic's messages in a
  lesson not about goroutines; the fixed one «верно», `executed`, and its
  node «подтверждено делом». The model put a test of its own into a file of
  its own. No call ended on its limits. The proxy saw `api.anthropic.com`
  alone. The line under a card stays, accepted: entry 38, "What the tutor
  writes around a card".

**Amended by entry 38** (2026-12-14): the lines of the prompt above are
facts now, no rule among them. The one way to answer a turn is the fact
that a card, a message or a ready reply sent starts the next call at once,
and nothing can be sent while it runs; the whole route in one change, the
fact that the chat opens the course's page when the call that gave the
route its first nodes ends; running what would show the solution wrong, the
fact of what a run of what shows it works misses. «Nothing written over the
learner's files» is gone: the tutor writes in the lesson's folder whatever
it judges, and «Проверить» hands in the folder with it.

**Amended by entry 34**, on 2026-12-09. Once a goal is confirmed the model
has `propose_finish` too, besides the tools of the route and the lesson;
gradus's turn after the journal says the finish confirmed, or that the goal
has none yet. Whether a course reaches its finish with nodes «со слов», and
how the tutor confirms the finish, are decided there.

**Amended by entry 33**, on 2026-12-09. The context of a call gives the
journal shortened, its older lessons as entry 33 says, and the route after
it gives each node's last verdict with its time, `verdict: {passed, mark,
at}`.

**Decided since by the owner, on 2026-12-09, when the finish was built**
(entry 34), since `propose_finish` comes in the same calls as `start_lesson`
and `give_verdict`:

- **The result of a verdict kept names its lesson's folder**, as a string of
  JSON: «The verdict is kept on the lesson in the folder "lessons/03": the
  solution is right, executed. …». A folder is one lesson's alone, so the
  projection, and the chat, put a verdict on the lesson its result names, not
  on the last one opened before its result: the provider may give the
  results of one call of the model in another order than gradus ran them, and
  a verdict on a lesson the same call opened may come before that lesson's
  result. A result of an earlier gradus, which names no folder, is read by
  the order of the results, as before. A verdict «верно» read after the next
  lesson's result closes its own lesson, «right», not «replaced». The model
  sees which lesson its verdict went to. Rejected: showing that the order
  cannot happen — gradus's MCP server runs the tools of one turn in the order
  of their calls (entry 27, 2026-12-23), but the engine may still give their
  results in another; a field of the lesson in `call.result` — a change of the entry for
  what the result's words can say.
- **The lessons are in the order of the calls that opened them**, not of
  their results: the last lesson opened is that of the latest call, and one
  whose result comes after that of a later call is closed, replaced by it.
  It is the order of their cards in the chat and of the lessons that cut the
  context (entry 33), so the last lesson and the open one are now always the
  same. The chat reads the lessons so too, passes over a lesson gradus
  refused when it looks for the folder a verdict names, and reads a
  backslash in a folder as a slash: gradus keeps one as a slash on Windows,
  where it runs with no sandbox and no `run` (entry 31), and as a letter
  elsewhere, which the page does not know.
- **A lesson is opened under the lock of the route too**: the check of its
  node, the folder made and the lesson opened are one step, which a change of
  the route at the same time comes before or after, never between. A lesson
  whose node a change applied by the route removed is closed by the route in
  its history whichever of the two results the journal holds first.

**Decided since by the owner, on 2026-12-09, by the frame of the lesson**
with the IDE of entry 35, drawn in the mockup
([draft/mockup/README.md](../draft/mockup/README.md), "The lesson with the
IDE"). It took effect when the lesson's screen with the IDE was built, on
2026-12-10 (entry 35, "What the lesson's screen chose"); the lesson's screen
above, its folder and the runs of its last check, is gone with it.

- **Nothing of the lesson's screen above stays beside the IDE.** The
  lesson's folder — its whole path, «Скопировать путь», «Откройте её в
  своём редакторе» and its files with their sizes — and the runs of the
  lesson's last check in the terminal's place leave the page: code-server
  takes the whole main area beside the chat. The IDE's explorer shows the
  lesson's files, its terminal the learner's own runs; the model's runs
  stay where they are, in the verdict's card in the chat, each its command
  and its code of exit. The top line, the chat from the lesson on with
  «Весь разговор», the card of the lesson, «Проверить», «Пропустить» and
  the verdict stand as decided above. `GET /api/courses/{id}/lesson/files`,
  which the folder alone read, is removed with it, on 2026-12-10, after the
  review of the lesson's screen with the IDE: the lesson's folder is no
  longer given to the interface, the IDE shows it. `workspace.Files` goes
  with it; the snapshot of «Проверить» reads the folder as it did.
- **The states of the IDE take its place**, the chat beside them working:
  Docker missing or not answering, the learner not in its group, the image
  not built, building or failed, the container starting or fallen. The
  image is built from the lesson's page alone, by «Собрать среду» there.
  Entry 35, "Decided since … by the frame of the lesson".

Rejected: **the lesson's folder and the runs of the last check kept beside
the IDE** — the IDE's explorer and terminal show the files and the
learner's runs, the model's runs are in the verdict's card, and with no
editor of the learner's own there is no path to copy: kept, they would
repeat the IDE in a narrower main area.

**Decided since by the owner, on 2026-12-13, by a remark** on the page of a
course of twelve nodes: the graph in the mockup's grid ran 1384 px wide in a
column of 1040 at most, so the frame scrolled to the side; a node was a box
of 64 px with its title cut; and the finish was a light block of lines. The
learner changes the size of the window, and the graph must fit it with no
scroll to the side. The owner chose from drawings at the page's real size
and in its colours, the course's own route on them, with a control of the
column's width: a first round of four graphs and three finishes, and the
graph by lines on the whole page halfway through a course.

- **The graph by lines.** The nodes are rows of a list, from top to
  bottom, each title whole and wrapped where it is long, under it what is
  known of the node — none for a node not begun. On the left of the rows,
  tracks join them as a graph of commits draws its lines: each node is a
  station on its track. A row comes after all a node builds on: the rows go
  by the longest way to them from a node that builds on nothing, and those
  of one step by the mean place of what they build on, else in the order
  the nodes were added. A node stands on the track of the leftmost link
  that reaches it, or on the first free one; its links leave on its own
  track first, then on the first free ones. The graph is as wide as the
  page's column, and its rows are measured once drawn and again whenever
  its frame changes its size, so the tracks follow the text; on a frame
  narrower than 480 px the padding and the space between the tracks
  narrow. Since the rows no longer stand in a grid, «rows by the longest
  path», rejected above for the mockup's grid, is the rule.
- **The stations** keep the states and their colours: «подтверждено делом»
  filled amber with a check; «проверено на глаз» an amber ring with an eye;
  «со слов» a dashed amber ring; the current node a larger amber ring with a
  halo that pulses, where motion is not reduced, its row on `#2E2616` and
  «вы здесь»; a node not begun a grey ring, its title quieter; «добавлен» a
  blue ring with a plus, its link from the node it was added from a dashed
  blue track; a large topic a dashed square. The legend draws each state by
  its station. A track between two nodes known, or to the current node, is
  travelled, in amber; the rest are grey.
- **The finish** is the last station: a dark card under the rows, a flag in
  a circle, «Финиш», «что вы будете уметь» and the abilities of the goal, a
  hollow check before each, in columns as wide as they fit. A track leads
  to it from each node no other builds on, a node added beside it not
  counted, but from such a node, added from another and building on
  nothing else, as before. A link that would run up is not drawn: gradus
  refuses a cycle of `after`s, not one through `from`, so a node may come
  to build on the one added from it, and then its `from` is left out. With no goal it says «Финиш»
  alone. Once the finish is confirmed (entry 34) the flag becomes a check
  on amber, and the track to it from a node known is travelled.
- **A screen reader** reads the rows as an ordered list and each link by
  its words, as before: «От узла «…» к узлу «…»», «… к финишу».

Rejected: **the mockup's grid, scrolled to the side** — the remark itself;
**the grid scaled to the column** — the text shrinks with it, to nothing on
a narrow window; **rows of nodes in columns, the links in channels
between them** — a narrow window needs another drawing all the same, and
the channels cross; **steps with no lines, the links lit under the
pointer** — the route's shape is not seen at rest; **one column with the
links as arcs on the left** — the arcs of a long route stack into a wide
fan; **a light finish** — the block the remark was on, tidied; **a finish
folded into one line** — what the course is for hides behind a click.

**Decided since by the owner, on 2026-12-13, by a remark on the lesson's
chat: the steps of a task.** The owner's words: «сами выполненные задачи
должны помечаться как сделанные».

- `start_lesson` takes `steps` too, **optional**: the steps of the task in
  their order, each a thing the learner does, 1 to 12 texts of 2000
  characters at most, drawn by their Markdown. Entry 40 raised the limit
  to 8000 (2026-12-15, "the description of each task on its step").
- `give_verdict` takes `steps` too, **optional**: for a lesson opened with
  steps, a boolean a step, in their order, whether the solution shows it
  done. gradus checks the number alone: a verdict that marks steps of a
  lesson opened with none, or another number of them, is refused, and the
  model may give it again. What a step is and whether it is done is the
  model's.
- The marks of a lesson are those of the **last verdict on it that gave
  them**. `/api/courses/{id}/route` gives the open lesson's `steps` and its
  marks, `done`.
- Both fields are optional, so that the journals of the courses begun read
  as before: a lesson of no steps is drawn as it was. Entry 33 shortens the
  steps of an older lesson, one mark for them all, as its theory and task.
- The card of a lesson in the course's chat draws the steps as a numbered
  list under its task; the lesson's screen draws them marked, in its tasks
  (entry 35, "Decided since by the owner, on 2026-12-13").

Rejected: **the learner's own ticks**, and **a learner's and a tutor's mark
on each step**: a step done is a step the tutor's check confirms;
**`steps` required**: the journals of the courses begun would lose their
lessons.

**Amended by entry 40** (2026-12-15): the steps are the lesson's tasks,
given one at a time. «Проверить», the verdict and «Пропустить» are on the
current task; `give_verdict` no longer takes `steps`, whose earlier verdicts
are read on the lesson whole; a lesson closes on its last task, and gives
its node a verdict by all its tasks.

**Decided since by the owner, on 2026-12-14, by the page of a lesson**
(entry 24, "Decided since by the owner, on 2026-12-14, by the same remark:
the page of a lesson"): the lesson's tools gain `show_page`, the page of the
open lesson, offered with `give_verdict` once the goal is confirmed and
refused, as it is, with no lesson open. Its result names the lesson's
folder, and the projection ties the page to that lesson by it.

**Amended by entry 41** (2026-12-16): "Modules: the standard library
alone, for now" is the Go kit's fact, said by its `prompt.md`; a task of
another kit uses what its container holds, as its prompt says. The
commands are the course's kit's, and a course of a kit with no command has
no `run`, its verdicts judged.

**Amended on 2026-12-23: a command that only reads.** Decided by the
orchestrator of the epic, at the owner's request. A run of
`excalidraw-outline`, which prints a drawing as text, made a judgment of a
design read as «проверено запуском» on its card and «подтверждено делом» on
its node: any run made a verdict `executed`.

- **The kit's list says it**: a command of `teacher.yaml` may have
  `reads: true`, optional, beside `paths`. It is a fact of the command that
  the kit alone knows, and gradus checks it of no kit: said of a command that
  checks, it makes a verdict less than it is, never more. A list that does not
  say it is read as before, so a kit of the learner's own confirmed earlier
  stays confirmed. Of the binary's kits `excalidraw-outline` of System Design
  says it, and `rattle-doc` of Rattle, which prints the documents of the
  image. A command that shows what the solution made — `objdump`, `tshark`,
  `perf report` — does not, nor one that both reads and checks, as psql.
- **A verdict is `executed` when one of the runs it names is of a command
  that checks**, whatever it names beside it, as a node is when one of its
  tasks was (entry 40). One that names only runs that read is `judged`, and
  is kept: its card says it was judged by eye, with those runs under it.
- **The mark is read from the verdict's result**, which has said it since the
  first gradus that had the tool, by the projection of the lessons and by the
  chat alike; a result that says none is read by whether the verdict names
  runs, as before. So a verdict stays as it was given, whatever the kit's list
  says later, and one given before the word, on the outline alone, stays
  `executed`: the journal is not rewritten.
- The tutor is told it as facts: in the description of `run`, of each such
  command, in that of `give_verdict` and in `route.md`. The page of a kit and
  the card that confirms one say it in the synopsis, as a comment of the
  terminal after the command.

Rejected: `checks: false` — a word whose absence would mean true; **refusing
a verdict that names only runs that read** — what the tutor rests on is true,
and it is worth showing; **a new field in the journal** — the result holds the
mark already; **the mark by the kit's list when the journal is read** — a
change of the list would change verdicts given.

## 33. The context of a long course and the date of a node — Accepted; amended by entry 43

Decided by the orchestrator of the epic of a long course (`RUN.md`) on the
owner's behalf on 2026-12-09; awaits the owner's reading. It decides how a
journal longer than one lesson is given to the model, which entries 29 and
32 left open (`docs/DESIGN.md`, open question 5), and takes in the date of a
node, the proposed addition of entry 11. It amends the context of a call of entries 29 and 32: the journal
is no longer given whole.

**Measured**, in characters, with the context put together as gradus puts it
today — the system prompt, the tools and the conversation —, on the
journals of the probe of 2026-12-09 (entry 32, "when the prompt of the route
and the lesson was written") and on courses made of them, their lessons
repeated a day apart. A token is about three characters, give or take a
third: the text is Russian, code and JSON.

- The probes, a lesson or two each: 52 to 71 thousand characters, about 17
  to 24 thousand tokens; the system prompt after the goal 5,000, the
  descriptions of the tools 8,400, the rest the conversation.
- What weighs in it: the output of `run`, the snapshots of «Проверить» and
  the files of `write_file`, together 37 to 54 %; the tutor's words 11 to
  14 %; the theory and the task of `start_lesson` 4 to 11 %; the route
  after the journal 6 to 8 %.
- A lesson adds 15 to 44 thousand characters, by how many times it is
  checked; 30 lessons are 0.49 to 1.34 million characters, about 160 to 450
  thousand tokens, in every call, and an API's loop sends them again on each
  of its turns.
- Shortened as below, 30 lessons are 75 to 146 thousand characters, and
  each lesson more adds about a line. With the files, the outputs, the
  theory and the task of every closed lesson left out and nothing more, 30
  lessons are still 174 to 390 thousand, and each lesson adds 5 to 11
  thousand: the tutor's words stay.

**Decision.**

- **The journal does not change.** Only the context of a call is shortened,
  the same way for every provider, always, by the count of lessons — not by
  the size of the context and not by the window of a model.
- **A lesson**, for the context, is a lesson of the projection of the
  lessons (entry 32, "when the lesson was built"): the entries from the call
  of `start_lesson` that opened it — its result did not fail and its input
  meets the schema of the gradus that reads the journal — up to the call
  that opened the next; the entries before the first are the course's
  opening. The current lesson is the open one or, with none open, the last
  one opened. One rule cuts the journal: the lessons as that projection
  reads them.
- **Given whole**: the opening — the request, the answers, the drafts of the
  goal — and the current lesson.
- **The three lessons before the current one**, each shortened:
  - the snapshot of «Проверить» names its files by their paths and sizes,
    without their text;
  - the content of `write_file` is left out, its path kept;
  - the output of `run` is left out, the head of its result kept: the
    run's id, its command and its code of exit;
  - the text of `read_file` is left out, its path kept in its call;
  - the theory and the task of `start_lesson` are left out, its node, title
    and folder kept.

  Each call of a tool is still followed by its result (entry 27). What is
  left out is said in its place by a mark of gradus's, which says how many
  bytes it held and, but for the theory and the task, which are no file,
  that `read_file` reads a file as it is now. A result
  that failed, a refusal, is given whole. The tutor's words and the other
  calls of tools are given whole.
- **An older lesson** is one text of gradus's in the place of its first
  entry: its node and title, its folder and the paths of its files — those
  of its last «Проверить» whose text it held, or with none those written
  in it, as many as fit in 300 characters, and how many files more —, each
  verdict with its mark and its date, how it closed — right, skipped,
  replaced, or closed by a change of the route —, and each change of the
  route made in it, by the keys it added, changed, removed and marked as
  said, and its reason. After the text come the learner's messages and
  answers to the widgets in the lesson, in their order; a lesson asked
  for, «Проверить» and «Пропустить» are not given: the text says them. Its
  calls of tools, their results and the tutor's words are not given; the
  route as it stands is given after the journal anyway. Turns of the
  learner that then follow one another are one turn for a provider that
  wants roles to alternate: how they are joined is a detail of the build.
- **`change_route` whole**, with its result, in the opening, in the current
  lesson and in the three before it.
- **A draft of the goal the learner confirmed**, `draft_goal` with its
  result, and the confirmation are given whole in every lesson, an older one
  too. Decided by the orchestrator on the owner's behalf on 2026-12-09, when
  it was built; awaits the owner's reading.
- **The learner's words are given whole in every lesson**, in their order:
  the messages and the answers to the widgets. Replaced by entry 43, on
  2026-12-20: they are given in the lessons the context gives, and the
  search finds the older ones.
- **The bound** is gradus's own, the same for every provider, on what the
  model and gradus write: a course of 30 lessons is given in about 150
  thousand characters of context at most, and each lesson past them adds
  about a line. The learner's words are given whole and are not counted in
  it. The exact number, and the test that holds it — on a course with
  messages of the learner of a usual size —, are set when it is built.
- **The date of a node** is the time of the last verdict on a lesson of it,
  of either kind, given with that verdict in the route after the journal:
  `verdict: {passed, mark, at}`, `at` in the layout of the time of a turn,
  `2006-01-02 15:04 -07:00`. A mark `said`, a skip and a lesson opened do
  not change it. It is data for the model's decision what to revisit, not a
  rule (entry 11): the prompt adds no rule of repetition.

**Why.**

- By the count of lessons, not by size: the same journal gives the same
  context on every provider, a test can name what goes, and the context
  changes only where a lesson ends. A short course loses little: the files
  of a closed lesson are in its folder, which `read_file` reads.
- The current lesson whole: its task, its files and its checks are what the
  call is about; with none open, the lesson just closed is what the next is
  chosen from.
- Three lessons shortened rather than gone: the next lessons build on them,
  and the tutor's words say what was taught and how it went. Raw evidence —
  code, output, a snapshot — is what weighs, and the model has the folder.
- One line for an older lesson: past three lessons, what the model needs is
  what was learnt and how well, which the line and the route with the
  verdicts and their dates say. Without it the context grows with the
  course without a bound, as the measurement shows.
- The learner's words whole and outside the bound: they are «со слов»
  (entry 29), a wish said once — a goal, a topic to leave out — holds for
  the course, and how much the learner writes is not gradus's to cut. The
  bound holds what the model and gradus write, which grows with the course.
- `change_route` whole near the current lesson, its reasons among them; in
  an older lesson its keys and reason in the lesson's line: the route as it
  stands is given after the journal, and a long course changes it often.
- A mark in place of what is left out, inside the call: the pairs of a call
  and its result stay as every format wants them, and the model sees that
  something was there. The risk: the model may copy the mark into its own
  `write_file`; the probe of a long course is to see it.
- A goal confirmed whole wherever it is: the goal may be drafted anew and
  confirmed in the middle of a course (entry 32), the route leads to it, and
  neither the opening, which holds the first goal, nor the route after the
  journal says it.
- gradus's own bound, not a model's window: gradus does not choose the
  learner's model or plan, a local model's window may be small, and a
  subscription's quota and an API's bill grow with every character of every
  call.
- The date of the last verdict of either kind: what is known of a node is
  set by its last verdict (entry 32), and its date is the date of the same
  fact; a recent «неверно» matters to the model as much as an old «верно».
  "The last successful use" of entry 11 is read from the same verdict:
  `passed`, `mark` and `at`.

**Rejected.**

- The journal given whole to every call: see "Measured".
- Shortening by the size of the context: a context that changes at a
  threshold, which depends on the content and would differ by provider.
- A bound set by the window of the provider: gradus does not know the
  window of the learner's engine, and a large window is still paid for.
- Only the raw evidence of closed lessons left out, with no line for old
  ones; or the last lessons whole and nothing older shortened: neither has a
  bound.
- A date of its own for the last «верно» reached by running: it is read
  from the verdict and its date. The date of the last lesson opened: a
  lesson opened says nothing of what the learner can do.

**Not decided here.**

- **A summary of a lesson written by the model** — a field of
  `give_verdict` or a tool of its own. Not built now, and not rejected:
  what to remember of the learner would be the model's (entry 3), but a
  field of `give_verdict` misses a lesson skipped, replaced or closed by a
  change of the route; a tool is one more call within the 8 of entry 27,
  beside the runs, the verdict and a change of the route; it needs a line
  of the prompt; and only a probe would tell whether it helps. Return when
  the probe of a long course shows the tutor forgetting its older lessons.
  Decided since by entry 43, on 2026-12-20: a field of `start_lesson`,
  `previous`, the summary of the lesson the new one follows.
- **The size of a call in tokens**, as the provider counts them, in
  `call.ended`: not recorded; the probe of a long course measures the
  context by a script over the journal. Decided since by entry 42, on
  2026-12-17: `call.ended` holds the tokens of the call as the provider
  reports them.
- **Caching the prompt** in the adapter of Anthropic's messages: an API's
  loop sends the whole context on each of its turns.
  Decided since, on 2026-12-17, by the cache between calls below.
- A way for the model to read what the journal holds and the workspace no
  longer does — an earlier attempt, the output of a run.

**Decided since by the orchestrator on the owner's behalf, on 2026-12-09,
when the context of a long course was built; awaits the owner's reading:**

- **The bound** is 150,000 characters for a course of 30 lessons, and 1,000
  for each lesson past them, held by a test of `internal/tutor` on a
  synthetic course of lessons the size of the probe's: the system prompt,
  the tools and the conversation are counted, the request of the course,
  the learner's messages and the answers to the widgets are not. That
  course is given in about 86 thousand characters at 30 lessons and 97
  thousand at 60, about 360 more a lesson, while its journal holds 1.9
  million bytes at 30. The courses of the measurement above, made of the
  probe's lessons, are given in 61 to 118 thousand characters at 30 lessons,
  against 0.49 to 1.34 million whole.
- **The lessons**, their verdicts with their times and how each closed, are
  read by the projection of the lessons, in the order of the calls that
  opened them: a provider may give the results of two lessons opened in one
  call in the other order, and then the last lesson and the open one are
  both whole (since the finish was built the last lesson is always the open
  one, if one is: entry 32, "when the finish was built"). A lesson whose node a change applied by the route removed is
  closed by the route unless a verdict or a skip closes it before the next
  lesson or the end of the journal, as the projection keeps the verdicts.
  The time of a verdict is that of its result's entry, at which the
  projection keeps it.
- **The head of a run** that a shortened lesson keeps is the result's up to
  its output — the run's id, its command, which may hold a line break, and
  its code of exit —, not its first line.
- **The text of an older lesson** is a line of JSON; what its fields mean is
  said once, before the line of the first older lesson. The calls whose
  raw evidence is left out keep their other fields, in the order of their
  names.
- **`read_file`** in the three lessons keeps none of its text: its first
  line, gradus's since entry 38 was amended, says the size and the page of a
  file as it was; **a result that failed** is a
  refusal, short, and stays whole; **a change of the route** in an older
  lesson's line names the keys it marked as said too, else a change that
  only marks one would name none; **a lesson asked for, «Проверить» and
  «Пропустить»** of an older lesson are not given: its line says them.

**Decided since by the orchestrator on the owner's behalf, on 2026-12-09,
when the date of a node was built; awaits the owner's reading:** the date is
read from the journal alone; a verdict given in a call has none until its
result is written, and the route of that call was told before it; the date
is written in the layout of the time of a turn, one constant of gradus's.

**Decided since by the orchestrator on the owner's behalf, on 2026-12-09,
after the probe of a long course; awaits the owner's reading:**

- **The probe** went through six lessons of the owner's course on Claude
  Code. Asked in the sixth about the solution of the first, which was
  given as a line by then, the tutor guessed six paths for `read_file` —
  the folder right once, the file never —, each refused, six of the 8 calls
  of entry 27, and answered by "the usual scheme" of the task rather than by
  the learner's solution, as if it were what was discussed then. The line
  named neither the lesson's folder nor its files, and no tool lists a
  folder: "the model has the folder", said above, did not hold.
- **An older lesson's line names its folder and the paths of its files**:
  those of its last «Проверить» whose text it held, or, with none, those of
  `write_file` in it that did not fail, cleaned as a snapshot writes them,
  each once, with no size, whole, from the workspace; as many as fit in 300
  characters of paths, so that a line stays a line however long they are,
  and how many files more there are, not named: past the 300, those a
  snapshot named without their text — a link among them, which `read_file`
  refuses, and a snapshot does not tell one apart —, and those past its
  limit. The legend says what they are. It costs 100 to 350 characters a
  lesson, by the length of its paths: the test's course of 30 lessons, its
  paths about 90 characters long, is given in about 100 thousand
  characters, and 60 in about 122 thousand, about 740 a lesson; the probe's
  lessons, repeated to 30, in about 127 thousand, within the bound.
  Asked the same once more, with the line, the tutor read the first lesson's
  file at its first call of `read_file` and answered by the learner's own
  solution.
- **The return to a summary of a lesson written by the model** ("Not decided
  here") is not met by this probe: what the tutor lacked was the paths, not
  a summary. Return if, with the paths, the tutor still forgets its older
  lessons.

**Amended by entry 34**, on 2026-12-09: gradus's turn after the journal says
the finish of the course, so that a finish confirmed in an older lesson,
whose calls of tools are not given, is still seen; an older lesson's
`finish.confirmed` is not given, as a lesson asked for is not: gradus's turn
says it.

**Amended on 2026-12-14, by the page of a lesson** (entry 24): the `html` of
`show_page` is left out of every call of it the context gives, of the
current lesson too, its title kept, a mark of gradus's with the bytes it
held in its place: a page is up to 64 KiB, which the model wrote and need
not read again; to change it, it sends it again.

**Amended on 2026-12-17, by the cache between calls**, planned by the owner
after a measurement on the live gradus: on the 4th lesson of the owner's
course the learner wrote «привет», and the call wrote 94,869 tokens to
Claude Code's cache and read 111,827, its context 274 KB of conversation
and 11 KB of system prompt. The call before, 78 seconds earlier, had
written 103 thousand: the cache did not outlive a call. The engine was
given the whole conversation as one message on stdin, «Today is …» first
and the route last, and Anthropic's cache matches only up to a mark a
request set, so from one call to the next only the system prompt and the
tools, about 8.5 thousand tokens, were read.

**The probe**, on Claude Code 2.1.331 with gradus's flags, a synthetic
conversation of about 30 thousand tokens, two or three calls in a row:

| How the conversation is given | The first call writes | Each next call reads / writes |
|---|---|---|
| All on stdin, one text, as before | 29,364 | 0 / 30,247 |
| The turns before the lesson in `--system-prompt-file`, the lesson and the tail on stdin | 30,779 | 28,515 / 3,684, then 28,515 / 5,118 |
| `--input-format stream-json`, one message of three blocks: before the lesson, the lesson, the tail | 30,472 | 0 / 31,883, then 0 / 33,284 |
| `--input-format stream-json`, the conversation and the tail as two messages | 30,449 | 0 / 31,855 — and each message is a turn of the model of its own |

Claude Code sets its marks itself: on the system prompt and on the end of
the last message; only a mark writes the cache, and its time is an hour.
So its system prompt is the only part that one call leaves for the next.
In a call with no tools Claude Code also sends the whole of stdin to a
model of its own, Haiku, with no cache (29,655 tokens in the first row);
the owner's calls, with tools, showed none.

**Decision.**

- **The context goes from what does not change to what does**: the system
  prompt; the turns before the current lesson — the opening, the older
  lessons' lines and the three lessons shortened, all the same, byte for
  byte, in every call until another lesson opens —; the current lesson;
  last, the route as it stands and today's date. The request says how many
  of its turns are settled so; before the first lesson none are.
- **The boundary is the current lesson's first entry**, the call of
  `start_lesson` that opened it, not the end of the previous call: on Claude
  Code a moving boundary would change the system prompt, and so the whole
  of the cache, in every call.
- **An engine** — Claude Code and Codex alike — gets the settled turns in
  its file of the system prompt, after the teacher's, in the same lines of
  JSON as on stdin, and stdin the rest of the turns, then today's date and
  «Write the tutor's next turn». Codex reads that file as the model's
  instructions, the head of what it sends; OpenAI's cache matches the head
  of the text, so the same order serves it. Codex is not probed: the owner
  has no ChatGPT plan (entry 27). The turns stay lines of JSON, said as the
  conversation, in the system prompt as on stdin: a text of a turn — a run's
  output, a file read — cannot pass for the teacher's words or for another
  turn there either.
- **Anthropic's messages**, to Anthropic's own API — the base URL by
  default —, carry the four marks of the cache the format allows,
  `cache_control` ephemeral: on the system prompt, sent as one block; on the last message made of the settled turns alone — when
  the turn after them is of the same role and joins that message, on the
  message before —; since 2026-12-23, on the end of the conversation, below;
  and on the last message of each request of the call's
  loop, so that its next request reads all before it. The messages a call
  keeps carry none; each request marks its own. A local runtime of the
  format, at another base URL, is sent the system prompt as a text and no
  mark, as before: it keeps no cache of the kind and may refuse a field it
  does not know. Measured on Anthropic's API, below.
- **The end of the conversation** is marked on Anthropic's own API since
  2026-12-23, so that the next call of a lesson's chat reads the lesson's
  turns, which this call wrote. The request says how many of its turns the
  next call gives again, `Kept`: those the journal tells; after them come
  gradus's own on the course as it stands, the route and the drafts of a
  kit, and today's date. They are a block of their own in the last message,
  not one text with the learner's last words, since the cache compares
  blocks whole. The mark stands on one block in every request of a call's
  loop. Before the first lesson, when no turn is settled, three marks are
  sent, and the opening is read so too. Every other provider is sent what it
  was.
- **When the lesson's turns are written again**: after five minutes with no
  call, the time of the cache; after a call that ended with no word of the
  tutor's, since the learner's next message joins the last one in one text; once a
  failure of a kit given whole is no longer the last; and after a call of
  many tools. The API looks for an earlier entry among 20 blocks, the marked
  one the first. It counts calls of tools in a row as one, and their results
  so, but gradus gives each result right after its call, so a tool takes two:
  eight tools in a call fit, or five with a text before each. In the seven
  courses of the dev container the entry lay 11 blocks back at the most, in
  165 calls. The settled turns are read all the same, by their own mark, and
  the call after reads the lesson again. Accepted.
- **Today's date** leaves the head: an engine's stdin ends with it; an
  API's system prompt no longer has it, and a text of gradus's at the end of
  the last message says it. The OpenAI-compatible format sends no mark: a
  runtime with a cache of its own matches the head of the text, which no
  longer changes with the day.
- **The tokens of a lesson** (entry 42) are counted as before. The first
  call after a lesson opens writes the settled turns to the cache, once a
  lesson; the next calls read them.

**Measured after**, on a copy of the owner's course on gradus with this
order, two short messages in the chat of the same lesson: the first, the
first call of the new order, wrote 105,518 and read 208,375; the second
wrote **15,010** and read 90,213 — the 4th lesson's turns, about 26 KB,
are written again in each call, and grow with the lesson. Against 94,869
before. Writes of a few thousand tokens would need the lesson's own
turns read from the cache, which the probe shows Claude Code
cannot do across calls.

**Measured on Anthropic's own API**, on 2026-12-23, `claude-opus-5-6`, whose
shortest prefix a cache takes is 512 tokens: a course whose request is six
thousand characters, its goal confirmed, one lesson opened, then two short
messages in its chat two seconds apart, each a call of one request. By
`usage` in the journal:

| Message | Read | Written | Neither |
|---|---|---|---|
| the first | 10,813 | 18,162 | 4 |
| the second | 20,614 | 8,546 | 4 |

The first read the tools and the system prompt and wrote the rest; the second
read the 9,801 tokens of the turns before the lesson too. What it wrote is the
lesson's own turns, written again in each call, as on Claude Code: the mark on
the last message stood after the date, before which the next call puts new
turns, so no later call finds what it wrote.

**Measured with the mark on the end of the conversation**, the same day, on
the same API and model: a new course on the Go kit, one lesson opened, then
four short messages in its chat, each sent as the answer before it ended:

| Message | Requests | Read | Written | Neither |
|---|---|---|---|---|
| the first | 1 | 13,282 | 8,891 | 4 |
| the second | 1 | 21,604 | 807 | 4 |
| the third, answered after two calls of `run` | 2 | 44,379 | 1,293 | 6 |
| the fourth | 1 | 21,968 | 1,243 | 4 |

The second read the 8,322 tokens the first had written of the lesson, and
wrote its own new turns and the route with the date; the fourth read the
lesson past the third's calls of tools. By Anthropic's
[prices](https://platform.claude.com/docs/en/about-claude/pricing) of that
day, on this model a token written for five minutes costs 1.25 of one of
input, 5 dollars a million against 4, and one read 0.05, 0.20 dollars.

**Rejected.**

- **The end of the previous call as the boundary**: it changes the system
  prompt of every call on an engine, and with it the whole cache.
- **The conversation as several messages or blocks of `stream-json`**: the
  probe above; each message is a turn of the model, and a block is not
  marked.
- **The end of the conversation found by the text of gradus's turns** in the
  adapter: the request knows it, and a text changed would lose the mark with
  no error.
- **The engine's saved session**, `--resume`: the context of every call is
  put together from the journal (entries 27 and 29).

**Amended by entry 43**, on 2026-12-20: the context no longer grows with the
length of the course. The settled turns are the system prompt, the opening,
the goal confirmed last when no lesson given holds it, the course's memory
as it stood at the current lesson's first entry, ten lessons as lines with
the tutor's summaries and the learner's words, and one lesson shortened
before the current one, in place of three; a lesson older than these is not
given, and a search of the journal finds it. The bound and its test are
entry 43's.

## 34. The finish of a course: the model proposes it, the learner confirms it — Accepted

Decided by the owner on 2026-12-09, before the finish was built, from the
options the agent laid out with a recommendation; the text awaits the
owner's reading line by line. It decides whether a
course may reach its finish with nodes «со слов» and «проверено на глаз»
(entry 22), what the tutor does when the learner says "I know this", who
says the finish is reached and how the journal records it, what the
learner sees, and what becomes of the course after. It decides entry 22 and
what entries 29 and 32 left open of the finish.

The example the options were weighed on: the owner's course, concurrency in
Go, a route of twelve nodes. Near its end eight
are «подтверждено делом»; «Проектирование под ограничения» is «проверено на
глаз», a task of design with nothing to run; «Каналы и select» and
«sync.Cond» are «со слов», the learner said "I know this"; one large topic
was never split.

**Decision.**

- **gradus blocks no finish by the state of the nodes.** A course may reach
  its finish with nodes «со слов», «проверено на глаз» and large topics:
  whether the goal is reached is the model's to judge, by the goal — its
  «Зачем» and its term among it. What gradus does is to show the finish as
  it is: what is known of each node, counted, and the nodes not proven by
  doing named (below). Entry 22's suggestion, proof first, lives in the
  teacher's prompt as the model's choice, not in code.
- **"I know this" is the learner's message.** No button says it: the
  mockup's «Это я знаю» is a ready reply the model offers. The tutor
  chooses what to do with it — mark the nodes `said` with `change_route`,
  or check them by a short lesson, whose verdict «верно» reached by running
  makes them «подтверждено делом» —, and both exist already. The teacher's
  part for the route, `teacher/route.md`, is to say the facts, with the
  lines of the finish: `said` is the learner's word and proves nothing; a
  short lesson can check it; a learner who declines the check keeps it as
  their word. No code beyond those lines.
- **The finish is proposed by the model and confirmed by the learner**, as
  the goal is drafted and confirmed (entry 29):
  - `propose_finish {summary}` — a tool of the model, given with the tools
    of the route once a goal is confirmed (entry 32): a card in the chat,
    the tutor's words of why the goal is reached in `summary`, and what
    gradus knows of the route beside them. Its result says that the card
    is shown, or, for an input that does not meet its schema or a route
    with no node, why not; the model may call again. Its bounds are set
    when it is built, as a message's are.
  - The learner confirms it, «Подтвердить финиш», or says they are not
    ready, which opens the field «Напишите тьютору» with a beginning of
    the text, as «Изменить» of the goal does, and sends nothing by itself.
    The words and the look are the mockup's, drawn first and agreed with
    the owner.
  - Only the latest proposal shown may be confirmed, and once; an earlier
    one is replaced. A proposal made before the latest goal confirmed is
    not confirmed: it was about another goal. An open lesson neither stops
    the finish nor is closed by it.
- **The journal**: the proposal is a `call.tool` with its `call.result`, as
  every call of a tool is (entry 29); no new type of the model's. The
  confirmation is a new entry of the learner's, `finish.confirmed {tool}`,
  `tool` the `seq` of the proposal's `call.tool`, as `goal.confirmed` is.
  It is sent by `POST /api/courses/{id}/finish` with `{"tool": n}`,
  answered `201` with the entry; a body that names no proposal is `400`;
  a proposal not the latest shown, one confirmed already, one before the
  latest goal confirmed, and a call running are `409`.
- **The finish confirmed calls no model.** There is nothing to build, and a
  subscription's quota is shared with the learner's own work; the learner
  may write to the tutor. No trigger is added (entry 7): the model proposes
  the finish in any call once a goal is confirmed, after a verdict among
  them, within the calls of tools of entry 27 — a check takes 3 to 4,
  the proposal one more.
- **The projection**: the course is at its finish when its latest
  `finish.confirmed` comes after its latest `goal.confirmed`. It lives in
  memory, as the route does. What is known of the nodes at the finish is
  the route's projection up to the confirmation; before it, a proposal's
  card shows the route as it stands.
- **What the model sees**: gradus's turn after the journal (entry 32) says
  each finish confirmed — its time, the proposal it confirmed and the goal
  it reached, the `seq` of that goal's `goal.confirmed` — and whether the
  goal confirmed last has one yet. `finish.confirmed` is the learner's turn
  that names the proposal, as a confirmation of the goal is; in an older
  lesson of a long course (entry 33), whose calls of tools are not given,
  the lines of gradus's turn are what say it, an earlier goal's finish
  among them.
- **What the learner sees**, drawn in the mockup first and agreed with the
  owner:
  - in the chat, the proposal's card: the tutor's words, the counts of the
    course's page — «подтверждено делом», «проверено на глаз», «со слов»
    and what is ahead, the nodes not begun and the large topics —, the
    nodes not proven by doing by their titles, the large topics among
    them, and the two buttons; confirmed, it says the finish is reached and
    when, with no buttons; an earlier one says it was replaced. At the
    finish no node is current: the node of an open lesson is counted by
    what is known of it, as any other;
  - on the course's page, the card of the finish under the graph says it
    is reached and when, with the abilities of the goal, the same counts
    and the same nodes; the graph keeps its states, and its finish has a
    check (since 2026-12-13, on amber in place of the flag: entry 32);
  - in «Мои курсы», a card's second line says the finish is reached, but
    with a lesson open, when it says «Вы здесь: «…»» as before (entry 32):
    where the learner is now matters more than what was reached.
- **After the finish the course stays open.** The finish is a fact of the
  journal, not a lock: the chat, the lessons, «Проверить» and the changes of
  the route go on as before, and what comes next — revising, going
  deeper — is the model's with the learner. A new goal is
  a `draft_goal` confirmed, which calls the model to change the route for
  it (entry 32) — extend it, or build its new part anew, as the model
  judges —: no key is given again and the verdicts stand. The course's
  page then shows the new goal with no finish; the earlier finish stays in
  the chat. The teacher's prompt is to say, with the lines of the finish,
  that after the finish the tutor may offer a new goal if the learner wants
  to go on, and what it does with a goal confirmed on a route that has
  nodes already: `route.md` speaks today only of a route with none.

**Why.**

- No block by the states: a rule of what counts as done is pedagogy in code
  (entry 3, `AGENTS.md`). Proof first in code would never let the example
  finish — the task of design has nothing to run, the large topic is never
  proven — nor any subject where nothing runs. The model reads the goal:
  for a goal with a date a false "I know" costs more than ten minutes, for a
  learner short of time the order may be the other.
- The states shown at the finish: the product's value is proof instead of a
  feeling (`draft/mockup/README.md`, "What the owner decided"). A finish
  that does not say what rests on the learner's word would hide the
  difference the projection keeps (entry 32).
- "I know this" left to the model: both answers are built — `said` and a
  lesson —, and which fits is the pedagogy the model owns. Fixed replies in
  the interface are rejected by entry 29.
- The model proposes, the learner confirms: the finish was written down and
  confirmed by the learner (entry 29); that it is reached is said by both
  too. The model alone would record a finish the learner disagrees with,
  with no way back; the learner alone could press it on the third lesson,
  and the finish would say nothing the tutor judged.
- The proposal as a call of a tool and the confirmation as the learner's
  entry: the same shape as the draft of the goal and `goal.confirmed`, read
  by the same parts of gradus; a change of the route already needs no new
  type of the model's (entry 32).
- No call on the confirmation: the same reason as entry 29 gave for the goal
  confirmed while there was no route.
- The course open after: a goal with a date is worked on up to its day, and a
  course with its history, its verdicts and its folders is worth more to a
  next goal than a new course from nothing. Entry 32 already lets a later
  goal be confirmed and the route be changed for it.

**Rejected.**

- Proof first, in code: gradus refusing the finish while a node is not
  «подтверждено делом». See "Why".
- Speed with nothing shown: the finish with no count of what is proven —
  the learner would read a finish as proof.
- The learner's choice in the goal, a field of `draft_goal` — "prove
  everything" or "faster": a fixed format of the learner's answer (entry
  29), and the learner can say it in «Зачем».
- The finish by gradus, from the state of the route — every node proven or
  said: a rule of teaching in code, and the large topics would hold it.
- The finish by the model alone, a tool that records it: see "Why".
- The finish by the learner alone, a button «Курс пройден»: see "Why".
- A button «Я это знаю» in the lesson or on the page: a reply fixed in the
  interface (entry 29).
- A call of the model on the finish confirmed: see "Why".
- The course closed after the finish, read only: the learner could neither
  ask nor revise, and a next goal would start a course from nothing.

**Not decided here.** The words and the look of the finish — the card in the
chat, the page, the line of «Мои курсы» —, which the mockup draws first:
drawn and agreed by the owner on 2026-12-09, `draft/mockup/README.md`, "The
finish". The bounds of `propose_finish`, when it is built. Which package
holds the tool. (Both decided since, when the finish was built: below.)

**Decided since by the owner, on 2026-12-09, when the core of the finish was
built** — the tool, the journal, the projection and the prompt; its screen
comes after:

- **The package** is `internal/finish`, beside `internal/route` and
  `internal/lesson`: the tool needs the route, which `internal/widget` cannot
  import. It holds the tool, the entry `finish.confirmed` and the projection.
- **The bounds of `propose_finish`**: `summary` alone, required, not blank, of
  16384 characters at most, as the task of a lesson and a message of the
  chat are, and the theory was until it held pictures (entry 24); an object
  closed to other properties.
- **The latest proposal** is the latest shown by the order of the calls of
  the tool, not of their results: a card stands where its call is, and the
  order of the results of one call of the model is the provider's.
- **The goal in gradus's turn** is named by gradus's id of the call of its
  draft, `t12`, not by the `seq` of its `goal.confirmed`, which the model
  never sees: a draft is confirmed once, so the id names one goal. The turn
  gives each finish confirmed as a line of JSON, `{at, proposal, goal}`, then
  whether the goal confirmed last has reached its finish or has none yet; the
  line of none is in every call once a goal is confirmed. A course with no
  finish keeps its projections, its pages and its requests as they were: its
  context gains that line and the tool.
- **A finish of the same goal confirmed again** is not refused: a later
  proposal, after a finish, may be confirmed as any latest one, and gradus's
  turn lists every finish.
- **The confirmation** is `POST /api/courses/{id}/finish`, as decided above:
  a body with no `tool`, or one that names no proposal shown, `400`.
- **The lines of `teacher/route.md`**: `said` is the learner's word and
  proves nothing; a short lesson can check it; a learner who declines the
  check keeps the topic as their word; what goes first, speed or proof, the
  model decides by the goal — no line of proof first, in `route.md`,
  `go.md` or `prompt.md`; `propose_finish`, what the card shows, that gradus
  blocks no finish, the learner's two answers, gradus's turn, and that the
  course stays open, a new goal offered with `draft_goal`; a new goal on a
  route with nodes changes the route for it, the verdicts standing; a check
  with its verdict and a proposal of the finish fit in one call.
- **What is known at the finish**, the route's projection up to the
  confirmation, is read by the core; what the page and the list are given of
  it is decided with the screen.
- **A finish confirmed whose proposal is in an older lesson** of a long
  course, whose calls of tools are not given (entry 33), is the learner's
  turn with the proposal's words, so that it names nothing the model cannot
  see.

**Decided since, on 2026-12-09, when the finish's screen was built** — the
answers the owner delegated in the session and confirms at the end of the
epic; each may be overturned:

- **What the page and the list are given.** `GET /api/courses/{id}/route`
  gives `finish`, null or `{at, nodes}` — the finish of the goal confirmed
  last, when it was confirmed and the nodes with what was known of each then
  —, and `proposals`, `[{tool, nodes}]`, each proposal shown in the order of
  the calls with the nodes its card counts and names. The list of courses
  gives `finished`, the time of that finish, left out with none.
- **The route a card shows**: a proposal that may still be confirmed, the
  route as it stands, since that is what a confirmation records (above); one
  confirmed, the route at its confirmation; any other — replaced by a later
  proposal, or made before the latest goal confirmed — the route as the call
  it came in left it, at that call's end, as the board draws its first card:
  within a call the results of its tools may come in another order than its
  calls, and a verdict of the same call is known on the card all the same, as
  a confirmation, which comes after the call, knows it (found by the review of
  the epic; a call with no end, a crash, is cut at the proposal's result).
  `internal/finish` says which (`Cards`). Rejected: every card the route as it stands — the cards replaced
  would all say the same, and the board would differ.
- **No node is current in a card**, a proposal's too: the open lesson's is
  counted by what is known of it.
- **A proposal made before the latest goal confirmed**, never confirmed, is
  «заменено», with no buttons, as a proposal a later one replaced.
- **«Ещё не готов к финишу: » alone may be sent**: it says the learner is not
  ready; «Изменить в цели: » alone still may not. «Отправить» is amber then,
  as the board draws it.
- **The heading of the page's card of the finish** is the goal's «зачем» as
  it is: the board's «Пишу конкурентный код на Go уверенно» has no field of the
  goal behind it. Rejected: a field of the finish in `draft_goal` — a change
  of the model's contract for one line —, and a heading of gradus's own.
- **The last line of that card** says nothing of what the goal was for:
  «Курс открыт: можно повторять темы или поставить новую цель в чате с
  тьютором.»
- **The eye of «проверено на глаз»** is drawn with the board's line, 1.75 px,
  on the course's page too.
- The words the board does not draw, when «Подтвердить финиш» is refused or
  fails: the server's answer, 409, names which refusal it is, `why` —
  `replaced`, «Это предложение уже заменено: тьютор предложил финиш позже.»;
  `confirmed`, from another page, «Финиш уже подтверждён.»; `before-goal`,
  «Это предложение было о прежней цели: после него подтверждена новая.» —,
  and a call running names none: «Финиш сейчас не подтвердить: тьютор ещё
  отвечает.» Each reads the route again. A failure: «Не удалось подтвердить
  финиш. Попробуйте ещё раз.»

## 35. The lesson in code-server in the browser, in a container of the course that is also the boundary of the model's commands — Accepted

Decided by the owner on 2026-12-09, from the options the agent laid out
after a probe of three servers of an IDE (below, "The probe"), with
departures from the agent's recommendation where the owner chose otherwise.
Accepted the same day, after a probe of the container itself in the dev
container, with Docker in Docker (below, "The probe of the container"),
and amended by the owner's choices on what that probe found: a C compiler
in the image, the bridge by `docker exec`, the image built for the
learner's uid, a home that lives as long as the container. It replaces entry
31 but for its allowlist, and the parts of entries 9, 10, 19 and 24 that
entry 31 amended. It is built: the image and its build — the
Dockerfile, code-server's settings and its start script in the binary
(`internal/image`), the build by the learner's Docker on their action and
its state for the screen at `/api/environment` — are; so are the course's
container and the bridge of `/ide/` (`internal/container`), its start, its
state for the screen and its stop (below, "Decided since by the owner, on
2026-12-10, when the container was built"); and the model's commands in
the container, with the sandbox of the OS removed (below, "What the build
of the model's commands chose, on 2026-12-10"); and the lesson's screen with
the IDE and its states (below, "What the lesson's screen chose, on
2026-12-10").

**Decision.**

- **The learner writes the code of a lesson in code-server**, Coder's
  server of VS Code in the browser, on the lesson's page beside the course's
  chat, in an iframe. It is the only editor: the learner's own editor is
  neither a choice nor a fallback, and a lesson does not open without it.
- **code-server runs in a container of the course**, which holds the IDE
  and the subject's toolchain and nothing of gradus or of an engine: gradus
  and the learner's Claude Code or Codex stay on the machine, as entry 27
  has them.
- **Docker is a requirement of the learner's machine.** Without it no lesson
  opens, and gradus says to install it. Podman does not do, nor
  does a rootless Docker, and gradus says so (below, "Decided in the task of
  Podman").
- **gradus builds the image on the learner's machine**, from a Dockerfile
  embedded in the binary, by `docker build`, once, on the learner's
  explicit action, and again when the files it is built from change.
  Everything in it is pinned:
  - the base `codercom/code-server:4.149.1` by tag and digest (the index's,
    on 2026-12-09:
    `sha256:1f1b0f56afa94fff5296af7e691b8590be72642c0723f9a9c4315c2906628baa`);
  - Go's archive by version and sha256, for amd64 and arm64;
  - `golang.Go` 0.58.0, the Go extension, as a `.vsix` of Open VSX by
    sha256, installed from the file into a folder of the image that is
    read-only at run time;
  - gopls v0.24.0 by `go install` at that exact version;
  - Delve v1.27.2, the debugger, by `go install` at that exact version,
    since 2026-12-14 ("The IDE ready to debug" below);
  - **`gcc` and `libc6-dev` from Debian**, which `go test -race` needs —
    cgo and a C compiler —, by exact versions through
    `snapshot.debian.org` at a fixed time, checked by apt's signatures —
    the archive and its security updates at the same time, the first that
    holds the base's `libc6`, 2026-12-09 for the base of that day —;
    `libc6-dev` of the same version as the base's `libc6`.

  The image is built **for the learner's uid**: build arguments
  `LEARNER_UID` and `LEARNER_GID` renumber the base's user `coder` to them,
  and the image is tagged by that uid and by the files it is built from.
  The Dockerfile removes from the base:
  - **the built-in Copilot**: the extension Copilot Chat and the native
    runtime of its SDK, `@microsoft/copilot-sdk-linux-*`. The SDK's
    JavaScript, `@microsoft/copilot-sdk`, stays: code-server's
    `server-main.js` imports it at its start, and does not start without
    it. `chat.disableAIFeatures` is set besides;
  - **the base's ways to root**: the file of `sudo` without a password for
    `coder`, `fixuid`, which is set-uid root, and the set-uid bit of every
    other program. The base's `entrypoint.sh`, which runs `fixuid` and
    `sudo`, is not used: the image starts code-server by a script of its
    own.

  No registry of gradus's own, no release of an image.
- **code-server's settings** are a file of the image, copied into its user's
  data at each start: AI features, telemetry, updates, checks of
  extensions, recommendations and experiments off, Workspace Trust off,
  `task.allowAutomaticTasks` off; the workbench as the board of the lesson
  draws it, «Default Dark Modern» whatever the browser prefers and no
  secondary side bar (`workbench.colorTheme`,
  `workbench.secondarySideBar.defaultVisibility`: `hidden`), added on
  2026-12-10 with the lesson's screen — the dark one the image's, the light
  one gradus's since 2026-12-14, "The theme of the IDE" below —; for the Go extension,
  `go.alternateTools.gopls` at the image's gopls, its checks and updates of
  tools off, its survey and its welcome page (`go.showWelcome`) off, and no
  key of gopls's vulncheck, whose default is off; since 2026-12-14,
  `go.alternateTools.dlv` at the image's Delve and the profiles of launch
  and debug, `launch` ("The IDE ready to debug" below). code-server reads a
  configuration file of the image, read-only, so that it writes none.
- **The model's commands run in the same container**, and **the container
  is their boundary**: `run`, `go test` among it, through gradus, with the
  allowlist of entry 14 and its limit of time as they are. gradus runs a
  command by `docker exec` as the learner's uid, with `umask 022` — Docker
  starts it with 0000 — and the limit of time enforced inside the container,
  by `timeout -s KILL`: a `docker exec` killed on the machine leaves its
  command running in the container. The container has no network
  (`--network none`), runs as the learner's uid (`--user`), so that the
  files of the bind mount stay theirs, with every capability dropped
  (`--cap-drop ALL`), `no-new-privileges` and a read-only root. Nothing of
  the learner's home, no `~/.claude` or `~/.codex`, no variable of the
  learner's environment.
- **What is mounted and what is writable**, and nothing else:
  - the course's `workspace/`, a bind mount;
  - gradus's cache of the toolchain — `GOCACHE`, `GOMODCACHE`, `GOPATH`, the
    cache of gopls —, a named volume of Docker's, **named by the learner's
    uid**, on a folder the image makes the uid's, since a new volume takes
    the owner and the mode of that folder;
  - **the home, a tmpfs**: code-server's user data, the terminal's files.
    The IDE's state — open editors, its own settings changed by the
    learner — is lost when the container stops; the lesson's code is in
    `workspace/` and stays;
  - `/tmp`, a tmpfs **with `exec`**, where `go test` builds and runs its
    binaries — Docker mounts a tmpfs `noexec` unless told;
  - the folder of code-server's socket, a tmpfs.
- **The sandbox of the OS of entry 31 is removed**: `internal/sandbox`, the
  helper `gradus sandbox`, Landlock and seccomp on Linux, `sandbox-exec` on
  macOS, and the job of CI on macOS. The learner needs no Go toolchain on
  the machine: the container's is the subject's.
- **The learner's terminal in the IDE is their own**, with no sandbox of its
  own: it runs in the container, inside the same boundary.
- **`write_file` refuses paths under `.vscode/` and files
  `*.code-workspace`**: they are what the IDE reads and may act on, and the
  model is not to configure the learner's IDE. Only `write_file` is guarded
  so: a command of `run`, the code it runs, and the learner's terminal write
  in `workspace/` with no such limit, and the container is their boundary.
  What a `.vscode/` written so may start by itself, and how it is kept from
  the IDE, is "The settings of a folder" below.
- **Access: the container has no port; gradus bridges `/ide/`** of its own
  origin to code-server's unix socket, which lies on a tmpfs inside the
  container: **each connection is a `docker exec -i` of a relay of a few
  lines run by the Node of code-server's image**, which joins its standard
  input and output to the socket. No program is added for it, nothing of
  the socket reaches the machine's file system, and only Docker's API is
  used. gradus keeps the connections it opened, as an HTTP client keeps
  its own. code-server runs with no password behind it (`--auth none`),
  and gradus checks the request: its `Host`, as it does already, and on the
  upgrade to a WebSocket its `Origin`, which must be gradus's own — **one
  missing is refused as a foreign one**, a check that is new, since the
  protection against another site's request covers no GET and code-server
  itself takes a WebSocket with no `Origin`. code-server's own switches:
  `--disable-telemetry`, `--disable-update-check`,
  `--disable-workspace-trust`, `--disable-proxy`, no gallery of extensions
  (`EXTENSIONS_GALLERY='{"serviceUrl":""}'`), and
  `--reconnection-grace-time 300`.
- **A file of `workspace/` is never gradus's page.** The bridge passes
  code-server's answers with their headers unchanged, and gradus serves no
  file of `workspace/` under its origin by any other way. code-server gives
  a file of the container — an HTML or an SVG the model wrote among them —
  with `Content-Security-Policy: default-src 'none'; sandbox` and
  `X-Content-Type-Options: nosniff`: it opens in an opaque origin, with no
  script, and reaches nothing of gradus's. The tests of the bridge check
  that such a file comes through `/ide/` with `sandbox` in its policy.
- **A course's container lives while its page does**: gradus starts it for
  the lesson's page, and stops it once no page of the course is open, and
  when gradus stops. The grace of a reconnection is 300 seconds, not
  code-server's three hours: the extension host and gopls of a page gone
  live as long as it.
- **What leaves the machine** (entry 27) gains one written exception: the
  build of the image fetches programs, not the learner's data, from these
  hosts by name — `registry-1.docker.io`, `auth.docker.io` and
  `production.cloudfront.docker.com` for the base; `go.dev` and
  `dl.google.com` for Go; `open-vsx.org` and `openvsx.eclipsecontent.org`
  for `golang.Go`; `proxy.golang.org`, `storage.googleapis.com` and
  `sum.golang.org` for gopls and Delve; `snapshot.debian.org` for `gcc` and
  `libc6-dev`. While a course works its container has no network.
- **The dependencies are accepted**: the image `codercom/code-server`
  4.149.1 (MIT), Go's archive, `golang.Go` 0.58.0 (MIT), gopls v0.24.0
  (BSD-3-Clause), Delve v1.27.2 (MIT), Debian's `gcc` (GPL-3.0-or-later,
  with the GCC Runtime Library Exception) and `libc6-dev`
  (LGPL-2.1-or-later), which stay in the image and are linked into nothing
  of gradus's, and Docker on the learner's machine.
- **The dev container runs Docker in Docker**, a daemon of its own in a
  privileged container, so that the container of a course is built and
  tested where gradus is developed. Entry 31 rejected Docker in Docker for
  the dev container when a container was a way for the model's commands
  alone, beside a sandbox of the OS; the container is now the product's
  boundary, and a boundary untested where it is developed is not held. What
  Docker in Docker buys over the host's socket is separation, not safety:
  images, containers and paths of its own, not the host's (below, "Not
  covered, and known").
- **A token of gradus for a machine shared with other users** was put off
  here; entry 46 decides it, for the IDE too, whose address holds a key.
- **The work** is three tasks: the image and its build; the course's
  container and the bridge of `/ide/`, with its checks of `Host` and
  `Origin`; `run` in the container, with the refusal of `.vscode/` and the
  removal of the sandbox of the OS.

**Why.** On 2026-12-09 the owner decided to work in an IDE in the browser,
on the lesson's page, rather than in the learner's own editor: that is what
changed since entry 31. Of entry 31's reasons against "the kit's container
with all of gradus and an IDE in the browser", three are lifted: no engine
lives in the image, so no sign-in to Claude Code or Codex is made in it or
mounted into it; Claude Code is in no image, so its Commercial Terms are not
in question; and the Go extension outside Microsoft's marketplace is
checked — `golang.Go` on Open VSX, MIT, installed from its `.vsix` with no
network. The rest the owner now accepts: Docker on the learner's machine; an
image, built on that machine, so that gradus has no image to release for
amd64 and arm64; Docker in the dev container. The container buys what no
choice on the machine did: the IDE's terminal, its extensions and the
model's commands see nothing of the learner's home. On the machine, with
its environment cleaned and a home of its own, the terminal of code-server
still read `~/.claude/.credentials.json` by its whole path, as the learner
can; and one boundary, the container's, replaces a sandbox written three
times — Landlock with seccomp, `sandbox-exec`, none on Windows.

**Why, after the probe of the container.** The container held what the
decision asked of it, and the probe found what the decision had not said.
`go test -race` is the subject's own check, and it needs cgo and a C
compiler, which the base lacks: Debian's, by a snapshot of its archive, is
pinned to a time, and its signatures are checked by apt. The base's own
sources name a snapshot of 2026-11-23, but its `libc6` came later, by a
security update: the snapshot is the first that holds it. The bridge by
`docker exec` needs no bind mount: a socket's path on the machine is bounded
to 108 bytes, which a course's folder in the learner's home may pass, and whether
Docker Desktop on macOS carries a socket through its file sharing could not
be checked here, while `docker exec` is Docker's API on every machine; it
costs about 130 milliseconds and a process of about 45 MB a connection, and
the connections are kept. The image built for the learner's uid gives the
uid a name in the container and keeps the cache volume of one uid, where a
uid with no name works but greets the terminal with "I have no name!", and a
volume shared by two uids refused the second. A home on a tmpfs keeps
nothing a lesson needs: its code is in `workspace/`, and the settings that
matter are gradus's, written at each start.

**The probe**, of 2026-12-09, in the dev container (Linux 7.2, amd64, Go
1.27.4, Chrome Headless Shell of `playwright` 1.65.2), in a folder of its
own outside the repository. Each server was started under
`strace -f -e trace=connect,sendto,sendmmsg`, with `HTTPS_PROXY` and
`HTTP_PROXY` at `tools/hostlog/` and `NO_PROXY` and `ALL_PROXY` unset;
Playwright opened it, opened a `.go` file with an error of type in it,
waited for gopls's diagnostic, opened a terminal and ran a script in it
that wrote the user, the home, whether `~/.claude` and `~/.codex` were
there, and the names of the environment. curl tried the access, and a
reverse proxy of a few lines on Go framed the IDE in a page on another
port, both on the IDE's own port and under `/ide/` of the page's origin.

- **code-server 4.149.1** (Code 1.149.1, 2026-12-09):
  `https://github.com/coder/code-server/releases/download/v4.149.1/code-server-4.149.1-linux-amd64.tar.gz`,
  sha256 `28d330e82b77898d1340e8cc1cd9a811b5e6134e321120a93ae8f92e0241e2fe`
  (arm64 `4892a40b95b68cf3b839dff4b4e73eba1dbf8fc574a485604f735b635ff655a1`),
  the same as the release's digest; 252 MiB, 725 MB unpacked, of which 386
  MB are the built-in Copilot Chat 0.77.0 and `@microsoft/copilot-sdk`
  2.0.3, both MIT; Node 24.22.3 inside; MIT; Linux and macOS, amd64 and
  arm64. Its gallery is Open VSX unless `EXTENSIONS_GALLERY` says otherwise,
  and its user's settings are a file of the server, which gradus can write.
  - `golang.Go` 0.58.0, `https://open-vsx.org/api/golang/Go/0.58.0/file/golang.Go-0.58.0.vsix`,
    sha256 `bc638d118041fe91c2b437c7bc478adac9e1b9525490ab39770f4bf10f58a78d`,
    the same as Open VSX's own; MIT; requires Code 1.110 or later.
    `--install-extension` of the `.vsix` with the proxy pointed nowhere
    installed it and connected nowhere. With `go.alternateTools.gopls` at a
    gopls v0.24.0 and its checks of tools off, the diagnostic came about a
    second after the file opened, with no network. With no gopls the
    extension only offers to `go install …@latest` and fetches nothing by
    itself.
  - By default, besides the proxy's `api.github.com`, `go.dev`,
    `mobile.events.data.microsoft.com`, `proxy.golang.org` and
    `sum.golang.org`, and the browser's `open-vsx.org`, **code-server's own
    telemetry went to `v1.telemetry.coder.com` past the proxy**, 164
    connections in two minutes, seen only by strace. With
    `--disable-telemetry --disable-update-check --disable-workspace-trust`,
    no gallery and the settings off: no connection of any kind, neither
    through the proxy, nor past it, nor from the browser.
  - Access: a password or nothing, no token of a connection. It refuses a
    WebSocket of a foreign `Origin`, another port of 127.0.0.1 among them,
    and does not check `Host`: **with `--auth none` on a TCP port, a
    request of DNS rebinding got the WebSocket, and so the terminal.** No
    header forbids framing it; `/proxy/<port>/` reaches any local port until
    `--disable-proxy`. On a unix socket of mode 600 with `--auth none`,
    under `/ide/` of the page's origin through the reverse proxy, the
    workbench, its WebSockets, gopls and the terminal worked in the iframe.
  - The terminal runs as the server's user, in the server's whole
    environment: started as it inherited it, it saw the dummy
    `ANTHROPIC_API_KEY`, `CLAUDE_CONFIG_DIR`, `CLAUDE_CODE_*`,
    `SSH_AUTH_SOCK`. Started by `env -i` with a short list and a home of its
    own, it worked and saw that list, and still read
    `/home/vscode/.claude/.credentials.json` by its whole path (checked by
    `test -r`, never read). Started with the `VSCODE_IPC_HOOK_CLI` of the
    dev container's VS Code inherited, code-server passed its folder to that
    VS Code and exited.
  - A `.vscode/tasks.json` of `runOn: folderOpen` did not run with
    Workspace Trust off, nor with `task.allowAutomaticTasks` set on in the
    folder's settings; the other settings of a folder were tried on
    2026-12-23, "The settings of a folder" below.
- **OpenVSCode Server 1.109.5** (Gitpod, MIT,
  `openvscode-server-v1.109.5-linux-x64.tar.gz`, sha256
  `b433bf4f0227321a7014d8460d10a8f958adc0f45aa79bd889e84e65e8f88363`): its
  last release is of 2026-02-20, and `golang.Go` 0.58.0 refused to install
  in it, "not compatible with VS Code '1.109.5'" (0.56.1 did). Its user's
  settings live in the browser, so gradus cannot turn its gallery off; its
  webviews come from Microsoft's `*.vscode-cdn.net`; it checks neither
  `Origin` nor `Host`, and its token is a cookie that is not HttpOnly, which
  a page of any other port of 127.0.0.1 reads. Linux only.
- **`code serve-web`** of Microsoft's CLI 1.149.1 (sha256
  `99c0a2e5000b4a11b18c87b2dd6dfbc87a56625390ee5f1ad006f5c415827a15`, as
  `update.code.visualstudio.com` lists it): the server it runs is under the
  Visual Studio Code Server License Terms, which allow it only with a
  licensed Visual Studio Code, "solely to develop and test applications",
  and forbid to "combine it with any of your applications for others to
  use" and to "work around any technical limitations". With no
  `--commit-id` it downloaded the latest server, 1.150.0, out the same
  day; it reached Microsoft's telemetry, experiments, Copilot and the
  Marketplace; `X-Frame-Options: SAMEORIGIN` keeps it out of a frame of
  another origin. The Go extension was not installed in it: that takes
  `--accept-server-license-terms`, and the agent did not accept Microsoft's
  terms for the owner.
- **Eclipse Theia** was not probed: it has no ready server for the browser
  to download — it is built as a framework or taken as an image —, and it is
  under EPL-2.0, outside `ALLOWED_LICENSES`.

**The probe of the container**, of 2026-12-09, in the dev container with
Docker in Docker (Docker 29.10.1 with the containerd snapshotter, BuildKit
0.35.1, Linux 7.2, amd64, Go 1.27.4, Chrome Headless Shell of `playwright`
1.65.2), in a folder of its own outside the repository. Hosts were taken two
ways at once: `tools/hostlog/` as `HTTPS_PROXY` and `HTTP_PROXY` of the
build, given as build arguments with `docker build --network host`, so that
the build reached the proxy on 127.0.0.1; and `sudo strace -f -tt -s 300 -e
trace=connect,sendto,sendmmsg,sendmsg,write -p <dockerd> -p <containerd>`,
started before the pull, the build or `docker run`, which follows every
process the daemon starts — the steps of a build, the container's processes,
each `docker exec` — and whose writes give the names of the DNS queries.

- **The image.** A temporary Dockerfile: `FROM` the base by tag and digest;
  `USER root`; the file `/etc/sudoers.d/nopasswd` and `fixuid` removed;
  `extensions/copilot` and `node_modules/@microsoft/copilot-sdk-linux-*` of
  `/usr/lib/code-server/lib/vscode` removed; Go 1.27.4 by `curl` from
  `https://go.dev/dl/go1.27.4.linux-${TARGETARCH}.tar.gz` and `sha256sum
  -c` — amd64 `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`,
  arm64 `3392582988a273a87ab5043ee1b2c9c17a2c3c00580bf9326c47a2e0aaaeac92`,
  as `https://go.dev/dl/?mode=json&include=all` gives them — into
  `/usr/local/go`; `GOBIN=/usr/local/bin go install
  golang.org/x/tools/gopls@v0.24.0`, with `GOTOOLCHAIN=local`; the `.vsix`
  by `curl` and `sha256sum -c`, installed by `code-server --extensions-dir
  /usr/lib/gradus-ide/extensions --install-extension <file>`; the settings,
  a configuration file of one line, `auth: none`, and a start script that
  copies the settings into the home and runs `code-server --config <file>
  --auth none --disable-telemetry --disable-update-check
  --disable-workspace-trust --disable-proxy --socket /run/ide/ide.sock
  --socket-mode 600 --user-data-dir "$HOME/data" --extensions-dir
  /usr/lib/gradus-ide/extensions /workspace`; `ENV` `GOCACHE`, `GOMODCACHE`,
  `GOPATH` and `XDG_CACHE_HOME` under `/cache`, `GOPROXY=off`,
  `GOTOOLCHAIN=local`, `EXTENSIONS_GALLERY='{"serviceUrl":""}'`.
  - Deleting `@microsoft/copilot-sdk` as well broke the build's install of
    the extension, and code-server's start: `ERR_MODULE_NOT_FOUND: Cannot
    find package '@microsoft/copilot-sdk' imported from …/server-main.js`.
    Without the extension and the native runtime it starts, and shows no
    chat. The two are 169 MB and 206 MB of the base, which stay in its layer:
    a later layer hides a file, it does not shrink the image.
  - `COPY --chmod=0644` also gave its mode to the folder it made, which no
    one but root could then enter: the folder needs its own `chmod 0755`.
  - Built with no cache and the base present: 36 seconds — Go 4.7, gopls
    19.4, the extension 5.5, the export 13. The pull of the base: 22
    seconds, 432 MB compressed. The image: 2.03 GB on disk, 513 MB of
    compressed content; its layers of Go 296 MB, of gopls 44 MB, of the
    extension 3.5 MB.
  - Reached: the pull, by the daemon, `registry-1.docker.io`,
    `auth.docker.io`, `production.cloudfront.docker.com`; the steps, through
    the proxy, `go.dev` and `dl.google.com` (its redirect),
    `proxy.golang.org`, `storage.googleapis.com` (its zips), `sum.golang.org`,
    `open-vsx.org` and `openvsx.eclipsecontent.org` (its file). Nothing went
    past the proxy. With no `# syntax=` line no frontend of BuildKit is
    pulled; BuildKit wrote its attestation of provenance locally.
- **The container**: `docker run -d --network none --user 1000:1000
  --cap-drop ALL --security-opt no-new-privileges --read-only --tmpfs
  /home/learner:rw,nosuid,nodev,size=256m,uid=1000,gid=1000,mode=0700
  --tmpfs /tmp:rw,exec,nosuid,nodev,size=1g,mode=1777 -v
  <course>/workspace:/workspace -v <volume>:/cache <image>`, with
  `HOME=/home/learner`, and `/run/ide` a bind mount or a tmpfs (below).
  - Started with nothing writable, it failed on the home; with only the home,
    code-server ran, and `go test` failed: `mkdir /tmp/go-build…: read-only
    file system`; with `/tmp` mounted as Docker mounts a tmpfs by default,
    `noexec`, `fork/exec /tmp/go-build…/lesson.test: permission denied`.
    With the mounts above it all worked: the home held 2.5 MB after a
    session.
  - A new named volume takes the owner and the mode of the image's folder:
    root's, 755, refused uid 1000 (`mkdir /cache/go-build: Permission
    denied`); a folder of mode 1777 in the image, or a bind mount of a
    folder the learner owns, worked.
  - Inside, by `/proc/1/status`: `Uid` and `Gid` 1000, `CapInh`, `CapPrm`,
    `CapEff`, `CapBnd` and `CapAmb` 0, `NoNewPrivs` 1, `Seccomp` 2, Docker's
    profile; the root mounted `ro`; only `lo`; `curl
    https://proxy.golang.org/` could not resolve, `curl http://1.1.1.1/` got
    `ENETUNREACH`; `test -e` found no `/home/vscode`, `~/.claude`,
    `~/.codex`, `~/.claude/.credentials.json` or Docker's socket, read
    nothing; no variable of an engine, of a key, of SSH or of GitHub. `sudo
    -n true`: "The "no new privileges" flag is set, which prevents sudo from
    running as root"; set-uid `sudo`, `su`, `mount` and others stay in the
    base, disarmed the same way.
  - The files a save in the editor, the IDE's terminal and `docker exec
    --user 1000:1000 -w /workspace <ctr> sh -c 'go test ./... && go build
    … && echo … > f && mkdir sub'` wrote in `workspace/` were all uid and
    gid 1000 on the machine. Those of `docker exec` were `0666` and its
    folders `0777`: its umask is 0000, code-server's 0022.
  - With `--user 1234:1234`, a workspace of that uid and its own tmpfs:
    code-server, its socket, `go test` and the files were 1234's; `whoami`
    said "cannot find name for user ID 1234"; and gopls failed on the cache
    volume uid 1000 had written first: `mkdir /cache/xdg/gopls/…:
    permission denied`.
  - A `docker exec` killed on the machine left its `sleep 300` running in
    the container; `timeout -s KILL 2 sleep 30` inside ended it, 137.
  - Memory: 535 MiB with one page of the IDE, code-server, the extension
    host, gopls and a terminal; 810 MiB after three pages were opened and
    closed, whose extension hosts and gopls stayed for code-server's grace
    of a reconnection, three hours by default.
- **The bridge.** code-server 4.149.1 has `--socket` and `--socket-mode`: the
  socket was `srw-------`, the uid's.
  - Through a bind mount of `/run/ide`, the machine's processes of the same
    uid reached it, about 2 ms a request through the proxy; its path on the
    machine, in the probe's folder, passed the 108 bytes of `sun_path` and
    had to be reached by a relative one.
  - Through `docker exec -i <ctr> /usr/lib/code-server/lib/node -e
    '<relay>'`, a relay of a line that pipes its standard input and output
    to the socket, with the socket on a tmpfs inside and no bind mount: the
    image has no `socat`, `nc` or Python, and needs none. A new connection
    took 120 to 140 ms and a process of 45 MB; through a Go
    `http.Transport` that keeps its connections, a whole session of the IDE
    took 11, nine of HTTP and two WebSockets, and left no relay behind.
  - Docker Desktop on macOS was not checked: Docker's old page of osxfs
    says socket files "only transmit between containers and between macOS
    processes", and no current page says otherwise.
- **The iframe through "gradus"**: a reverse proxy of Go's
  `httputil.ReverseProxy`, a page with `<iframe src="/ide/?folder=/workspace">`
  on 127.0.0.1, `/ide` stripped, `Host` passed unchanged — code-server
  compares the `Origin` with it —, and either bridge as the dialer of its
  transport. Playwright opened the page, the workbench came in 1.7 to 2.1
  seconds with its two WebSockets; `counter.go`, opened by Quick Open, took
  a line `var typeError int = "not an int"` and was saved, and the
  diagnostic of gopls stood under it, «Errors: 1» in the Problems; a
  terminal ran `id`, the checks above and `go test ./...`, which failed on
  the same error. The Go extension's welcome page and a preview of Markdown,
  both webviews, worked in the iframe: their resources at
  `https://vscode-remote+….vscode-resource.vscode-cdn.net` were answered by
  the service worker, `fromServiceWorker`, not by the network. The only 404
  was `vsda`, Microsoft's closed module, which code-server does not have.
- **A file of `workspace/` under gradus's origin**, checked after the
  review of this entry, in the same image and container, by `curl` on the
  socket inside with `Host: 127.0.0.1:18461`: `GET
  /vscode-remote-resource?path=/workspace/x.html` gave 200, `Content-Type:
  text/html`, with `Content-Security-Policy: default-src 'none'; sandbox`
  and `X-Content-Type-Options: nosniff`; the same for `x.svg`, as
  `image/svg+xml`, and for `path=/etc/passwd` — any file of the container
  is read so, and the container holds nothing of the learner's machine;
  `/stable-x/static/../../workspace/x.html` gave 404. Such a file opens in
  an opaque origin, with no script.
- **`go test -race`**: the base has no `gcc`, so `-race requires cgo`, and
  with `CGO_ENABLED=1`, `cgo: C compiler "gcc" not found`. A trial layer of
  `apt-get install --no-install-recommends gcc libc6-dev`, through the proxy,
  took 42 packages from `deb.debian.org` — trixie, trixie-security,
  trixie-updates —, 57.3 MB, 217 MB installed, 82 MB more of compressed
  content: `gcc` 4:14.2.0-1, `gcc-14` 14.2.0-19, `binutils` 2.44-3,
  `libc6-dev` 2.41-12+deb13u6, the version of the base's `libc6`. In the
  container as above, `go test -race` passed, and a test with a race failed
  with "WARNING: DATA RACE".
  - Again, with the sources pointed at
    `http://snapshot.debian.org/archive/debian/20261209T000000Z` (trixie,
    trixie-updates) and `…/archive/debian-security/20261209T000000Z`
    (trixie-security), `Check-Valid-Until: no` and Debian's keyring, and
    `apt-get install --no-install-recommends gcc=4:14.2.0-1
    libc6-dev=2.41-12+deb13u6`: the same 42 packages and versions, 35
    seconds, every request to `snapshot.debian.org` alone, through the
    proxy, and nothing past it by strace; `libc6` stayed the base's. At
    `20261123T000000Z`, the time the base's own sources name, apt found no
    `libc6-dev` 2.41-12+deb13u6: that snapshot's archive has +deb13u5, and
    its security updates had no `libc6-dev` yet. `go test -race` caught the
    race in that image too.
- **Offline**: `golang.Go` activated on `onLanguage:go` and ran
  `gopls(v0.24.0/go1.27.4)`, whose view had `GOPROXY=off` and
  `GOTOOLCHAIN=local`. At each activation the extension runs `go install
  -trimpath github.com/golang/vscode-go/vscgo@v0.58.0` into its own folder,
  for its helper of telemetry (`maybeInstallVSCGO`); with the folder
  read-only, `GOPROXY=off` and no network it failed into the console, with
  no effect on the rest. Its welcome page took the focus from the first
  file opened until `go.showWelcome` was off; a key of gopls's vulncheck in
  the settings gave "duplicate value for vulncheck". gopls's telemetry ran
  as a child of its own, locally, into the home.
- **`Host` and `Origin`**, by `curl`, through the proxy: `Host`
  `127.0.0.1:<port>` and `localhost:<port>` passed; `evil.example:<port>`
  and another port were refused, 403; an upgrade with gradus's `Origin` got
  101; with the `Origin` of another port of 127.0.0.1, of another site,
  `null` or none, 403. code-server alone, on its socket, took an upgrade
  whose `Host` and `Origin` were both `evil.example`, and one with no
  `Origin`, 101, and refused a foreign `Origin` with `Host: localhost`; with
  `--disable-proxy`, `/proxy/8080/` and `/absproxy/8080/` were 403. Its
  answers have no `X-Frame-Options`, no `frame-ancestors` and no cookie.
  All the switches above are in `code-server --help` of 4.149.1, and its
  log says "Proxy disabled" and "Using custom extensions gallery".
- **What the container reaches while it works**: under the strace above,
  from `docker run` to the end of a session in each bridge — code-server,
  the extension host, the language servers, gopls and its telemetry, the
  host of the terminals, bash, each `docker exec` —, no connect of the
  Internet's families but the probe's own `curl`s, which failed; only unix
  sockets: code-server's own, the bridge's, containerd's, and nscd's, which
  is absent. The browser, started with a hostlog as its proxy for every
  host, loopback among them, asked for nothing but the page's origin.

**Not covered, and known.**

- Docker Desktop on macOS is a virtual machine, and under Docker's terms a
  paid subscription for larger companies. The bridge by `docker exec` and
  the owner of the bind mount's files were checked on Linux alone: whether
  Docker Desktop maps the learner's uid onto the files of `workspace/` as
  Linux does is not known, nor how its file sharing bears the build cache on
  a named volume. Windows with Docker is not decided. Both are **accepted by
  the owner, on 2026-12-23**: the owner has no Mac, and there a lesson may
  not open, or the files of `workspace/` may not be the learner's. What
  brings it back: gradus is about to be run on macOS, or a learner asks for
  Windows; the probe of the container above is then repeated there. Podman
  was probed since, on 2026-12-23 (below, "Decided in the task of Podman").
- The image is large: 2.03 GB on disk and 513 MB compressed for amd64, and
  about 80 MB more compressed with `gcc`; 375 MB of it is the Copilot the
  Dockerfile hides, which stays in the base's layer. A container holds about
  535 MiB of memory with one page of the IDE.
- golang.Go tries, at each activation, to `go install` its helper of
  telemetry: in the container it fails, with no network and a read-only
  folder, into the console. A later version of the extension may try
  something else; it is raised by hand, and the probe's strace is the way
  to check it.
- Access to Docker's socket is root on the machine: gradus asks the learner
  to be in Docker's group, as any user of Docker is.
- A version of code-server, of Go, of the extension, of gopls, of Delve or
  of the snapshot of Debian is raised by hand, with its sums; `libc6-dev`
  must stay the version of the base's `libc6`.
- **The privileged dev container is root on the host.** Its user has
  `sudo` without a password, and a privileged container gives root all of
  the host: anything that runs in it — an agent, an npm package the checks
  run, a probe on a real model — can reach the host as fully as through the
  host's Docker socket. The owner chose Docker in Docker knowing it costs a
  privileged container. Sysbox, or a rootless dockerd inside, are the ways to
  narrow it later.

**Rejected.**

- **The learner's own editor**, as a choice beside code-server or as its
  fallback: the owner wants the lesson in the IDE on the page.
- **code-server on the learner's machine, its environment cleaned and its
  home its own** (the agent's recommendation): its terminal still reads
  `~/.claude` by its whole path, and the owner wants the container's
  boundary.
- **OpenVSCode Server**: not maintained since February 2026, the current Go
  extension does not install, its settings are out of gradus's reach, and
  its access is weaker than code-server's.
- **`code serve-web`**: Microsoft's license forbids combining it with an
  application for others to use, and it fetches the latest server at its
  start.
- **Eclipse Theia**: no ready server for the browser.
- **An editor in the SPA**, Monaco or CodeMirror: entry 24 rejected it, and
  nothing has changed for it; it would have no terminal and no gopls.
- **The terminal through `gradus sandbox`**: tried on a pty, a shell runs
  but without control of jobs, since the filter refuses `setpgid`; the
  learner switches to another profile in one click, and the extension's
  tests run past the terminal. In the container it is needless.
- **No terminal**: an IDE without one is not the IDE asked for.
- **A TCP port of code-server with a password**: its cookie goes to every
  port of 127.0.0.1, `Host` is not checked, nothing forbids framing it.
- **An image of gradus's own in a registry**: a release for amd64 and arm64
  that gradus does not have; built on the machine, it needs none.
- **The official image with the learner's Go from the machine**: the image's
  toolchain would depend on what the machine has, and the boundary would
  reach out of the container for it.
- **For the dev container, the host's Docker socket**: the containers it
  starts are the host's, with the host's paths and images, beside the
  owner's own; Docker in Docker is no safer — privileged, it opens the host
  as much ("Not covered, and known") —, but keeps the dev container's Docker
  its own. **And rootless Podman**, which is not the learner's Docker the
  container is to be tested on.
- **The sandbox of the OS kept beside the container**: two boundaries to
  write and test on three systems where one holds.

Rejected after the probe of the container:

- **code-server's socket in a bind mount**, reached by gradus on the
  machine: the socket's path is bounded to 108 bytes, which a course's
  folder in the learner's home may pass, so gradus would keep a folder of
  its own for it; and Docker Desktop on macOS may carry no socket through
  its file sharing — Docker's old page of osxfs says it does not, and this
  could not be checked here. `docker exec` is Docker's API everywhere.
- **No `-race`**, the teacher steering around it: it is the subject's own
  check of concurrency. **A C toolchain from another archive**, such as `zig
  cc`, by sha256: larger, and not the compiler Go's documentation and the
  learner's own machine know.
- **`--user` alone**, with no name for the uid in the image: it works, but
  the terminal says "I have no name!", and a cache volume shared by two
  uids refused the second. **A generated `/etc/passwd` mounted read-only**:
  one more file gradus writes and mounts at each start, for what the build,
  which runs on the learner's machine anyway, does once.
- **A volume of the IDE's user data for each course**: what a lesson needs
  is its code, in `workspace/`; the settings that matter are gradus's,
  written at each start; and it is one more volume to keep and to delete
  with the course.
- **`@microsoft/copilot-sdk` removed with the rest of Copilot**: code-server
  does not start without it.
- **golang.Go's helper of telemetry built into the image**: one more module
  fetched, for a helper of telemetry the container has no use for.
- **code-server's grace of a reconnection as it is, three hours**: the
  extension host and gopls of each page gone stay as long, about 140 MB
  each.

**Decided since by the owner, on 2026-12-09, by the frame of the lesson**,
drawn in the mockup before the lesson's screen with the IDE is built
([draft/mockup/README.md](../draft/mockup/README.md), "The lesson with the
IDE"), and agreed by the owner the same day, its eight boards as drawn. Its
screen is built since, on 2026-12-10 (below, "What the lesson's screen
chose"); the states of the image's build it draws are what
`/api/environment` gives.

- **No lesson is worked without the IDE, but its page opens.** Where the
  decision above says that without Docker no lesson opens, and that a
  lesson does not open without code-server, it reads so: the lesson's page
  opens with the IDE's state in the IDE's place — Docker missing, the image
  not built, the container starting or fallen —, and the chat and the
  lesson's card stay beside it.
- **The IDE takes the whole main area** of the lesson's page, beside the
  course's chat, which «Чат» hides and shows (since 2026-12-13 the lesson's
  panel, below, "Decided since by the owner, on 2026-12-13"). Nothing stands beside it: not
  the lesson's folder with its path and files, nor the runs of the last
  check, which entry 32 had in its place (entry 32, "Decided since … by the
  frame of the lesson"). The model's runs are in the verdict's card in the
  chat. Since the owner's remark of 2026-12-13 the page has no rail of
  gradus on its left either, and the IDE beside the chat takes the window's
  width; the arrow of the lesson's top line leads back to the course's
  page (entry 25, "Decided since by the owner, on 2026-12-13, by a remark
  on the lesson").
- **The states of the IDE are drawn in its place**, one board each, the
  chat beside them as it is: Docker missing or its daemon not answering,
  which gradus says to install; Docker there but the learner not in its
  group, which gradus says how to join, and that the group is root on the
  machine; the image not built; the image building, with its step and its
  output; its build failed, with the tail of its output and «Собрать
  снова»; the container starting; the container fallen, with
  «Перезапустить».
- **The image is built from the lesson's page alone**, in the IDE's place,
  by «Собрать среду», the learner's explicit action. Before it, the page
  says what the course's environment is, that it is built once on this
  machine, about how long it takes and how much it downloads and takes on
  disk, and the hosts named above that it downloads from. **The chat and the
  lesson's card work while it builds.** What «Проверить» does while there
  is no container is open ([docs/DESIGN.md](DESIGN.md), "Open questions",
  7): the boards draw it as it is, and decide nothing of it.
- **The build keeps BuildKit's cache**: no `--no-cache`, so that the steps
  done stay, and «Собрать снова» after a failed build goes on from the step
  that failed, as the board of the failure says.
- **The workbench in the frame is a placeholder** of code-server's, drawn
  in the mockup's markup; the comparison of the lesson's screen (entry 26)
  puts the same drawing in place of the live IDE for its snapshot.
- **The words that promise the IDE are right again**: «Короткая теория и
  сразу практика в IDE» of «Мои курсы» with no course, which gradus says as
  «практика в вашем редакторе» by a departure of entry 26, and «IDE в
  браузере» of «Наборы». The departure ends when the lesson's screen with
  the IDE is built (entry 26, "Decided since … by the frame of the lesson").

Rejected: **the lesson's folder and the runs of the last check kept beside
the IDE** — entry 32, "Decided since … by the frame of the lesson", says
why.

**Decided since by the owner, on 2026-12-10, when the container was built.**

- **A page of the course is a stream of its events.** gradus counts the
  open streams of `/api/courses/{id}/events`, which each page of a course
  holds — its chat, its page, its lesson —; once there are none, the
  container stops 60 seconds later, so that a page loaded again, or another
  page of the course opened, leaves it running. A page sends no request of
  its own for it.
- **The state of the IDE for the screen** is `GET /api/courses/{id}/ide`
  and the event `ide` in the stream of the course's events, not a stream of
  its own: a browser keeps six connections to an origin over HTTP/1.1, and
  the IDE in its iframe needs its own. While the image is not built, or
  builds, the state is `/api/environment`'s — its step and its output —,
  with no address; then the container starting, running or crashed, with
  the address of the iframe, `/ide/{id}/`.
- **The start** is `POST /api/courses/{id}/ide` with `{}`, as «Продолжить
  урок» is, since another site's page cannot send JSON without a preflight:
  it starts the container unless one starts or runs, and «Перезапустить» of
  one that crashed is the same request. With no image built it is refused,
  409, with the image's state, and the screen asks again once the image is
  built. A GET of `/ide/` starts nothing.
- **The names**: the bridge `/ide/{id}/`; the container
  `gradus-course-<uid>-<id>`, with the labels `io.gradus.container=course`,
  `io.gradus.uid=<uid>` and `io.gradus.course=<id>`; no `--rm`, so that the
  exit code and the tail of `docker logs` of one that crashed are read
  before gradus removes it. A gradus that starts removes the containers of
  the label and its own uid, left by a gradus before it; those of another
  uid it does not touch.
- **Docker's CLI**, through `internal/docker`, runs the container and each
  `docker exec` of the bridge: no client of Docker's API, no dependency.

What the build chose besides, on the same day:

- **gradus learns that a container ended by itself by `docker wait`**, one
  process of docker for each container, which gives its exit code as soon
  as it ends. Rejected: `docker inspect` asked again and again, late and a
  load on the daemon; `docker events`, one stream for every container, to
  parse and to keep. A container gradus stops is no crash.
- **`docker run --pull never`**: the image is gradus's own build, which no
  registry has; a missing image would be asked of Docker Hub otherwise.
- **`workspace/` is made by gradus, 0755, and mounted by `--mount`**, which
  refuses a folder that is not there, where `-v` would make it as root; its
  path is quoted as `--mount` reads it, CSV.
- **The container runs once code-server answers its `/healthz` through the
  bridge**; one that has not in 60 seconds has crashed, and is removed.
- **A container is removed by `docker rm --force`**: code-server keeps
  nothing to save, the editor writes the lesson's code into `workspace/` as
  it goes. 1.5 seconds for it, and docker's three of `StopDelay` after, keep
  it inside the five seconds of gradus's stop. One stopped while its
  `docker run` runs is removed at once, while `docker run` is
  interrupted, and again once that has returned, for one the daemon made
  meanwhile — by gradus's labels, since until `docker run` has said that it made
  one the name may be of another gradus's container, or of one gradus did not
  start, which stay: a `docker run` that ignored its interrupt and was killed at
  `StopDelay` still ends inside the five seconds.
- **Every question to the daemon has its time**: the look for containers a
  gradus before left, their removal, the volume of the cache and the logs of
  a crash `docker.Timeout`, ten seconds, as a probe of Docker has; `docker
  run` thirty, since it makes the container's layer and its mounts. A
  daemon that does not answer in it is a crash that says so, which
  «Перезапустить» starts again, not a container starting for ever; a stop
  ends the waits of a start at once.
- **Docker's own init, `docker run --init`, is the container's first
  process**: code-server, a program of Node, reaps no process but its own,
  and a process a shell of the terminal leaves behind, or one of a command
  killed by its time, stayed a zombie under it as long as the container. The
  init comes with Docker, and the image and its hash do not change.
  Rejected: `dumb-init` of the base in the image's start script, which
  changes the image's files, and so a build on every learner's machine.
- **The bridge keeps up to six relays of a container**, none longer than 90
  seconds unused: a browser opens six connections to an origin, and each
  relay is a process of about 45 MB in the container.
- **A request of `/ide/` with a foreign `Host` is refused 421**, as on all
  of gradus's paths, not 403 as the probe's proxy refused it; an upgrade to
  a WebSocket needs an `Origin` that is exactly `http://` and the request's
  `Host`.
- **The bridge adds two headers to code-server's answers, and changes none
  of its own**: `Content-Security-Policy: frame-ancestors 'self'`, a second
  policy beside code-server's, and `X-Frame-Options: SAMEORIGIN` where
  code-server gives none. code-server says nothing of who may frame it, so
  any site could frame the IDE at 127.0.0.1 and lead the learner's clicks
  into its terminal. A browser holds to every policy it is given, so the
  `sandbox` of a file of `workspace/` stays, and `'self'` is gradus's origin,
  whose lesson's page frames the IDE: in Chromium, through Playwright, the
  workbench and the webview of a preview of Markdown loaded in a frame of a
  page of gradus's origin, and a page of another origin was refused the
  frame by `frame-ancestors`.
- **Refined by the orchestrator of the work, on the owner's leave, after
  the review of the code**: a container is labelled `io.gradus.pid` too,
  the pid of the gradus that started it, and a gradus that starts removes
  only the containers of the label and its uid whose gradus is no longer
  alive — a signal 0 to its pid finds none —, where the system can tell;
  elsewhere, all of them, as before. Removing all of them removed the live
  containers of a second gradus of the same user — one on another port, or
  the tests of `cmd/gradus`, which run gradus beside the developer's own.
  A pid that another process has taken since keeps its container until the
  next start of gradus, which is accepted; one that has ended, as after a
  restart of the machine, gives its name to the course's next start. A
  container of the course's name that is another living gradus's, or that
  gradus cannot say whose it is, is neither read nor removed: the start says
  so. Two gradus on one course do not meet in
  Docker: the start of the container takes the course first (entry 30), and
  the IDE of the second has crashed, saying that another gradus is using the
  course. Where the system has no such lock they meet on the container's
  name, on which the second's `docker run` fails.

**What the build of the model's commands chose, on 2026-12-10**, when `run`
moved into the course's container and the sandbox of the OS was removed:

- **`run` reaches the container through gradus.** In an API's loop the
  tools run in gradus, which runs the command itself. On an engine they run
  in `gradus mcp`, a process the engine starts with the engine's
  environment, which holds none of Docker's variables (`DOCKER_HOST`,
  `DOCKER_CONTEXT`), and keeps no container: its `run` asks gradus, `POST
  /api/courses/{id}/run` with the command and its folder, at gradus's own
  address, which it is given in place of the cache, `-gradus
  http://127.0.0.1:PORT`. gradus checks the command again — the list, a
  folder of the workspace, no link — and runs it as for an API's loop.
  This is not the relay to gradus that entry 27 rejected for gradus's MCP
  server: the server stays `gradus mcp` over stdio, with its state from the
  journal, and none of the reasons holds — the port is gradus's own, open
  for the interface already; the request goes to the loopback through no
  proxy, whatever the proxy variables say; no server is added. The body is
  JSON, so another site's page cannot send it, as the interface's requests.
  Since entry 46 it brings gradus's token too, which `gradus mcp` reads from
  its file: the engine is given none.
  Rejected: `gradus mcp` running `docker` itself — the learner's variables
  of Docker would reach the engine, and nothing there starts or holds the
  container; the container started by gradus for every call with the tools
  of execution — a container of about 535 MiB for calls that run nothing.
- **A command starts the container and holds it**, as the lesson's page
  does: one that is not there is started and waited for until code-server
  answers; while the command runs it is held, as by an open page, so that
  its grace does not stop it; with no page open it stops 60 seconds after
  the last command. With no container to run in — Docker missing or
  refusing, the image not built, building or failed, a container that
  crashed — `run` refuses, saying why and that the solution is then judged
  by reading it. `run` starts no build, nor a container that crashed: the
  build and the restart stay the learner's actions, and a crash keeps its
  state and log for the learner to read.
- **The command**: `docker exec --user <uid>:<gid> --workdir
  /workspace/<dir> <container> timeout -s KILL <limit> sh -c 'umask 022 &&
  exec "$@"' sh <command…>`. `timeout` kills its own group at the limit,
  itself with the command, 137; Docker's init reaps what is left. A command
  is said killed at its limit when it ends with 137 once the limit has
  passed, or when its `docker exec` has not ended ten seconds after it and
  gradus interrupts it. A process that leaves its group outlives the limit,
  inside the container, until the container stops; a command whose call
  ends first runs on, inside, to its limit. Both are accepted: the
  container bounds them, as it bounds the learner's terminal. A `docker
  exec` that never ran the command — 125, 126 or 127, Docker's codes, which
  `timeout` and the shell share, or the daemon's or the runtime's refusal —
  is the tool's refusal, not a run a verdict may rest on; `go test` that
  failed exits with 1 or 2. A command whose container gradus stops while it
  runs is told that gradus stops.
- **The command's environment is the image's**: `GOCACHE`, `GOMODCACHE`,
  `GOPATH` and `XDG_CACHE_HOME` on the volume of the cache, `GOPROXY=off`,
  `GOTOOLCHAIN=local`, the home a tmpfs; gradus adds no variable. Go's
  telemetry is left as it is: it counts into that home and has no network
  to send by, and its child, which the sandbox refused, starts in the
  container, so nothing of it comes into a run's output (checked). The file
  of Go's telemetry that gradus wrote in its cache goes with the sandbox's
  environment.
- **gradus's cache on the machine**, `~/.cache/gradus` of entry 31, is no
  longer used: the toolchain's builds are in the volume. gradus does not
  delete it — removing a folder of the learner's machine is a risk not
  worth a cache made once —; the learner may.
- **`golang.org/x/sys`** stays in `go.mod`, indirect: a dependency of the
  module's needs it, and `go mod tidy` keeps it.
- **The comparison of the screens** (entry 26) runs its gradus with a
  `docker` program of its own, first on its `PATH`: it answers as a Docker
  whose image is built, and runs nothing, so that the comparison needs no
  Docker, and the tutor's checks by a run of `gofmt -l` are runs. The tests
  of `just ci-image` check the container itself.
- **The mark `executed`** of entries 6 and 32 is a run in the course's
  container.

**What the lesson's screen chose, on 2026-12-10**, when the lesson's screen
with the IDE was built from the eight boards, by the agent, on the owner's
leave to work alone; each to be reread and overturned:

- **The page starts the container itself once the image is built**, and at
  no other state: `POST /api/courses/{id}/ide` once each time the state
  comes to `built` — the page opened with the image built, a build that
  ended —, whether the course's stream or an answer of the server gives it.
  A container that fell is started again only by «Перезапустить», so that
  its state and its code stay for the learner to read; «Проверить снова» of
  either board of Docker is the same start, which with the image built
  starts the container, and otherwise answers with the image's state. The
  IDE, and so its start, is the main area of a lesson that is open: with no
  lesson open the page says so, as before, and starts nothing.
- **The state the page shows** is the course's stream's, and an answer's to
  a start or a build only where the stream may not give it: Docker asked
  anew — missing, refusing, or back with no image or with one —, and no
  build on this system. A build, a start and a crash the stream gives
  itself as they change, and an answer may come after a later one of them.
  While nothing is known yet the IDE's place is empty; the image built is
  drawn as the container starting, which the page asks for at once.
- **The card of a build**: «Шаг k из n: <the step's name>», the name from
  the Dockerfile; the time since the build began by the browser's clock, in
  minutes and seconds; a bar of the steps done, k − 1 of n; the last twelve
  lines of its output, wrapped. Before BuildKit names a step, «Сборка
  началась». A build that failed says the step it stopped at, or, with none,
  that it failed, and its last lines, or its error alone.
- **A container that fell with no code of exit** — `docker run` refused, or
  code-server never answered — says «Контейнер курса не запустился.» and
  what failed, as gradus says it, where the board draws its code of exit.
- **The comparison of the screen** (entry 26) runs its gradus with a
  `docker` of its own that answers in the mode written beside it, so that
  each board's state is a Docker's: its daemon not answering, refusing the
  learner, no image, a build that writes the board's lines and goes on, one
  that fails with them, code-server that never answers, a container that
  ends at once with 137. In the state of a running IDE its bridge gives the
  board's drawing of code-server's workbench, from `Lesson.dc.html`, as the
  page of the iframe. The lesson is prepared once, as the learner reaches
  it; before each snapshot of a state gradus is started again on the same
  courses and port with its docker in that state, so that what it kept of
  a container or a build does not depend on what came before; the build is
  asked for through the API, and the page of the building board is drawn at
  the moment the board draws, a minute and three seconds after the build
  began, by Playwright's clock.

- **The workbench is the board's**: the image's settings set
  «Default Dark Modern» and hide the secondary side bar. Without them
  code-server in the browser takes a light theme where the browser prefers
  light, and opens an empty side bar on the right, as the live IDE showed in
  Chrome Headless Shell; the board, which the owner agreed, draws neither.
  Decided by the orchestrator of the work, on the owner's leave, after the
  review of the screen: no learner has an image yet, so a new tag costs
  nothing. The light theme of the interface turns it to «Default Light
  Modern» since 2026-12-14, without a new tag: "the theme of the IDE",
  below.

- **The chat's width beside the lesson is the learner's**, by the owner's
  wish of 2026-12-10: a separator on the border between the IDE and the
  chat, `role="separator"`, dragged by the pointer with its capture — the
  IDE's frame takes no pointer meanwhile, or it would take the drag —,
  moved by the arrows 16 px a press, Home and End to its bounds, and back to
  the mockup's width by a double click. The chat is 320 px at least, where
  its cards and its field still fit, and leaves the IDE 400 px at least; a
  window narrowed holds it to the bounds. The width chosen is kept in the
  browser's `localStorage`, a convenience of one browser; with none, or
  none to reach, the mockup's. Unseen at rest, so the comparison is
  unchanged.

Rejected: **the container started again by the page when it fell**: the
learner would not read why; **the lesson's page holding the environment's
own stream**, `/api/environment/events`, beside the course's: the course's
stream gives the same state (above, "when the container was built");
**the board's workbench drawn in gradus's page by the comparison** in place
of its iframe: the iframe, its address and gradus's bridge would go
uncompared.

**Decided since by the owner, on 2026-12-13, by a remark on the lesson's
chat: the lesson in three areas.** The owner's words: «нужно отделить сам
чат от контента самого урока с задачами … Если перемешать контент урока с
чатом, то кнопка Проверить, например, останется вверху чата и придётся
скролить, чтобы добраться до неё, если я много чатился во время урока».
The layout the owner agreed: https://claude.ai/artifact/JtdRK2C6LjN51MbsF7dhAZ.

- **The menu**: the top line's switch of the chat gives way to a menu of
  icons, with no words, each named for the reader of the screen and the
  pointer's hint. «Урок» and «IDE» choose the main area; «Задачи» and «Чат»
  open the panel on the right on their tab; a switch of its own hides and
  shows the panel.
- **The main area** is the lesson — its node, its theory drawn by its
  Markdown in a column of 720 px for reading, and the tutor's words of the
  turn that opened it — or the IDE, which stays loaded while the lesson is
  shown.
- **The panel** has two tabs. The tasks: the lesson's node, its task, its
  steps marked as the tutor's verdict says (entry 32, "Decided since … the
  steps of a task"), the first not done the current one, and under them,
  always in sight however long the conversation, «Проверить», «Пропустить»
  and «N из M шагов». The chat: the course's chat from the lesson on, with
  no card of the open lesson, whose tasks are the other tab; its icon counts
  the tutor's turns that came while it was out of sight. Amended on
  2026-12-17, by the owner's remark: once it is in sight again, a line
  «Новое» stands before the first of those turns, until the chat is out of
  sight again.
- **«Проверить» is in the tasks alone**: with the panel hidden, the learner
  opens it by «Задачи».
- Amended by entry 40 (2026-12-15): the tab of the tasks shows the lesson's tasks one
  at a time — those done or skipped and the current one, then «Ещё N
  задач» —, and «Задача k из n» in place of «N из M шагов».
- The page opens on the IDE and the tasks; what is chosen is not kept. The
  separator sets the panel's width, as it set the chat's, 420 px at rest.
- With no lesson open, the main area says so as before, «Урок» and «IDE»
  are muted, and the tasks say «Урок не открыт.».

Rejected, from https://claude.ai/artifact/XiQN3wwDSqcqC1T7utFY3F: **the
lesson over the chat in one column**, each scrolling: both cramped; **three
columns**, the lesson, the IDE and the chat: the IDE too narrow; **the task
as a drawer over the IDE**: the code hidden while the task is read; and
**«Проверить» in the top line too**: words in a menu of icons; **the card
of the lesson in the chat as before**: its actions went up the chat as the
learner talked.

**Decided since by the owner, on 2026-12-14, by a remark on the lesson: the
paths of the lesson's files.** The owner's question: might code such as
`01-pprof-cpu`, the name of a folder in the IDE, be clicked to show that
folder in the IDE. During the planning the owner added that the IDE may be
another one, and that other tools of visualisation may come. The variants
the owner saw: https://claude.ai/artifact/LdKizCSR4hdi6gGapLoPu6.

- **What is a link**: code within a line of the tutor's text — the theory,
  the tutor's words, the task, its steps, the chat — whose whole text, a
  slash at its end let go, is a path the course's environment shows: of the
  open lesson's folder first, then of the course's `workspace/`. gradus reads
  the paths from the workspace itself, not from how the text looks: a link of
  the file system is never one, nor what lies past it; `wordfreq`, a package,
  is no file; a command that names one, `go tool pprof cpu.out`, is no path;
  and `cpu.out` becomes a link once the benchmark has written it. The page
  reads the paths while a lesson is open, again a quarter of a second after
  the last of a burst of entries of the journal and when its window takes the
  focus back from the IDE, whose terminal writes files of its own; the paths
  are the open lesson's, and another lesson, or none, has none of them. A
  block of code, code within a link of the text and the learner's own words
  have no links.
- **Its look**: the code as it is, with a thin dotted line under it at rest,
  in the colour of secondary text; under the pointer and in focus its text
  and its line are amber, the line solid. The boards of the lesson draw the
  line under `counter.go` and `task.md` of the task's steps.
- **A click on the lesson's page** turns the main area to the IDE and shows
  the file there: code-server opens it in its editor, and its Explorer
  reveals its folder. The panel stays as it was.
- **Elsewhere** — the course's chat, the cards of the course's page — the
  code is not a link: the IDE lives on the lesson's page alone, and an older
  message there may speak of the folder of an earlier lesson.
- **With the IDE not running** — no image, the container starting or fallen
  — the click still turns the main area to it, whose card of the state says
  «Откроется <the file's name>»; the file is shown once the IDE runs, the
  last one asked, whatever order the answers come in, and only while its
  lesson is open. gradus starts nothing for it: the build and the restart
  stay the learner's actions. A show that fails otherwise is let go.
- **A layer that shows a path, not a link to code-server**: the page asks
  gradus for the paths the course's environment shows, `GET
  /api/courses/{id}/paths`, and to show one, `POST /api/courses/{id}/show`
  with `{"path": …}`, JSON as the other actions; gradus answers with the area
  of the page that shows it, `{"area": "ide"}`, and the page turns to it.
  Neither the routes nor the page name the IDE: behind them is the
  environment's own way, in Go, today code-server of the course's container,
  and another IDE, or a tool that shows a profile, takes its place there.
  gradus checks the path as the model's tools check theirs — inside the
  workspace, through no link — and that it is there; 409 with the state of
  the IDE while it does not run, 504 when no window of it took the file.
- **How code-server shows a file**: as its own terminal does, by the socket
  of its CLI, which each extension host of a window opens as
  `/tmp/vscode-ipc-*.sock`, and `code-server -r`. gradus runs a script of a
  few lines by `docker exec` as the learner's uid, as the bridge and the
  model's commands do, with its limit inside: for each socket it runs
  `VSCODE_IPC_HOOK_CLI=<socket> code-server -r <file>`, all at once and each
  for three seconds at most — the window of a page gone keeps its socket
  while its grace lasts, and may never answer —, so that every window of the
  course shows it; it refuses anything but a file that is not a link,
  since the CLI opens a path that is not there as a new file; with no socket
  yet, gradus looks again for 15 seconds while the window connects. The
  image does not change.
- **A folder is not shown, and is not a link**, until the environment can
  show one: the socket of the CLI takes only `open`, `openExternal`,
  `status` and `extensionManagement` (VS Code's `extHostCLIServer.ts`), no
  command such as `revealInExplorer`, and an open of a folder makes it the
  window's workspace, the IDE loaded again — the probe of 2026-12-14 saw it
  so. The Explorer reveals a file's folder when the file is shown.
  **Accepted by the owner, on 2026-12-23**: a folder named in the tutor's
  text stays plain code, and gradus puts no extension of its own into the
  image for it, as rejected below. What brings it back: another reason to
  have an extension of gradus in the image, or an environment that shows a
  folder by itself; `Shows` of `internal/container` then takes folders, and
  the page does not change.

Rejected: **the code a link only under the pointer**, unseen until the
pointer finds it; **amber code at rest**, the accent spent on every name of
a file; **an icon of a file or a folder before the name**; **the file opened
in the IDE behind the lesson's text**, with a word to go to it, one click
more; **a link outside the lesson's page** that leads to the lesson and
opens the file there: an older message may name another lesson's file;
**no links while the IDE does not run**, which come and go with its state;
**an extension of gradus in the image** that reveals a folder in the
Explorer: a new part of the image, its hash and its build again on each
machine, for a folder the Explorer shows anyway once a file of it is shown;
**routes that name the IDE**, `…/ide/open`: another IDE or tool would take
new ones, and a change of the page.

**Decided since by the owner, on 2026-12-14, by a remark on the settings:
the theme of the IDE.** The interface has a light theme since the same day
(entry 24), and the owner's remark asked that it change the ground of the
IDE too, where it can. The IDE is no longer always «Default Dark Modern».

- **Its theme is the interface's**: «Default Dark Modern» for the dark,
  «Default Light Modern», VS Code's own pair to it, for the light.
- **The image is not changed**: its settings, copied into the user's data
  at each start, keep the dark one, and its tag stays as it is, so no
  learner builds the image again. For the light theme gradus writes
  code-server's settings with the light workbench over the copy, by `docker
  exec` as the learner's uid — through a file beside it, then in its place —,
  once code-server answers and before the page is told the container runs,
  so that the workbench opens light; nothing else of the settings changes.
  A container of the dark theme is written nothing, where the kit's settings
  name the dark one, as those of every kit of the binary do. Of a kit of the
  learner's own, whose settings may name another theme or none, gradus sets
  that one key and writes the settings of the dark theme too, since 2026-12-22
  (entry 45, "Settled in the task of the probe").
- **A theme chosen is applied at once**, by the owner's choice: gradus writes
  it into every container that runs, in the background, and one that is
  starting takes it as it comes to run. A window of the IDE takes it when it
  loads: the lesson's page, which the learner left for the page of the
  settings, loads the IDE again when they come back to it, in the new theme.
  A window left open in another tab keeps its theme until it loads again,
  as the rest of that tab does: code-server, tried on 2026-12-14, does not
  turn an open window when its user's settings change — written in place or
  by a rename, with the themes' old ids or their new ones, `Light Modern`
  and `Dark Modern`, to which it rewrites the old as a window loads. A write that fails leaves the IDE in
  the theme it had, until the next choice or start: the theme is no reason
  to stop a lesson.

Rejected: **the theme at the start of the container alone**, which would
leave a running IDE in the other theme than the lesson's page around it;
**the theme in the image's start script**, by a variable of `docker run`,
which changes the image's files and so every learner's tag; **the
workbench following the browser's colour scheme**,
`window.autoDetectColorScheme`, which an iframe takes from its page only in
some browsers.

**Decided since by the owner, on 2026-12-14, by the page of a lesson**
(entry 24, "Decided since by the owner, on 2026-12-14, by the same remark:
the page of a lesson"). The main area has a third view, the lesson's page.
The variants the owner saw: https://claude.ai/artifact/CC3dPgWAWp2W9nwFwUN7VB.

- **The menu**: the group that chooses the main area is «Урок», «Страница»
  and «IDE». «Страница» is in the menu only while the open lesson has a
  page, as «IDE» is only while the course has its area: amended by the
  owner on 2026-12-20, by a remark on the live gradus. Rejected: **the icon
  muted while the lesson has no page**, as it was until then — an icon
  that does nothing and says nothing of why.
- **The area** is the page's frame, edge to edge, under a line of its own:
  the page's title and, with more than one page in the lesson, the choice
  of the page by its title, the last one made chosen when it comes. The IDE
  stays loaded, hidden, while the page is shown, as it is while the lesson
  is.
- **The card in the chat**, «Страница урока», names the page and opens it:
  on the lesson's screen, in this area; from the course's chat, the lesson's
  screen on this page; a page of a lesson closed since, in a tab of its
  own, in gradus's frame of it (entry 24). A card of a page sent again
  since under its title opens the page that took its place.
- The page opens on the IDE, as before: a page that comes while the
  learner works in the IDE does not take the area from them; its card says
  that it came.

Rejected, from the same variants: **the page in the theory** and **a window
over the lesson** (entry 24).

**Decided since by the owner, on 2026-12-14, by a remark on the lesson: the
IDE ready to debug.** The owner's remark: in the lesson's IDE «Run and
Debug» was empty but for «create a launch.json file», and the Go extension
said at a debug that «The `dlv` command is not available» and offered to
install `dlv@latest`. The IDE is to open ready: the debugger in the image,
its profiles given, what the extension asks for by itself installed. The
variants the owner saw: https://claude.ai/artifact/VxKnFQAX3NdFGdDmQWsLQ8.

- **Delve v1.27.2 in the image**, a step of its own on the layer of the
  tools after gopls, built as gopls is: `go install` at the exact version,
  which the Go checksum database vouches for, with the image's Go and
  `GOTOOLCHAIN=local`, its caches removed in the same step. The extension
  finds it by `go.alternateTools.dlv`, as it finds gopls. The dev container
  has no Delve, so there is no version of its own to match.
- **No other tool and no other extension.** golang.Go 0.58.0, read in its
  code, asks by itself only for gopls, at each activation, and for `dlv`,
  at a debug: `go.lintTool` is unset by default, so staticcheck is not
  asked for. gotests, impl and gomodifytags serve only their commands of
  generating code, which gopls's own actions mostly cover; goplay sends the
  code to play.golang.org, and the container has no network. The adapter of
  debugging, the lenses «debug test» and the explorer of tests are
  golang.Go's own.
- **The profiles live in code-server's user settings**, the key `launch` of
  the image's `settings.json`, which the start script copies at each start:
  «Run and Debug» offers them in every course and lesson, and nothing is
  written into `workspace/`. The theme of the IDE replaces one line of the
  settings and keeps them. Three profiles, each of the package of the file
  open in the editor, `${fileDirname}`, named in English as code-server is:
  «Debug tests», `mode: test`; «Debug tests (-race)», the same with
  `buildFlags: -race`, since a course on concurrency is the subject; and
  «Debug program», `mode: debug`, for a lesson with a `main`. Each builds
  the program into the container's `/tmp`, `output: /tmp/__debug_bin`, not
  into the lesson's folder, where Delve's default would leave a binary of
  megabytes behind a session cut short — the container stopped, the page
  closed —, the probe on the stand saw it so, and «Проверить» would hand
  it in. With no Go file open the profile says that it finds no package.
- **The boundary does not change.** Delve traces only the program it
  starts, a child of the learner's uid, which Linux allows with no
  capability under Yama's `ptrace_scope` 1. The probe of 2026-12-14, in the
  dev container (Linux 7.2, Docker 29.10.1), with the course's container's
  switches — `--cap-drop ALL`, `no-new-privileges`, a read-only root,
  `--network none`, Docker's default seccomp; `CapEff` 0, `NoNewPrivs` 1 —:
  `dlv test` stopped at a breakpoint in a goroutine and showed its
  variables, its stack and the goroutines, with `-race` too; `dlv dap`
  listened on the container's loopback; in code-server in a browser a
  profile of the user settings was offered at once, F5 stopped at the
  breakpoint, and no notification came. `ci-image` holds it: `dlv test`
  stops at a breakpoint, with and without `-race`, in the container gradus
  starts.
- **What it costs.** The build fetches Delve's modules from the hosts it
  fetches gopls's from, `proxy.golang.org` and `sum.golang.org` by the
  proxy's log, about 16 MB in 19 modules, about 10 seconds; the image grows
  by 24 MB on disk, 2.37 GB in all. Its files change, so its tag does, and
  each learner builds it again (above, the image built on the learner's
  action).

Rejected: **a `.vscode/launch.json` gradus writes when a lesson opens**,
which could point at the lesson's folder rather than the open file's, but
is a file of gradus's in the learner's tree, which the learner may change
and gradus would write over, and configures the IDE by a file of the
workspace, which this entry keeps the model out of; **the lenses «debug
test» alone**, with «Run and Debug» left empty, as the remark found it;
**gotests, impl and gomodifytags**, three more steps and versions for
commands a course on concurrency hardly needs; **staticcheck's checks in
gopls**, `ui.diagnostic.staticcheck`, which is a choice of what the learner
is shown, not of being ready to debug; **other extensions**, each a
`.vsix` with its version, its sum, its licence and its hosts, with nothing
that golang.Go lacks for debugging.

**Decided on 2026-12-23: the settings of a folder.** code-server opens the
course's `workspace/` as its folder and reads the `.vscode/` at its top,
which a command of `run`, the code it runs and the learner's terminal may
write, and which outlives the container. Which of its settings start a
program was tried that day by hand, in a browser, on the images of the Go,
Python and Rust kits, with the flags of gradus's `docker run`: each setting
named a program that wrote down when it started.

| Setting of `.vscode/` | Starts its program |
|---|---|
| Python: `python.defaultInterpreterPath`, `python.poetryPath`, `python.pipenvPath`, `python.pixiToolPath`, `ruff.path` | **by itself, as the folder opens** |
| Rust: `rust-analyzer.server.path`, `rust-analyzer.procMacro.server`, `rust-analyzer.check.overrideCommand`, `RUSTC_WRAPPER` in `rust-analyzer.cargo.extraEnv` | **by itself, as the folder opens** |
| `terminal.integrated.profiles.linux` with `defaultProfile.linux`, the shell of the terminal | **by itself, as the folder opens, in the Python kit**; in the Go and Rust kits, once the learner opens one |
| Go: `go.alternateTools` for `go` and `gopls`; `-toolexec` by `go.toolsEnvVars` and `gopls`'s `build.buildFlags`, tried together | **by itself, as a file of Go opens** |
| `php.validate.executablePath`, of an extension built into code-server | **by itself, as a file of PHP opens** |
| Go: `go.lintTool` with its path in `go.alternateTools` | as a file is saved |
| `launch.json` with a `preLaunchTask`, `terminal.integrated.automationProfile.linux`, `go.alternateTools` for `dlv` | by the learner's debug, F5 |
| `tasks.json`, a task | by the learner's run of it |
| `tasks.json`, a task of `runOn: folderOpen`, with `task.allowAutomaticTasks` on in the folder | did not start: that setting is the application's, which a folder does not change |
| `typescript.tsserver.nodePath` | did not start: code-server asks the learner first |
| `git.path`; `mcp.json` with the AI features on in the folder | did not start |
| `extensions.json`, the recommendations | started nothing |

A `*.code-workspace` is not opened by itself: code-server offers it in a
notification. `ruff.interpreter`, `python.pythonPath`,
`python.testing.pytestPath`, `rust-analyzer.rustfmt.overrideCommand` and
`lldb.server` started nothing in the probe, which neither formatted nor
debugged in the Python and Rust kits.

- **The container of a kit of code-server has an empty tmpfs, read-only, over
  `/workspace/.vscode`** (`internal/container`), so none of the settings
  above reaches code-server, whatever wrote them. Nothing in the container
  can write, rename, remove or unmount it, tried so. With it none of the
  programs named by `.vscode/` started, in the same three images, on opening
  the folder and files, on a save, on a terminal and, in the Go kit, on F5,
  which took the kit's own profile.
- **The images are not changed**, so nobody builds one again: the cover is a
  flag of `docker run`.
- **gradus makes the folder `.vscode/` in `workspace/`** before the start,
  since one Docker makes is root's. What the learner has there stays on the
  machine, unseen by the container; a link or a file of that name is renamed
  to `.vscode.moved`.
- **What it costs.** A `launch.json`, a `tasks.json` or settings of the
  learner's own in the `.vscode/` of a course have no effect. The learner
  meets no dead end by it: in the Go kit code-server's own «Debug: Add
  Configuration…» opens the `launch` of the user's settings, where a profile
  works, and lasts, as every change of those settings, until the container
  stops. The tutor is told so, as a fact, and the contract of a kit's folder
  says it. In the tutor's words a file of that folder is no link: the IDE has
  none of it to show.
- **What it leaves in `workspace/`** is one empty folder, `.vscode/`, which
  the Explorer shows and git does not. Where the learner made the workspace
  itself a repository that holds a `.vscode/`, git on the machine sees no
  change, and git in the container's terminal sees its files as deleted:
  `git commit -a` there would record it. Lessons are folders below, and
  gradus makes no repository, so nothing is done about it.
- **What stays to the boundary of the container.** The IDE runs files of a
  project by itself too, which are the lesson's code and no settings: in the
  same probe `core.fsmonitor` of `.git/config`, `build.rs` of a crate and
  the `python` of a `.venv` ran as the folder opened, and pytest's
  `conftest.py` on a save. So would the `.vscode/` of a lesson's folder the
  learner opens in the IDE as its own. All of it runs in the course's container,
  as the learner's terminal does, and reaches nothing of the machine.
- **Held by** the tests of `internal/container` — with Docker, that the
  settings are not there for code-server, nor writable, and stay on the
  machine —, not by a browser: the table is the probe's, of code-server
  4.149.1, `golang.Go` 0.58.0, `ms-python.python` 2026.14.0, Ruff 2026.100.0
  and rust-analyzer 0.3.3154.

Rejected: **Workspace Trust**, whose switch is in every kit's start script,
so each image would be built again; tried with it on, the folder opened in
the restricted mode, with no gopls and no terminal until the learner trusts
the folder, whose settings then have their effect again, as VS Code has it; **settings gradus writes into
the running container**, the user's, which a folder's are stronger than;
**`settings.json` alone covered**: a process in the container renamed the
folder and made another, tried so; **`.vscode/` emptied or removed at the start**, which
erases the learner's files and holds nothing once the container runs.

**Amended by entry 41** (2026-12-16): the image is its kit's, whole, from
`kits/<id>/image/`, and gradus requires nothing of it. What this entry puts
in the image — code-server, Copilot, `sudo` and `fixuid` taken out, the
learner's user, no set-uid bit, the IDE's settings, `gcc` and `libc6-dev` —
is the Go kit's `Dockerfile`. The boundary stays gradus's, by the flags the
container starts with. An image, a tag and a volume of the cache for each
kit; the hosts of a build its kit's; the IDE of a lesson the kit's web
interface — code-server, another, or none —, the show of a file and the
theme of the IDE only where it is code-server.

**Amended by entry 44** (2026-12-21): a kit may widen the boundary by a
name of gradus's short list — user namespaces of the learner's own, the
randomization of a process's addresses turned off by itself and the
hardware's counters of the container's own processes, by a profile of
seccomp of gradus's, and a TUN device —, with no capability and
still no network; and every course's container has a limit of 4,096
processes and of three quarters of the memory Docker has, with no swap.

**Amended by entry 45** (2026-12-22): `/ide/{id}/` is answered from an
origin of the course's own, `http://<id>.localhost` on gradus's port, for
every kit, since a kit of the learner's may join any program to it, and on
gradus's own origin no more. So the browser must take `*.localhost` for this
machine, as Safari does only from macOS 26. The `Origin` of a WebSocket is
that of the course's IDE, a foreign `Host` of a request to `/ide/` is still
421, and of the two headers above the first names both of gradus's origins
and has a policy beside it that keeps the interface's requests to its own
origin, while the second is gone; the frame has a sandbox. The image of
the learner's own kit is built once they confirm its files, from the chat or
the kit's page as well as from the lesson's.

**Decided in the task of Podman**, on 2026-12-23, by the orchestrating
agent, on the owner's commission, by the numbers of a probe:

- **gradus does not support Podman.** It knows it and says so, in the IDE's
  place, and builds nothing and starts nothing on it: the state
  `unsupported`, with the `cause` `podman`. A command of the model is refused
  with the same reason, and the example of a kit of the learner's own could
  not be run, which is no fault of the kit.
- **How it is known**: by `docker version --format '{{json .}}'`, the one
  question gradus asked already, in another form. Podman's service behind
  Docker's program names a component "Podman Engine"; Podman's own program
  calls the time it was built at `BuiltTime`, which Docker's calls
  `BuildTime`. An answer that cannot be read is taken for Docker's, as
  before.
- **A rootless Docker is refused too**, by the same card in other words: the
  `cause` `rootless`, by `name=rootless` among the `SecurityOptions` of
  `docker info`. It is asked before an image is built and at each start,
  before the limits of entry 44: with or without them the lesson cannot
  write its files. The card says to start the service of ordinary Docker and
  to switch to it, by `docker context use default`, and to remove `DOCKER_HOST`
  where it is set, which is stronger. A course refused so shows the state of the
  image once the Docker turned to has none. What it left in that
  Docker can still be deleted from gradus.
- **Measured on Podman**, 4.9.3 of Ubuntu 24.04 with its `podman-docker` and
  6.2.1 of Podman's own image, each rootless, the learner uid 1000, in
  containers with no privilege, Linux 7.2.15:
  - with gradus as it was no lesson opens: `docker info --format
    '{{.MemTotal}}'` exits with 125, and an image that is not there is
    "image not known", which gradus took for a fault of Docker;
  - `--tmpfs` with `uid=` and `gid=` is refused, "unknown mount option", by
    both, and through Docker's program too;
  - by `--user 1000:1000` the container cannot write in `workspace/`,
    "Permission denied". `--userns=keep-id` mends it by Podman's program,
    and Docker's program refuses that flag;
  - with no cgroup of its own to write to, 4.9.3 drops the limits in
    silence: 150 processes ran under a limit of 100, and 400 MB went into 256
    MiB, while `inspect` gives what was asked; 6.2.1 refuses the start. Podman's
    service says `true` of the limits of memory and processes all the same;
  - `volume create` of a volume that is there exits with 125; the short name
    of the base's image, `codercom/code-server`, is not resolved;
  - the rest holds: the image of the Go kit was built by 6.2.1 in 388
    seconds, with a registry named for it and the host's network, and, with a
    shim that translated the flags, the bridge to code-server answered in 0.8
    to 2.3 seconds, `go test -race` passed, and gradus's rules of seccomp for
    `namespaces` and `aslr` worked.
- **Measured on a rootless Docker** 29.10.1, in `docker:29.10.1-dind-rootless`:
  by `--user 1000:1000`, on a folder of the learner's with the mode 0755,
  `touch` in `workspace/` is "Permission denied"; the uid 1000 of the
  container is 100999 outside it. As root of the container it writes.
- **Not checked**: Podman run by root; its limits with a cgroup that systemd
  delegates; `/dev/net/tun`, the profile of `perf` and SELinux there; the empty
  tmpfs over `workspace/.vscode`, which came after the probe; Podman
  Desktop on macOS; the IDE in a browser, and a lesson from its start to
  «Проверить», on Podman. On a rootless Docker, a course of gradus from end
  to end, and `docker context use default` on a learner's machine. A Docker
  of root's with `userns-remap` shifts the uids too, most likely with the same
  refusal; it was not measured, and gradus does not look for it.
- **Rejected**:
  - **Podman supported now**: a second set of flags of the start, by which
    program answers, since Docker's program refuses `keep-id`; the names of
    the base images written whole in the kits, which changes the hash of
    each and builds each anew; limits that hold or not by the version and by
    the machine's cgroup, where the service says they hold; and a second
    program for each test with Docker. No learner has asked. What brings it
    back: a learner asks for Podman; the probe is then repeated, with what
    was not checked.
  - **Podman not told from Docker**, as it was: the learner reads that Docker
    is needed where a `docker` command answers.
  - **The container run as its root on a rootless Docker**, where that root
    is the learner outside: the images of the kits, the commands of the model
    and the folders of the container are all made for the learner's uid, and
    would need a second form for one kind of Docker. That `touch` alone was
    tried so.

## 36. «Наборы» shows the kits built into the binary and launches nothing — Accepted

Proposed on 2026-12-13, when the work on «Наборы» was planned, from what the
owner decided that day: «Наборы» is a page of tiles of the kits there are —
the image of a container, the IDE and the tutor's settings, from which the
model chooses a kit for a new course —, a tile opens and shows what the kit
holds, what it is for and its description, and no button on the page
creates a course. Three questions of the plan — where an open kit is, where
its description lies, whether the state of the image is shown — the agent
settled by the plan's own recommendations, on the owner's leave. The owner
read it and accepted it the same day. It amends entry 8 for the
catalogue of kits, and decides the button «Новый курс на этом наборе» that
entry 25 left open ([draft/mockup/README.md](../draft/mockup/README.md),
"What is open", 1). Amended on 2026-12-20 by entry 41, "Decided in the
task of the examples of courses": a kit's page has examples of courses,
each opening the start screen with its request in the field; still no
button of «Наборы» creates a course.

**Decision.**

- **«Наборы» is a page of gradus, at `/kits`**, which «Наборы» of the rail
  and of the panel lead to, lit there as «Мои курсы» is on its pages (entry
  25). It shows the kits built into the binary as tiles — one today, «Go» —
  and **only shows them**: it creates no course, chooses no kit, starts no
  container, builds no image, launches, proxies and downloads nothing. The
  model chooses the kit by the request, and the learner confirms it with the
  goal (entry 9).
- **A kit in the binary, today**, is what stays the same for a subject
  area: the folder `teacher/` — the tutor's prompts, the subject's `go.md`
  among them, and `teacher.yaml`, what the model may run (entries 9 and 14)
  — and the files of the image of a course's container,
  `internal/image/files/` (entry 35). There is one kit, so these are its
  folders as they lie: none is moved, renamed or split for it.
- **Its description is a file of the kit, `teacher/kit.yaml`**, beside
  `teacher.yaml`, embedded into the binary, with four fields, each required,
  and no other:
  - `id` — the kit in its address, `go`: lowercase Latin letters, digits and
    hyphens, a letter first;
  - `name` — the name of its tile and of its page, «Go»;
  - `purpose` — what it is for, one line, on its tile and under its name
    (since 2026-12-17, entry 41: under its picture, with no name on the tile);
  - `description` — its description, a few sentences, on its page.

  It is read strictly, as `teacher.ReadList` reads `teacher.yaml`: a field
  it does not know, a field missing or empty, an `id` of other characters,
  or a `name` or a `purpose` of more than one line fails it, and a file that
  fails is a fault of gradus, found by its first test. Its words are the
  interface's, in Russian. It holds no version and no list of programs or
  commands.
- **The versions have one source, the names of the Dockerfile's steps**,
  `image.StepNames()`: those of code-server, Go, gopls, Delve and the Go
  extension hold their versions. The card of a build shows the same names,
  and the tests of `internal/image` hold the version a name gives to the one its
  step installs ([QUALITY.md](QUALITY.md), "Versions"): a version raised
  without its name fails them. The step of `gcc` and `libc6-dev`, which
  `go test -race` needs, names no version yet: when the kit's API is built
  it names Debian's versions of both without their epoch and revision,
  `gcc 14.2.0 и libc6-dev 2.41` today, held by the same test to
  `GCC_VERSION` and `LIBC6_DEV_VERSION`, so that the page shows them too.
- **A tile** shows the kit's name and what it is for, and the whole tile
  opens the kit (since 2026-12-17, entry 41: its picture, which writes its
  name, and what it is for, with no name under the picture; and, the same
  day, over what it is for, the kit's categories, by which «Наборы»
  filters its tiles).
- **An open kit is a page of its own, at `/kits/{id}`**, as a course's page
  is at `/courses/{id}`. It shows:
  - the kit's name, what it is for and its description, from its file;
  - **its environment**: the image of a course's container, which gradus
    builds on this machine from the Dockerfile in the binary (entry 35),
    and what it is built of — the names of its steps, in order, the versions
    among them;
  - **its IDE**: code-server in the browser, with the Go extension, the IDE
    of every lesson (entry 35); their versions are those of the steps;
  - **what the tutor may run**: the commands of `teacher.Commands`, each
    with the flags it takes and whether paths may follow them, and their
    limit of time, the `limit` of `teacher.yaml` — the environment and
    the IDE drawn since as one diagram of layers, and the commands as a
    synopsis (below, "Decided since by the owner, on 2026-12-13, by a
    second remark");
  - **the state of the image**: built on this machine or not, by `GET
    /api/environment` when the page opens — built is the state `built`, any
    other, Docker missing or refusing and a build under way among them, is
    not —, **with no button to build it**: the image is built from a
    lesson's page alone, by the learner's action (entry 35, "Decided since
    by the owner, on 2026-12-09, by the frame of the lesson").

  A kit that is not there is not found: its page and `GET /api/kits/{id}`
  answer 404, as the page of a course that is not there does.
- **The server** gives the tiles at `GET /api/kits` and a kit at `GET
  /api/kits/{id}`, in JSON, from the kit's file, `image.StepNames()` —
  since, `image.LayeredSteps()`, each step with its layer — and
  `teacher.Commands`; the pages `/kits` and `/kits/{id}` give the
  interface's `index.html`, as `/courses` does.
- **The boards come first**: «Наборы» without the button and the page of an
  open kit are drawn in the mockup from this entry and agreed by the owner
  before the screens are built, and the screens are compared with them
  (entry 26).
- **The work** is three tasks: the boards; the kit's file, read strictly,
  and the API; the screens, compared with the boards.

**Why.**

- **What changed since entry 8.** Entry 8 rejected a catalogue of teachers,
  each a server of its own, which gradus would launch and reach through a
  reverse proxy: a server to run and a routing to keep. A kit is now a
  folder in the binary (entries 9 and 31) and its environment an image built
  on the learner's machine from the binary's own files (entry 35): there is
  nothing to launch, to proxy or to download. The page reads what the
  binary holds already.
- **What the page is for**: before a lesson asks for Docker and a build, the
  learner sees what a course of the kit runs in, which IDE it opens and what
  the tutor may run on their machine, and for how long.
- **A page of its own**: its link lives, and the browser's back leaves it
  for «Наборы», as from a course's page.
- **The description in a file of the kit**: the kit's other parts are
  files of the binary, and a second kit brings its own file; read strictly,
  a mistake in it fails the first test, not a page.
- **One source of versions**: a second list goes stale at the first version
  raised, and the names of the steps are held to the steps by tests
  already.
- **The state without the button**: entry 35 builds the image from the
  lesson's page alone, where the learner sees what the build costs —
  its time, its download, its place on disk, its hosts.

**Decided since by the owner, on 2026-12-13.** The tile of a kit shows a
picture of the kit over its name, not its id in large letters as the board
drew it and as it was built: the id said nothing a picture does not say
better. The owner chose the picture of «Go» from three rounds of drawings,
each on the tile at its real size and in its colours: the word «Go», bold,
in the blue of the language, `#00ADD8`, in the system's font, as the rest
of the interface is.

- **The picture is a file of the kit, `teacher/kit.svg`**, beside
  `kit.yaml`, embedded into the binary, and required. `kit.yaml` keeps its
  four fields and no other.
- **It is read strictly**, as the description is: one element `svg` at its
  root; every element in SVG's namespace and one of shapes, text, groups and
  paint — no `script`, `style`, `foreignObject`, `image`, `a`, `use`,
  animation or filter —; no attribute `on…` and no `style`; no reference
  outside the picture, an `href` or a `url()` not to an id of its own, nor
  an `xml:base` or an escape of CSS that could hide one; no declaration of
  a document type, no instruction but XML's declaration at its start, no
  text outside the root and no second root. A picture that fails is a fault of gradus,
  found by its first test.
- **The server gives it at `GET /api/kits/{id}/picture`**, `image/svg+xml`,
  with the headers of every answer, its policy among them unchanged; 404 for
  a kit that is not there. The tile shows it as an image, `<img>`, from that
  address, in the middle of its field, at its own size and never larger than
  the field.
- **Only on the tile**: the page of a kit, `/kits/{id}`, shows none.
- **The picture is drawn for gradus**: nobody else's image, so `NOTICE`
  and the check of licences do not change.
- **The board draws the same file**, in its own markup, since the mockup's
  server gives boards alone; the comparison of the screens holds the two
  the same.

**Decided since by the owner, on 2026-12-13, by a second remark.** The
page of a kit draws its environment as a diagram of layers, not as two
cards of text and a numbered list, and what the tutor may run as a
terminal prints a command's synopsis, not as a table. The owner chose both
from drawings on the page at its real size and in its colours: a first
round of six diagrams, mostly words, rejected as text; a second of five
diagrams of layers, of which the stack in frames; and four ways to draw
the commands, of which the synopsis.

- **The diagram, «Среда»**: a frame of this machine, dashed, holds a frame
  of Docker, with the state of the image in its chip, which holds the
  course's container, framed in the accent, with three marks of its
  boundary — «без сети», «только чтение», «без прав root». Inside the
  container, the image's layers from the top: «IDE», «Инструменты», the
  toolchain, named by the kit's name — «Go» —, and «Система», each in a
  colour of its own, and on each layer the names of the steps that are
  its, in the Dockerfile's order, as blocks. Under the layers, what is
  mounted — `/workspace` the course's `workspace/`, `/cache` the cache
  of the toolchain —; under Docker, in the machine's frame, gradus and the
  course's `workspace/`; over the frames, the browser, the lesson's page,
  with an arrow into them. A layer with no step is not drawn. Under the
  heading, one sentence: «Образ контейнера курса gradus собирает на этой
  машине — один раз для всех курсов набора, на странице урока, по вашему
  действию.» The card «IDE» and its sentences go: the IDE is the top layer.
- **The layer of a step is a mark of the Dockerfile**, `# layer: <id>`,
  the line right under its `# step: <name>`, and one of four ids —
  `system`, `toolchain`, `tools`, `ide` —, common to any kit; package
  image reads both, and a step with no layer, with two, with one under no
  name or of another id is an error, found by its first test. The
  versions keep their one source, the names of the steps: the layers only
  sort them. The server gives a step as its name and its layer. The words
  of the layers and of the frames are the interface's, the toolchain's
  name the kit's.
- **Only the steps are drawn on the layers**: no word the Dockerfile's
  steps do not hold — not the base's system, Debian, which no step names
  and which would go stale unseen.
- **What the tutor may run** is a block drawn as a terminal: a line for
  each command of `teacher.yaml`, in its order, its words, then each flag
  in brackets in the list's order — a flag that takes a value as
  `[-flag=…]` —, then `[пути…]` if paths may follow; a line of comment
  under them, «# каждая — в контейнере курса, без сети, не больше 2
  минут», the limit of `teacher.yaml` in words; and under the block what
  the brackets, `=…` and the paths mean. The table, «Время» over it, and
  the note under it go. The line over the block stays.
- **The colours of the layers are the interface's**, the same for any
  kit: the IDE's grey-blue, the blues of the tools and of the toolchain —
  their icons in the blue `#00ADD8` —, the system's muted violet. A kit's
  own colours, if a second kit needs them, are not decided here.
- **The diagram and the block are HTML and CSS in the interface**, with
  its own icons inline, no library: on a narrow screen a layer's blocks go
  under its name and the frames stay; the block of commands scrolls
  sideways within itself.
- **The mark in the Dockerfile changes the hash of its files**, and so the
  image's tag: a learner's image is not built again until the next build,
  which takes its layers from BuildKit's cache.

**Rejected.**

- **The first round, diagrams mostly of words**: a stack of the steps
  beside the cards' sentences, a nesting of machine, Docker and container
  with lists in it, the paths of the browser and of the tutor to the
  container, the build's steps as stairs with the hosts each reaches, the
  build and the work as two tiers, and the list of steps with a small
  diagram: the owner wanted a picture of the architecture, not text.
- **The second round's other diagrams**: isometric plates, the stack with
  the browser, the tutor and the disk wired to it, a pyramid, frames of
  icons as a cloud's diagram draws its services.
- **The layers as a field of `kit.yaml`**: the names of the steps would
  stand in two files, and the kit's file holds four fields. **A choice of
  the layers in code**, by the step's place: the kit's words in code, wrong
  at the first step added.
- **The diagram without the steps**, the steps a list under it: the versions
  are what the layers hold.
- **«Debian» on the system's layer**, a word of the interface: see above.
- **The commands as a card each, as their way through gradus's check into
  the container, or as examples of what runs and what does not**: the
  owner chose the synopsis; examples would be words to keep in step with
  the list by hand.
- **«Новый курс на этом наборе»**, the button of the mockup's tile: the
  model chooses the kit, and a button would choose it for the model. It was
  drawn before the dialog «Новый курс», when a course began from the start
  screen. The recommendation of the mockup's README, "What is open", 1.
- **The open kit as a tile unfolded on «Наборы»**: no address of its own,
  and the browser's back leaves «Наборы» instead of folding it.
- **A second list of versions**, in the kit's file or in code: two sources,
  one stale after the first version raised.
- **The description in `teacher.yaml`**, beside `limit`: that file is the
  model's allowlist, a boundary of execution (entry 14), and the page's
  words do not belong in it. **And in code**, beside `teacher.Prompt`:
  words of the interface in Go, which a second kit could not bring as a
  file.
- **A button on the kit's page that builds the image**: see "Why".
- **The catalogue of entry 8, with a launcher and a reverse proxy**, stays
  rejected, with multiple users and sessions in the cloud: nothing here
  launches or proxies.
- **The id in large letters**, as drawn and built first: see above.
- **The Go logo**, go.dev's file: a trademark of Google, used only by the
  rules of the Go brand — not recoloured, not changed, with no suggestion
  that the Go project endorses gradus —, which is no open licence.
- **The gopher**: under CC BY 4.0, with its author and licence named
  wherever it is shown, and in a style apart from gradus's flat icons.
- **A picture of the kit's layers** — Docker, the course's container, Go,
  its tools, the IDE —: the owner chose a picture of Go alone.
- **The picture as fields of `kit.yaml`**, a mark and a colour the tile
  draws as text: a second kit could not bring a picture of its own.
- **The SVG's markup in the JSON of `/api/kits`, put into the page**:
  markup from outside the build inside the page; an image runs no script.
- **The picture on the kit's page too**: the remark was on the tile.

**Not decided here.** A second kit, and how two kits lie in the binary; the
registry of kits and how the model chooses one
([draft/mockup/README.md](../draft/mockup/README.md), "What is open", 8,
which stays open); a dev container as the format of a kit's environment —
it stays a Dockerfile in the binary (entry 35); a build of the image from
the kit's page. The words and the look of the two pages are the boards'.

**Amended by entry 41** (2026-12-16), which decides a second kit, the
registry and how the model chooses a kit: the kits are folders
`kits/<id>/`, as many as there are; `kit.yaml` gains `tutor`, and
`hosts`, `steps` and `container`, optional; the page of a kit shows the
kit's own description of its environment, Markdown or HTML, in place of the
diagram «Среда» drawn from the marks of the `Dockerfile`, with the state of
the image beside it; the commands keep their synopsis; the board of
«Наборы» takes its tiles from the kits' files. Built on 2026-12-16: the
state of the image by the heading «Среда», the Go kit's diagram its own
HTML, `kits/go/image/README.html` and `README.ru.html`, as it was drawn.

**Amended by entry 45** (2026-12-22): «Наборы» shows the learner's own kits
in the same grid, with a mark that they are theirs, and has «Создать набор»,
which leads to the start screen; the page of an own kit confirms it, builds
it, checks its example again and deletes it. The page of a kit of the binary
still launches nothing.

## 37. «Удалить» erases a course's folder whole, and there is no archive — Accepted

Decided by the owner on 2026-12-14: a course stayed in «Мои курсы» for
good, and its folder could be removed only by hand. The owner decided that
the action erases the course's folder whole and that «В архив» of the
mockup is not built; how it acts while the tutor answers, where it stands
and how it asks, the owner chose the same day from the options of the plan.
It decides what entry 28 left open and closes
[draft/mockup/README.md](../draft/mockup/README.md), "What is open", 3.

**Decision.**

- **«Удалить» erases the course's folder from the disk, whole**: its
  `state/` with the journal, and its `workspace/` with the code of its
  lessons. Nothing is moved, copied or kept, and it cannot be undone.
- **It asks first**, in a dialog over the dimmed page, drawn after the
  dialog «Новый курс» of the mockup: the course's name, that it is erased
  from the disk whole — the conversation with the tutor, the route and the
  code of the lessons — and cannot be brought back; while the tutor
  answers, that the answer is interrupted. «Отмена», the cross and Escape
  touch nothing; «Удалить» is filled with the colour of «Удалить» of the
  mockup's "The look".
- **Where.** A button «…» on every course's card on «Мои курсы», shown
  always, as the board draws it on the pinned card; the same button beside
  the course's name on its page and in the head of its chat. Its menu has
  one item, «Удалить». A course whose goal is not confirmed opens its chat
  alone (entry 28), and is deleted there too.
- **While a call of the model runs** — the tutor answers, checks a lesson
  after «Проверить», or runs a command in the container, which the model
  does only within a call —, the deletion interrupts it: the call is
  cancelled, and gradus waits for its end and writes nothing of it, unless
  the deletion fails.
- **What gradus does, in order**: it takes the course, and where another
  gradus has it refuses the deletion, nothing touched (entry 30); from the
  start of the deletion, it
  refuses what would write into the course — a message, an answer, an
  action — as it refuses a course that is not there; it interrupts the call
  under way; it removes the course's container, whatever pages of the
  course are open, and starts none for it again — a page or a command that
  asked before the deletion does not raise it on a folder being erased —;
  then it erases the folder, that course's alone, inside the folder of
  courses, the id checked by its shape (entry 30): `workspace/` first and
  the journal last. The Docker volume of the toolchain's cache, which every
  course shares, stays (entry 35). The server's request is `DELETE
  /api/courses/{id}`: 204, or 404 for a course that is not there; it goes
  on to its end if the page that asked is closed meanwhile.
- **A deletion that fails.** One whose container was not removed gives the
  course back: nothing is erased yet. If it interrupted a call of the model,
  the call is then written to its end — the words the learner had seen, and
  `call.ended` with the outcome `interrupted` —, and the chat says that the
  answer was interrupted and the course was not deleted (decided on 2026-12-23
  by the orchestrator of the work on the owner's behalf: the call was left with
  no end, and the message with no word of why). Of two deletions at once, the
  last to fail gives the course back, never one while the other goes on. A
  deletion asked again removes the container that stayed before it erases
  the folder. One whose erasure failed leaves the course refused, since part
  of it may be gone, most likely still listed with its journal; the dialog
  says that it failed, and the deletion may be asked again.
- **The pages.** The page the deletion was asked from goes to «Мои
  курсы», and on «Мои курсы» the card goes. The course's stream says the
  course is deleted, and its chat and its lesson, open elsewhere, go to
  «Мои курсы» — one whose stream was away then, once its stream is refused
  and the course found gone —; the course's page, which holds no stream
  — a stream holds the course's container —, goes there once it reads the
  course again, as its window comes back into focus.
- **The journal is still append-only.** That rule is about the entries of
  a course that is: none is rewritten or deleted while the course lives.
  Deleting the course is its end; its journal goes with its folder, whole,
  and no journal that stays loses an entry.

**Why.**

- Erasing is what the learner asks for: the course is theirs, on their
  machine, and its folder takes room that a hidden or moved folder would
  still take. The dialog is the step back that the action itself does not
  have.
- Interrupting rather than refusing or waiting: the learner has confirmed
  the deletion, and the answer of a call has nowhere to go once its course
  is erased; a check of a lesson may run for minutes.
- The container goes before the folder: it has `workspace/` mounted, and a
  command in it would write into a folder being erased.
- The button shown always: a menu that appears on hover is hidden on a
  touch screen and harder to reach from the keyboard, and the board draws
  it shown.

**Rejected.**

- **A bin of gradus's own**, the folder moved there: the disk is not
  freed, and the course comes back only by hand.
- **«В архив», an archive in place of deletion**, the course hidden from
  the list and its folder kept: the owner closed the question without an
  archive.
- **Refusing the deletion while a call runs**, as a message is refused,
  **or waiting for the call to end**: see "Why".
- **Deleting from «Мои курсы» alone**: a course whose goal is not
  confirmed has only its chat, where a wrong start is seen.
- **The button «…» shown on hover**: see "Why".
- **The mockup's menu of five items** — «Открыть в новой вкладке»,
  «Открепить», «Настройки», «В архив», «Удалить»: the pinning, the
  settings of a course and the archive are not built, and a new tab is the
  browser's.
- **A stream held by the course's page**, so that it left at once on a
  deletion elsewhere: the stream holds the course's container, which the
  page of a course does not need.

**Amended by entry 45** (2026-12-22): a course's folder may hold drafts of
kits, `kits/`, erased with it; a kit confirmed is not the course's and
stays. The learner's own kit is deleted by a menu and a dialog of the same
kind.

## 38. The teacher's prompt states facts, and the tutor works in the lesson's files as the learner asks — Accepted

Decided by the owner on 2026-12-14, by a remark on the stand: in the chat
of a lesson the owner asked the tutor to write a function of the task for
them, and waited for it in the file, in the IDE. The tutor refused — it
writes nothing in the learner's folder — and gave the code in the chat,
twice: `teacher/route.md` said «Write nothing over the learner's files».
The owner decided that the prohibition goes, and not for a rule «only when
the learner asks»: a prompt should restrict the model as little as it can,
since prohibitions make it work worse. So the whole prompt of the teacher
was gone through, and every prohibition and rule of pedagogy in it taken
out or written as a fact. It extends entry 3 from code to the prompt, and
amends principle 2 of [DESIGN.md](DESIGN.md).

**Decision.**

- **The prompt states facts**: what tools the tutor has and what gradus
  does with them, what the learner sees and does, what the code holds.
  What to teach, how to verify, what to do on the learner's request is the
  model's, as entries 3 and 5 hold for code. `teacher/prompt.md`,
  `route.md` and `go.md` hold no «do not», «don't», «never», «must not»,
  «should not», «avoid» or «write nothing»; a test holds it. A behaviour
  of the model to change is changed by a fact it lacks, not by a
  prohibition.
- **What the code holds stays in the code, not in the prompt**: the
  boundary of the writes and of the commands (entry 35) — `write_file` in
  the open lesson's folder alone, no setting of the IDE, the allowlist,
  the container with no network —, the limits of a call (entry 27), the
  bounds of the tools' inputs. The prompt says them as facts, as it did.
- **The tutor writes in the lesson's folder whatever it judges**, the
  learner's files among them: `write_file` writes a file of the open
  lesson's folder whole, whoever wrote it before. Its description says «a
  file in the open lesson's folder», not «a file of the task».
- **The facts added**, each found on the stand:
  - every text the tutor writes in a call reaches the learner, not only
    the last, so words written again after a call of a tool are read twice
    (with the line «repeat nothing you said» gone, the tutor wrote its
    whole turn again after `offer_replies` in each of three calls; with
    the fact, not once in the next probe);
  - a card, a message or a ready reply sent starts the next call at once,
    and nothing can be sent while a call runs (with «one way to answer at
    most» gone, the tutor showed two cards in a turn: the second was
    refused, 409, while the call on the first ran; with the fact, one card
    a turn again);
  - the IDE saves the learner's edits about a second after they type
    them, where `read_file` reads them, and shows a file it has open anew
    as it is written, once the learner's edits in it are saved: code-server,
    as VS Code for the Web, has `files.autoSave` at `afterDelay` by
    default, and on the stand an open file the tutor wrote was shown anew
    with no action of the learner's; a file with edits not saved yet, in
    that second, keeps them, as VS Code keeps an editor's edits over a
    change on the disk;
  - `write_file` replaces a file that is there while it holds what the tutor
    last saw in it, and leaves one changed since as it is (amended on
    2026-12-23, below; until then it replaced whatever the file held);
  - a block of code with no language is guessed — Go, the shell, or none
    —, as `web/src/highlight.ts` does, and one named `text` is drawn plain
    (since 2026-12-16 none is guessed: entry 24, the decision of that day);
  - code in a line of the tutor's words whose whole text is a path of the
    lesson's folder is a link on the lesson's screen that shows the file
    in the IDE (entry 35);
  - «Проверить» hands in the folder with whatever the tutor wrote in it,
    and gradus does not tell who wrote a file.
- **The mark of the node does not change**: a verdict that the solution is
  right, reached by running, makes it «подтверждено делом» (entry 32),
  whoever wrote the files. Whether to give one on a solution the tutor
  wrote is the model's: it sees its own calls of `write_file`. On the stand
  it gave none, said that the code was its own, and offered «Пропустить» or
  a question in the chat.
- **The line of entry 6** — run rather than judge the text, and run what
  would show the solution wrong — is a fact with its reason: a reading of
  code misses what shows only while it runs — a race, a deadlock, a leak
  —, and a run of what shows a solution works misses what a run that would
  show it wrong finds. The mark `executed` or `judged` stays gradus's.
- **A file written is not shown in the IDE by itself**: an open file is
  shown anew, and the path in the tutor's words is the link that shows
  another (entry 35).
- **`write_file` stays whole**: a lesson's files are small, at most 64
  KiB; the tutor reads the file and writes it whole, and on the stand kept
  the learner's line it had not been asked about. Edits the learner saves
  between the tutor's `read_file` and its `write_file` were lost until
  2026-12-23, below.

**Why.**

- The owner's remark: a learner who asks the tutor to do a part of the
  work for them, to see it done or to go on, gets it done where they work.
- Prohibitions in a prompt make the model work worse, the owner's
  experience; the line «Write nothing over the learner's files» is what
  made the tutor refuse.
- Safety is the code's (entry 35), so nothing of it rested on the lines
  taken out.

**Rejected.**

- **A rule «the tutor writes in the learner's files when they ask»** in
  place of the prohibition: a rule of pedagogy in the prompt, the owner's
  decision.
- **The prohibition kept**, «Write nothing over the learner's files»: it
  is what made the tutor refuse.
- **Principle 2 as it was**, «The learner does the work by hand. The LLM
  is a mentor, not an executor»: what the tutor does for the learner is
  the model's judgment and the learner's wish.
- **A mark of gradus's for a lesson the tutor wrote in**, on the node or
  the verdict: pedagogy in code, and gradus cannot tell how much of a file
  is whose.
- **The file the tutor writes shown in the IDE at once**: it would turn
  the lesson's area without the learner's action, and an open file is
  shown anew anyway.
- **A tool that changes a piece of a file**: a new tool for files of a few
  kilobytes; it comes back if the tutor is seen losing the learner's code.
- **`files.autoSave` set in the image**: code-server's default saves
  already, and a change of the image builds it again on every machine.

**Amended on 2026-12-23**, by the agent and the orchestrator of the work, on
the owner's behalf: the learner's edits stay, and a long file is read whole.

- **`write_file` replaces a file that is there only while it is the version
  the tutor last saw**: the one it wrote, read to its end with `read_file`, or
  was given with the learner's «Проверить». Any other — changed since by the
  learner or a run, or never seen — stays as it is, and the refusal says that
  `read_file` gives it. An empty file, and one that holds what is written
  already, lose nothing and are written. A file `read_file` does not read —
  past 64 KiB, as a program's output grown so, or no text — the tutor cannot
  replace, and the refusal says that it stays until the learner removes it.
- **gradus compares the versions, not the model** (`workspace.Seen`): it takes
  what earlier calls saw from the journal, from where the open lesson was
  opened, whose calls and checks the context of a call gives whole, and keeps
  what the call sees in the memory of its tools. A lesson's folder is new, so
  nothing before it is needed. So a lesson opened as before costs no call of a
  tool more: new files, a solution of the tutor's own over its blank and the
  blank again, a write after a check of a file not touched since. A file that
  changed costs two: its reading and the write again.
- **`read_file` gives a long file in pages**, `page` from 1, each of whole
  lines and within what the engines give the model whole (entry 45, "A result
  is 34 KB at most"), measured on the text as JSON, since a file of JSON is
  longer so by much more than a kit's files. A file is 64 KiB at most, as
  before: one page as a rule, and two or three at the bound.
- **The first line of the result is gradus's**: the path, the size, the hash
  of the whole file, the page and how many there are, and how much is left.
  The hash ties the pages of one version together, in one call or several, and
  the journal, which holds the text of a result alone, to the file. A file is
  seen once every page of one version is read; until then a write over it is
  refused and says which pages are left; a page of a file changed since the
  pages before it says so.
- **The output of `run` stays 16 KiB**: twice as long as JSON it is within
  the same bound. Only an output almost wholly of control characters is past
  Codex's, which cuts its middle and keeps the head that names the run.
- What is left: the few milliseconds between the comparison and the write;
  the second in which the IDE has not saved an edit yet, as above; and a write
  the model sends in one turn with the reading, before it has the result.

Rejected in it:

- **The hash as an argument of `write_file`**: required, it costs a reading of
  a file the tutor wrote itself, or a hash copied by the model; optional, it is
  left out just where it is needed.
- **The text of the file in the refusal**, which would save a call: a result
  that failed stays whole in the context of later lessons (entry 33).
- **A larger bound than 64 KiB** now that there are pages: the snapshot of
  «Проверить» and entry 41 rest on it.

**What the tutor writes around a card, accepted on 2026-12-23**, by the agent
and the orchestrator of the work, on the owner's behalf, by the numbers of a
probe on Claude Code 2.1.354 and `claude-opus-5-6`: three fresh courses, on the
Go, the Python and the math kits, and two copies of courses of earlier probes,
whose openings were given by hand the habit of 2026-12-09, the whole turn
written before a call and again after it: no journal with such an opening was
kept. The copies are short, a lesson or two each, so a course long in truth,
whose own opening repeats, is not tried by this probe. 25 calls, 35 texts,
13 cards in 12 calls; beside them the day's earlier probes, on the same
versions, five courses: 27 calls, 38 texts, 12 cards in 11 calls.

| | the probe | the day's earlier ones |
|---|---|---|
| calls with a card, words under it | 12 of 12 | 11 of 11 |
| under it only what to do with the card or next | 6 | 7 |
| under it something new: a question, what to check in the draft, a hint | 5 | 0 |
| the call's only words, all under the card | 1 | 3 |
| a part of the turn told again, shorter | 0 | 1 |
| the whole turn written twice | 0 | 0 |
| texts in another language than the learner's | 0 of 35 | 0 of 38 |
| drafts of a goal that need what the container has not | 0 of 4 | 0 of 4 |

- **The words under a card stay as the model writes them.** They are a line or
  two, five of the twelve in the probe said something new, and none repeated the
  turn. The turn written twice, seen on `claude-opus-5-5` until 2026-12-16, did
  not come back in the four calls with a card of the two courses whose opening
  shows it.
- **The words on a check stand before the finish they propose**: the tutor put
  them into the `summary` of `propose_finish`, so that the card holds them, and
  wrote under it one line, on confirming it. One proposal was seen.
- **The learner's language** was kept in all of the 73 texts, and in the 88 of
  2026-12-22: the English of 2026-12-09 was the earlier model's.
- **A goal names what the container holds.** Asked for pandas and requests, the
  tutor drafted a goal on the standard library and said why; asked for
  `errgroup`, `semaphore` and `goleak`, it offered a kit of the learner's own
  with them, and, when that was declined, a goal of writing the learner's own.
- **Known, and left**: of three questions by `ask_choice`, one asked about code
  the tutor wrote only after the card, and one about code it never showed, which
  it saw itself in its next turn. The prompt says already that a card stands in
  its place among the texts.

Looked at again when the model or Claude Code changes.

Rejected in it:

- **A fact in the results of the cards' tools**, that the learner sees the card
  now: a result that said the turn was over did not stop the line, a wording
  that the card ends the turn made the tutor write its whole turn again, and
  there is no repeat left for it to cure.
- **The card drawn after all the words of its call**, as the verdict is: the
  tutor says where the card is, «на карточке выше», «на карточке ниже», by the
  order it wrote in, which the screen would make untrue; and a card would move
  down under the learner's hand while the words after it come.
- **The words under a card hidden**: some of them are new, and gradus does
  not hide what the model wrote.

## 39. While the tutor works, the screen shows it by motion, not by a line of words — Accepted

Decided by the owner on 2026-12-15, by a remark on the stand: while the
tutor worked the interface wrote a line — «Тьютор проверяет решение…»
under «Проверить» and «Пропустить», «Тьютор готовит урок…», «Тьютор
пишет…». The owner asked for motion in its place, in every place the
learner waits. Three looks were drawn in Claude Artifacts, each in the six
places, in both themes and with less motion: three dots everywhere, a look
of its own for each place, and a shine over the words. The owner chose a
look of its own for each place, and no counter of the time. It amends
entry 32 where it names two of these lines.

**Decision.**

- **The six places**, each with its own look, in the colours of the
  theme (entry 24):
  - **the tutor's answer in the chat**, from a call's start until its first
    words come — three dots in amber, rising one after another, where the
    tutor's words will stand;
  - **a lesson being prepared**, after «Продолжить урок» until the tutor's
    `start_lesson` is shown — the lesson's skeleton: bars of a title, of
    three lines and of a block of code, a shine passing over them;
  - **a check**, from «Проверить» until the call it started ends, in the
    panel of the tasks and in the card of the lesson in the chat — a
    quarter of a ring turning inside «Проверить», as the mark of the
    container starting does (entry 35), and under the actions a thin bar
    with an amber piece running along it;
  - **a picture being drawn**, a block of SVG the tutor is still writing —
    a frame of the picture, a sketch of two boxes and a link drawn in it,
    a shine passing;
  - **a course being deleted**, after the dialog's «Удалить» until gradus
    answers (entry 37) — the quarter of a ring turning in that button, in
    the button's own colour.
- **The words stay for a screen reader**: each place is a `status`, whose
  words are the old line, «Тьютор пишет…», «Тьютор готовит урок…»,
  «Тьютор проверяет решение…», «Схема рисуется…», and are not drawn; a
  status comes empty and takes its words once it is in the page, since a
  screen reader may pass over a live region that comes with them. The
  button of the deletion is named «Удаляется…», and a status of the dialog,
  there from its opening, says it too: the button closed loses the focus.
  The motion is hidden from a screen reader.
- **Less motion**: when the learner's system asks for it
  (`prefers-reduced-motion`), nothing moves — the dots, the bar, the ring
  and the skeleton stand, the sketch is drawn whole —, as the mark of the
  container starting and the halo of the current node stand (entries 32
  and 35).
- **A long wait shows nothing more**: a check that runs tests may take a
  minute, and the motion says the work goes on. No counter of the time, no
  words that change.
- **The cards of the IDE's states** — Docker missing, the image building,
  the container starting — keep their own marks and words (entry 35): they
  are states of the environment, not the tutor working.
- **The mockup**: the board `draft/mockup/Waiting.dc.html` draws the six
  places in their motion, as gradus's screens draw the places around them;
  the comparison of the screens takes each (entry 26).

**Why.**

- The owner's remark: a line of words is read as a message, and says
  nothing a learner does not know after the action they took; motion says
  that the work goes on without being read.
- A look of its own says where the result will come: the tutor's words in
  the chat, a lesson in the lesson's area, a verdict of the check where
  «Проверить» was pressed, a picture in its place.

**Rejected.**

- **The line of words**, as it was: the owner's remark.
- **One look for every place**, three dots: in the lesson's area and in a
  button it says less of what is coming.
- **A shine over the words**, the line kept: the line is what the remark
  was about.
- **A counter of the time after ten seconds**, «0:42» beside the motion: the
  owner's choice; the motion is enough.
- **Words that change on a long wait**, «Тесты идут…»: gradus does not know
  what the tutor runs before it is written, and it is a line again.

## 40. A lesson gives its tasks one at a time and checks each apart — Accepted

Decided by the owner on 2026-12-15, by a remark on the stand: a lesson on
goroutines and `sync.WaitGroup` had three tasks — `ParallelMap`, the bugs of
`SumSquares`, the answers in `answers.md` —, all seen at once, and
«Проверить» checked the three together: the first was solved and the
verdict was «Неверно», since the other two were not touched. Asked «ты
проверяешь сразу 3 задачи а не одну?», the tutor answered «Да, я проверяю
урок целиком». The model had given the three as `steps` (entry 32, "the
steps of a task"), and the verdict judged the lesson whole, its marks
beside: `{"passed":false,"steps":[true,false,false]}`. The owner's words:
the tutor gives one task; once the learner has done it, it gives the next
and checks each apart. The owner chose among the variants of the planning;
it amends entry 32 — the steps of a task, the verdict, «Проверить» and
«Пропустить», what a node knows — and entry 35 — the panel of the tasks.

**Decision.**

- **The tasks are the lesson's `steps`**, given when it is opened, in their
  order; how many and which is the model's (AGENTS.md, "Do not hard-code
  pedagogy"). No tool is added: `start_lesson` keeps its input. A lesson of
  no `steps` is one task, its `task`, and works as before.
- **One task at a time.** The learner sees `task` from the start, and under
  it the tasks done or skipped and the current one — the first neither —;
  the tasks after it are hidden, and the panel says how many, «Ещё 2
  задачи». The count under the actions is «Задача 2 из 3». The card of the
  lesson in the course's chat draws the tasks the same way while the lesson
  is open, and all of them once it is closed.
- **«Проверить» hands in the current task**: `lesson.checked` and the
  request take `step`, its number from 1, which must be the current one —
  a page left open while the lesson moved on is refused, `409`, as one on
  another lesson is. The learner's turn names the task: «Asked to check the
  solution of the task 2 of the lesson t12».
- **The verdict is on the current task.** `give_verdict` takes `passed` and
  `runs` alone: «верно» marks the task done and makes the next one current;
  on the last task left it closes the lesson; «неверно» leaves the task
  current. Its result names the task after the folder of the lesson — «…in
  the folder "01", on its task 2 of 3: the solution is right, executed. The
  task is done; the task 3 is current.» —, which the projection and the
  chat read. The card of the verdict says «Вердикт · задача 1 из 3 ·
  проверено запуском».
- **«Пропустить» skips the current task**: `lesson.skipped` takes `step`
  too; the next task is current, and after the last one the lesson is
  closed. What a skip means for the node is the model's, as before.
- **What the node knows, by all the tasks.** A verdict that a task is wrong
  is the node's last verdict, as one on a whole lesson is. A verdict that a
  task is right leaves the node as it was. A lesson whose every task is
  right gives the node a verdict that it is right — `executed` when the
  verdict on any of its tasks rested on runs, else `judged` —, and is
  «пройден». A lesson with a task skipped is closed «пропущен» on its last
  task, and gives the node nothing.
- **The context of a call**: gradus's line of the open lesson adds its
  current task, how many there are and those skipped; an older lesson in
  short gives each verdict its task.
- **The prompt**, `teacher/route.md`, says it as facts (entry 38): what the
  learner sees, what «Проверить», the verdict and «Пропустить» do, what the
  node takes, and that the files of a task may be written when it opens.
- **The courses begun read as before.** A verdict of an earlier gradus,
  whose schema marked the steps, is read by that schema — kept in
  `internal/lesson` for the journal alone — and on the lesson whole: its
  marks stand, and the lesson goes on from the first task not done, which
  the next verdict, of this gradus, is on. A skip that names no task
  skipped the lesson whole.
- **The mockup**: the boards of the lesson draw the first task done, the
  second current, «Ещё 1 задача» in place of the third and «Задача 2 из
  3»; the first check's verdict is «Верно», «Вердикт · задача 1 из 3 · на
  глаз».

**Why.**

- The owner's remark: a verdict on three tasks says «Неверно» of a task
  that is right, and a learner who sees all three does all three before
  pressing «Проверить».
- The tasks given when the lesson opens: no new tool, no new field of the
  verdict, the same calls of a check — Codex allows 8 (entry 27) — and a
  lesson that ends on a count gradus knows.
- The hidden tasks: the owner's words, one task at a time.
- The node by all the tasks: a code checked by running and answers read by
  eye prove the topic by doing; the last task alone would make the node
  «проверено на глаз» whenever the last task is words.

**Rejected.**

- **A tool for the next task**, `give_task`, the next one given after
  «верно» by what the learner did: a tool and a field of the verdict more
  — which verdict closes the lesson —, and a check, its verdict, the next
  task and its files in one call.
- **One task a lesson**, the next one a lesson of its own: a folder and a
  call of «Продолжить урок» for each task, and the theory again.
- **The tasks all seen, those after the current one muted**: the remark is
  that the learner sees the three.
- **The marks of the steps in the verdict**, `steps` of `give_verdict`: the
  verdict judged the lesson whole — the remark itself.
- **The node by the last task alone**: above, "Why".
- **«Пропустить» skipping the lesson whole**: the owner's choice; the
  learner moves on to the next task, as a verdict «верно» moves them.

**Decided since by the owner, on 2026-12-15, by a remark on the stand: the
description of each task on its step.** In the same lesson, the field
«Задача» over the tasks described the three files from the start —
`parallel.go` with `ParallelMap`, `sumsquares.go` with the bugs of
`SumSquares`, `answers.md` with its questions. The owner's words: «не вижу
смысла зачем в самом начале загружать меня информацией о 3-х файлах.
Выдавай по одному на каждом этапе», and «на каждом этапе только
информация, относящаяся к этому этапу». That lesson was opened before this
entry, when the steps were those of one task, seen at once; a lesson opened
since, on another stand, had `task` in general words and its tasks as
steps, yet its theory held from the start a part only its third task used,
and its second step was a line, the task told whole in the chat after the
verdict. The prompt said only that `task` is seen from the start.

- **What the learner sees when**, said as facts in `teacher/route.md` and
  in the description of `start_lesson` (entry 38): on a lesson of `steps`,
  `task` stands above every task, from the first to the last; the text of
  a step stands before the learner from when its task becomes current, so
  that what the task alone needs — its files, what to do in them, how to
  check it, a part of the theory only it uses — fits in its step; the
  theory is seen whole from the start; a file of the lesson's folder is
  seen in the IDE from when it is written.
- **«Об уроке»**: on a lesson of `steps`, the lesson's panel and the card
  of the lesson in the chat label `task` «Об уроке», «About the lesson»,
  not «Задача», which read as a task of its own; a lesson of no `steps`
  keeps «Задача». The eight boards of the lesson label it so.
- **A step holds up to 8000 characters**, not 2000 (entry 32, "the steps of
  a task"): the description of a task whole, with its command and a part of
  the theory. The schema only widens, so the journals read as before; the
  lessons opened already are not changed.

Rejected: **a theory of each task**, a step an object of its task and its
theory, the area of the theory growing as the tasks open: the schema of
`start_lesson`, its projection and the reading of the journals begun, both
screens and the boards, for what a step can hold in its text; **the label
«Задача» kept**: the remark read it as the description of the tasks;
**`task` optional on a lesson of steps**: a lesson needs a line of what it is
about, and a schema that only widens.

## 41. A kit is a folder `kits/<id>/` with an image wholly its own, and gradus knows only its contract — Accepted

Proposed on 2026-12-16, when the work on more than one kit was planned,
from what the owner decided that day: a kit is added with no change of
gradus's code, which knows no kit by its name, only the contract of a
kit's folder; a course whose goal names no kit is told so; the hosts of a
build are those the kit's file names, its toolchain fresh from its
vendor's site; the loose coupling is proved three ways (below). In the
planning of its task the owner went further: **nothing is required inside
a kit's container** — a kit for bash may hold bash alone, a kit for SQL
PostgreSQL alone —, and **gradus brings nothing into it, not even the
IDE**: what the learner works in is the kit's choice, as the rest of its
image is, and gradus requires nothing of the image; the description of a
kit's build lies in the build, and the kit's page shows it if there is
one. That replaces the image put together from gradus's parts and the
kit's steps, which the owner had chosen first the same day. The owner
also chose: the board of «Наборы» drawn from the kits' files, the check
that the image's Go is the dev container's dropped, `teacher/route.md`
common to every kit, a volume of the cache for each kit, the command of a
kit's example in its `teacher.yaml`, a kit that may have no command, one
entry; a description of a kit's environment in Markdown or in HTML, so
that today's diagram keeps its look; and kits written by the learner, or by
the model at the learner's request, later. The rest is the agent's. The
owner read it and accepted it the same day. It amends entries 9, 14, 23,
24, 27, 29, 32, 35 and 36, and decides "What is
open", 8, of [draft/mockup/README.md](../draft/mockup/README.md): the
registry of kits and how the model chooses one. Built in part, on
2026-12-16: the registry, package `kits`, and the Go kit's folder
`kits/go/` but for its image and its example, with a kit of the tests'
own; and the same day the course's kit — `tutor` of `kit.yaml`, the list
of the kits in the prompt before the goal, `kit` of `draft_goal`, the line
«Набор» of the card, the course's kit's part of the prompt and its
commands, and a course whose goal names no kit told so —; and the same day
«Наборы» for any number of kits — the board's tiles from `kits/`, by the
mockup's runtime, and the kit's own description of its environment on its
page in place of the diagram, the Go kit's in HTML (below, "Decided in the
task of «Наборы»") —; and the same day the kit's image — the Go kit's
`Dockerfile`, its settings of code-server and its start script in its
`image/`, without the marks `# layer:`, an image for each kit, built from
its `image/` but the description, under a tag and a label of the kit,
with a volume of the cache of the uid and the kit, `hosts` and `steps` of
`kit.yaml`, the card of a build with the kit's hosts from the server, a
step with no mark by BuildKit's line, the state and the build of
`/api/environment/{kit}`, a course's container from the image of its
kit, a course of no kit with no container and no IDE, and the pins of each
kit checked by `ci-lint` —; and the same day the kit's container —
`container` and `build` of `kit.yaml`, the relay, the tmpfs and the cache
the kit names, the start with `--interactive`, the limit held as the image
allows, another kit stopping the container, a build waking its kit's
courses alone, and a kit with no web interface with the IDE's area only
while the learner acts (below, "Decided in the task of the kit's
container") —; and the same day the kit's example — `example` of
`teacher.yaml`, the Go kit's `example/`, not embedded into the binary, a
kit of no command read, the kit of the tests with a program of its own,
and the test with Docker of every kit (below, "Decided in the task of the
kit's example") —; and the same day the removal of old images — after a
build that ended well, the kit's images of earlier versions for the uid,
those of no kit and the volume of one uid, by their tags, an image a
container was made of kept, in gradus's log (below, "Decided in the task
of the old images"). Amended on 2026-12-17, by the owner, in the task of
the TypeScript kit: the tile of «Наборы» shows no name (below, "Decided in
the task of the TypeScript kit"); and in the task of the kits' categories:
`categories` of `kit.yaml` and the filter of «Наборы» by them (below,
"Decided in the task of the kits' categories"). Built on 2026-12-17: the System Design
kit, the first with no toolchain, whose one command only reads (below,
"Decided in the task of the System Design kit"); and the SQL kit, the
first with a service of its own, a server of PostgreSQL (below, "Decided
in the task of the SQL kit"); and the Lean kit, the first with a library
built beforehand, Mathlib, pinned by its commit and its cache by one
sha256 (below, "Decided in the task of the Lean kit"). Built on
2026-12-20: the mathematics kit, the first whose learner writes
mathematics, a solution in Markdown with formulas, and whose tutor checks
a computation by SymPy (below, "Decided in the task of the mathematics
kit"); and the LLM kit, the first with models in its image, served
from the container's start (below, "Decided in the task of the LLM kit");
and the Rattle kit, the first whose toolchain is built from its sources
on the learner's machine, for hours, and runs on x86-64 alone, with
its library proved in the image (below, "Decided in the task of the
Rattle kit").
Amended on 2026-12-20, by the owner, in the task of the examples of
courses: `examples` of `kit.yaml` and the section of a kit's page that
shows them, each opening the start screen with its request in the field
(below, "Decided in the task of the examples of courses").
Amended on 2026-12-21, by the owner, in the task of the kits in CI: CI
checks gradus's code on the kit of the tests and the kit its tests run
in, and each other kit only when its folder changes, on a runner of its
own; `ci` of `kit.yaml` marks a kit no stock runner builds (below,
"Decided in the task of the kits in CI"). Built on 2026-12-21: the Linux
kit, the first whose subject is the system of its own container, which
the boundary cuts, and says so (below, "Decided in the task of the Linux
kit"). Amended on 2026-12-21 by entry 44: `widen` of `container`, the
names of gradus's short list by which a kit widens its boundary, and the
limits of processes and memory of every course's container. Built on
2026-12-21: the C kit, the first with two compilers, one of them built
from its sources in the image, and the first whose tool the boundary
stops, ThreadSanitizer (below, "Decided in the task of the C kit").
Amended on 2026-12-21 by entry 44, "Decided in the task of
ThreadSanitizer": the C kit widens its boundary by `aslr`, and its
ThreadSanitizer, MemorySanitizer and debuggers work. Built on
2026-12-21: the C++ kit, on the C kit's compilers and its steps word
for word, a lesson built by CMake through presets of the kit's image
(below, "Decided in the task of the C++ kit").
Built on 2026-12-21: the kit of the hardware's concurrency, `cpu`, the
first whose lessons measure, on the C++ kit's steps word for word, with
perf, hwloc and Google Benchmark, widened by `aslr` and `perf` (below,
"Decided in the task of the kit of the hardware's concurrency").
Built on 2026-12-22: the networks kit, `networks`, the first that widens
its boundary by `namespaces` and `tun`, on the Python kit's steps word for
word, whose lessons make networks of their own in the container by a
library of the kit (below, "Decided in the task of the networks kit").
Built on 2026-12-22: the compilers kit, `compilers`, on the C kit's steps
up to GCC word for word and a step of Clang and LLVM of its own, whose
lessons write a compiler by hand or on LLVM and QBE and test it by programs
the compiler compiles (below, "Decided in the task of the compilers kit").

**Decision.**

- **A kit is a folder `kits/<id>/` of the repository**, embedded into the
  binary but its example (below, "Decided in the task of the kit's
  example"), the folder's name its `id`. It holds these, and a file at its top
  the list does not name is a fault:
  - `kit.yaml` — its description, below;
  - `kit.svg` — the picture of its tile, read as entry 36 reads it;
  - `prompt.md` — the subject's part of the teacher's prompt, added after
    `teacher/route.md` once the goal is confirmed, as `teacher/go.md` was
    until 2026-12-16 (entry 9);
  - `teacher.yaml` — what the model may run, below;
  - `image/` — the image of the kit's container: its `Dockerfile` and the
    files it copies, the context of its build, and, if the kit has one, the
    description of its environment, in Markdown or in HTML, in English
    and in Russian (below);
  - `example/` — the folder of a lesson, with what a task of the kit looks
    like, which its command passes (below, `teacher.yaml`).

  Every file is read strictly when gradus reads its kits: a kit that fails
  is a fault of gradus, found by its first test, as a `kit.yaml` that fails
  is today. Nothing of gradus names a kit: not its Go, not the interface,
  not the `justfile`, not CI, not the mockup's runtime. Each takes the
  kits from `kits/*/`, in the order of their ids. One exception: the
  comparison of the screens names the kit whose page the board `Kit.dc.html`
  draws, the one place a drawing of the mockup meets a kit (entry 26), and
  names no other.
  `teacher/` keeps what is the same for every kit: `prompt.md` and
  `route.md`.
- **The image is the kit's, whole.** Its `Dockerfile` chooses its base and
  everything in it: a toolchain, a server such as PostgreSQL, an IDE —
  code-server or another web interface —, or nothing but a shell. gradus
  adds no layer, no file and no program to it, and **requires nothing of
  it**: no base, no program, no mark, no form of its `Dockerfile`. What
  today's image does for the Go kit — code-server, Copilot, `sudo` and
  `fixuid` taken out, the learner's user, no set-uid bit, telemetry and
  updates off in the IDE's settings, the marks `# step:` and `# layer:` —
  goes into the Go kit's own `Dockerfile`, as it stands. gradus builds the
  image on the learner's action, from the lesson's page alone (entries 35
  and 36), and passes every build the arguments `LEARNER_UID` and
  `LEARNER_GID`, which a kit uses if its image gives the learner's uid a
  name, as Go's does, and ignores if not.
- **The kits of this repository keep its rules**, which are the
  repository's, not gradus's contract: exact versions — each `FROM` by tag
  and digest, each download by its version and a sha256 checked, or by an
  exact version from a registry whose own hash vouches for it, no
  `# syntax=` line (AGENTS.md, "Exact versions only") —, checked by
  `ci-lint` for each kit; the toolchain fresh from its vendor's site, not
  from Debian's archive, and a package of the system, as `gcc` for `go test
  -race`, from the snapshot of Debian's archive by its exact version (entry
  35); the hosts of its build, those its `kit.yaml` names (below). A kit
  the learner writes, later, is not held to them.
- **The description of a kit's environment is the kit's own**, in its
  `image/`, in Markdown or in HTML, in each language of the interface, and
  the page of the kit shows it, if there is one, in place of the diagram
  «Среда» that gradus draws today from the marks of the `Dockerfile` (entry
  36). A kit with none has no such part on its page.
  - **Markdown**, `README.md` and `README.ru.md`, is drawn as the chat
    draws the tutor's words: in the theme of the interface, its blocks of
    SVG as pictures (entry 24). It fits a description of words and a
    picture.
  - **HTML**, `README.html` and `README.ru.html`, is one whole document,
    its style, pictures and icons inline, shown in a frame of its own in a
    sandbox (entry 24, "the page of a lesson"), by a policy of its own:
    nothing outside it loads and no script runs, unlike a lesson's page,
    which runs its own; with no script, the frame may be of the
    interface's origin, so that the page measures the document and gives
    the frame its height. How, exactly, is for the task of «Наборы» (decided below, 2026-12-16). gradus
    gives it the theme of the interface — dark or light —
    and the interface's colours as CSS variables, so that the description
    draws in both themes and narrows with the window, as the diagram does
    today. It fits a diagram.
  - A kit has one of the two, Markdown or HTML, not both; the Russian file
    and the English one are of the same form.
  - The description lies in `image/` but is no part of the image: gradus
    leaves its files out of the context of the build and out of the hash
    of the tag, so that a word changed in it builds no image again.
  - The Go kit's description is HTML: today's diagram, drawn as it is — the
    browser over the frames of the machine, Docker and the course's
    container, its marks of the boundary, its layers with their icons,
    colours, steps and versions, what is mounted —, its words and versions
    the kit's own now. The state of the image, which the diagram holds in
    Docker's frame today, is gradus's and stays on the page by the
    description, read from `/api/environment` as entry 36 has it.
- **The card of a build** (entry 35) shows the build's progress as
  BuildKit counts its steps, a step by its `# step:` where the kit's
  `Dockerfile` gives one, else by BuildKit's own line.
- **The boundary is gradus's, and none of it is inside the image**: gradus
  starts the container of a course with no network, no capability,
  `no-new-privileges`, a read-only root, as the learner's uid, with
  nothing of the learner's home or environment, and the course's
  `workspace/` mounted (entry 35). The container runs the image's own
  start: a kit of PostgreSQL starts its server, a kit of code-server its
  IDE. The model's commands run in it by `docker exec`, from the kit's list
  alone, with their limit of time. How a container lives whose image starts
  nothing that lasts — a shell alone exits at once —, and how the limit is
  held where the image has no `timeout`: decided in the planning of the
  task of the kit's image, below.
  A kit may widen this boundary by a name of gradus's list, and every
  container has a limit of processes and memory: entry 44.
- **`kit.yaml`** keeps the four fields of entry 36 — `id`, `name`,
  `purpose` and `description`, in both languages of the interface — and
  gains these, so that the rule "four fields and no other" becomes "these
  and no other":
  - `categories` — required, one or more: the kit's categories, each its
    key and its name in both languages, by which «Наборы» filters its
    tiles (below, "Decided in the task of the kits' categories");
  - `tutor` — what the tutor is told of the kit before the goal, so that
    it can choose it: what courses it serves, and the facts a goal rests
    on, such as that a task uses the standard library alone, since the
    container has no network, which a draft of the goal named before it
    was told. A few sentences, in English, as the teacher's prompts are;
  - `hosts` — the hosts the build of its image reaches, its base's
    registry among them, as a list of what is fetched, in both languages,
    and its hosts, for the card of a build (entry 35). Optional to gradus;
    a kit of this repository has it, which `ci-lint` checks;
  - `steps` — optional: the names in English of the steps whose
    `# step:` in its `Dockerfile` is in Russian, by those names, as
    `englishSteps` of `internal/image` holds them today: beside the image,
    so that the words of the interface do not change its files, its hash
    and its tag;
  - `container` — what gradus needs to run the image, each part optional:
    the web interface the learner works in, which the lesson frames under
    `/ide/` — of gradus's origin at first, of one of the course's own
    since entry 45 —, as it frames code-server today, by the
    kit's relay to it (below); the paths the container writes besides
    `/workspace` and `/tmp`, each a tmpfs of the learner's uid; the path of
    the volume of the cache; and whether the interface is code-server,
    which lets gradus show a lesson's file in it and give it the theme of
    the interface (entry 35), which a kit of another interface goes
    without. A kit with no web interface has no IDE area in its lessons.
    The exact shape is the task's that runs the kit's container (below,
    "Decided in the task of the kit's container").
  - `examples` — required, one to three: examples of courses on the kit,
    each a request a course may start from, for the kit's page (below,
    "Decided in the task of the examples of courses").
  - `ci` — optional, `false` alone meaningful: a kit whose image a stock
    runner of CI does not build in its time and memory, which CI skips and
    its author checks by `just check`. gradus does nothing with it (below,
    "Decided in the task of the kits in CI").

  Decided by the owner in the planning of the task of the kit's image, on
  2026-12-16:
  - **The task is four**, each of one review: the kit's image — its build,
    its tag, its state —; the kit's container — `container` and what
    follows below —; the kit's example and the test with Docker of every
    kit; the old images and volume, after the tag of each has changed (the
    row of the debt on old images, closed since).
  - **The kit names its relay.** With no network, no port of the
    container is reached from the machine, so a program inside joins
    gradus to the web interface, as the Node of code-server's image does
    today for its socket (entry 35, "the bridge"). That program is the
    kit's: `container` names a command of its image whose standard input
    and output it joins to its web interface, and gradus runs it by
    `docker exec` for each connection. gradus needs no port; only a kit
    with a web interface has a relay. Rejected: **a helper of gradus's
    mounted into the container**, as Docker mounts its init — gradus
    brings nothing into it, and the helper would be built for Linux of
    each architecture beside gradus; **a socket in a folder of the
    machine** mounted into the container — Docker Desktop on macOS passes
    no socket through a mount.
  - **The limit of time and the mode of files are held as the image
    allows.** gradus asks the container for `timeout` and `sh`: with both,
    a command runs as it does today, `timeout -s KILL` and `umask 022`.
    Without them, the command runs as it is, and gradus holds its limit
    from outside: once the limit has passed, it stops the course's
    container, the command with it, and the next start starts it anew.
    Its files are then written with Docker's umask, 0000, in a course's
    folder of mode 0700, which no other user reaches. Nothing is required
    of the image. Rejected: **`sh` and `timeout` required of a kit with
    commands** — a kit of bash alone would have to bring coreutils;
    **the limit always from outside** — a test caught in a deadlock would
    restart the learner's IDE in every kit.
  - **The start is the image's**, and no field: a container whose start
    has ended has crashed, as today. gradus starts it with `--interactive`,
    its standard input open, so that a shell as its start waits for input
    and lasts. Rejected: **a field of the command** in `container` — it
    says what the `CMD` of the kit's `Dockerfile` says already; **a command
    of gradus's own** — it would need a program of gradus's inside.
  - **Another kit stops the container**: a goal confirmed with a kit other
    than the course's stops the course's container at once, and the next
    start, by the lesson's page or a command, is from the new kit's image.
    Rejected: the old container left until its grace ends — the new kit's
    commands would run in the old kit's image.
  - **A course with no kit has no container**, and its lessons no IDE
    area, as a kit with no web interface.
- **`teacher.yaml`** keeps `limit` and `commands` (entry 14), and gains
  `example`: a command, a list of arguments, which the kit's own list
  allows, and which passes, exiting 0, when it runs in the folder of
  `example/` in a container of the kit. **A kit may have no command**: an
  empty list, and then no `example`. Since 2026-12-23 a command may say
  `reads: true`: it only reads and checks nothing (entry 32, "a command that
  only reads"). A course of such a kit, of no command, is given no
  `run`: the model reads the learner's files with `read_file`, and its
  verdicts are judged, never executed (entry 32). Its example is checked by
  the image built and the container started.
- **An image for each kit.** The tag is the learner's uid and gid, the
  kit's id and the hash of its `image/`, under gradus's label of the image
  and a label of the kit. The volume of the cache, where the kit names a
  path for it, is the learner's uid's and the kit's,
  `gradus-cache-<uid>-<kit>`: the caches of two kits do not meet, and a
  kit's can leave with its images. The state of the image,
  `/api/environment`, and its build name the kit: the lesson's page asks
  for the kit of its course, the page of a kit for its own. A course's
  container starts from the image of its kit.
- **A kit's versions are its own**, where its `Dockerfile` and its
  description say them: the image's Go is no longer held to the dev
  container's, whose Go builds gradus, and `ci-lint` drops that check
  ([QUALITY.md](QUALITY.md), "Versions"); the tests of `internal/image`
  no longer read the versions in the names of the steps, which are the
  kit's.
- **The model chooses the kit in the draft of the goal**, and the learner
  confirms it with the goal (entries 9 and 29):
  - until the goal is confirmed, gradus adds to `teacher/prompt.md` the
    list of the kits, each by its `id`, `name` and `tutor`;
  - `draft_goal` gains `kit`, required, one of the ids of the kits of the
    binary, its schema's `enum` built from them. The card of the goal shows
    it as «Набор», by the kit's name, as `Main.dc.html` draws it. A draft
    of a journal written before, with no `kit`, is read as it is;
  - the course's kit is that of the goal confirmed last. Its `prompt.md`
    joins the system prompt, its `teacher.yaml` bounds `run`, its image
    is the course's container's;
  - **a course whose goal names no kit** — confirmed before this entry was
    built — is said so to the tutor, as a fact, in the context of its next
    call; the tutor drafts the goal again with a kit, the learner confirms
    it, and the route goes on as a new goal confirmed leaves it (entry 34).
    No kit is named in code for it.

  Decided by the owner in the planning of the task of the course's kit,
  on 2026-12-16:
  - **The kit is a field of the draft**, `kit` of the input of
    `draft_goal`; the entry of the goal confirmed is as it was, the number
    of the draft's call, and the course's kit is the `kit` of the draft
    confirmed last. No entry of the journal is added. A draft that names a
    kit the binary does not have is read as it is, and its course is as one
    with no kit, told that the binary does not have it.
  - **A course with no kit has no `run`**, as a kit with no command: its
    tools have none, and gradus's own `/api/courses/{id}/run` refuses with
    409. «Проверить» is as it was: the tutor is called, told that the
    goal names no kit, and judges by reading or drafts the goal again. Its
    system prompt holds the list of the kits beside the part of the route,
    and no subject's part.
  - **The card names the kit by its name** alone, as this entry has it:
    the board `Main.dc.html`, which said «Go: инструменты языка и IDE в
    браузере», a line no file of the kit holds, says «Go». The line makes
    the conversation of the board taller than its window: its `$preview`
    grows by the line, from 1440 × 1340 to 1440 × 1382, and the window of
    the comparison with it (entry 26).
  - **A later goal that names another kit** changes nothing of the
    lessons: the journal and `workspace/` stay, the open lesson stays open,
    and closing it or not is the tutor's; the next call has the new kit's
    part and commands. gradus's turn after the goal names the course's
    kit, so that a later draft keeps it, or changes it, knowing which it
    is. The container of the course and its image are the task's that
    builds the image of a kit.
  - **The comparison of the screens names the one kit** of `Kit.dc.html`
    in the draft of the goal of its tutor too, since `Main.dc.html` draws
    that kit's name on the card: still one kit, named in one place.
- **`teacher/route.md` names no kit**: its example of a page of a lesson
  (entry 24, "the page of a lesson") is of a mechanism of any subject, and
  the goroutines go to the Go kit's `prompt.md`, as what is Go's alone
  (entry 9).
- **The hosts of a build** (entry 27; entry 35, "What leaves the machine")
  are the kit's: gradus has none of its own, since the base is the kit's
  too. A kit of this repository reaches those its `hosts` names, and no
  other, which `just proxy` (entry 27) checks by hand. While a course works
  its container has no network, whatever the kit put in it.
- **The interface holds no list of kits**: the card of a build takes the
  hosts from the server; the chat highlights a block of code by the
  language the block names, of any language TanStack Highlight has, loaded
  when a block asks for it (entry 24); the screens take the kits from the
  API.
- **The board of «Наборы» draws the kits of `kits/`**: the mockup's
  runtime (entry 23) gives the board the tiles from each `kit.yaml` and
  `kit.svg`, and the board holds the markup of one tile, which the runtime
  repeats for each kit. The board stops being a drawing alone. The page of
  a kit, `Kit.dc.html`, stays drawn by hand, and the comparison of the
  screens compares it with the page of the kit it draws (above, the one
  exception).

  Decided in the task of «Наборы», on 2026-12-16 — by the owner, where the
  state of the image goes and how the runtime reads the kits; the rest by
  the agent:
  - **The state of the image goes to the right of the heading «Среда»**,
    in the card's head, as a chip by a frame's name was drawn; under the
    heading, gradus's sentence on where the image is built; under it, the
    kit's description, wholly the kit's. A kit with none has the heading,
    the chip and the sentence alone.
  - **The mockup's runtime reads the kits by Go**: a program of its own,
    `tools/mockup/kits`, prints the kits built into gradus — package
    `kits`, its strict reading, the order of the ids — as JSON, and the
    server of the mockup runs it for each request of `/kits.js`, which
    gives the board `DC_KITS`: each kit's id, name, what it is for in both
    languages, and its picture as an address of `data:`. One reader of
    `kit.yaml`, not a second in JavaScript, which could part from gradus's.
    The runtime draws a list by one tag more, `<sc-for each="{{ path }}"
    as="name">`, its content once for each item; every tile of the board
    leads to `Kit.dc.html`, the one page of a kit drawn.
  - **The description in HTML** is served at `/kits/{id}/environment`, in
    the language of the interface, under a policy of its own — `sandbox
    allow-same-origin`, `default-src 'none'`, its style inline, pictures
    and fonts of `data:` alone, no base, no form, framed by gradus's pages
    alone —, and framed by the kit's page with the same sandbox. No script
    runs in it; the page, of the same origin, dresses it once it is loaded:
    the theme as `data-theme` on its root, and every custom property of
    the interface's root with its colour scheme, so that the frame stays as
    clear as the card; again whenever the theme changes. The page gives the
    frame the height of the document, whenever that changes, and the
    document does not scroll. `/api/kits/{id}` names the form, and gives
    the text of a description in Markdown, which the page draws as the chat
    draws the tutor's words; the steps of the image leave it.
  - **The colours of the Go kit's layers are its description's**, in both
    themes, by `data-theme`: they leave the interface's `theme.css`, as a
    layer is the kit's word now.
  - **The comparison frames the board's diagram**: a browser draws a
    frame's document on a layer of its own, put at a whole pixel, and the
    edge of a shape drawn there differs by a shade from one drawn on the
    page, so that no page drawn in place equals a frame to the pixel. A
    step of the comparison puts the board's diagram, as the board draws it,
    into a frame of its own before the snapshot: the kit's document and the
    board's drawing are then compared to the pixel, as the rest of the
    page.

  Decided in the task of the kit's container, on 2026-12-16 — by the
  owner, the words of the card of a build, of a start and of a fall, and
  where a kit with no web interface builds its image; the rest by the
  agent:
  - **The shape of `container`**: `relay`, a list of arguments, the
    command of the image, its program first; `codeServer`, with
    `settings`, the path of code-server's `settings.json` in the
    container, which gradus writes in the theme of the interface from the
    image's own `settings.json` — a kit names it only with a relay, only
    under one of its tmpfs, the root being read-only, and only if its
    `image/` holds that file —; `tmpfs`, a list of paths; and
    `cache`, a path. A path is absolute and clean, not the root, not
    `/workspace` or `/tmp` or under them, not another path of the kit or
    under it, with no comma, colon or control character, which Docker's
    flags of a mount read as their own; each tmpfs is of 256 MB at most.
    The Go kit's relay is the Node of code-server's image with a script of
    a few lines to code-server's socket, as entry 35 has it, now in its
    `kit.yaml`: its image does not change.
  - **The start**: `docker run --interactive` beside the boundary; a kit's
    container runs once its web interface answers through the bridge —
    code-server its `/healthz` with 200, another its root with any answer
    but an error of the server's —, and a kit with none once it has
    started; one whose start ends has crashed, as today.
  - **The limit**: gradus asks a container for `timeout` and `sh` at its
    first command, by `sh -c 'command -v timeout'` in `/workspace`, and
    keeps the answer for the container's life — the answer alone: sh not
    found, or timeout not found; a failure of Docker is asked again by the
    next command —; a container that has not both runs the command as it
    is, and is stopped once the limit has passed, or once the command is
    given up before its end, since nothing inside would end it.
  - **Another kit**: the goal confirmed tells the course's containers its
    kit, which stops a container of another kit's image and wakes the
    course's stream at once; a start or a command with another kit than
    the container's stops it too, so that no command of the new kit runs
    in the old kit's image.
  - **A build wakes its kit's courses alone**: the stream of a course
    watches the build of its own kit's image, and watches anew when the
    kit changes.
  - **The words of the card of a build** (the owner's): what is the
    kit's comes from `build` of `kit.yaml`, optional, each part in both
    languages — `contents`, a few sentences on what the environment holds,
    and `time`, `download` and `disk`, one line each —, and a kit that
    gives none has the card's general words alone; gradus keeps its own —
    the boundary, that the container has no network and sees only the
    course's code, and that the build runs once for all the courses of the
    kit, again when the kit changes. Rejected: **the general words alone**
    — the learner would not know what a build costs; **the kit's
    `description`** as what the environment holds — it is the words of its
    tile, not of its build.
  - **The words of a start and of a fall** (the owner's): code-server's
    where the kit's interface is it, as today; general ones for another
    interface and for none.
  - **A kit with no web interface** (the owner's): the lesson has the IDE's
    area while the learner has something to do there — Docker to install
    or reach, the image to build, its build to follow or failed, a fallen
    container to start again —, and none once the image is built and the
    container starts or runs, which the tutor's commands start. Rejected:
    **the card above the lesson's theory**, an area of its own for the same
    cards; **the build on the kit's page** — «Наборы» launches nothing
    (entry 36).
  - **The show of a file and the theme** are code-server's: a kit of
    another interface shows no path of the lesson, and the paths of a
    course of it are none.

  Decided in the task of the kit's example, on 2026-12-16 — by the owner,
  where the example lies and what the kit of the tests runs; the rest by
  the agent:
  - **The binary embeds no example** (the owner's): `example/` is a part of
    a kit's folder in the repository, read strictly there, and gradus,
    which never reads it while it runs, embeds every other part. Go
    refuses to embed a folder that holds a `go.mod`, a module of its own,
    and the Go kit's example is one, as a task of Go is in its prompt. The
    package `kits` reads the folder of the repository by
    `ReadRepository`, the examples with it, and a test holds it to the
    binary's kits, so that a file of a kit's folder the contract does not
    name, which the binary no longer embeds, still fails. Rejected: **the
    Go kit's example with no `go.mod`**, its command `go test` of files —
    it would not look like the tasks the tutor writes; **the whole folder
    embedded** — Go does not embed another module.
  - **The kit of the tests has a program of its own** (the owner's):
    Docker starts no container of an image with no command, so the image
    of a file on scratch could never start. Its image is now `abacus`, a
    program of a few lines built from its source in a stage of its own on
    Go's image, by tag and digest, on scratch with its beads: no shell, no
    `timeout`, no web interface. Alone it is the image's start, which
    reads its standard input and so lasts; `abacus count` and `abacus
    check -strict` are its kit's commands, which really run, its limit
    held from outside, as an image with no `timeout` has it. Its build
    reaches Docker Hub, which its `hosts` names. Rejected: **the kit of
    the tests built alone, never started** — the test of every kit would
    leave out the kit that proves gradus requires nothing.
  - **`teacher.yaml`**: a list of commands has its limit and its
    `example`, required, which its list allows; a list of none, `commands`
    empty or absent, has neither. The page of a kit of no command has no
    card of what the tutor runs.
  - **The test with Docker of every kit** is one test of
    `internal/container`, run by `just ci-image` and the job of CI with
    the rest of the tests of the build tag: for each kit of `kits/` and
    the kit of the tests, its image built by gradus's Builder, a course's
    container of it started by gradus's Manager as a course's is, and the
    example copied as a lesson's folder of the workspace, its command
    checked as gradus checks a command of the model and run in the
    container. A kit of no command is checked by its image built and its
    container started. Neither the recipe nor CI names a kit.

  Decided in the task of the old images, on 2026-12-16 — by the agent,
  within what the planning of the task of the kit's image gave it:
  - **When.** Once a build of a kit's image ends with the image in
    Docker, and only then: a build that failed, or left Docker no image,
    removes nothing, since the earlier image may be the only one the
    learner has. A course's container is started from the image of its
    kit's current tag alone, so an earlier one is of no use to this
    gradus. The build is done, for gradus's stop, once the removal is.
    A gradus of another version that runs beside this one — a second
    binary, a stand — loses its image unless a container of it is there,
    and builds it again on the learner's action: accepted, since the
    learner runs one gradus (entry 8).
  - **What.** The images of gradus's name, `gradus-course`, and label,
    `io.gradus.image=course`, whose tag is `<uid>-<gid>-<kit>-<hash>` of
    the learner's uid, any gid, the kit built and another hash — the
    image of the same files for another gid of the uid is of this version,
    and stays —; those of
    the uid whose tag names no kit, `<uid>-<gid>-<hash>`, which gradus
    built before this entry, of no kit's label; and the volume of the
    cache of one uid, `gradus-cache-<uid>`, which preceded a volume for
    each kit. A kit's id begins with a letter and the hash is last, so
    the tags of no kit and of another kit never pass for the kit's. The
    kit's own volume, `gradus-cache-<uid>-<kit>`, stays: it is of no
    version, and its cache serves the next.
  - **How.** An image is removed by its tag, `docker image rm <tag>`,
    never by its id and never forced: a tag of another name on the same
    image — one the learner gave it — keeps the image, and a tag of
    another repository is never looked at, though its image carries
    gradus's label. An image any container was made of, running or
    stopped (`docker container ls --all --filter ancestor=`), is kept
    whole, with its tags; whether one is, if Docker does not say, keeps
    it too; and Docker itself refuses to remove the last tag of an image
    a container uses. A volume a container uses Docker refuses to remove.
    What is gone already is no news: two kits' builders may both reach
    the images of no kit.
  - **Said in gradus's log**, a line for each image and for the volume
    removed or kept, with why it was kept: no screen draws it, and the
    mockup has no place for it. A removal gradus's stop cuts short says
    nothing, and nothing is removed after it.
  - Rejected: **`docker builder prune`** for BuildKit's cache of the
    earlier builds — the cache is the daemon's, shared with the learner's
    own builds, which it would remove as well, and BuildKit collects its
    own garbage; **a removal at gradus's start** — every start of a
    version that builds nothing, its images there, would remove another
    version's, and a build is the moment a version is known to have its
    own image; **`docker image prune --all --filter label=…`** — it removes
    every image of the label no container uses, of every uid and every
    kit, the image of each kit's current tag among them.

  Decided in the task of the kits that are no more, on 2026-12-23 — by the
  agent and the orchestrator of the work, whom the owner gave the open
  choices:
  - **The binary holds the ids of the kits it once had**, `Retired` of
    `kits/retired.go`: a kit taken out of `kits/`, or the old id of one
    renamed. None has left yet, and the list is empty. After a build of any
    kit that ends well — not at gradus's start, as above —, the images of
    those ids for the uid, of any gid, and the volume of the cache of each,
    `gradus-cache-<uid>-<id>`, leave Docker in the way decided above: by
    their names, never forced, one a container uses kept, a line of the log
    for each. They do not wait for the kit built to let its own earlier
    versions go. A gradus older than the kit's leaving, run beside this one,
    loses the image, as it does that of another version.
  - **Why a list.** Docker does not say whether a kit gradus does not know
    is gone or is newer than this gradus: the image has the labels of its
    name and its kit, the volume has none, and an image of a branch may be
    older than the binary beside it. One forgotten in the list stays on the
    disk, which costs room; one removed by mistake costs its build.
  - **The list is kept by `just ci-image`**, which compares the kits with
    those of `main` anyway: a kit `main` has and the branch has not fails
    it until its id is in the list. A test holds that no kit there is, of
    the binary, of the tests or of the learner's own, is in the list.
  - **A kit of the learner's own whose folder is gone** by another way than
    its deletion is only told of in gradus's log, after such a build and
    once while gradus runs: what Docker holds of it, why gradus takes it for
    lost, and the commands that remove it. A home that is not this folder's
    (entry 45) is of another folder of courses or of this one before it was
    moved, and the line says that gradus does not know which. Nothing is
    said of a kit whose folder is there, whatever its state, of a folder of
    kits that cannot be read, or of a kit being deleted.
  - Rejected: **the images of every kit the binary does not have, removed
    after a build**, which the plan had recommended. On the machine of the
    work, on 2026-12-23, gradus of that day would have removed by it nothing
    but the images of two kits of the tests, 4 MB and 131 MB, one of which
    `just ci-image` may be running at that moment; a gradus from before the
    Rattle kit, by the same rule, nine images, Rattle's of 14.5 GB and
    2 h 17 min of build among them; one from before the Lean kit, twelve,
    Lean's of 16.3 GB too. **The images of the learner's own lost kits
    removed**: another folder of courses may use them. **The path of the
    folder in a label**, to tell a folder moved from another one: a volume
    created by its name takes none, and the images there have none.

  Decided in the task of the TypeScript kit, on 2026-12-17 — by the owner:
  - **A tile of «Наборы» shows no name**: its picture writes the kit's
    name already, and the name under it said it twice. The tile is the
    picture and, under it, `purpose`; the picture's text is the kit's
    `name`, so that the link of the tile is named by the kit and what it is
    for. `name` stays a field of `kit.yaml`: the heading of the kit's page,
    the picture's text and the list of the kits the tutor is told. The
    picture of a kit of this repository writes `name` in a `<text>` of its
    own, which a test of `kits` holds: a rule of the repository, not of the
    contract, which reads a picture of any drawing.
  - **`purpose` says what the kit is for**, a line of each kit's own — what
    a learner takes it to learn and with what —, not one line every kit
    repeats with its name changed, as «Курсы по Go: решения тьютор
    проверяет запуском, а не на глаз.» was. Entry 36's «what it is for, on
    its tile and under its name» becomes «on its tile, under its picture».
  - Rejected: **the name kept and the picture made smaller** — the word
    would still stand twice on a tile; **the name in place of the
    picture** — the pictures were chosen by the owner (entry 36).

  Decided in the task of the System Design kit, on 2026-12-17 — by the
  owner, where the learner draws, the command, the name and the picture;
  the rest by the agent:
  - **A kit with no toolchain is code-server and an extension**: the
    learner draws in Excalidraw's own extension for VS Code, from Open
    VSX, which opens a file `*.excalidraw` of the lesson in the IDE, so
    that a drawing is a file of `workspace/`, which the show of a file
    and the theme of the interface reach as in any kit of code-server.
    The extension runs in the learner's browser, its editor and fonts
    served from the extension's folder through code-server: a lesson
    reaches no host. Rejected: **Excalidraw's own web application as the
    kit's interface** — it keeps a drawing in the browser, and a file of
    `workspace/` would need a server of the kit's own to save it.
  - **A command that reads**: `excalidraw-outline`, a script of the kit on
    code-server's Node, prints a drawing as text — its shapes with their
    labels, the arrows between them, its frames —, since a drawing of a
    few dozen shapes is past the 64 KB `read_file` reads, and its JSON
    some twenty times longer than the text. Its run checks nothing, which
    the kit's prompt says, with the mark gradus gives a verdict that names
    the run. Rejected: **no command**, the tutor reading the JSON alone —
    the design of an interview would not fit `read_file`; **the bound of
    `read_file` raised** — a change of code for one kit, and the JSON as
    long. Since 2026-12-23 the list says of the command that it only reads,
    and a verdict that names its runs alone is `judged` (entry 32, "a
    command that only reads").
  - **The name is the subject's**, «System Design», not the tool's, and
    the picture a sketch of blocks and an arrow over the name.

  Decided in the task of the SQL kit, on 2026-12-17 — by the owner, the
  learner's interface, where the data lives, the name, the version, the
  base of the image and the picture; the rest by the agent:
  - **The interface is code-server and psql in its terminal**: a lesson's
    queries are files `*.sql` of its folder, which the IDE highlights as
    SQL with no extension and «Проверить» hands in as any file of a
    lesson; the learner runs them by psql in the IDE's terminal, or by
    Ctrl+Enter in the file, a key of the kit's settings. Rejected: **an
    extension of databases in the IDE** — SQLTools installs its driver of
    PostgreSQL from npm on its first use, which the container's network
    does not allow, and the others of Open VSX are long unmaintained;
    **a web client of the database**, such as pgweb, as the kit's
    interface — its queries are no files of `workspace/`, which the tutor
    and «Проверить» read.
  - **The cluster is on a tmpfs, made anew at each start** of the
    container by the kit's start, as the learner's uid, reached by its
    socket alone; a lesson brings the database to its start by its own
    files, which the tutor runs before the learner's query. One database,
    the learner's, for the course; a schema or a database of a lesson's
    own is the tutor's choice, which the prompt says can be. The start
    ends once the server or the IDE ends, so that a fallen server is a
    fallen container. Rejected: **the cluster in `workspace/`**, kept
    between the starts — a folder of the server's files in the IDE and in
    the snapshot of a lesson, and a check that rests on what the learner
    did to the database before.
  - **The base is code-server's image, PostgreSQL by its own packages**:
    PGDG's packages of version 19.0 for Debian 13, those the official
    image of PostgreSQL installs, by their exact versions from
    `apt-archive.postgresql.org`, which keeps every version, its key by a
    sha256, and what they need of Debian from its snapshot, as the Go kit
    takes gcc. Rejected: **the official image of PostgreSQL as the base,
    code-server copied from its image** by `COPY --from=` — BuildKit then
    counts the steps in a stage it names, and the card of a build names
    them by BuildKit's line, not by the marks `# step:` (entry 41, "The
    card of a build"); `ci-lint` checks the pin of a `FROM` alone, not of
    a `COPY --from=`.
  - **psql is the one command**, by its long flags with their values and
    no path, its database and user from the image's environment, and
    `ON_ERROR_STOP` from the image's file of psql's settings, so that a
    file that fails exits with 3, not 0; `--no-psqlrc`, which would drop
    it, is not on the list. The values of its flags are not checked, and
    psql runs what it is given — a shell by `\!`, a program by the
    superuser's `COPY … TO PROGRAM` —, as `python` and `go run` do in
    their kits: the container bounds what a run reaches, not the list.
    The server ends the query of a psql that has gone, killed at the
    limit, waits for a lock 20 seconds, ends a transaction idle 5
    minutes, keeps its WAL small and its shared memory of parallel
    queries in the cluster, for the tmpfs and Docker's 64 MB of
    `/dev/shm`. A run of psql runs SQL and checks it; one that
    only describes the database, `\d`, is a run of psql all the same, and
    a verdict that names it is marked `executed`, as the prompt says: psql
    reads and checks by one command, which the list does not tell apart,
    so it is not one that only reads (entry 32).
  - **The name is the subject's**, «SQL», PostgreSQL 19.0 in its
    description, and the picture a cylinder of a database beside the
    name, in PostgreSQL's blue, with no elephant, PostgreSQL's mark.

  Decided in the task of the kits' categories, on 2026-12-17 — by the
  owner, the look, how many categories a kit has, how a category is named,
  the order of the filter, where the page keeps it and the colour of a
  category; the rest by the agent:
  - **A filter over the tiles**: a row of buttons between the line under
    the title of «Наборы» and the tiles — «Все», with the number of all
    the kits, then a button for each category with the number of its kits
    —, and over what a kit is for, on its tile, its categories as marks.
    The owner chose it from four looks drawn in Claude Artifacts. Rejected:
    **the tiles in sections by category** — a kit of two categories would
    stand twice, and a section of one kit is a heading over one tile;
    **a list of the categories to the left of the tiles** — a column taken
    from the tiles for a handful of words; **a field of search with a list
    of the categories** — a search among a dozen kits finds nothing a
    glance does not.
  - **One or more categories**: `categories` of `kit.yaml` is a list, of at
    least one, and a kit of two is under both buttons, so that the number
    of «Все» may be less than the sum of the others. Lean is a language of
    programming and of proofs alike. Rejected: **one category for each
    kit** — Lean would be missing from one of the two.
  - **A category is a key and a name**: each `{id, name: {en, ru}}`, the
    key of the rule of a kit's id, the name one line in each language of
    the interface, no key twice in a kit. The key makes two kits' categories
    one, and names the category shown in the address of «Наборы»; a key
    that two kits name with different names, or a name, in either
    language, of two keys, fails the registry, as any fault of a kit does,
    so that the filter names a category once. gradus
    knows no category by its name: the filter is built from the kits'.
    Rejected: **a name alone, two kits' categories one by its English
    words** — a word changed in one kit would part them silently, and the
    address would hold words of the interface; **a list of the categories
    in gradus**, with their translations — gradus would know the subjects
    of its kits, which entry 41 keeps out of it.
  - **The order of the filter**: after «Все», the category of the most kits
    first, then by its name in the language of the interface. Rejected:
    **by name alone** — the category of most kits would stand anywhere;
    **an order of the kits'** — a field more in each `kit.yaml` that no kit
    alone can set.
  - **The filter is kept in the address**: `/kits?category=` and the key,
    replaced, not added, at each button pressed, so that the browser's back
    from a kit returns to the kits of the category, and a link holds it; so
    does the way back of a kit's page, «Наборы», to the page of kits the
    learner came from, of gradus's origin. An address of a key no kit
    names shows them all. Rejected: **nothing
    kept**, «Все» at each return; **in the settings** — a choice of a page,
    not of the learner's gradus.
  - **One colour for every category**: the mark of a category is the
    secondary colour of the text in an edge of the outline's colour,
    whatever the category, and `kit.yaml` holds no colour. Rejected: **a
    colour of each category, the kit's**, for each theme — a field more,
    and two kits of one category would have to agree on it too.

  Decided in the task of the Lean kit, on 2026-12-17 — by the owner,
  Mathlib in the image and the picture; the rest by the agent, by
  measure:
  - **Mathlib is in the image, built**: Mathlib v4.37.0, of the version
    of the kit's Lean 4.37.0, in `/opt/mathlib`, its cache of built
    files fetched at the build by Mathlib's own tool, and a project that
    imports the whole of it built once there as root, so that every file
    Lake keeps beside Mathlib's is written in the image and none at a
    lesson, when the root is read-only. A lesson's project of Lake takes
    it by a `require` of its path and finds its eight dependencies by a
    `packagesDir` of the image's, both of which the prompt gives; the
    image's environment keeps Mathlib's hook from fetching the cache for
    a new project and has git trust its repositories, root's. The image
    is about 16 GB on the disk, Mathlib 7.5 GB of it. Rejected: **Lean's
    core alone**, the smaller image, which teaches no mathematics beyond
    the natural numbers and lists; **Mathlib built from its sources at
    the build**, an hour or two on the learner's machine; **Mathlib by
    `LEAN_PATH`**, which `lake env lean` sees and `lake build` does not;
    **a `require` with no `packagesDir`**, by which Lake clones the
    dependencies from GitHub into the lesson's folder, which the
    container's network does not allow.
  - **Mathlib is pinned by its commit, its dependencies by those of its
    manifest, and its cache by one sha256** — a form of pin the rule
    "Exact versions only" does not name, since Mathlib is a repository of
    git and a cache of files, not one archive: the build clones Mathlib's
    tag and fails where it is not the commit written beside it, Lake
    checks out the commits of Mathlib's `lake-manifest.json`, and the
    build fails where the sha256 of the list of the sha256 of the cache's
    9211 files is not the one written beside it. Mathlib's tool does not
    check what it fetches; its files of a commit are those its CI built
    once, the same for amd64 and arm64, which two fetches confirmed.
  - **No elan**: Lean's archive of the release, by version and sha256,
    its programs linked into `/usr/local/bin`, since code-server's
    extension host takes its PATH from a login shell. The Lean 4
    extension, which without elan tries to install it from the network
    and starts no server, runs with `lean4.showSetupWarnings` off and
    starts Lake's server with the Lean of the image; it is installed with
    no gallery, so that the server of TOML its pack names, of no version,
    is not fetched.
  - **A lesson's builds are in `/tmp`**, by the `buildDir` of its
    lakefile, as cargo's are in the Rust kit: the snapshot «Проверить»
    hands in walks the lesson's folder whole, and Lake's `.lake/build`,
    first in it and of files of text, would crowd out the learner's.
  - **A file that imports Mathlib starts with `module`**, as Mathlib's
    own do: otherwise each import warns, and `lake build --wfail`, the
    check that every proof is whole, fails on it.
  - **The name is the subject's**, «Lean», and the picture the word in a
    green of its own on the board, with no mark of Lean's, «L∃∀N».

  Decided in the task of the mathematics kit, on 2026-12-20 — by the
  owner, the courses, where the learner writes, the tools, the formulas in
  gradus, the name and the picture; the rest by the agent:
  - **The courses are mathematics on paper**, from school to the first
    years of university: algebra, geometry and trigonometry; calculus,
    linear algebra, probability and statistics, discrete mathematics and
    number theory, at the level the tutor takes from the goal. A proof is
    read by the tutor; a proof a machine checks is the Lean kit's, which
    the kit's `tutor` says, so that the tutor chooses between the two.
  - **The learner writes in code-server, in Markdown with formulas**: a
    solution is a file `.md` of the lesson, its formulas in LaTeX, `$…$`
    and `$$…$$`, which the preview of code-server's own extension of
    Markdown draws by KaTeX, its script and fonts in the extension's folder:
    a lesson reaches no host. The tutor reads the file by `read_file`, and
    the show of a file and the theme are code-server's, as in any kit of it.
    Rejected: **JupyterLab as the kit's interface** — a notebook is JSON
    with its outputs, past the 64 KB `read_file` reads after a few graphs,
    and a kit of another interface has no show of a file and no theme;
    **Jupyter's extension in code-server** — heavy, its work with no
    network unproved, and the same JSON.
  - **The tools are Python, SymPy, NumPy and matplotlib**, and the commands
    `python -m pytest` and `python`, as the Python kit's: the tutor checks a
    computation or an answer in symbols by a script or a test, and reads
    the reasoning; matplotlib draws a graph into a file of the lesson, by
    Agg, which the IDE and the preview of Markdown show. The base and the
    steps up to Python, Python with them, are the Python kit's, word for
    word, so that BuildKit's cache serves both images; the wheels by version
    and sha256, one of each architecture where the wheel is built, from
    PyPI. Rejected: **SymPy alone** — no numbers to compare and no graph;
    **no command**, every verdict judged — a computation the tutor could
    check would be checked by eye.
  - **The formulas in gradus wait**: the chat and the theory of a lesson
    draw Markdown with no formulas (entry 24), and the kit changes no code
    of gradus. Its `prompt.md` says so, as a fact: a formula there is
    written in Unicode, a derivation lies in a file of the lesson or on a
    page of the lesson, where the browser draws MathML with no script.
    Since 2026-12-23 gradus draws them (entry 24), and the prompts of this
    kit and of the LLM kit say so.
    Rejected: **a task before the kit** that draws `$…$` in the chat by
    KaTeX or Temml, a dependency more in the binary, the kit waiting for it.
  - **A kit of no extension keeps a manifest of none**: the folder of
    extensions the kit's start names holds `extensions.json` of `[]`,
    written in the image. Without it code-server, which cannot write the
    manifest on the read-only root, finds no extension on its side and runs
    its own extensions in the browser, which has none of their code: the
    preview of Markdown, the kit's whole interface of formulas, did not
    open, which the probe of the kit found. The TypeScript kit, of no
    extension of its own either, writes the same manifest already; the
    SQL kit, of none, had an empty folder, and takes the manifest in a
    fix of its own the same day; the other kits install extensions, which
    writes it.
  - **The name is «Math»**, one word in both languages, and the picture a
    sum, ∑, drawn by lines beside the word, in an orange of its own on the
    board, #E0701F. The owner chose it from five drawn in Claude
    Artifacts, among «Math» alone, a graph over «Math» and «Mathematics».

  Decided in the task of the LLM kit, on 2026-12-17 and 2026-12-20 — by
  the owner, the courses, the models, the tools of Python, the corpus and
  the picture; the rest by the agent:
  - **The courses are large language models from both sides**: from the
    inside, a tokenizer, attention and a small GPT the learner writes and
    trains; from the outside, an application on a model — structured
    output, calls of tools, retrieval by embeddings, evaluations. The tutor
    chooses the depth and the share of each by the learner's goal.
    Rejected: **the inside alone** and **the application alone**. A course
    of OpenAI's or Anthropic's API called by the learner's code is not
    possible: the container has no network and no key (entry 35, the rule
    of secrets in AGENTS.md).
  - **The models lie in the image and run in the container**: llama.cpp's
    llama-server, of its build for the CPU from its release on GitHub,
    serves Qwen3-0.6B, quantized to 8 bits by Qwen, and
    nomic-embed-text-v2-moe, quantized to 4 bits by nomic-ai, both of many
    languages and under Apache-2.0, each from Hugging Face by the commit of
    its repository and a sha256, each by an API like OpenAI's on the
    container's loopback, on a port of its own. `start.sh` starts both
    before code-server and the IDE once both answer, as the SQL kit starts
    its server of the database, so that gradus, which runs a command once
    the IDE answers, runs none before the models are loaded; but it waits
    40 seconds at most, since gradus takes a container whose IDE has not
    answered in a minute for fallen: a model slower than that loads on
    behind the IDE, answering 503 meanwhile. A model that falls ends the
    container. Thinking is off on the server, and a request turns it on by
    the template's `enable_thinking`, which the server's switch does not
    override, as measured. The image needs of Debian libgomp1 alone,
    by its version from a snapshot, as the Go kit takes gcc. Rejected:
    **SmolLM2-360M**, faster, of English alone and weaker in JSON and
    tools; **a quantization of 4 bits** of Qwen3-0.6B, by a third party;
    **English models of embeddings**, lighter, for a learner who writes
    Russian; **Qwen3-Embedding-0.6B**, of 639 MB; **a model started by a
    command of the model** — the tutor's run would wait for its load;
    **llama.cpp built in the image** from its sources — minutes of a
    compiler for what its release gives.
  - **The tools are the Python kit's, with NumPy, PyTorch for the CPU,
    matplotlib and the client openai with pydantic**, the base and the steps
    up to Ruff's extension the Python kit's, word for word. PyTorch's wheel
    is the build for the CPU from PyTorch's own index, download.pytorch.org:
    PyPI's wheel for Linux is the build for CUDA, which needs gigabytes of
    NVIDIA's libraries. The image's environment gives OPENAI_BASE_URL, which
    the client takes by default; the key is a word the learner's code
    passes, which llama-server does not check, not a variable of the
    image. The limit of a command is the longest gradus allows, 4 minutes,
    for a model trained on the CPU. Rejected: **NumPy alone and the
    standard library's HTTP** — a GPT trained by a backward pass written
    by hand, and no client a learner meets again; **Jupyter's extension
    and ipykernel** — a notebook the tutor runs by no command, as the
    mathematics kit found.
  - **The corpus is Tiny Shakespeare**, about a megabyte, in the public
    domain, from the repository char-rnn by its commit and a sha256.
  - **Measured on 2026-12-20**, on a CPU of 10 cores and 20 threads: the
    image 5.4 GB
    on the disk, about 1.8 GB to download, two minutes to build with no
    cache but the base's; both models loaded in a second; Qwen3-0.6B about
    90 tokens a second; the two servers about 1.4 GB of memory while the
    container runs; a step of training of a GPT of 0.8 million parameters
    about 50 ms. At temperature 0 the same request gets the same answer
    whatever the number of threads of llama-server, and a run of PyTorch
    with a seed the same loss whatever the number of its threads; arm64 is
    not measured. The first import of PyTorch in a new container compiles
    its modules into the tmpfs, 2.2 seconds where a later one takes 0.9,
    since the container reads compiled modules from /tmp alone, as the
    Python kit's. The build reaches Hugging Face's CDN by the host
    us.aws.cdn.hf.co, which `hosts` names as `just proxy` found it. The
    host does not follow the machine's region as far as was seen on
    2026-12-23: 15 runners of GitHub in 8 regions of the United States were
    redirected there for both models, and so was this machine through six of
    the CDN's edges, in Europe, Asia, Africa, Australia and South America. The
    "us" is where Hugging Face stores the files, `xet-bridge-us` in their
    address. Hugging Face has a second host of the kind,
    us.gcp.cdn.hf.co, to which nothing was redirected, so `hosts` does not
    name it. A build on a machine outside the United States was not seen; a
    learner's `just proxy` that shows another host, or a change of the
    models, opens the question again.
  - **The name is «LLM»**, the category a new one, «Artificial
    intelligence», `ai`, and the picture three layers of a transformer
    drawn by lines beside the word, in a magenta of its own on the board,
    #C8429B. The owner chose it from four drawn in Claude Artifacts, among
    «LLM» alone, arcs of attention over tokens and a bubble of a chat.

  Decided in the task of the examples of courses, on 2026-12-20 — by the
  owner, on 2026-12-17, the look, where the section stands and what its
  action does; the rest by the agent:
  - **A section of cards, «Курсы с этим набором»**, on the kit's page
    after its description and before «Среда», the first thing the learner
    does with a kit: a heading, a line — «Примеры запросов. Тьютор уточнит
    цель в чате и составит маршрут под вас.» — and a card for each example,
    three in a row on a wide page and one on a narrow one, each with its
    level, its title, its request in full, its topics and «Начать курс».
    The owner chose it from four looks drawn in Claude Artifacts. Rejected:
    **rows, as the examples of the start screen** — a title and the
    request, nothing of what the course covers; **the learner's messages
    as bubbles of the chat**; **the start of the conversation**, the
    request and the tutor's first answer in tabs — an answer written for
    the page would promise one the model does not give.
  - **«Начать курс» opens the start screen with the request in its
    field**, the focus there and the caret at its end, as an example of
    the start screen puts its own: the learner may edit it and starts the
    course themselves, by the start screen's own action. No course is
    created from the kit's page, which still creates nothing (entry 36).
    Rejected: **a course created at once** — the learner could not edit
    the request, and the page of a kit would create a course, which entry
    36 rules out.
  - **The request goes in the start screen's address**, `/?request=` and
    the text; the start screen, once it has put it into the field, replaces
    its address by `/`, so that the browser's back from it returns to the
    kit's page, and a reload opens the field empty. The start screen takes
    the request only when the browser's referrer is a kit's page of
    gradus's origin, so that a link of another site cannot put words into
    the field for one press to send to the tutor (found by the review of
    the task). The action is a link, which a learner may open in a tab of
    its own. Rejected: **the state of
    the browser's history** — every page of gradus is loaded whole, and a
    state set before the load is not the new page's; **the storage of the
    session** — a state no address shows, which a second tab would not see.
  - **`examples` of `kit.yaml`**: a list of one to three, each with
    `title`, its short name, `level`, `request` and `topics`, a list of
    one or more; each word of them `{en, ru}`, in both languages of the
    interface, one line each; no other field. A kit with none, an example
    missing a field or a language, a word of more than one line, or more
    than three examples fails the registry, as any fault of a kit does.
    Three is what a row of the page holds, and a kit of this repository
    has three. Rejected: **examples optional** — the page of a kit with
    none would have no way to a course, and every kit, a learner's too,
    can say what courses it serves; **more than three** — a second row, a
    catalogue of courses the page is not.
  - **The level is the kit's own words**, not a key of a list gradus
    translates: «С нуля», «Средний», «К интервью» — what a level is
    differs by subject, and gradus knows none, as it knows no category by
    its name. **The topics stay**, as the owner's look holds them: they
    say what a course covers before its request is read.
  - **The tutor is told nothing of the example.** The model chooses the
    kit by the request, as it does by any (entry 29); a request of an
    example names its subject, so that it leads to its kit, and the
    learner may change it before it is sent. The examples are words for
    the learner alone, no part of `tutor` or of the prompt, which keeps
    the tutor's context as it was. Rejected: **a hint of the kit sent with
    the request** — a request the learner edited into another subject
    would carry a kit it no longer names.
  - **`/api/kits/{id}`, the page of a kit, gives its examples** in the
    language of the interface; the tiles of `/api/kits`, which show none,
    do not. The quotes around a request are the interface's, «…» in
    Russian and “…” in English, not the kit's.

  Decided in the task of the Rattle kit, on 2026-12-20 — by the owner,
  the build on the learner's machine, the IDE, the check of the kit by CI
  and the picture; the rest by the agent, by measure:
  - **The courses are Rattle's**, Anthropic's research language of
    github.com/anthropics/rattle: Rust's syntax and ownership, linear
    types, contracts — `requires`, `ensures`, totality — and invariants
    written and proved in AnTT, its prover, down to x86-64 code. The
    kit's `tutor` names the border: Rust without proofs is the Rust kit's,
    mathematics in a prover the Lean kit's. Its category is «Programming
    languages».
  - **The toolchain is built from its sources on the learner's machine**,
    as every image is: Rattle has no release, and its repository one
    commit. Its archive by that commit and a sha256, from
    codeload.github.com; the Rust nightly of AnTT's `rust-toolchain.toml`
    by its date and a sha256 for the bootstrap alone, removed with its
    stages; AnTT's crates by its `Cargo.lock`. `bootstrap.sh` runs whole,
    as its authors run it: Cargo builds AnTT, AnTT a first compiler, and
    the compiler itself four times, the last two equal byte for byte.
    Measured on 2026-12-20, on 20 threads and 93 GB: 2 h 17 min — AnTT
    11 min, the first compiler 1 h 31 min, the stages after it 35 min —,
    the compiler's sha256 `f33002fb…`. The card of the build says so, and
    the 32 GB of memory Rattle's README asks. Rejected: **an image of
    gradus's own in a registry**, rejected above and still; **the stages
    cut short**, a compiler its authors do not build; **`rattle build
    --unproved`**, which proves nothing.
  - **x86-64 with AVX2 alone**: Rattle runs nowhere else. The image's
    first step after those it shares with the Go kit's stops the build,
    saying why, on another architecture — an Apple Silicon Mac — or a
    processor with no AVX2, before the hours. gradus does not hide the kit there: that would be a
    field of `kit.yaml`, a change of the contract.
  - **A lesson is a module of Bazel of its own**, of two lines of
    `MODULE.bazel` that name the image's Rattle at its path, which the
    prompt gives: the toolchain of Rust that Rattle's own module names
    is no input of a lesson's actions, measured, and rules_rust's own
    serves the analysis. Bazel 9.3.1, the version of Rattle's
    `.bazelversion`, by its release and a sha256, not Bazelisk.
  - **Rattle's library is proved in the image**: a crate of a lesson's
    shape is built, tested and run once at the build, 6 minutes, into a
    cache of Bazel's downloads, 1.4 GB, and a cache of its actions,
    6.9 GB, in `/opt/rattle-bazel`. A lesson's first build then takes
    some 30 seconds and a crate changed some 20, where the library's
    proofs would take 5 minutes on 20 threads, past the limit of a
    command. Bazel takes a hit only from a cache it can write — one
    read-only re-ran every action, measured —, so `start.sh` copies both
    into the volume of the caches at a container's first start for each
    version of the image, into a folder of that version, in the
    background, 8.4 GB in about 50 seconds, behind a lock of the volume
    that the image's `bazel`, a script before Bazel, waits for, saying so;
    a link then names that folder, and the folders of other versions go,
    so that a container of the version before, still running, finds
    caches under the same path. Bazel keeps the cache of actions to 16 GB
    by its own collection. Bazel's modules come from a copy of their registry
    in the image: the files a lock file in the image's folder pins by
    sha256, read from bcr.bazel.build at the build, and the patches of
    the modules fetched, by their sha256. Rejected: **Bazel's vendor
    mode**, which writes into its folder; **caches read-only in the
    image**; **the library proved at a lesson**, past the limit;
    **Docker's copy of an image's folder into a new volume**, done once,
    never for a new version.
  - **One output base for every lesson of a course**, in the volume: a
    lesson's crate reads the library's theorems, 1.7 GB, which an output
    base of each lesson would hold again — 3.4 GB each, measured —; one
    holds them once, 3.2 GB. A command in another lesson's folder
    restarts Bazel's server, in seconds, and two at once run one after
    the other. The volume is one for every course of the kit, and the
    server of another course's container, of another namespace, is one
    no client can reach or stop, so the image's `bazel` gives each course
    its own, named after the folder on the machine `/workspace` is mounted
    from; one unused for two weeks goes. It reads the image's bazelrc
    alone, none of a lesson's folder, which could move the output base
    into the workspace. Bazel downloads from the cache of actions only
    what a command needs.
  - **The tutor reads Rattle's documents by `rattle-doc`**, a script of
    the image on the list of commands: Rattle is newer than what a model
    was taught, and its documents, of the image, are out of `read_file`'s
    reach. It prints a document, its headings or one section, each within
    the 16 KB of a command's output; the authors' pages for a model of
    Rattle and of AnTT among them; and the search for a lemma and for a
    function's contract those pages make by `grep`.
  - **The IDE highlights, with no language server**: `.rt` as Rust, by
    code-server's own grammar; `.antt` by AnTT's grammar of the commit,
    an extension the image writes from it. Rattle has no language server,
    and AnTT's `antt-lsp` no client of code-server. Rejected: **a client
    of `antt-lsp` of gradus's own**.
  - **The image is about 14.5 GB**, with about 12 GB more in the volume
    — the caches and the output base —, and its build downloads about
    1.5 GB: Docker Hub's base, snapshot.debian.org's gcc, codeload and
    static.rust-lang.org, crates.io's index and crates, Bazel and its
    modules from github.com and bcr.bazel.build, as `just proxy` found
    them. CI's runner builds no such image in its limit of time and
    memory; CI does not build it (below, "Decided in the task of the kits
    in CI").

  Decided in the task of the kits in CI, on 2026-12-21 — by the owner,
  the kits of gradus's code, the mark, what `just check` checks and the
  matrix; the rest by the agent:
  - **The test with Docker of every kit did two things at once**: it
    proved this entry's contract — gradus knows a kit only by its folder
    —, which the kit of the tests and one real kit prove, and it checked
    each kit — its image builds, its example passes —, which is needed
    only when that kit's folder changes. Built for every kit on every
    change, its time and its disk grew with each kit, and a kit no stock
    runner builds failed it always. The two are now apart.
  - **gradus's code is checked on the kit of the tests and the reference**
    (the owner's): the kit its tests with Docker already run in, the first
    of the binary whose list runs `go test`, chosen by what it runs, not
    by its name — `kittest.Reference`. The kit of the tests covers the
    other end: no shell, no `timeout`, no web interface. CI's job Course
    image runs once for each content of gradus's code and of the kit of
    the tests, not of `kits/<id>/`.
  - **A kit is checked when its folder changes** (the owner's): CI's job
    Kits changed finds the folders `kits/<id>/` with a `kit.yaml` that a
    change touched — against the base of a pull request, the commit before
    a push, or, run by hand, where the branch left `main` —, and the job
    Kit image checks each **on a runner of its own**, a matrix, with its
    own disk and its own limit of time, once for each content of the
    kit's folder and of gradus's code its check rests on. A kit reaches
    `main` by a pull request, which checked it, so one that fails on `main`
    all the same stays failed there until its folder changes again. Its tests build that kit's image and the kit of the
    tests', start a course's container of each and pass their examples;
    for the reference they run gradus's tests of it as well, and the
    tests of another kit's image they skip. Neither job names a kit: the
    variable `GRADUS_KITS` of the tests carries the ids they found.
    Course image is not a check `main` requires, so a matrix that is
    empty or skipped leaves no check waiting.
  - **`ci: false` in `kit.yaml`** (the owner's) marks a kit whose image a
    stock runner does not build in its time and memory — the Rattle kit,
    2¼ hours and 32 GB. CI's job Kits changed leaves it out, with a
    notice; and CI's runner sets `CI` to `true`, where the test of such a
    kit is skipped, saying so, should it come; elsewhere it runs. gradus
    reads the field strictly, as every field, and does nothing with it.
  - **`just check` checks the code and the kits that changed** (the
    owner's): its recipe `ci-image` runs the tests with Docker first with
    `GRADUS_KITS` unset — the kit of the tests and the reference —, then
    the test of every kit for the kits whose folder differs from that of
    `main` where the branch left it, a file not yet added among them, a
    kit of `ci: false` too. So the author of a kit is its check where CI
    cannot be: on their machine, from BuildKit's cache or for hours
    without it, the build waited for as long as the test's own limit, four
    hours for that run. Every kit at once is `GRADUS_KITS` naming them all.
  - **A runner's disk is enough**, measured on CI's first run of the
    matrix, 2026-12-21: 145 GB, 85 of them free; the Lean kit, the largest
    a runner builds, took 12 GB and its job 6 minutes, each of the nine
    kits 3 to 6. Freeing the runner's tools, two minutes, was dropped.

  Rejected:
  - **Every kit's image on every change**, as before: see above. At a
    hundred kits it is hours of runners for a change of one line of
    gradus.
  - **The kits one after another in one job**, an image removed after
    each: one disk and one limit of time for every kit a change touched.
  - **The reference kits named in `ci.yml` or the `justfile`**: this
    entry has nothing of gradus name a kit. **A list of the kits CI does
    not build, outside their folders**: the same.
  - **The resources of a build as facts of `kit.yaml`**, its memory and
    its hours, compared with the runner's: numbers to keep true for every
    kit, for a choice of one bit.
  - **A larger runner of GitHub's** for such a kit: paid, and not the
    stock runner every other check runs on.
  - **`just check` of every kit always**: on a branch of one kit it builds
    every other, and a kit of `ci: false` with no cache takes hours.

  Decided in the task of the Linux kit, on 2026-12-21 — by the owner, the
  courses and what the kit says of the boundary, the interface, the tools
  that check, the utilities, the picture, the category and the limit of
  processes; the rest by the agent, by measure:
  - **The courses are Linux from the command line**: the shell bash and
    its scripts, files and their permissions, processes and signals,
    streams, redirections and pipes, and the text utilities. The
    boundary — no network, no capability, `no-new-privileges`, a
    read-only root, the learner's uid — leaves out the administration of
    a system: packages, services, users and groups, the network, disks
    and mounts. The kit's `tutor` and `prompt.md` say so, as a fact, so
    that a goal does not promise it. Measured with the boundary's flags:
    modes, links, FIFOs, signals and `trap`, `/proc`, `strace` of a
    command it starts and ACLs on the tmpfs work; `chown`, a write under
    `/etc`, a read of `/etc/shadow`, `strace -p` of a process already
    running, which Yama allows only to a descendant or to a capability,
    and a program run from the home, a tmpfs of the kit, which gradus
    mounts with no `exec`, do not; the kit's `prompt.md` says each. A
    lesson's live system — files with their modes, a log, processes — is
    made by a script of the lesson, in its folder or in `/tmp`. Rejected: **a
    widened boundary for the kit**, root or capabilities — a decision of
    its own (the task after this one), not this kit's.
  - **The interface is code-server and its terminal**, bash, as the SQL
    kit's and the Python kit's: a lesson's scripts are files of
    `workspace/`, the show of a file and the theme are code-server's;
    the shell's files of `/etc/skel` are copied into the home at each
    start, under the tmpfs that hides them, for a prompt with the user
    and the folder; Ctrl+Enter in a `.sh` runs `bash` on it in the
    terminal, in the file's folder, in a `.bats` `bats`, the terminal
    shown and the editor focused again. Rejected: **a web terminal alone**,
    ttyd — a lighter image and nearer the bare system, but a file edited
    in nano or vim alone, no show of a lesson's file and no theme of the
    interface, which are code-server's.
  - **The checks are bats, ShellCheck, shfmt and the shell**: bats-core
    1.14.0 with bats-support, bats-assert and bats-file, in
    `BATS_LIB_PATH`, ShellCheck 0.12.0 and shfmt 3.15.0, each from its
    author's releases on GitHub by version and sha256; the commands
    `bats`, `shellcheck`, `shfmt` with no `-w`, and `bash` and `sh` on a
    script of the lesson. bats reads a flag's value as the next argument,
    not after "=", which the list of commands alone allows, so its flags
    on the list take no value. Bash IDE, from Open VSX, runs the same
    ShellCheck and shfmt in the IDE. Rejected: **bats and ShellCheck
    with no formatter**; **bash alone**, a test of the tutor's own in
    each lesson.
  - **The utilities are Debian's**, of the base's Debian 13 — bash 5.2.37
    among them, the one a distribution gives — and those added from the
    snapshot of Debian's archive by their exact versions, as the Go kit
    takes gcc: file, strace, lsof, jq, tree, bc, gawk, tmux, vim, rsync,
    the archivers, inotify-tools, acl, and the manual's sections 2, 3, 5
    and 7, which the base lacks, its section 1 being there; the index of
    the manual built in the image for `man -k`. A Linux distribution is
    the vendor of its own utilities, so the rule of a toolchain fresh
    from its vendor's site holds. Rejected: **bash 5.3 built from GNU's
    sources** — the newest bash, not the one a learner meets.
  - **No limit of processes**: a course's container has none, of any
    kit, and a fork bomb in it reaches the learner's machine; the
    learner's processes, of the IDE's uid, can kill code-server. The
    kit's `prompt.md` says so, as a fact; a limit for every kit is a row
    of the debt and a question of the decision on a
    kit that widens its boundary. Decided since by entry 44: 4,096
    processes and three quarters of the memory, for every kit.
  - **The name is «Linux»**, the category a new one, «Operating
    systems», `os`, and the picture the frame of a terminal with its
    prompt `>_` beside the word, in a green of its own on the board,
    #3DA35D, with no Tux, the mark of Linux's mascot. The owner chose
    it from five drawn in Claude Artifacts, among a `$` before the word,
    the word in a monospace with a cursor and a pipe of three blocks.
  - **Measured on 2026-12-21**: the image 1.76 GB on the disk, about
    35 MB downloaded over the base's, 72 seconds to build with the base
    in Docker; its build reaches snapshot.debian.org, github.com,
    release-assets.githubusercontent.com, codeload.github.com, open-vsx.org
    and openvsx.eclipsecontent.org, as `just proxy` found them.

  Decided in the task of the C kit, on 2026-12-21 — by the owner, the
  compilers, the library of tests, the build, the debuggers, the picture
  and the boundary; the rest by the agent, by measure:
  - **The courses are C's of C23**, `-std=c23`: from the basics to
    pointers and memory, structures, strings, files, the preprocessor,
    undefined behaviour, and threads of `<threads.h>` with atomics of
    `<stdatomic.h>`, on glibc 2.41 of the base. Both compilers take
    `-std=c2y`, the next standard's draft, in part; the kit's `prompt.md`
    says so as a fact, and no lesson is held to it. Its category is
    «Programming languages».
  - **Two compilers, each its vendor's newest** (the owner's): GCC 16.2,
    which GNU releases as sources alone, built in the image from
    sourceware.org's archive, signed by GNU and checked by hand once, by
    Debian's gcc, in one stage, with C and C++, so that the C++ kit,
    whose step it is word for word, takes it from BuildKit's cache:
    6¾ minutes on 20 threads; and Clang 23.1.8 from LLVM's release on
    GitHub, of which the image keeps clang, clangd, clang-tidy,
    clang-format, llvm-symbolizer, llvm-cov and llvm-profdata, each
    static, about 0.7 GB of the release's 12 GB — and, since the task of
    the C++ kit, clang-scan-deps, which CMake needs for its modules (below,
    "Decided in the task of the C++ kit"). Rejected: **Clang
    alone**, minutes of build and no GCC, the compiler most courses of C
    name; **GCC alone**, the IDE's clangd and clang-tidy are LLVM's
    anyway; **apt.llvm.org's packages**, which that archive does not keep
    once the next are out, so no version can be pinned.
  - **A lesson is a folder with a `Makefile`** (the owner's), GNU make
    4.4.1, GNU's latest and Debian's, from the snapshot: the list of
    commands names no program by its path, so a lesson's tests run by a
    target of its `Makefile`, or under `valgrind`; and the list gives
    gcc and clang their flags before their files, where a library's
    flag, as `-lunity`, is dropped by the linker, so the compilers alone
    serve `-S`, `-E` and `-c`, and a test is built by make. The example's
    `Makefile` builds anew at each target, with gcc unless `CC` says
    clang, with AddressSanitizer and UndefinedBehaviorSanitizer unless
    `SAN` says otherwise, and its `check`, the kit's example, runs the
    tests with both compilers. Rejected: **CMake with Ninja and CTest**,
    a layer more for a lesson of the basics; **the compilers alone**,
    with a script of the kit's own that runs a program.
  - **The tests are Unity's** (the owner's), ThrowTheSwitch's library,
    2.7.0, MIT, from its release on GitHub: its headers in
    `/usr/local/include`, double precision on, and `libunity.a`, built by
    GCC, which a test links by `-lunity` with either compiler; a test is
    its `test_` functions, run by `RUN_TEST` from its `main`. Rejected:
    **utest.h**, tests registered by constructors; **cmocka**, a build of
    CMake for a library of mocks; **`assert` alone**, which stops at the
    first failure and names no test.
  - **The debuggers are CodeLLDB in the IDE and gdb in the terminal**
    (the owner's): CodeLLDB 1.12.3, as the Rust kit's, its configuration
    running the program named as the open file; gdb 17.2 from its signed
    sources, with no Python, which the base does not have, and its
    address randomization left on, which the boundary's seccomp would
    refuse. Amended by entry 44, "Decided in the task of ThreadSanitizer":
    the kit widens its boundary by `aslr`, and gdb and CodeLLDB start a
    program with no randomization, as by default, the settings that kept
    it on removed. Rejected: **CodeLLDB alone**; **gdb in the IDE** by Native
    Debug.
  - **ThreadSanitizer and MemorySanitizer do not run in the container**,
    measured: they start the program again with `personality`'s
    `ADDR_NO_RANDOMIZE`, which Docker's profile of seccomp refuses, and
    gradus's of entry 44 with it — «unable to disable ASLR». GCC's and
    Clang's alike. AddressSanitizer, its leaks, and
    UndefinedBehaviorSanitizer do. Valgrind 3.27.1, built from its
    sources, finds a data race by Helgrind and DRD where no lock orders
    the threads, and reports races that are none where atomics of acquire
    and release order them. It runs a program built with no sanitizer.
    The kit's `prompt.md` and `tutor` say so as facts,
    and the boundary is not widened for this kit (the owner's): a name of
    gradus's short list for it is a task of its own, after this one.
    Amended by entry 44, "Decided in the task of ThreadSanitizer": `aslr`
    of `widen`, so that both start, measured, with both compilers;
    ThreadSanitizer does not follow a thread of `thrd_create`, and a
    program of such threads stops under it, with no seccomp at all too:
    the kit's `prompt.md` and `tutor` say so, and its example runs its
    tests under ThreadSanitizer too.
    Valgrind needs glibc's symbols, which Debian ships stripped: the
    image adds `libc6-dbg` of the base's version.
  - **The IDE is code-server** with the clangd extension 0.6.0 from Open
    VSX, which reads `-std=c23 -Wall -Wextra -Wpedantic` for a folder
    with no `compile_flags.txt`, and its terminal, bash, where Ctrl+Enter
    in a C file runs `make test` of its folder. clang-tidy 23 enables no
    check unless `--checks=` names them, and reads a lesson's flags from
    its `compile_flags.txt`, which the example has: the list of commands
    cannot give clang-tidy's flags after `--`, as they follow its paths.
  - **The picture** (the owner's): three cells of memory and a pointer
    from the first into the third, beside «C», in an indigo of its own,
    #5C6BC0, with no hexagon, the shape C is often drawn in; chosen from
    five drawn in Claude Artifacts, among the letter alone, «C» in a
    chip, in braces and with «23».
  - **Measured on 2026-12-21**: the image 3.85 GB on the disk, about
    1.5 GB downloaded over the base's, most of it LLVM's release; 11
    minutes to build with the base in Docker and no cache, on 20 threads,
    GCC 6¾ of them; its build reaches snapshot.debian.org, sourceware.org,
    github.com, release-assets.githubusercontent.com, codeload.github.com,
    open-vsx.org and openvsx.eclipsecontent.org, as `just proxy` found
    them. On 4 threads of the same machine, those of CI's stock runner,
    the builds from sources took 13½ minutes — GCC 9½, gdb 3, Valgrind
    ¾ —, inside the 30 minutes of the test of a kit in CI: the kit is
    checked by CI, with no `ci: false`. In CI, its first run on the
    commit of the kit, 2026-12-21: the job Kit image 26 minutes, its
    tests with Docker 25 of their 30, the image of the kit the tests of
    gradus's code run in built among them — the kit fits, with 5 minutes
    to spare, not 16. Amended in the task of the C++ kit, by the owner,
    on the measure: its next run, on the commit of the C++ kit, did not
    end the build of the image in the 29 minutes of the test, the GCC
    of both kits the same step, so the kit is on the edge of a stock
    runner, as fast as the runner it is given, and both kits are
    `ci: false`, checked by `just check`.

  Decided in the task of the C++ kit, on 2026-12-21 — by the owner, the
  standard, the library of tests, the step of Clang shared with the C
  kit and the picture; the rest by the agent, by measure in the C kit's
  image:
  - **The courses are C++'s of C++26**, `-std=c++26`, with both
    compilers of the C kit, GCC 16.2 and Clang 23.1.8, from the basics
    to classes, RAII and ownership, move semantics, templates and
    concepts, ranges, modules and `import std;`, coroutines, threads and
    atomics. Its category is «Programming languages». What each compiler
    builds, measured: both, pack indexing, `#embed`, packs of structured
    bindings, `std::inplace_vector`, `<generator>`, `std::flat_map`,
    `std::mdspan`, `std::views::concat`, and `<stacktrace>` and
    `<debugging>`, which link libstdc++'s `stdc++exp`; GCC alone,
    reflection by `-freflection`, contracts by `-fcontracts`, exceptions
    in constant evaluation and `<simd>`, which libstdc++ gives GCC alone —
    Clang's `-freflection` is in its help and does nothing; neither,
    `std::execution`, the senders, `<hive>` and `<linalg>`. The kit's
    `prompt.md` and `tutor` say so as facts. Rejected: **C++23 by
    default**, with C++26 by a flag, when most of C++26 the courses
    reach builds with both.
  - **One library of C++, GCC's libstdc++ 16, for both compilers**:
    Clang with no setting takes Debian's GCC 14, whose libstdc++ has no
    C++26, so a file of Clang's settings beside its programs,
    `clang++.cfg` and `clang.cfg`, points it to GCC 16 by
    `--gcc-install-dir`, which clangd, clang-tidy and clang-scan-deps
    read too. `import std;` builds with both from libstdc++'s module,
    and one GoogleTest, built by GCC, links with either. Rejected:
    **LLVM's libc++**, which the release holds: it has no `<generator>`,
    `<stacktrace>`, `<inplace_vector>`, `<simd>` or `<meta>`, and would
    double the libraries a lesson may link against.
  - **The step of Clang is the C kit's, with clang-scan-deps** (the
    owner's): CMake builds modules by Clang only with it, so the C kit's
    step keeps it too, about 70 MB, and the steps of both images up to
    Valgrind stay the same word for word, built once for both. Rejected:
    **a step of Clang of the C++ kit's own**, which would download
    LLVM's 1.2 GB again and build gdb and Valgrind again.
  - **A lesson is a folder with a `CMakeLists.txt` and a
    `CMakePresets.json`**, built by CMake 4.5.2, whose `import std;`
    needs no experimental flag, and Ninja 1.13.2, both from their
    releases on GitHub, Ninja unpacked by CMake, as the base has no
    unzip. The kit's presets, five, lie in the image, and a lesson's
    presets include them by their path, so that a lesson is a line of
    presets, not seventy: `clang` and `gcc`, with AddressSanitizer and
    UndefinedBehaviorSanitizer, `clang-tsan` and `gcc-tsan`, with
    ThreadSanitizer, and `valgrind`, GCC with no sanitizer, which runs
    each test under Memcheck by CMake's test launcher, each C++26,
    Debug, warnings as errors, each a configure, build, test and
    workflow preset of one name. The kit's script of the check,
    `cmake -P` of it in a lesson's folder, runs the workflows of the
    first four: it is the example's command, as a workflow of CMake has
    one configure preset and so one compiler. Measured: the example
    passes the four in 20 seconds on 4 threads.
  - **A lesson's builds lie out of its folder**, in `/tmp/cpp-build/`
    under the lesson's path and the preset's name, as the Rust kit's
    `target/` lies in `/tmp`: measured on the model, a lesson whose
    `build/` lay in its folder handed in 245 KB of the build's files
    with «Проверить», near all the snapshot holds, and the call took
    180 thousand tokens more. clangd and clang-tidy find a lesson's
    commands by the folders above its files, so the preset `clang`
    links the lesson's `compile_commands.json` to its build's, by a
    file of the kit CMake includes at the lesson's `project()`, and
    clangd keeps no background index there. The same file, with every
    preset, removes the builds of the other lessons: `/tmp` is a tmpfs
    of 1 GiB, and a lesson's four builds of its check take 204 MB,
    measured, so a course of many lessons on one open page would fill
    it; the container's `/tmp` is emptied when it stops, and the next
    workflow builds anew. A test preset that finds no test fails, so
    that a lesson that registers none is not passed. Rejected: **`build/` in the lesson's folder**, which
    clangd finds alone; **a lesson with presets of its own**, seventy
    lines the tutor would write each time; **make over CMake**, as the
    C kit's `Makefile`.
  - **The tests are GoogleTest's** (the owner's), 1.18.0, BSD-3, with
    gMock, from its release on GitHub, built by GCC into `/usr/local`
    with its package of CMake, which a lesson finds by
    `find_package(GTest)` and registers by `gtest_discover_tests`.
    Rejected: **Catch2**, its expressions decomposed, rarer in the code
    a learner meets; **doctest**, one header, slower to build each test.
  - **The debuggers, the IDE and the boundary are the C kit's**:
    CodeLLDB, whose configuration runs the program of the build of
    `clang` named as the open file, and gdb in the terminal; clangd with
    `--experimental-modules-support`, which sees a lesson's modules and
    `import std;` by the link of `clang`: clangd finds the command of
    libstdc++'s `std.cc` by the folders above it, not by a lesson's
    link, so the image puts a `compile_commands.json` of `std.cc`
    beside it, and the folder where clangd writes the module it builds
    there is a tmpfs of the kit's `container`, the root being read-only;
    measured, with no such file clangd fails to build `std`, and with
    one it reports no error in the example; Ctrl+Enter in a C++ file runs
    `cmake --workflow --preset=clang` of its folder; `widen: [aslr]`, so
    that ThreadSanitizer runs. It finds a data race between threads of
    `std::thread` and `std::jthread`, which start by `pthread_create`,
    with both compilers, measured, and none where a mutex or atomics
    order them. MemorySanitizer, which needs every library built with
    it, does not serve: libstdc++ of the image is not.
  - **The picture** (the owner's): two cells of memory in braces, an
    object living as long as its scope, beside «C++», in a teal of its
    own, #14978B, with no hexagon of the standard's logo; chosen from
    five drawn in Claude Artifacts, among a smart pointer, a template's
    `<T>`, pluses of cells and the word with «26». Its word has a width
    of its own, `textLength`: the interface has no Inter, and the
    fallback's wider pluses ran out of the picture.
  - **Measured on 2026-12-21**: the image 4.18 GB on the disk, about
    1.6 GB downloaded over the base's, most of it LLVM's release; 12¼
    minutes to build with the base in Docker and no cache, on 20
    threads, GCC 6¾ of them, and 75 seconds with the steps up to
    Valgrind in BuildKit's cache from the C kit's image; its build
    reaches snapshot.debian.org, sourceware.org, github.com,
    release-assets.githubusercontent.com, open-vsx.org and
    openvsx.eclipsecontent.org, as `just proxy` found them. On the
    model, Claude Code 2.1.331 with `claude-opus-5-5`, a course of
    ownership in C++: the tutor chose `cpp` in the goal, wrote a
    lesson's presets as one line, and checked two of its tasks by
    `cmake --workflow --preset=clang`, `executed`. In CI, on the commit
    of the kit: the build of its image did not end in the 29 minutes of
    the test of a kit on a stock runner of 4 cores, nor the C kit's in
    the same run; so the kit is `ci: false` (by measure, as the owner
    asked), checked by `just check` (above, "Decided in the task of the
    C kit").

  Decided in the task of the kit of the hardware's concurrency, on
  2026-12-21 — by the owner, when the kit was planned, the languages, the
  counters by `perf` in a task of their own before it, the library of
  measures, the category and the picture; the rest by the agent, by
  measure in the kit's image under its boundary:
  - **The courses are concurrency under the languages**: the cores and
    their caches, lines of the cache and their coherence by MESI, false
    sharing, what an atomic operation costs, the memory models of x86-64
    and of arm64, barriers and reorderings, and the scheduler of Linux. A
    lesson is a hypothesis, a measure and an explanation; a test of the
    lesson checks what a program computes, not its time, and the tutor
    judges the explanation. C++26 is the main language and C23 the other,
    with the C++ kit's compilers (the owner's); its category is a new
    one, «Computer architecture», `architecture` (the owner's); its name
    is CPU, as its picture writes it, its id `cpu`. Litmus tests are
    programs of C++ on relaxed atomics. Rejected: **herd7 and litmus7**
    of diy, a toolchain of OCaml and opam for one tool.
  - **The image is the C++ kit's up to GoogleTest, word for word**, so
    that BuildKit builds GCC once for the three, and adds, from the same
    snapshot of Debian, perf 7.3.4 and hwloc 2.16.0 of trixie-backports,
    by their exact versions alone, the archive's priority left as it is,
    and libpfm4 of trixie; and Google Benchmark 1.10.0, Apache-2.0, from
    its sources on GitHub, whose release has no file of its own, built by
    GCC with libpfm4, so that a measure counts the hardware's events too
    (the owner's). perf brings Debian's Python, which cg_annotate of
    Valgrind needs too. Rejected: **trixie's perf**, of the kernel 6.12;
    **hwloc with X**, Cairo and X11 for a tree the console draws.
  - **A lesson is the C++ kit's, with presets of the kit's own**:
    `clang`, `gcc`, `clang-tsan` and `gcc-tsan`, Debug, as the C++
    kit's, and `release` and `clang-release`, RelWithDebInfo, `-O2 -g`
    with the frame pointers kept, the builds a lesson measures, each of
    C++26 and C23, in `/tmp/cpu-build/` (the owner's: out of the lesson's
    folder, as the C++ kit's). Every preset links `build` in the
    lesson's folder to the lesson's builds, so that a command names a
    program by a path inside the folder it runs in,
    `./build/release/name`, and a record of perf or of Cachegrind,
    written as `build/name`, lies out of the lesson's files: the
    snapshot of «Проверить» names a link and does not follow it. A `build` of
    the lesson's own, as `cmake -B build` makes, is left as it is, and
    the configure warns that it is not linked. The
    check, `cmake -P` of the kit's script, runs `clang`, `clang-tsan`,
    `gcc-tsan` and `release`. Rejected: **a program built by g++ in the
    lesson's folder**, a binary the folder of the course keeps, which
    links no library; **the C++ kit's preset of Memcheck**, not the
    subject.
  - **A program runs by a command that starts it**: `perf stat`, `perf
    record`, `valgrind --tool=cachegrind` and `taskset -c`, its arguments
    after its path, none of which starts with `-`, the list being read
    so; a flag of Google Benchmark is given by a lesson's own `main`. A
    runner starts what it is named, as the C kit's valgrind and make do;
    the container bounds what it reaches. `lstopo-no-graphics -v` is not
    on the list: it writes the machine's DMI — its vendor, its model and
    its BIOS —, which would reach the model's provider with the output;
    `lscpu` gives the processor's model, which a lesson reads.
  - **The boundary widened by `aslr` and `perf`** (entry 44): ThreadSanitizer
    and gdb, as in the C++ kit, and Google Benchmark, which starts a
    measure with its addresses not randomized and warns where it cannot;
    perf, Benchmark's counters and a lesson's own `perf_event_open`
    count the user's mode of the container's own processes, as far as
    the learner's kernel opens them.
  - **clangd reads a source by its language**, C23 for C and C++26 for
    C++, by a setting of clangd's own that the start copies into the
    home, as a lesson may be of either; the C++ kit's fallback of
    `-std=c++26` gave a file of C clang's error that C takes no such
    standard.
  - **The presets keep CMake's warning of variables a project does not
    use quiet**, `warnings.unusedCli` false: every preset names the
    compilers of C++ and of C, and a lesson of C++ alone, measured on the
    model, read «Manually-specified variables were not used» in each
    workflow.
  - **Measured on 2026-12-21**, in the kit's container with gradus's
    flags, on the machine of entry 44's measure — an AMD Ryzen AI 9 365,
    Zen 5, 20 threads, two caches of the last level of 16 and 8 MB, one
    node of NUMA, Linux 7.2.15, `perf_event_paranoid` 2: two threads
    adding 10⁸ times each, relaxed, to two counters of one line took 11.2
    billion cycles and 41 million `cache-misses` by `perf stat`, a line
    apart 4.1 billion and 20 thousand, both pinned to CPU 0 4.0 billion;
    Google Benchmark counted the same by `--benchmark_perf_counters=`,
    the threads a measure starts among them, and, with no rule of `perf`,
    said it failed to open the counter and measured time alone, as perf
    said «No permission to enable cycles:u event»; Cachegrind counted 15
    thousand misses of D1 for the line shared, its model being one
    hierarchy for every thread; `perf record -g` alone failed, and with
    `--user-callchains` sampled the stacks; `perf annotate` put the cost
    of `lock addq` on the instruction after it. `objdump` named a
    function with `-C` by its name and its parameters; on x86-64 both
    compilers make a store of seq_cst `xchg`, a store of release and a
    load of acquire `mov`, and a fence of seq_cst `lock or` on the
    stack. GCC errs on `std::hardware_destructive_interference_size` in a
    header, `-Winterference-size` with warnings as errors, so the
    example aligns by a constant of its own; C23 with no extensions
    declares `sched_getcpu` only after `_GNU_SOURCE`. The kit's
    `prompt.md` says each as a fact. The example passes its check in 36
    seconds on 20 threads. The image is 4.3 GB on the disk; 13 minutes to
    build with the base in Docker and no cache, GCC 7 of them, and 94
    seconds with the steps up to GoogleTest in BuildKit's cache from the
    C++ kit's image; its build reaches snapshot.debian.org,
    sourceware.org, github.com, release-assets.githubusercontent.com,
    codeload.github.com, open-vsx.org and openvsx.eclipsecontent.org, as
    `tools/hostlog` found them. On the model, Claude Code 2.1.331 with
    `claude-opus-5-5`, a course on caches, MESI and false sharing: the
    tutor chose `cpu` in the goal, opened a lesson of a first measure by
    Google Benchmark with the kit's presets in one line, and checked its
    first task by `cmake --workflow --preset=release`, the measure run by
    `taskset -c 0` and its assembly read by `objdump`, `executed`. Not
    measured: arm64, a kernel at 3 and above, Docker Desktop.
  - **`ci: false` from the start**: its steps up to Valgrind are the C
    and C++ kits', which no stock runner of CI builds in its time (above,
    "Decided in the task of the C++ kit").
  - **The picture** (the owner's): two cores writing to neighbouring
    cells of one line of the cache of four, beside «CPU», in a gold of
    its own, #C08A1E; chosen from five drawn in Claude Artifacts.

  Decided in the task of the networks kit, on 2026-12-22 — by the owner,
  when the kit was planned, the language, where the captures come from,
  the category, the name and the picture; the rest by the agent, by
  measure in a container of the course's flags, widened by `namespaces`
  and `tun` (entry 44):
  - **The courses are computer networks**: the models of OSI and TCP/IP,
    addresses and subnets, routing, ARP, UDP and TCP — the handshake, the
    window, retransmissions, congestion control —, DNS, HTTP, TLS and
    sockets. The learner's programs are Python, with the Python kit's
    toolchain (the owner's); its category is a new one, «Networks»,
    `networks` (the owner's), its name Networks, its id `networks`. The
    captures are the lessons' own, made in their networks: the image
    holds none (the owner's). Rejected: **Go** and **C** as the language
    of the lessons — Go has no library of packets of scapy's reach, and
    C's image is the C kit's GCC, `ci: false`; **captures of others**,
    each of its own licence and host of the build.
  - **The image is the Python kit's up to Ruff, word for word**, then
    scapy 2.8.0, GPL-2.0, PyPI's wheel by sha256, and the tools of a
    network, Debian's from the snapshot of the Linux kit by exact
    versions: iproute2, iputils, traceroute, mtr, tcpdump, tshark,
    termshark, nftables, iptables, conntrack, ethtool, dig, dnsmasq,
    openssl, netcat, socat, iperf3, nmap and BIRD 2. The system's resolver
    reads `/etc/hosts` alone, by `hosts: files` of `nsswitch.conf`.
    Rejected: **FRR**, which wants groups of its own and `/var/tmp`, and
    **nginx**, whose workers take a uid the lab has not: Python's servers
    and dnsmasq serve a lesson, BIRD routes.
  - **netlab, a library of the kit in Python**, makes a lesson's network:
    a lab is `unshare -Urn` holding a user namespace and a network, a host
    `unshare -n` inside it, a link a veth pair, a switch a host with a
    bridge; a program runs on a host by `nsenter -U -n
    --preserve-credentials`, so that the process that makes the lab, a
    test of pytest, changes no namespace of its own, and every process of
    the lab stays in its process group, which the limit of time of a
    command ends; closing, the lab ends every process of its networks, a
    daemon that left the group among them, so a server of a lesson runs
    in the foreground — dnsmasq by `--no-daemon`, as a lab gives it no
    group to change to. Captures by tcpdump `-Z root --immediate-mode`.
    The model's list reaches a lab through `python`, a script or a test of
    the lesson, and reads its captures by `tshark -r`, `tcpdump -r` and
    `capinfos`, `-r` last of their flags so that the capture is a path
    inside the folder, with long flags or flags of no value, since a flag
    of theirs whose value is apart is not on a list. Rejected: **a lab
    left between commands**, re-entered by a pid, which would need
    `nsenter` on the list, a door to any program; **`os.unshare` in the
    test's own process**, which a thread of pytest's makes fail.
  - **Measured on 2026-12-22**, in the dev container — Linux 7.2.15,
    x86-64, Docker 29.10.1 in Docker, no AppArmor —, the learner's uid
    in a lab: hosts, veth, routes across a host as a router, ping,
    arping, tracepath, traceroute, mtr, tcpdump and tshark live and from
    a file, `tc netem` — a delay of 50 ms in each ping —, nftables of
    filter and NAT, iptables, conntrack, a TUN by `ip tuntap`, scapy's
    `sr1`, packet sockets, dnsmasq answering `dig @`, TLS of a
    certificate authority of the lesson read in clear by tshark from
    `SSLKEYLOGFILE`, iperf3 at about 60 Gbit/s on a veth, nmap's scans of
    connect and of SYN, BIRD 2 putting a route in the kernel, IPv6 of a
    local prefix. Not: the container's `/proc/sys` is read-only in every
    network, so a sysctl is never written; IPv4 forwards in every host as
    the machine does, on with Docker, IPv6 forwards nowhere; TCP's
    congestion control is cubic or, by a socket, reno; `ip netns` mounts;
    tcpdump as root of a lab drops to its own user, of no uid there, but
    by `-Z root`; with no `--preserve-credentials` nsenter fails on
    `setgroups`. `/etc/resolv.conf` is Docker's, read-only, its servers
    out of any lab: with DNS in `nsswitch.conf`, a host of a route by
    default waited 5 seconds on a name, Python's `HTTPServer` among them.
    A lab outlives the `docker exec` that made it, unless its group is
    ended. The example passes its three tests in 1.4 seconds. The image is
    2.4 GB on the disk; 79 seconds to build with the base in Docker and
    no cache, about 55 MB downloaded more than the Python kit's image,
    whose card says about 500 MB with the base; its build reaches
    github.com, release-assets.githubusercontent.com,
    files.pythonhosted.org, open-vsx.org, openvsx.eclipsecontent.org and
    snapshot.debian.org, as `tools/hostlog` found them. On the model,
    Claude Code 2.1.331 with `claude-opus-5-5`, a course on TCP from
    inside: the tutor chose `networks` in the goal, opened a lesson of a
    lab — two hosts, then a router between two subnets — on netlab, and
    checked its three tasks by `python -m pytest` and `python stand.py`
    in the container, `executed`. Not measured: arm64, Ubuntu's AppArmor,
    Docker Desktop.
  - **The example skips its tests of a lab where the machine refuses a
    user namespace**, by `netlab.available()`, its test of the loopback
    passing everywhere: a machine of Ubuntu whose AppArmor keeps them from
    a container has the loopback alone (entry 44, "The cost"). On such a
    runner of CI the kit's job passes with no lab run, which the log of
    its example says, «1 passed, 2 skipped». The runner CI uses has since run
    the example whole.
  - **The picture** (the owner's): three hosts joined as a triangle,
    beside «Networks», in a violet of its own, #9457D6; chosen from five
    drawn in Claude Artifacts.

  Decided in the task of the compilers kit, on 2026-12-22 — by the owner,
  when the kit was planned, the language, the ready projects, the machine
  of the assembly, the category and the picture; the rest by the agent, by
  measure in a container of the course's flags, widened by `aslr`:
  - **The courses make a compiler of a small language**, from its source
    text to a program that runs: lexing, parsing, the syntax tree, names
    and types, an IR in SSA, optimizations, code generation, the
    allocation of registers, the calling convention and a runtime. The
    learner goes all by hand, on a ready backend, or mixing both, as the
    request and the goal confirmed say; the source language is the
    tutor's choice by the goal. The compiler is written in C++26 or C23,
    with the C++ kit's toolchain (the owner's); the ready projects are
    LLVM, QBE, Bison and Flex (the owner's); the assembly written by hand
    is that of the learner's machine, x86-64 or AArch64, by `uname -m`,
    with no emulator (the owner's); its category is a new one,
    «Compilers», `compilers` (the owner's), its name Compilers, its id
    `compilers`. Rejected: **Python with llvmlite**, lighter and built by
    CI, but with no pass of LLVM's own and no C++ API of LLVM; **Rust with
    Cranelift**, a third toolchain and crates the container cannot
    download, to be vendored in the image; **MLIR**, about 0.5 GB of
    headers and libraries more, for compilers of domains of their own
    rather than the stages above; **libgccjit**, a second build of GCC with
    `--enable-host-shared` and the language jit, the C kit's step not
    shared; **ANTLR**, its tool on a runtime of Java; **Tree-sitter**,
    which parses for editors and makes no code; **one target, x86-64,
    everywhere**, by qemu-user, Debian's 465 MB for every machine, with a
    cross binutils and a C library of x86-64 for an arm64; **the code of
    Crafting Interpreters, chibicc or Kaleidoscope in the image**, which a
    lesson writes itself and the tutor knows; **extensions of the IDE for
    LLVM's IR, QBE's language, Bison and Flex**, publishers of Open VSX of
    a few thousand downloads, left to the owner.
  - **The image takes the C kit's steps up to GCC word for word**, so that
    GCC, the longest step, is built once for the C, C++, CPU and compilers
    kits, and then a step of Clang of its own, which keeps from LLVM's
    release, beside the C++ kit's programs of Clang, LLVM's headers, its
    static libraries of every target, llvm-config, llc, opt, lli, llvm-as
    and llvm-dis, so that the archive of 1.2 GB is downloaded once; gdb,
    Valgrind, Clang on libstdc++, CMake, Ninja and GoogleTest follow, as
    the C++ kit's, word for word; Bison 3.8.2, Flex 2.6.4 and zlib, zstd
    and libxml2, which LLVM's libraries link against, from Debian's
    snapshot; QBE 1.3, MIT, from c9x.me by sha256, built by GCC. Rejected:
    **the C++ kit's steps word for word up to GoogleTest, LLVM's libraries
    in a step after them**, which would download the archive twice for a
    learner of this kit alone; **lld, llvm-mc and llvm-objdump**, some
    320 MB, whose work GNU ld, as and objdump do.
  - **LLVM is linked by llvm-config**, through the kit's
    `lesson_link_llvm`: the release has no `libLLVM.so`, and its package of
    CMake fails `find_package(LLVM)` unless every one of the release's 75
    programs lies beside it. A target linked so is built with no RTTI, as
    LLVM is; UndefinedBehaviorSanitizer leaves out its check of a dynamic
    type then, with both compilers.
  - **A lesson's programs are tests of CTest**, by the kit's
    `lesson_add_programs` and `program.cmake`: the lesson's compiler
    compiles each `tests/name.ext` as `compiler source -o file`, the file
    of the kind the lesson names — the machine's assembly, QBE's language,
    LLVM's IR, an object or C —, qbe, clang or cc makes a program of it,
    linked with the lesson's runtime, and its standard output and its
    status are compared with `name.expected` and `name.status`; a
    `name.error` makes it a test of a program the compiler rejects. The
    test's output shows what the compiler wrote, which `ctest -V` gives the
    model: the lesson's compiler is no program of the list, and runs so,
    or under valgrind with paths alone after it. Rejected: **LLVM's lit and
    FileCheck**, which the release does not hold and which need Python,
    which the image has not; **a runner of the kit's own on the list**,
    which would run a program of the lesson as valgrind does already,
    without what CTest compares. The compiler and its program write at
    most 16 MiB a file, by `ulimit -f`, and their output is read from
    files, cut at 16 KB, so that a program gone wrong fills neither the
    container's `/tmp` nor the model's context.
  - **The list** holds clang's `-Xclang -disable-O0-optnone`: Clang's `-O0`
    marks each function `optnone`, which opt passes by, and IR Clang writes
    for opt is the model's example of what a construct becomes; no other
    flag follows `-Xclang` on the list. gdb is not on it: its `-ex` runs
    any command.
  - **Measured on 2026-12-22**, in the dev container — Linux 7.2.15,
    x86-64, Docker 29.10.1 in Docker —, in a container of the course's
    flags and the learner's uid: the example passes its 13 tests — five
    of GoogleTest and four programs for each of its two compilers — under
    `clang` and `gcc` in 8.8 seconds on 4 cores, calc_llvm, 46 MB under
    the sanitizers, built and linked in about 2 seconds. A program the
    compiler writes as QBE's language, as LLVM's IR, as C or as assembly
    of absolute addresses with `-no-pie` is made and run; a program that
    writes other than expected fails its test, showing both. The assembly
    calc_asm writes for AArch64 is assembled by Clang for
    aarch64-linux-gnu; it was not run, the machine having no emulator of
    arm64. The image is 5.3 GB on the disk; 13½ minutes to build with no
    cache on 20 threads, 6¾ from BuildKit's cache of GCC; about 2 GB
    downloaded with the base; its build reaches snapshot.debian.org,
    sourceware.org, github.com, release-assets.githubusercontent.com,
    c9x.me, open-vsx.org and openvsx.eclipsecontent.org, as
    `tools/hostlog` found them, the base already in Docker. On the model,
    Claude Code 2.1.331 with `claude-opus-5-5`, a course of a compiler of
    a small language of its own from scratch, by hand to x86-64 and then
    on LLVM: the tutor chose `compilers` in the goal, built a route of 20
    nodes, opened a lesson of the project — CMake through the kit's
    presets, a test of GoogleTest that fails — and checked its two tasks
    by the kit's check, `executed`; a second lesson, the grammar in EBNF,
    opened. The first call of the lesson found no tool of gradus's and was
    asked again; the calls before and after it found them. Not measured:
    arm64, Docker Desktop.
  - **The picture** (the owner's): a node and its children, as the syntax
    tree of an expression, beside «Compilers», in a pink of its own,
    #D9467A; chosen from five drawn in Claude Artifacts.

- **The loose coupling is proved three ways**:
  - the commit of a new kit changes only its folder and the documents of
    the plan;
  - a test with Docker builds the image of a kit, starts its container
    and runs its example's command, in the dev container and in CI: for
    the kit of the tests and the reference on a change of gradus's code,
    for each other kit on a change of its folder (above, "Decided in the
    task of the kits in CI");
  - the tests hold a kit of their own, from `testdata`, which goes the
    whole way: the registry, the API, the choice in the goal, the commands.

**Why.**

- **A folder as the contract**: a kit's parts are files already — its
  prompt, its commands, its description, its picture, its image —, and
  they lie in different folders today only because there was one kit
  (entry 36). One folder is read whole, checked whole, and added by one
  commit that changes nothing else.
- **The image wholly the kit's**: a subject needs what it needs — a
  server of a database, a canvas to draw on, a shell alone —, and a frame
  gradus imposed would be the one subject it was drawn for. The boundary
  does not need the image's help: no network, no capability, a read-only
  root and the learner's uid are flags of the container, and with no
  network an IDE's telemetry has nowhere to go while a course works.
- **The description in the build**: what an image holds only the kit
  knows; a diagram gradus draws from marks of the `Dockerfile` would make
  every kit mark its `Dockerfile` for gradus, and would show only what the
  marks can say.
- **A volume for each kit**: two kits share no cache, and a kit's cache can
  leave with its image.
- **The example in `teacher.yaml`**: it runs through the list it is
  checked by, as the model's `run` does; `kit.yaml` holds the page's words
  and the facts of the kit, not commands (entry 36).
- **A kit with no command**: a subject whose work is not run — a drawing,
  an essay — is judged by reading, and a kit made to carry a command it
  does not need would bring a tool of its own for nothing.
- **The versions of a kit its own**: the dev container's Go builds gradus;
  a kit's Go is what a learner learns in. Held together, the kit could not
  move apart from gradus's toolchain, and a kit of another language has no
  dev container's version to be held to.

**Rejected.**

- **The image put together from gradus's head and tail and the kit's
  steps**, the owner's first choice of the same day: every kit would be
  code-server on gradus's base, no kit could start from PostgreSQL's image
  or bring another interface, and gradus would bring what the owner wants
  it not to.
- **gradus's diagram «Среда» for every kit**, from the marks `# step:` and
  `# layer:` of its `Dockerfile` (entry 36): see "Why". **The description
  in Markdown alone**: a block of SVG is a picture that knows neither the
  theme of the interface nor the width of the window, and today's diagram,
  HTML and CSS with the interface's colours in both themes, could not be
  kept. **In HTML alone**: a description of a few lines would need a
  document of its own. **A script in the HTML**: a description has nothing
  to run.
- **The pins as gradus's contract**, checked by gradus in any kit: they are
  a rule of this repository, and a kit the learner writes is not held to
  it.
- **The IDE brought by gradus into any image**, a folder mounted at the
  container's start, as VS Code's Dev Containers bring their server: the
  same — the IDE is the kit's choice.
- **A registry of kits in code**, a list in Go of what each kit is: a new
  kit would change it, which this entry rules out.
- **One volume of the cache for every kit**, as it is today: the kits
  would share its paths, and no kit's cache could be removed alone.
- **The check that the image's Go is the dev container's, kept for Go**:
  the `justfile` would name a kit; **made a field of the kit**: a field of
  the contract for one kit.
- **The command of the example in `kit.yaml`** or **in a file of
  `example/`**: see "Why"; one more format for one line.
- **A command for every kit**: see "Why".
- **Toolchains from Debian's archive**: they lag behind their vendors'
  releases, and the owner chose them fresh.
- **The paragraph of a lesson's page in each kit's `prompt.md`**: each kit
  would say the same of a tool of gradus's.
- **The tiles of «Наборы» drawn by hand for each kit**: the commit of a kit
  would change the board.
- **The catalogue of entry 8**, with a launcher and a reverse proxy, stays
  rejected: a kit is a folder, and its container is started as a course's
  is.

**Deferred by the owner; decided since by entry 45** (2026-12-22). **Kits
written by the learner, or by the model
at the learner's request**, lying outside the binary: an epic of its own,
after this one, which decides first how. One way it must have: the learner
describes in a dialog with the model what they want to learn, and the
model writes the kit for them. Their place on the learner's disk, what
gradus trusts in a kit it did not ship, and how one is checked before it
is built, are not designed yet; the contract of this entry is the one such
a kit is read by.

**Not decided here.** The exact shape of `container`: decided above, in
the task of the kit's container, 2026-12-16. What becomes of the course's container when a later goal
names another kit; how gradus enforces the limit of time and the mode of
the files a command writes in an image that may have no `timeout` or no
shell; how a container lives whose image starts nothing that lasts: decided
above, in the planning of the task of the kit's image, 2026-12-16. How the
page of a kit and its board, `Kit.dc.html`, draw a description of the
kit's own in place of the diagram (for the task of «Наборы»; decided
above, 2026-12-16). The removal of a kit's old images, and of the volume
of the cache of one uid that this entry leaves unused: decided above, in
the task of the old images, 2026-12-16. The images and the volume of a kit
the binary no longer has, which no build of it removes: decided above, in
the task of the kits that are no more, 2026-12-23. A kit's own colours on
its page (entry 36).

**Amended by entry 45** (2026-12-22): a kit may lie outside the binary, the
learner's own, of this same contract, its id in gradus begun with `own-`,
which no kit of the binary has; it is built, run and told to the model only
once the learner confirms its files, and gradus runs its example after its
build. A fault of an own kit stops neither gradus nor the other kits. In the
tag of its image and in the name of the volume of its cache its id is followed
by the home of its folder (entry 45, "Settled in the task of the deletion").

## 42. The tokens of a call are in the journal, and the lesson shows those it took — Accepted

Decided by the owner on 2026-12-17, by a remark on the live gradus: the
learner sees nowhere what a lesson costs. Four places were drawn in Claude
Artifacts on the lesson's screen; the owner chose the top line of the
lesson, beside the menu of its areas, with what the number is made of
under the pointer, and answered, in the planning of the task, what is
counted, which calls are the lesson's, what is shown with no count, and
that this entry is written. It amends entries 29 and 30, the data of
`call.ended`, and decides what entry 33 left open on the size of a call.

**Decision.**

- **Each provider reports the tokens of a call**, as an event of its own,
  `Usage`, of four counts: the input that no cache held, the input read
  from the provider's cache, the input written to it, and the output, its
  thinking among it. An API adapter gives one for each request of its loop,
  from the response, even one whose stream is cut off: Anthropic's `usage`
  of `message_start`, taken over by `message_delta`'s; the
  OpenAI-compatible format's last chunk, which gradus asks for by
  `stream_options.include_usage`, its input holding
  `prompt_tokens_details.cached_tokens` — a server that refuses the field
  is asked again without it, and from then on not asked. An engine gives
  what it says at the call's end: Claude Code the tokens of each model in
  its result, `modelUsage`, added up — it may call a model of its own
  besides the one it names —, or its `usage` where a version gives no
  such list; Codex the `usage` of `turn.completed`, its input holding the
  cache read and written. A call an engine did not end — gradus stopped
  it, or the engine fell — has no count. A provider that says nothing
  gives nothing.
- **The journal keeps them with the call**: `call.ended` gains `usage`,
  `{"input", "output", "cache_read", "cache_write"}`, the events of the
  call added up, however the call ended; with none reported there is no
  field. The journal is only appended to (entry 37): no entry is written
  for the tokens alone, and none is changed.
- **The tokens of a lesson are a projection** of the journal, read with
  the route: those of the call that opened the open lesson, and of every
  call after it — the lesson is open as the journal ends, so it has been
  since —, each by what called it: the learner's check, «Проверить»; the
  learner's skip, «Пропустить»; and the chat, a message or the answer to a
  widget. A call before the lesson is not the lesson's; one under way is
  not counted until it ends.
- **What is counted**: the input not read from the cache, the input
  written to it and the output. The cache read, an order larger with
  Claude Code, which reads its own prompt from it on every call, is shown
  apart, not added.
- **Where**: in the lesson's top line, before the menu of its areas, an
  outlined pill as high as the menu's groups — a mark of a token, the
  number short, in the language of the interface («8,7 тыс.», "8.7K"), and,
  once the lesson has two calls counted, what the latest added («+3,1
  тыс.»). Under the pointer, or with the focus, a tip under it: the call
  that opened the lesson, the chat with the number of its answers, the
  checks with theirs, the skips when there were any, and in all, each
  exact; under them the cache read, «не в сумме», and how many calls the
  provider reported no tokens of, when there were any.
- **It grows with no reload**: the route is read again as each call ends,
  as the stream of the course says it (entry 29), and brings the number.
- **With no count**: while no call of the lesson was counted — a lesson
  of an earlier gradus, a provider that reports none — there is no number;
  with some counted, the number is theirs and the tip says how many calls
  had no count.
- **The mockup**: `Lesson.dc.html` and the seven boards of the IDE's
  states draw the pill; `Lesson.dc.html` its tip under the pointer. The
  tutor of the comparison of the screens reports the tokens of each of its
  answers, so that gradus draws the number the boards do.

**Why.**

- The owner's remark: a learner who pays for the model by the token, or
  by a share of a subscription, wants to see what a lesson costs, and
  which part of it — the tutor's own words, the questions, the checks.
- The journal is the source of truth (entry 28): the number of a lesson,
  as any state, is rebuilt from it, and an earlier lesson's could be
  rebuilt the same way.
- Without the cache read the number is the work the call did; with it, a
  call of Claude Code that says one word counts tens of thousands. Shown
  apart, it lets the learner put the two together and find the provider's
  count.

**Rejected.**

- **The line over the chat's field, beside the share of the
  subscription**: one more line of small words where the learner writes;
  the owner's choice.
- **A card on the tab of the tasks**, with a bar of the calls: out of sight
  while the chat or the IDE is in front.
- **A mark under each turn of the tutor**: many numbers where one is asked
  for, and none for the lesson.
- **The cache read in the number**: the number would be ten times the work
  of the call, and scare (the owner's choice).
- **A dash for a lesson with no count**: it says nothing the absence does
  not.
- **An entry of its own for the tokens**: they are part of how the call
  ended, and `call.ended` holds it.

**Not done.** Money, prices and a forecast of what a lesson will cost; a
limit that stops a lesson. The tokens of a closed lesson, of a whole
course, or of a call under way.

**Amended by the owner on 2026-12-17: the share of the subscription in the
pill.** The owner's remark on the live gradus: the line «Подписка: неделя —
93 %, сброс 20 дек. в 07:00» over the chat's field held a line all the time
and looked foreign. Three forms were drawn in Claude Artifacts, in the size
and the colours of the real top line, in both themes; the owner chose one.

- **The pill has two parts**: the tokens, then, past a thin line, a mark
  of a gauge and the share of the subscription used, as Claude Code
  reports it (entry 27) — the window nearest its limit, the largest share.
  The tip is one: the tokens' rows, then, under a line, «Подписка» and
  each window, that window first, its share and when it resets.
- **A limit reached** — the subscription refuses calls — draws the share
  and its mark in the colour of an error, and the tip says «Лимит
  исчерпан»; there are no thresholds of colour.
- **Either part stands alone**: a provider that reports no share has the
  tokens alone, as before; with the share and no tokens counted, the pill
  is the share alone.
- **The course's chat**, which has no top line of a lesson, has the same
  pill of the share alone in its header, before the link to the route, 44
  px high, as the menu of the course is.
- The line over the chat's field is gone.

**Rejected** (the owner's choice): a pill of its own for the share beside
the tokens' — two pills, wider; a ring of the share, its outline the gauge
— a form of its own, its number small; both windows' shares in the pill —
one number is asked for; the line over the chat's field, as it was.

## 43. The memory of a long course: the tutor's notes, its summaries of lessons and a search of the journal — Accepted

Decided by the owner on 2026-12-17, when the context of a long course was
planned, and on 2026-12-20, when this entry was planned: the tutor keeps
the course's memory and a summary of each lesson by its own tools, the
learner's words older than a few lessons leave the context for a search
of the journal, the summary is a field of `start_lesson`, one lesson
before the current one is given shortened, the memory holds 8,000
characters, and the route is left open. It amends entry 33: the context
of a call no longer grows with the length of the course.

**Measured**, in characters, on the owner's course of 2026-12-15 on Go,
eight lessons, by the journal: a lesson's tutor's words are 15 to 45
thousand, the learner's 0.03 to 2.4 thousand, the snapshots of
«Проверить» 25 to 104 thousand, the files of `write_file` 4 to 32
thousand; the opening, before the first lesson, about 10 thousand. As
entry 33 gives it, three lessons shortened before the current one are 60
to 150 thousand, the tutor's words most of it: on the 4th lesson the call
held 274 KB of conversation, about 100 thousand tokens, and entry 33's
estimate of 150 thousand characters for 30 lessons was passed at the
fourth. Past the three, a line of 300 to 700 characters a lesson and the
learner's words whole grow with no bound: 0.3 to 0.7 million characters
of lines at 1,000 lessons.

How others keep a long conversation, searched on 2026-12-17: a small
working window in the context, what is past compressed, the rest outside
and read on request. Anthropic's "Effective context engineering for AI
agents": the old history compressed and the agent's notes outside the
context. Letta (MemGPT): blocks of memory the agent edits by a tool and
that are always in the context, the whole conversation outside with a
search, the old compressed into a summary. AI tutors (CoLearn,
Intelli-Code, LOOM, MERIT): an explicit model of the learner — what is
mastered, the mistakes that stay —, not a log of the sessions. HiMem and
TiMem: a session folded into a summary, the summaries into knowledge.

**Decision.**

- **The context goes from what does not change to what does**, as the
  cache between calls of entry 33 orders it. Settled — the same, byte for
  byte, in every call until another lesson opens, in an engine's file of
  the system prompt:
  1. the system prompt: the teacher's, the route's and the kit's parts;
  2. the course's opening, whole, as entry 33 gives it: it never changes;
  3. the goal confirmed last before the current lesson, when it was
     confirmed in a lesson the context gives no more: its `draft_goal`,
     its result and its confirmation, whole, after the opening. A goal
     confirmed earlier and outside the lessons given is not given: the
     route leads to the last one, and the search finds the others.
     Which goal this is, as every part of the settled turns, is read from
     the journal as it stood at the current lesson's first entry. A draft
     confirmed later — the learner confirms, in the current lesson, a
     draft whose call lies in a lesson given as a line or not at all —
     changes no settled turn: the turn of its confirmation, in the
     current lesson, gives the draft's text with it, as the confirmation
     of a finish proposed in an older lesson gives the proposal's words
     (entry 34). Found by the review of this entry: as entry 33 gives the
     context, such a confirmation brings the draft into the settled turns
     in the middle of a lesson, and they are written to the cache again;
  4. **the course's memory**, as the journal held it at the current
     lesson's first entry;
  5. the lessons given as lines: the ten before the previous one, each
     as entry 33's line of an older lesson, with the tutor's summary of it
     in the line, and after it the learner's messages and answers in it.
     Before them a text of gradus's says how many lessons before them are
     not given and that the search finds them;
  6. the previous lesson, the one before the current lesson, shortened as
     entry 33 shortens a lesson: its raw evidence left out, the tutor's
     words and the other calls whole.

  Then, as before: the current lesson, whole; last, the route as it
  stands, the open lesson, the finish, the kit and today's date. The
  boundary of the settled turns stays the current lesson's first entry.
  The opening stands before the memory because it never changes, and a
  cache that matches the head of a text, as OpenAI's does, keeps more of
  it so; for Claude Code the settled part is one block, whatever its
  order.
- **A lesson older than the eleven before the current one is not given**:
  neither its line nor the learner's words in it. The route, with the
  last verdict on each node and its date, the memory and the summaries
  say what was learnt; the search finds the rest.
- **The course's memory** is the tutor's notes on the course, written by
  a tool of its own, `remember`: a key the model chooses and a text; a
  key set again takes the new text, an empty text removes the key. What
  the notes hold — who the learner is, what they asked for, the mistakes
  that stay, what was promised — and how they are keyed is the model's
  (entry 3). Each note is a call of the tool in the journal; the memory
  as it stands is a projection of the journal, as the route is, and no
  entry of a new type is written; the journal is only appended to. The
  tool is given from the opening on, the chat's tools beside it.
- **Its bound is 8,000 characters**, of all the notes' keys and texts
  together. A note that would pass it is refused, and the refusal says
  how many characters the memory holds, the bound, and the size of each
  note. The result of a note set says, as facts: how many characters of
  the 8,000 the memory holds, in how many notes, when it was changed
  before this, and that from the next lesson's opening on the memory is
  given at the head of the context with this change. The tool's
  description states what the memory is and where it is given, not what
  to keep in it.
- **Where the memory stands, and when a change reaches it.** The memory
  is given among the settled turns, as it stood at the current lesson's
  first entry, one note a line, as JSON, with its key, its text and the
  time it was set; once a lesson opened — before the first lesson the
  whole conversation is the current one, and its calls of `remember`
  are in it. A note set in the middle of a lesson is seen at once: its
  call, with its input and its result, is one of the current lesson's
  turns, which every call writes to the cache anyway. The memory among
  the settled turns takes it in when the next lesson opens, when the
  settled turns change and are written to the cache in any case. So a
  change of the memory costs no write of the settled turns: on the
  owner's course such a write is about 100 thousand tokens. A note set
  in the same call before the `start_lesson` that opens the next lesson
  is in the memory of that lesson; one set after it, in its turns.
- **The summary of a lesson** is a field of `start_lesson`, `previous`:
  the tutor's summary of the lesson the new one follows, 2,000
  characters at most, by the schema. It is written when that lesson
  stops being the current one, while the context still gives it whole,
  however it closed — right, skipped, replaced by this one, closed by a
  change of the route —, and it takes no call of the 8 of entry 27. The
  projection of the lessons gives it to the lesson it summarises, and
  that lesson's line holds it, `summary`. A lesson with none — the model
  wrote none, or the course began before this entry — has its line of
  gradus's alone, as entry 33 gives it. The last lesson of a course needs
  none: it is the current one. In the previous lesson, given shortened,
  the `previous` of its own `start_lesson` is left out, a mark of
  gradus's in its place: the line of the lesson it summarises holds it.
- **The search of the journal** is a tool that only reads,
  `search_journal`, given with `remember`, on the whole journal, in one
  of three ways:
  - by a text: a substring, its case ignored, in the learner's words,
    the tutor's words and the inputs of the calls of tools; up to 20
    matches, the newest first, each with its lesson, its entry, its
    time, who wrote it and 150 characters on each side; 6,000 characters
    at most, and how many matches more there are;
  - by a node: the lessons of the node, the newest first, up to 20, each
    as its line with its summary;
  - a lesson whole: as a shortened lesson gives it — its raw evidence
    left out, the tutor's words, the learner's and the calls whole —, in
    pages of 20,000 characters, `page` naming one.

  Its result is given whole in the current lesson; in the previous one,
  shortened, a mark of gradus's takes its place, as it does for
  `read_file`. The output of an old run and the text of an old file are
  raw evidence, which the search does not give: the workspace holds the
  files, and the old outputs stay where entry 33, "Not decided here",
  leaves them.
- **The learner's words** — their messages and answers to the widgets —
  are given in the current lesson, in the previous one and in the ten
  given as lines, in their order. Older ones are not given; the search
  finds them, and a wish said once and for good the tutor keeps in the
  memory. This replaces entry 33's "The learner's words are given whole
  in every lesson".
- **A course begun before this entry** has no memory and no summary.
  Its first call after the update gets the layers above: its lines with
  no `summary`, and in the place of the memory a text of gradus's that
  says, as a fact, that the memory holds no note and that the search
  finds the learner's words of the lessons not given. Its lessons past
  the eleven are not given, as any course's are.
- **The bound** holds what is given whatever the course's length: the
  context of a call, but for the current lesson and the route — the
  current lesson grows with itself, not with the course, and the route is
  left open below —, is 100,000 characters at most, the learner's words
  counted in it now that their lessons are bounded. Held by a test of
  `internal/tutor` on a synthetic course of lessons the size of entry
  33's probe, its memory full, each lesson summarised to the full 2,000,
  the learner's messages of a usual size, the route of 30 nodes: the
  course of 12 lessons, of 100 and of 1,000 is each within the bound, and
  that of 1,000 is given in at most 2,000 characters more than that of
  12 — the ids of the lessons are longer. The exact number is set when it
  is built, as entry 33's was. By estimate, not measured: on the owner's
  course, its heaviest lesson the previous one, about 125 thousand — the
  system prompt and the tools 15, the opening 10, the memory 8, ten lines
  with their summaries and the learner's words 37, the previous lesson up
  to 55 —, the same at the 12th lesson and at the 1,000th.

**Why.**

- The memory by its own tool and the summary in `start_lesson`: a wish
  of the learner, or a mistake that stays, is said in the middle of a
  lesson, so the memory takes a call when it is said; the summary has
  one moment, when its lesson stops being the current one, and
  `start_lesson` is that moment, whatever closed the lesson.
- Notes by keys rather than one text: a change of the memory is the
  note changed, not up to 8,000 characters written again by the model at
  each change, slowly and paid as output; the keys are the model's own.
- The memory at the head of the settled turns, as of the lesson's
  opening: the head is read from the cache by every call of the lesson,
  and changes only when another lesson opens. Rebuilt on each call it
  would change the settled turns with each note, and Claude Code, which
  keeps only its system prompt from one call to the next (entry 33), would
  write them all again.
- One lesson shortened, not three: the next lesson builds on the one
  before, whose explanations stay at hand; past it, the tutor's own
  summary says what it taught, at 2,000 characters against 15 to 45
  thousand of its words.
- Ten lines with summaries, then none: what was learnt long ago the
  route says, with its verdicts and their dates (entry 11); a line for
  every lesson is the growth this entry removes.
- The learner's words in the window and the memory: they are «со слов»
  (entry 29), and a wish said once holds for the course; the memory keeps
  it, and the search finds what the memory did not.
- The search by text, by node and by lesson: the three ways the tutor
  looks back — a word the learner said, what was done on a topic, a
  lesson as it went —, in the journal gradus already reads, with no new
  dependency.

**Rejected.**

- **The whole journal in the context**: entry 33, "Measured".
- **The learner's words whole in every lesson**, as entry 33 gave them:
  they grow with the course, without a bound.
- **The memory rebuilt into the settled turns on every call**: each note
  set in the middle of a lesson would write the settled turns to the
  cache again, about 100 thousand tokens on the owner's 4th lesson.
- **The memory in the tail, after the current lesson**: always up to
  date, but written to the cache by every call, about 2.7 thousand
  tokens at its bound, and a change is seen at once in the lesson's turns
  anyway.
- **The memory as one text, written whole by each change**: up to 8,000
  characters of the model's output for one note.
- **The summary as a field of `give_verdict`**: a lesson skipped,
  replaced or closed by a change of the route has none (entry 33).
- **The summary by a tool of its own**: one more call of the 8 of entry
  27, at a moment the model may pass over.
- **The summaries as notes of the memory**: they would share its bound,
  and stand at its head rather than at their lessons.
- **Three lessons shortened, as entry 33 gave them, or none**: three are
  60 to 150 thousand characters of the tutor's words; none leaves the
  next lesson with only a summary of the one it builds on.
- **A call of the model of its own to compress the course**: a new
  trigger of a call (entry 7).
- **A vector database for the search**: a new dependency, for a journal
  a substring search reads.

**Not decided here.**

- **The route of a long course** is given whole, as entry 32 gives it: a
  node is 150 to 250 characters, and a route of hundreds of nodes is up to
  100 thousand. It grows with the graph the model builds, not with the
  count of lessons, so the bound leaves it out. Return when a course's
  route passes about 30,000 characters: nodes long mastered could be
  given shorter (`docs/DESIGN.md`, "Open questions").
- **The growth within one lesson**: each «Проверить» of the current
  lesson is given with its snapshot whole; the owner's 3rd lesson held
  104 thousand characters of snapshots, its 4th, the current one of the
  call the cache between calls measured, 55 thousand. It does not grow
  with the course (`docs/DESIGN.md`, "Open questions").

**Decided since by the agent on the owner's behalf, on 2026-12-20, when it
was built; awaits the owner's reading:**

- **The bound, measured** by the test the entry names, its lessons' paths
  about 90 characters long: the context but the current lesson and the
  route — the system prompt, the tools and the settled turns — is 81.0
  thousand characters at 12 lessons, 78.5 thousand at 100 and 80.1
  thousand at 1,000, while the journal of 1,000 lessons holds 67 million
  bytes. The bound stays 100,000 and the growth 2,000: the lessons the
  test closes otherwise — skipped, replaced, closed by the route — weigh
  more than the longer ids, and the course of 1,000 is given in 0.9
  thousand less than that of 12.
- **`remember`**: a key of 100 characters at most, not blank; a text of
  8,000 at most, which may be empty. An empty text for a key the memory
  does not hold is refused, as a note past the bound is, and the refusal
  says what the memory holds. The notes are in the order they were set, a
  key set again last, each with the time of its result's entry.
- **The memory and the goal of the settled turns** are read from the
  entries before the current lesson's first entry — the memory from the
  calls of `remember` before it, wherever their results lie, since an
  engine may write the results of one message's calls after them all —:
  a draft of the goal in a lesson given as a line is given there when
  that part of the journal holds its confirmation. The goal after the opening is given when the
  confirmation of the goal confirmed last then lies in a lesson not given:
  its draft with its result, unless the opening holds it, then the
  confirmation. Any confirmation the context gives of a draft whose call
  it does not give — in the current lesson, or in a lesson given as a line
  of a draft in a lesson not given — gives the draft's input with it, as
  the confirmation of a finish gives the proposal's words.
- **The text before the lines** that counts the lessons not given opens
  the first line's legend, the same turn. An entry of a lesson not given
  is read all the same: one gradus cannot read fails the call, as it does
  wherever it lies.
- **The search**: one of `text`, `node` and `lesson` a call, `page` only
  with `lesson`, the schema's own; JSON Schema's `integer` with
  `minimum` is now among the keywords gradus reads, for `page`. By a text,
  one match an entry, its first place, each a line of JSON; the learner's
  answers are read in the words of their widget, the inputs of the calls
  without the content of `write_file` and the `html` of `show_page`, and
  the search's own calls are not read. By a node, the lessons' lines as
  the context gives them, the current lesson's among them. A lesson, one
  turn a line of JSON, a page ending between two turns, a turn longer than
  a page cut at its end with a mark of gradus's.
- **Where the search lives**: in `internal/tutor`, beside the context, since
  it tells a lesson and its line as the context does; `internal/toolset`
  takes the tools a caller adds and gives them after `remember`, in gradus
  and in `gradus mcp` alike.
- **The probe**, on Claude Code with gradus's flags, a course of seven
  lessons on Go through gradus's HTTP API, a wish of the learner or a
  mistake in most of them. The tutor kept the wishes by `remember` when
  they were said — examples on bank accounts, steps of two or three lines
  — and followed them in the lessons after; it kept a mistake made twice,
  `wg.Add` inside the goroutine, once it found the first by
  `search_journal`, a lesson whole, and wrote in the sixth lesson's steps
  to call `wg.Add` before `go` and run `go vet`. Asked in the seventh what
  it remembered, it named both wishes, that mistake, and the self-deadlock
  on a `Mutex` of the second lesson, given then as a line with its
  summary. It wrote `previous` from the third lesson on, not when it
  opened the second. The settled turns were 6.6 to 19.3 thousand
  characters, the system prompt 12.5 and the tools 13.6 thousand, against
  274 KB of conversation on the owner's 4th lesson before.

## 44. A kit may widen its container's boundary by namespaces of its own, and every course's container has a limit of processes and memory — Accepted

Decided by the owner on 2026-12-21, when this entry was planned, from the
measure below: a kit widens its boundary by user namespaces inside its
container, not by capabilities; every course's container, of any kit, has
a limit of 4,096 processes and of three quarters of the memory Docker has,
with no swap; and a kit whose boundary is wider is said so in gradus's own
words, on its page and on the card of its build. The owner allowed a wider
boundary for the course on networks on 2026-12-20. The rest is the
agent's, by measure. It amends entries 35 and 41: the boundary of the
course's container is no longer the same for every kit, and it has limits
of processes and memory it did not have. It decides the row of the debt on
the container's limits; the code is a task of its own.
Amended on 2026-12-21, in the task of ThreadSanitizer: `aslr`, a name
more, by which a process turns off the randomization of its own addresses
(below, "Decided in the task of ThreadSanitizer"). Amended on 2026-12-21,
in the task of the hardware's counters: `perf`, a name more, by which a
process counts the events of the hardware of the container's own
processes (below, "Decided in the task of the hardware's counters").
Amended on 2026-12-23: a container starts only on a Docker that holds its
limits (below, "Decided in the task of the limits that hold"). Amended on
2026-12-23 too: how Docker's profile is compared and raised, and what is said
where the `docker` program does not see it (below, "Decided in the task of the
profile's version").

**Measured on 2026-12-21**, in the dev container: Docker 29.10.1 in
Docker, cgroup v2, Docker's default seccomp, no AppArmor; the machine's
Linux 7.2.15, x86-64, 20 threads of CPU and 95 GB of memory, Yama's
`ptrace_scope` 1, `perf_event_paranoid` 2. The image was the Linux kit's,
with tcpdump 4.99.5, iproute2 6.15.0, iputils 20240905, nftables and
stress-ng 0.19.02 added from its snapshot of Debian, started with the
course's container's flags — `--network none`, `--user 1000:1000`,
`--cap-drop ALL`, `no-new-privileges`, a read-only root —, and one change
at a time, each probe run as the learner's uid by `docker exec`:

- **As today**: `ping 127.0.0.1` works, by the ICMP sockets Docker's
  `ping_group_range` gives any uid; a raw or a packet socket, `tcpdump`,
  `ip link add` of a veth or a bridge, `ip addr add`, `tc qdisc` and `nft`
  are refused; `ip netns add` meets the read-only root; `unshare`, with a
  user namespace or not, is refused by Docker's seccomp.
- **`--cap-add NET_RAW --cap-add NET_ADMIN`**: the two are in the bounding
  set alone, `CapBnd` `0x3000`, `CapEff` and `CapAmb` 0: a process of the
  learner's uid has neither, and Docker sets no ambient capability.
  Everything refused as today. `SYS_PTRACE` and `PERFMON` the same.
- **The same with file capabilities and no `no-new-privileges`**: `tcpdump`
  and `tc`, given `setcap` in the image, work; `ip`, given it too, does
  not, since iproute2 drops its capabilities when its user is not root; a
  program of the learner's has none. With `no-new-privileges` kept, file
  capabilities are ignored.
- **Root by `docker exec --user 0`, with the two capabilities**: veth,
  bridges, addresses and `tc netem` on the container's own interfaces
  work; one network namespace, so one host.
- **A profile of seccomp that allows `unshare`, `setns` and `clone` with
  the flags of namespaces**, no capability, `no-new-privileges` kept:
  `unshare -Urn` makes a user namespace and a network namespace, in which
  the learner's uid is root of that network alone: `ip link set lo up`,
  veth, a bridge, addresses, `tc netem` — a delay of 30 ms each way made a
  ping of 60 ms —, `tcpdump -Z root`, raw and packet sockets, `nft add
  table`, and a TUN made by `ip tuntap` once the container has
  `/dev/net/tun`. Several hosts in one container: a network namespace more
  by `unshare -n` inside the first, a veth between them moved by `ip link
  set … netns`, each side reached by `nsenter -n`; a ping crosses it. A
  file written inside is root's there and the learner's uid outside. The
  container's own loopback, its root and the machine's network are as
  they were. `clone3` left as Docker's profile has it, refused, glibc and
  `unshare` work. With `mount` and the new mount API allowed too, a tmpfs
  mounts, but `ip netns exec` mounts a sysfs, which Docker's masked paths
  forbid to a user namespace, and `unshare --mount-proc` a proc, for the
  same reason.
- **`--cap-add SYS_ADMIN`**, with the learner's uid: not effective, but
  Docker's seccomp, which gates by the capabilities given, then opens every
  call it keeps for `CAP_SYS_ADMIN` — `unshare -Urn` works, and `mount`,
  `bpf` and the rest of that list pass the filter too.
- **`perf_event_open`**, for the kit of the hardware's concurrency: a
  profile that allows it, no capability, opens a software clock and the
  hardware counter of cycles of the process itself, at
  `perf_event_paranoid` 2; Docker's own profile refuses it.
- **`strace -p`** of a process the tracer did not start stays refused in
  each case: Yama allows it to a capability, never effective for the
  learner's uid.

And the limits, each kit's image with gradus's flags, its example run as
the learner's uid, the peaks read from the container's cgroup — tasks,
which count threads, and memory, anonymous apart from the cache of files:

- after the start: 29 tasks and 62 MiB for a kit of code-server alone;
  the SQL kit 38 and 134 MiB with its server; the LLM kit 98 tasks and
  1.25 GiB anonymous, its two models served; the Rattle kit 30 tasks and
  9 GiB, of which 56 MiB anonymous and the rest the cache of its files;
- after the example: Rattle 564 tasks — Bazel's server, which stays —,
  0.9 GiB anonymous and 12 GiB of cache; Go 200 tasks for `go test -race`;
  LLM 123 and 1.3 GiB; Lean 66 tasks and 2 GiB, the cache of Mathlib's
  files almost all of it; the others under 70 tasks and 0.2 GiB;
- with `--pids-limit 4096 --memory 6g --memory-swap 6g`, three quarters
  of a machine of 8 GB, the examples of Rattle, Lean, LLM and Go pass:
  Rattle in 16 seconds, not 12, as the kernel takes back the cache;
- a fork bomb of bash, `b(){ b|b& }; b`, in the Linux kit's container
  with 4,096 processes: it reached the limit and died out by itself in
  15 seconds, the forks refused, 60 MiB, code-server alive; one that
  forks for ever, `perl -e 'fork while 1'`, held 4,096 processes,
  1.1 GiB and 17.6 of the 20 threads of CPU until the container was
  removed, in a quarter of a second; meanwhile a command of `docker
  exec` that forks failed, and the machine answered;
- a program that takes 3 GiB in a container of 2 GiB, with no swap: the
  kernel killed it inside the container, 25 times as stress-ng started it
  again, and code-server and the container lived on. With `--memory` and
  no `--memory-swap`, Docker gives the container as much swap again.

**Decision.**

- **A kit names what widens its boundary**, `widen` of `container` in its
  `kit.yaml`, a list of names gradus knows, each at most once; a name
  gradus does not know, or `tun` without `namespaces`, fails the kit, as
  any fault of its folder does. A kit with no `widen` has the boundary of
  entries 35 and 41. The names, today:
  - `namespaces` — gradus starts the container with a profile of seccomp
    of its own: Docker's default profile, from Docker's repository of
    profiles at a commit gradus pins, with one rule more, which allows
    `unshare`, `setns` and `clone` whatever their flags. `clone3`,
    `mount` and the rest of what Docker keeps for `CAP_SYS_ADMIN` stay
    refused. No capability, `no-new-privileges`, the learner's uid, no
    network and a read-only root stay. The learner's processes and the
    model's commands may make user namespaces and, in them, networks of
    their own, in which they are root of that network alone: interfaces,
    bridges, `tc`, capture of traffic, raw sockets, a firewall, several
    hosts. How a kit's lesson makes them — `unshare`, `nsenter`, a script
    of its own — is the kit's.
  - `tun` — gradus passes the container `/dev/net/tun`, by `--device`,
    so that a TUN or a TAP may be made in a network of the learner's own.
  - `aslr` — gradus's profile of seccomp allows `personality` with
    `ADDR_NO_RANDOMIZE`, so that a process turns off the randomization of
    its own addresses (below, "Decided in the task of ThreadSanitizer").
  - `perf` — gradus's profile of seccomp allows `perf_event_open` for a
    process the container shows, and refuses it by `EACCES` for every
    process of a CPU or of a cgroup, so that a process counts the events
    of the hardware of the container's own processes (below, "Decided in
    the task of the hardware's counters").
- **The profile is gradus's file**, embedded in the binary beside the
  container's code, never the kit's: the boundary stays gradus's, and
  none of it is in the image (entry 41). A test holds the file to Docker's
  default profile at the commit pinned, plus the one rule.
- **The network outside stays none**: `--network none` for every kit,
  `namespaces` too. The networks a kit makes are inside its container; a
  way out of the machine from a lesson would break the rule of AGENTS.md
  that nothing leaves the machine but the call to the model, and is the
  owner's to decide, not this entry's.
- **Every course's container has limits**, of every kit, `widen` or not:
  - `--pids-limit 4096`: seven times the Rattle kit's peak on 20 threads
    of CPU, which by the same share holds Bazel to about 140 threads; a
    fork bomb stays inside, at about 1.1 GiB.
  - `--memory` of three quarters of the memory `docker info` gives — the
    machine's on Linux, that of Docker Desktop's virtual machine on macOS
    and Windows —, and `--memory-swap` of the same, so that the container
    has no swap: a program that takes too much is killed inside it,
    without driving the machine into swap. The cache of files counts and
    is taken back under the limit, as Rattle's was. The tmpfs of `/tmp`
    and of the kit count too, and are within it.
  - No limit of CPU: Bazel, cargo and `go test` take every core. A bomb
    that forks for ever holds the cores until the container stops: the
    learner closes the lesson's page, and gradus stops the container once
    no page of the course has been open for its grace (entry 35); the
    next opening starts it anew.
  - The learner's uid can still end its own IDE, `kill -9 -1`, which no
    limit stops: the container falls, and the lesson starts it again on
    the learner's action, as any fallen container.
- **The learner sees a wider boundary in gradus's words**: for a kit with
  `widen`, the kit's page, in «Среда», under gradus's sentence on the
  image, and the card of the build of its image, by gradus's words on the
  boundary, say for each name what it opens, in each language of the
  interface — `namespaces` «Внутри контейнера можно создавать свои сети:
  интерфейсы, мосты, задержки и потери, захват трафика, правила фильтра.
  Сети наружу у контейнера по-прежнему нет.», `tun` «Внутри своих сетей
  можно создавать устройства TUN и TAP.», `aslr` «Программа внутри
  контейнера может отключить у себя случайное размещение адресов в памяти,
  ASLR, — так работают ThreadSanitizer, MemorySanitizer и отладчик gdb.»,
  `perf` «Программа внутри контейнера может считать аппаратные события
  процессов контейнера — такты, инструкции, промахи кэша, — как это
  делает perf. Счётчики всей машины и программ вне контейнера ей
  по-прежнему недоступны.».
  The kit says more of it in its own description and prompt, as it says
  the rest of its image. The board `Kit.dc.html` draws the Go kit, which
  widens nothing, and does not change.

**Why.**

- **A network of the learner's own, not the container's**: what a course
  on networks needs — several hosts, links with delays and losses, a
  capture, a firewall — is root of a network, and a user namespace gives
  it with no capability of the machine: the capabilities there act only
  on what that namespace owns. The container's loopback, where the IDE and
  the relay live, cannot be changed, and with no network there is no
  route out of what the learner builds.
- **No capability is effective for the learner's uid**, measured: the two
  ways that make one so — root in the container, or file capabilities
  with `no-new-privileges` dropped — give either root's files in the
  course's `workspace/`, or a boundary that rests on the image, whose
  set-uid and capabilities of files would come alive (entry 41: gradus
  requires nothing of the image).
- **A short list gradus knows**, not flags of Docker in `kit.yaml`: each
  name is a widening gradus has measured and can say to the learner in
  words; a kit asks for what it needs, and the strict reading refuses the
  rest.
- **Limits for every kit**: a fork bomb, or a program run away, is a
  mistake of a lesson in any language, not of one kit; each kit's measured
  need is far under them.
- **Three quarters of the machine**, not a number: a fixed one is either
  all of a laptop or a small part of a workstation; a quarter is left to
  the learner's desktop, browser and gradus.

**The cost.** A user namespace opens to the learner's uid kernel code that
a process with no capability does not reach: netfilter, the drivers of
virtual interfaces, `tc`. A number of the local escalations to root of the
last years ran there, nf_tables' among them. An ordinary user of Debian,
Fedora or Arch has the same on the machine already; Ubuntu since 23.10
limits unprivileged user namespaces by AppArmor, and whether Docker's
AppArmor profile there lets a container make one is not measured, since
the dev container's Docker runs with no AppArmor. The test with Docker of
the code's task runs on CI's ubuntu-24.04 and says it; a kit whose
`namespaces` the machine refuses has the boundary of entry 41 there, and
its lessons are told by the refusal of `unshare` itself.

**Rejected.**

- **`--cap-add NET_RAW` and `NET_ADMIN` alone**, with the learner's uid:
  measured, they reach the bounding set only, and Docker sets no ambient
  capability.
- **File capabilities on the kit's programs, with `no-new-privileges`
  dropped for the kit**: the boundary would rest on the image, its set-uid
  programs coming alive with it; `ip` drops them; a program the learner
  writes, a ping of their own, gets none.
- **The IDE and the commands as root of the container, with the two
  capabilities**: the files of `workspace/` root's on the machine, and one
  network, so one host.
- **`--cap-add SYS_ADMIN`** to open `unshare` through Docker's profile:
  measured, it opens `mount`, `bpf` and the rest of that capability's list
  too, and names the widest capability for a network.
- **`--security-opt seccomp=unconfined`**: every call the filter keeps
  from a container.
- **`mount` in the profile, for `ip netns`**: `ip netns exec` still fails
  on sysfs, measured, and mounts open more; `unshare -n` and `nsenter`
  make the hosts.
- **Several containers of a course on an internal network of Docker**, as
  its hosts: a set of containers and a network for each course, the IDE in
  one of them, for what namespaces do in one.
- **Flags of Docker named by the kit** in `kit.yaml`: a kit could ask for
  anything, and gradus could say nothing of it to the learner.
- **The limits as fields of a kit**: a kit does not know the learner's
  machine, and each kit's need is far under the limits for all.
- **A fixed limit of memory**; **Docker's swap**, as much again — the
  machine slows before the container fails; **no limit of memory**, the
  limit of processes alone — it holds a fork bomb, not a program that
  takes memory; **8,192 processes**, or **64 for each CPU** — room no kit
  measured needs, a bomb twice as large.
- **A limit of CPU**: the builds of the kits take every core, and a CPU
  shared with the desktop is the scheduler's.
- **The kit's own words alone** for a wider boundary: nothing would make a
  kit say it.

**Not decided here.**

- **A network out of the machine** from a lesson — an internal network of
  Docker, the internet —: the owner's, since it changes what leaves the
  machine.
- **The kit of the hardware's concurrency**, whether it widens its
  boundary by `perf_event_open`, a name more: a question to the owner,
  asked in the report of this entry's task. Measured above: a profile that
  allows it is enough, with no capability, at `perf_event_paranoid` 2; a
  machine whose setting is higher refuses it to a process with no
  `CAP_PERFMON`, not measured. Decided by the owner on 2026-12-21, when
  that kit was planned: a name more, `perf`, in a task of its own before
  the kit (below, "Decided in the task of the hardware's counters").
- **What the machine refuses**: on a machine whose AppArmor keeps user
  namespaces from a container, `namespaces` gives nothing, which the test
  of the code's task on ubuntu-24.04 measures first.

**Decided in the task of the code**, on 2026-12-21, by the agent, as the
owner left it:

- **The profile in the binary is Docker's file as it is**,
  `internal/container/seccomp/default.json`, 18,182 bytes, sha256
  `3320527d…5406`, from `github.com/moby/profiles` at the commit
  `8c7b0d245fcc96dcb12ded02e1c2a976933cda90` of 2026-12-14, held to its
  sum by a test; gradus adds its one rule, `clone`, `setns` and `unshare`
  with no condition, after Docker's own when a container starts, and a test
  holds the result to Docker's file plus that rule. Docker's repository is
  under Apache-2.0, and the binary embeds the file: `NOTICE` gives its
  license, from a list `embedded` of `licenses.json` — the files of others
  the binary embeds, neither a Go module nor an npm package —, which
  `tools/licenses` reads as it reads the rest.
- **Where the profile is written.** The `docker` program reads the profile
  of `--security-opt seccomp=` from a file on the learner's machine, at
  `docker run`, and sends the daemon what it read; the daemon keeps it with
  the container. gradus writes it, for each start of a container of
  `namespaces`, into a file of its own in the system's folder of temporary
  files, the learner's alone, and removes it once `docker run` has
  returned; a file it could not write is a crash of the start, as any fault
  before `docker run`. A `docker` confined from that folder — Docker's snap
  on Ubuntu, whose `/tmp` is its own — does not see it: the crash says so and
  what to do (below, "Decided in the task of the profile's version"), as it
  says a machine of Docker with no `/dev/net/tun` for `tun`.
  Rejected: a file kept in gradus's folder of courses
  or in the system's folder of the data of programs — a file on the disk
  for a moment's use, which a newer gradus would have to find and replace,
  and which the learner may edit; the profile given on `docker`'s standard
  input, `/dev/stdin` — a path of Linux and macOS alone, and a hack of the
  CLI's reading of a file.
- **Measured**, in the dev container — Docker 29.10.1 in Docker, no
  AppArmor —, by the test with Docker and a kit of its own,
  `internal/container/testdata/tunnel`, Debian's slim image with iproute2:
  with `widen: [namespaces, tun]` the learner's uid makes, by `unshare
  -Urn`, a network of its own with a veth pair and a TUN, and the
  container's own network stays the loopback alone; the same image with no
  `widen` refuses `unshare -Urn`, «Operation not permitted», and has no
  `/dev/net/tun`. On a machine whose AppArmor keeps user namespaces from a
  container — `kernel.apparmor_restrict_unprivileged_userns` 1 and the
  refusal — the test writes so in its log and skips the network of the
  learner's own; the flags, the profile and the refusal with no `widen` it
  checks everywhere.

**Decided in the task of ThreadSanitizer**, on 2026-12-21 — by the agent,
as the task of the plan set it (T125), the owner's to reread: `aslr`, a
name of the short list more, for the C kit first, and the C++ kit and the
kit of the hardware's concurrency after it.

- **Measured on 2026-12-21**, in the dev container — the machine's Linux
  7.2.15, x86-64, `kernel.randomize_va_space` 2 and `vm.mmap_rnd_bits` 32,
  the most x86-64 allows, read as root of a container; Docker 29.10.1 in
  Docker, no AppArmor —, in the C kit's container with the course's flags,
  the learner's uid, one profile of seccomp at a time:
  - **Why the sanitizers stop.** ThreadSanitizer of GCC 16.2 and of
    Clang 23.1.8 and Clang's MemorySanitizer check, at a program's start,
    that the addresses the kernel gave it leave room for their shadow
    memory; at 32 bits of randomization they often do not, and the
    sanitizer starts the program again by `personality` with
    `ADDR_NO_RANDOMIZE` added, PER_LINUX in a container, so 0x40000.
    Docker's profile allows `personality` with 0, 8, 0x20000, 0x20008 and
    0xffffffff alone, and refuses it: «encountered an incompatible memory
    layout but was unable to disable ASLR». Not always: of 200 starts of
    one program, ThreadSanitizer of GCC started 17, of Clang 29, and
    MemorySanitizer 114, the layout falling right by chance — a check by
    ThreadSanitizer with Docker's profile fails at random, not at once.
    Built with `-no-pie`, 17 and 14 of 50: the libraries are placed at
    random all the same.
  - **With one rule more**, `personality` with 0x40000: ThreadSanitizer of
    both compilers starts every time, reports the data race of two threads
    of `pthread_create` on one counter, exit code 66, and nothing where
    atomics of acquire and release order a producer and a consumer;
    MemorySanitizer reports a read of memory nothing has written; the C
    kit's example passes under ThreadSanitizer with both compilers, and
    under MemorySanitizer with Clang, its Unity built by GCC with none.
    GCC 16 does not warn of `atomic_thread_fence` under ThreadSanitizer,
    at `-O0`, `-O1` or `-O2` with `-Werror`. The same as
    `--security-opt seccomp=unconfined`, measured side by side.
  - **What else the flag gives**: `setarch -R`, the same addresses at each
    start, `/proc/self/personality` 00040000, kept by a child and through
    `exec`, and with the four rules below `setarch linux32 -R` and
    `--uname-2.6 -R`, 00040008, 00060000 and 00060008; gdb's default,
    which starts the program it debugs so — with Docker's profile it warns,
    «Error disabling address space randomization», and runs it randomized —,
    and LLDB's, which CodeLLDB starts — with Docker's profile it does not
    start the program, «personality set failed» —, both working with the
    rule, the address of a local the same in two runs.
    `setarch -X` (READ_IMPLIES_EXEC), `-L` (ADDR_COMPAT_LAYOUT),
    `-Z` (MMAP_PAGE_ZERO), `-B`, `-3`, `-F`, `-S` and `-RX` stay refused.
  - **Not of the boundary**: ThreadSanitizer of either compiler does not
    follow a thread that `thrd_create` of `<threads.h>` starts — neither
    runtime has an interceptor of it, by `nm` —, and a program of such
    threads stops under it with a SEGV in the runtime, with no profile of
    seccomp at all too. A program of `pthread_create` is checked.
  - **Less randomization of the machine**, `vm.mmap_rnd_bits` 28: not
    measured. It is a setting of the machine's kernel, one for all its
    processes, which a container cannot read but as root, nor write, and
    gradus does not change; ThreadSanitizer's own words, in its runtime,
    say it is the way it prefers: «reducing ASLR entropy is preferable».
- **Decision**:
  - **`aslr`** of `widen`, a name of gradus's short list: the container
    starts with gradus's profile of seccomp, Docker's with four rules more
    — `personality` with `ADDR_NO_RANDOMIZE` added to each value Docker's
    own rules allow but the question 0xffffffff: 0x40000, 0x40008,
    0x60000 and 0x60008, each equal, as Docker's rules are written. A
    process turns off the randomization of its own addresses and its
    children's; no other flag of `personality` is opened. `aslr` needs no
    other name; with `namespaces`, the profile has the rules of both, in
    the order of the list.
  - **The profile is one**: `namespaces`, `aslr` or both start the
    container with gradus's profile, written and removed as for
    `namespaces` (above, "Where the profile is written"); a test holds it
    to Docker's file and the rules of the names given, and the values of
    Docker's rules of `personality` to those the rules are written for.
  - **The words** for the learner, on the kit's page and on the card of
    its build: «Программа внутри контейнера может отключить у себя
    случайное размещение адресов в памяти, ASLR, — так работают
    ThreadSanitizer, MemorySanitizer и отладчик gdb.», «A program inside
    the container can turn off the randomization of its own addresses in
    memory, ASLR, as ThreadSanitizer, MemorySanitizer and the gdb
    debugger do.».
  - **The C kit names it**, `widen: [aslr]`; its example runs its tests
    under ThreadSanitizer too, with both compilers, so that the kit's check
    in CI shows the widening at work; its gdb and CodeLLDB start a program
    as they do by default, with no randomization, the settings that turned
    it on again removed (entry 41, "Decided in the task of the C kit").
- **Why**:
  - **The flag widens nothing but the process's own layout**: it is a bit
    of the process, kept by its children, which opens no call of the
    kernel the container did not have — `personality` is open already, for
    other values. The kernel drops it at the `exec` of a set-uid program,
    and `no-new-privileges` makes none such anyway; it reaches no other
    process, and the kernel's own randomization stays.
  - **What it costs**: a program of the container that runs with it has
    its addresses known in advance, so a fault of its memory is easier to
    turn into a run of code of the attacker's; but what reaches a program
    of the course's container is the learner's and the model's, with no
    network, and the program is the learner's own.
  - **A name of the short list**, not the profile of every container: a
    kit asks for what its tools need, as `namespaces` (above, "A short
    list gradus knows"), and a kit that names nothing keeps the boundary
    of entries 35 and 41.
- **Rejected**:
  - **`personality` with no condition**: it opens READ_IMPLIES_EXEC,
    which makes every readable page executable, MMAP_PAGE_ZERO and the
    domains of other systems, which Docker keeps from a container.
  - **0x40000 alone**: a process of PER_LINUX32 or UNAME26, which Docker
    allows, could not turn the randomization off; the four values are
    Docker's own with the flag added.
  - **Less randomization of the machine**: the learner's machine whole,
    every program on it, for the tools of a course; and gradus does not
    change the machine's kernel.
  - **`--security-opt seccomp=unconfined`** for a kit of the sanitizers:
    every call the filter keeps from a container, for one flag.
  - **Valgrind's Helgrind and DRD in place of ThreadSanitizer**: measured
    in the C kit's task, they report races that are none where atomics of
    acquire and release order the threads.
  - **A shim that turns `thrd_create` into `pthread_create`** for
    ThreadSanitizer: a library of the kit's that a lesson would link and
    the learner would not see; a lesson checked by it makes its threads by
    `pthread_create`, as the kit's prompt says.

**Decided in the task of the hardware's counters**, on 2026-12-21 — by
the agent, as the task of the plan set it, the owner's to reread:
`perf`, a name of the short list more, for the kit of the hardware's
concurrency first, as the owner decided when that kit was planned
(above, "Not decided here").

- **Measured on 2026-12-21**, in the dev container — the machine's Linux
  7.2.15, x86-64, an AMD Ryzen AI 9 365 of Zen 5 with 20 threads,
  `kernel.perf_event_paranoid` 2, Yama's `ptrace_scope` 1; Docker 29.10.1
  in Docker, no AppArmor —, in the C++ kit's container with the course's
  flags, the learner's uid, `perf` 7.3.4 of Debian's trixie-backports
  added to its image for the measure, a probe of its own in C that calls
  `perf_event_open` for each case, and one profile of seccomp at a time:
  - **Docker's profile** refuses the call whatever it asks, by `EPERM`,
    the software events too: Docker keeps it for `CAP_PERFMON` and
    `CAP_SYS_ADMIN`.
  - **One rule more, `perf_event_open` with no condition**, no
    capability: the kernel opens, by its own setting of 2, events of the
    user's mode of the caller and its children and of another process of
    the container of the learner's uid, pid 1 among them — the software
    clock; cycles, instructions and misses of the cache; samples with the
    user's callchains, the branch stack of the user's mode, a breakpoint
    of the hardware on a variable of its own. `perf stat`, `perf stat
    -r`, `perf record -g --user-callchains` and `--call-graph dwarf
    --user-callchains` and `perf report` work; two threads that add to
    two counters of one line of the cache took 11.6 to 12.2 billion
    cycles and 45 to 52 million misses, as in the measure of the kit's
    planning. The kernel refuses, by `EACCES`, the events of the kernel's
    mode, every event of a CPU — `perf stat -a`, `-C`, `perf top` —, of a
    cgroup, a tracepoint of any id from 1 to 2,999, a kprobe and an
    uprobe. The PMUs of AMD's IBS, of RAPL, of the MSRs and of the IOMMU
    refuse an event of a task, `EINVAL`: `perf c2c` and `perf mem` ask
    for IBS, «in per-thread mode, enable system wide with '-a'». `perf
    trace`, `perf probe` and the tracepoints by name find no tracefs,
    which the container does not mount. With no `--user-callchains`, `perf record -g` asks for the
    kernel's callchains, which the kernel refuses at 2.
  - **What the kernel's setting decides**, by its documentation, measured
    at 2 alone: the kernel checks a process of another's by the access of ptrace's
    reading, which Yama's `ptrace_scope` 1 does not narrow, so a process
    of the learner's uid samples another of the container, code-server
    too — its registers and, by `PERF_SAMPLE_STACK_USER`, a copy of its
    stack, more than `/proc/<pid>/mem`, which Yama keeps, gives; the copy
    not measured —; the
    container's namespace of pids shows no process of the machine. At 1
    and under, which a learner who profiles sets on the machine, the
    events of the kernel's mode of the container's processes open; at 0
    and under, the events of a CPU, every process of the machine on it,
    outside the container too, and the energy RAPL counts. At 3 and
    above the kernel of Linux reads as at 2; Debian's kernels, and those
    built after them, carry a patch by which 3 refuses every event to a
    process with no `CAP_PERFMON` — not measured here: the test with
    Docker writes in its log what CI's ubuntu-24.04 says. Docker Desktop
    runs the container in a virtual machine, whose kernel and counters
    are its own: not measured; `perf` says of a counter the machine has
    not `<not supported>`, and the software events stay.
  - **The skid of a sample**: of about 10,000 samples of `cycles:u` that
    `perf record` takes of the two threads, 6 to 19 carry an address of
    the kernel's entry, `0xffffffffbba00b90` and its neighbours — the
    counter's interrupt lands past the return to the user's mode. It is
    the kernel's at that setting, for any process of the machine; it
    tells the base of the kernel's randomization of its own addresses,
    which a measure of time tells a process of no privilege too.
  - **Conditions**: `perf record` opens the events of its task on each
    CPU, `pid` the task and `cpu` the CPU — with a rule that allows
    `cpu` -1 alone, `perf stat` counts and `perf record` fails, «Failure
    to open any events for recording». A rule that allows `pid` not
    under 0 with no `PERF_FLAG_PID_CGROUP` opens all the above, and
    refuses every event of a CPU or of a cgroup before the kernel sees
    it, whatever its setting. Refused by Docker's `EPERM`, `perf top`,
    `perf c2c` and `perf mem` say «perf_event_open(...,
    PERF_FLAG_FD_CLOEXEC) failed with unexpected error 1»: perf probes
    the flag on a CPU and falls back to its own task on `EACCES` alone.
    Refused by `EACCES`, every command of `perf` above said what it says
    with no condition, at 2. `pid` is an `int`: the rule masks the sign
    bit of its low 32 bits, and -1 is refused whether the caller passes
    it as a `long` or as an `int`; of `flags`, an `unsigned long`, it
    reads the bit of `PERF_FLAG_PID_CGROUP` alone.
- **Decision**:
  - **`perf`** of `widen`, a name of gradus's short list: the container
    starts with gradus's profile of seccomp, Docker's with three rules
    more — `perf_event_open` allowed when its `pid`, masked to 32 bits,
    is not under 0 and its `flags` have no `PERF_FLAG_PID_CGROUP`; and
    refused by `ERRNO` `EACCES`, the kernel's own answer, when its `pid`
    is under 0 or its `flags` have `PERF_FLAG_PID_CGROUP`. No capability.
    What a process may count of the processes it is allowed to stays the
    kernel's, by `perf_event_paranoid`, which gradus does not change.
    `perf` needs no other name; with others, the profile has the rules of
    each, in the order of the list.
  - **The words** for the learner, on the kit's page and on the card of
    its build: «Программа внутри контейнера может считать аппаратные
    события процессов контейнера — такты, инструкции, промахи кэша, —
    как это делает perf. Счётчики всей машины и программ вне контейнера
    ей по-прежнему недоступны.», «A program inside the container can
    count the hardware events of the processes of the container —
    cycles, instructions, cache misses — as perf does. The counters of
    the whole machine and of the programs outside the container stay out
    of its reach.».
  - **No kit names it yet**: the kit of the hardware's concurrency does,
    `widen: [aslr, perf]`, in its own task. The kit of the tests of the
    container, `internal/container/testdata/tunnel`, names every name,
    and the test with Docker counts by a program of Perl, which Debian's
    base has, with no `perf` in the image.
- **Why**:
  - **The events of a task stay in the container**: the pid a call names
    is of the container's namespace, and the kernel checks the caller's
    access to it; an event of a CPU or of a cgroup is the one that counts
    processes the container does not show, and the rules close it on any
    machine, not only on one of `perf_event_paranoid` 1 or 2.
  - **`EACCES`, not Docker's `EPERM`**: perf reads `EACCES` as the
    machine's setting and falls back, measured, and a refusal by gradus
    reads as the kernel's at 2.
  - **What it costs**: the code of `perf_event_open` in the kernel is
    reached from the container, as it is by any process of the learner's
    on the machine; local escalations to root have run there, 2013's in
    `perf_swevent_init` among them, and Docker keeps the call from a
    container of untrusted code for that. What runs in the course's
    container is the learner's and the model's, with no network. A
    process's own counters are a finer clock than `rdtsc`, which it has
    already. A process of the container reads the samples of another of
    the container, code-server's too, which holds nothing of the
    machine's or of gradus's.
  - **A name of the short list**, as `namespaces` and `aslr`: a kit asks
    for what its course needs, and a kit that names nothing keeps the
    boundary of entries 35 and 41.
- **Rejected**:
  - **`--cap-add PERFMON`**: measured in this entry, the capability
    reaches the bounding set alone for the learner's uid; were it
    effective, it would open every event of the machine, of a CPU and of
    the kernel, past `perf_event_paranoid`.
  - **`--security-opt seccomp=unconfined`**: every call the filter keeps
    from a container, for one.
  - **A lower `perf_event_paranoid` of the machine**: the learner's
    machine whole, every program on it, for the tools of a course; and
    gradus does not change the machine's kernel.
  - **The rule with no condition**: the same at 2, measured, but on a
    machine of 0 and under the container would count every process of
    the machine on a CPU, and the energy of RAPL.
  - **A condition on `cpu`**: it stops `perf record`, measured.
  - **`EPERM` for the events refused**: measured, perf takes it for a
    fault and does not fall back.

**Decided in the task of the limits that hold**, on 2026-12-23, by the
agent, to whom the owner had left the choices of the task:

- **Before each start gradus asks Docker whether it can hold the limits**,
  by the `docker info` that gives the memory: `MemoryLimit`, `PidsLimit`
  and `SwapLimit`. An answer that leaves one of them unsaid is a crash of
  the start, as one with no number of memory is.
- **With no limit of memory, or of processes, no container starts**, and
  `docker run` is not called: a state of its own, `no-limits`, with what
  Docker lacks. The card in the IDE's place says it and has Docker asked
  again on the learner's action; a command of the model is refused with the
  same reason and does not start the container; the example of a kit of the
  learner's own could not be run, which is no fault of the kit.
- **With no limit of swap alone the container starts**, and a strip over
  the IDE says so, as a line of gradus's log does, once. A kit with no web
  interface has no place for the strip, and there the log alone says it.
- **Measured** on Docker 29.10.1 in the image `docker:29.10.1-dind-rootless`,
  Linux 7.2.15, cgroup v2, a rootless daemon with no systemd, so with no
  cgroup of its own — a kind of Docker gradus starts no container on since,
  whatever its limits (entry 35, "Decided in the task of Podman"):
  - `docker info` says `false` of the three, and `CgroupDriver` `none`;
  - `docker run` with gradus's flags exits with 0 and writes nothing to
    stderr, and `docker inspect` gives the limits that were asked for;
  - inside, the files of the cgroup are of the cgroup around the daemon:
    `pids.max` 3,000 and `memory.max` 8 GiB, its own container's;
  - a container of 256 MiB took 600 MB on its tmpfs, and one of 20
    processes ran 60 more.

  The rootful daemon of the dev container says `true` of the three, and
  the cgroup of a container there holds what was asked. A rootless daemon
  under systemd 257, its user's service with the controllers `cpu`,
  `memory` and `pids`, says `true` of the three too; whether its limits
  hold was not measured. Nor were a cgroup that delegates one controller of
  the two, cgroup v1 and a kernel with no accounting of swap: the tests
  give those answers by a docker of their own.
- **Why**: a limit asked for and dropped in silence is the machine with no
  limit, which this entry closed; swap slows the machine, and does not
  take it. By the code of Docker 29, `SwapLimit` is whether a file of the
  daemon's own cgroup is there, so a `false` there may be too much: a
  refusal by it would keep a lesson that is well held.
- **Rejected**:
  - **`docker inspect` after the start**: it gives what was asked for,
    measured.
  - **The warning of `docker run` on stderr**: there is none, measured.
  - **The files of the cgroup read inside the container**: gradus requires
    no `cat` and no shell of an image (entry 41), and the numbers there
    may be another cgroup's, measured.
  - **A container started with no limit, and a warning**: the learner
    would take a fork bomb of the lesson for the price of a strip.
  - **A refusal with no limit of swap**: the memory is held.

**Decided in the task of the profile's version**, on 2026-12-23, by the
agent, to whom the owner had left the choices of the task:

- **Whether Docker's profile has changed is asked by hand**, by `just
  docker-profile`: it takes the profile at the latest commit of
  `github.com/moby/profiles` and names each call whose rule is in one of the
  two files alone. It is run when the dev container's Docker is raised, or a
  kit meets a refusal. On 2026-12-23 the commit pinned was the latest.
- **How the profile is raised.** The file at the new commit is put in
  `internal/container/seccomp/default.json` as it is; its commit, date, size
  and sum in the comment of `seccomp.go`, in the constants of
  `seccomp_test.go` and in this entry; the commit in `licenses.json`, with
  the text of the license there if it changed, and `just notice`. What the
  recipe named is read against gradus's own rules, those of `clone`,
  `setns`, `unshare`, `personality` and `perf_event_open`, and `just check`
  starts a container with the profile.
- **Accepted: the profile does not follow the learner's Docker.** A
  container of `namespaces`, `aslr` or `perf` has the profile of the commit
  pinned, whatever Docker's own is there: a call a newer Docker allows is
  refused in it, and one a newer Docker refuses is allowed until the commit is
  raised. The other way round today: Docker 29.10.1 embeds
  `seccomp/v0.3.0`, older than the commit pinned, which allows `socketpair`
  of any family, where gradus's allows AF_UNIX and AF_TIPC, the only two that
  have it, and `riscv_hwprobe` on every machine, not on riscv64 alone. What
  brings the question back: a kit of these names that meets a refusal the
  learner's Docker would not make, or a call Docker closes for a fault of the
  kernel; the commit is raised then.
- **A `docker` that does not see the profile**: the state of the container
  that did not start has a `cause`, `profile`, by which the card in the IDE's
  place says in the learner's language what is the matter, that it is so with
  Docker's snap, and what to do: to start gradus with `TMPDIR` naming a
  folder of the home folder that is not hidden, by a command it gives, or to
  install Docker from Docker's own packages. Docker's words stay on the card, and
  the crash says all of it to the model in English. The cause is read from the
  words of the `docker` program, "opening seccomp profile"; a daemon that
  refuses the profile it was sent is another fault, and is not laid on a snap.
- **Read, on 2026-12-23**: the `docker` program 29.10.1 reads the file itself,
  before it asks the daemon; snapd gives a snap a `/tmp` of its own, and its
  interface `home` lets the owner's files of the home folder be read, but
  those under a hidden folder at its top and under `~/snap`; the snap of
  Docker takes that interface.
- **Measured** with a `docker` 29.10.1 run in a namespace of mounts whose
  `/tmp` is empty, as a snap's is: with the profile in the `/tmp` outside it
  exits with 125, "no such file or directory"; with the profile in a folder of
  the home folder in sight the container starts with a filter, `Seccomp` 2.
- **Accepted: not tried on Docker's snap itself.** A snap needs snapd, and
  snapd systemd, which the dev container must not run. That `TMPDIR` is enough
  there rests on what was read and on that model, which has no AppArmor. A home
  folder outside `/home` is one a snap does not reach by default, and there
  the words do not help. What brings the question back: a learner on Docker's
  snap whose container does not start with that `TMPDIR`.
- `TMPDIR` moves the folder of an engine's call too (entry 27) into the home
  folder. By the flags of that entry Claude Code is given no settings of a
  project, and Codex none of its instructions, from the folders above it.
- **Rejected**:
  - **The recipe among the checks of `just check` and CI**: it needs the
    network, and a commit of Docker's would fail a change of gradus's.
  - **gradus finding out the snap and choosing the folder itself**: a file of
    gradus's in sight in the learner's home folder, for a setup nobody has
    tried.
  - **Words of gradus's for a bind mount Docker refuses**: not known to happen
    on the snap (entry 30); Docker's own say it.

## 45. The learner's own kits: outside the binary, built and run only once the learner confirms their very files — Accepted

Decided by the owner on 2026-12-22, in two sittings: when the work on the
learner's own kits was planned — the dialog in the course's chat, the
kit's place among the others in «Наборы», `widen` with the learner's
consent, a failure given to the tutor by the learner's action alone, a
folder put there by hand, the deletion —, and when this entry was planned,
each of its questions from options with a recommendation — the place, the
draft and the mark, the ids, the origin of the IDE, a course of a kit
changed, the triggers, the tools, the example, the card and the bounds.
What the agent settled is marked so. It decides what entry 41 deferred,
and amends entries 7, 8, 27, 29, 30, 35, 36, 37 and 41. The owner read it,
with the earlier version of a kit kept until the new one is built, and
accepted it the same day. Built on 2026-12-22: the registry of the kits of
the binary and the learner's own, package `kits` (below, "Settled in the
task of the registry"); the IDE of every kit on an origin of its course's
own (below, "Settled in the task of the origin"); the confirmation of a
kit put into the folder by hand, by gradus's API, with the refusal of any
other (below, "Settled in the task of the confirmation"); what puts a
draft in the place of a kit and the earlier version back, the return by
gradus's API too (below, "Settled in the task of the replacement"); the
page of an own kit, with the card of its confirmation, its build and why it
cannot be read (below, "Settled in the task of the page"); «Наборы»
with own kits among the others, and «Создать набор» (below, "Settled in the
task of the list"); what the lesson says of a kit gradus may not use now,
in the IDE's place or over an IDE that runs (below, "Settled in the task of
the IDE's place"); the two tools of the tutor which read a kit and write a
draft (below, "Settled in the task of the tools"); and the third, which shows
the draft, with its card in the journal and the prompt's part for a kit (below,
"Settled in the task of the showing"); the confirmation of that card by
gradus's API, with the first of the two triggers (below, "Settled in the task
of the card's confirmation"); and the card itself, drawn in the chat with its
confirmation and the build (below, "Settled in the task of the card in the
chat"); and the run of the example, its mark and gradus's API of it (below,
"Settled in the task of the example"); and how it ended on the card, on the
page and on the tile, with its check again (below, "Settled in the task of the
example on the screens"); and a failure given to the tutor by gradus's API, the
second trigger (below, "Settled in the task of the failure given"), and the
actions that give it and put the earlier version back, on the card, in the
lesson and on the page of the kit (below, "Settled in the task of the actions
on a failure"); and the deletion of a kit, by gradus's API (below, "Settled in
the task of the deletion"), with its menu and its dialog (below, "Settled in the
task of the deletion on the screens"); and what a probe of all of it on a real
model changed (below, "Settled in the task of the probe").

**Decision.**

- **The learner's own kit is a kit of the same contract**, entry 41's: a
  folder with `kit.yaml`, `kit.svg`, `prompt.md`, `teacher.yaml`, `image/`
  and `example/`, read as strictly as a kit of the binary. The rules of
  this repository — exact versions, sums, `hosts` present — are not asked
  of it. Two ways lead to one: the tutor writes it in the chat of a course
  no kit fits, or the learner puts its folder in place by hand. gradus has
  no page that imports one, and fetches none by a link.
- **Where it lies**: `kits/<id>/` in the folder of courses, beside
  `settings.json`, so that `-courses` moves the kits with the courses that
  use them, and `gradus mcp`, which knows a course's folder, finds them
  beside it with no argument more. A course's folder is named by its time
  (entry 30), so `kits/` is taken for none.
- **Its id inside gradus begins with `own-`**, which gradus adds: the
  folder `kits/haskell/`, whose `kit.yaml` says `id: haskell`, is
  `own-haskell` in the list the tutor is told, in the goal, in the tag and
  the label of its image, in the name of its volume and in the addresses
  `/kits/{id}` and `/api/…`. The folder and its `kit.yaml` hold the id as
  the contract has it, so a folder of `kits/` of this repository, copied,
  works as it is. No kit of the binary has an id that begins with `own-`,
  which a test holds: an own kit never meets one, not after an update of
  gradus either. The interface shows the kit's name, not its id. The id in
  its `kit.yaml` is 60 characters at most, so that both fit entry 41's 64
  (the agent's).
- **Nothing of an own kit is built, run or told to the model until the
  learner confirms it**, and what is confirmed is the very files:
  - **the mark** is in `kits.json`, beside `settings.json`, outside the
    kit's folder, so that no kit confirms itself. gradus alone writes it,
    on the learner's action: for each kit, the hash of what was confirmed
    and when, the hash of each file, and, once it is run, how its example
    ended and when;
  - **the hash** is of every file of the folder, by path, length and
    contents, not of `image/` alone: the list of commands, `widen` and the
    prompt lie outside it. A file changed, added or taken away is a kit not
    confirmed;
  - **the learner confirms what was shown**: the request names the hash of
    the kit the card drew, and gradus refuses it, 409, if the files have
    another by then;
  - **what is not confirmed is refused everywhere** — the build, the
    container, `run`, in gradus and through `gradus mcp` —, `draft_goal`
    does not offer it, and none of its words goes into a prompt: not its
    `tutor`, not its `prompt.md`. The one exception is the course whose
    tutor writes it, which reads its own draft;
  - **a kit of the binary needs no confirmation.**

  The agent's: gradus reads the folder into memory once, takes the hash of
  what it read, and builds, runs and tells from those bytes, never from the
  disk again, so nothing changes between the check and the use. A
  confirmation in the chat writes the folder first and the mark last: a
  crash between the two leaves a kit to confirm. A `kits.json` gradus
  cannot read confirms nothing; gradus starts, says so in its log and in
  «Наборы», and the next confirmation writes it anew.
- **The draft lies in the course that writes it**, `kits/<id>/` of the
  course's folder, beside `state/` and `workspace/`, and is not mounted
  into the container. Confirmed in the chat, it is copied into the folder
  of the learner's kits, in place of the version there, and leaves the
  course; the tutor's next change starts from the kit as confirmed. So
  while the tutor changes a kit, it stays confirmed as it was, and other
  courses go on with it; a draft given up is in no list and goes with its
  course.
- **A new version of a kit** (the agent's, from the review of this entry):
  - **the card names what it replaces**, whatever lies there: a version
    confirmed, or a folder put there by hand and never confirmed; and the
    confirmation is refused, as for the draft, if that folder has changed
    since the card was drawn;
  - **a container is known by the hash of the kit it was started from**, not
    by the kit's id alone, nor by its image's tag, which leaves out `widen`
    and the commands: the next start, or the next command, after a new
    version is confirmed is in a container of that version, as with another
    kit (entry 41);
  - **the version replaced from the chat is kept until a build of the new
    one ends well**, in `kits/.previous/<id>/` with its mark, and its image
    stays, since only such a build removes earlier ones (entry 41). A build
    that failed would else leave every course on the kit with none: until
    the tutor mends it, the learner may put the earlier version back, by an
    action beside the failure, «Вернуть прежнюю версию», with no build. A
    version changed by hand in its folder has no such copy: there is no
    earlier version to put back. Files the learner never confirmed, such a
    change among them, gradus does not erase when a draft replaces them: it
    keeps them (below, "Settled in the task of the replacement").
- **A kit gradus cannot read is no fault of gradus**: it stops neither its
  start nor the other kits, stands in «Наборы» with the reason, and is
  chosen by no goal. A link in place of a file or a folder, a file that is
  not a plain one and a folder past the bounds are such reasons. A kit
  added, changed or removed is seen without a restart. The agent's: a name
  at the top of `kits/` that begins with a dot, and a file there, are passed
  over; so are, anywhere in a kit's folder, in the reading, the hash and the
  build alike, the files a system or an editor leaves behind it —
  `.DS_Store`, `._*`, `Thumbs.db`, `desktop.ini`, `*.swp`, `*~` —, so that a
  look into a folder takes no kit from its courses; a category whose key a
  kit of the binary names takes that kit's name for it, and one whose key
  only own kits name, the name of the first by id, those confirmed before the
  others, so that no own kit fails by another's words and the tutor reads no
  word of one not confirmed in one that is. The fault `CheckCategories` finds stays one of the
  binary's kits alone.
- **The bounds of a kit's folder**: 200 files, 256 KB a file, 1 MB in all,
  and 64 KB for each of `kit.yaml`, `kit.svg`, `prompt.md` and
  `teacher.yaml`. The largest kit of the binary has 32 files, another
  131,776 bytes, the largest file of any 59,199. `tutor` of `kit.yaml` is
  2,000 characters at most, since the prompt of every course before its
  goal holds it (the agent's; the longest of the binary's is 1,295). What
  is larger, a kit downloads in its build.
- **The dialog is the course's chat.** The request is an ordinary one; the
  tutor says that no kit fits and writes one, and shows it by a card.
  «Создать набор» in «Наборы» leads to the start screen, the same way.
- **The tools of the tutor** are three: one reads files of a kit — of the
  binary's, of an own one confirmed, of the draft —, several at once; one
  writes the draft — begun from one of those kits or from nothing, several
  files in one call, each whole or by the replacement of a piece of it,
  files removed —; one shows the draft to the learner as the card. They
  write in the course's draft alone. What the strict reading finds comes
  back to the model in words it can mend the kit by; a draft that fails is
  not shown. The contract of a kit's folder is told by the tools, when a kit
  is written, not by the prompt of every course, which gains a few facts at
  most (entry 38). Their names and schemas are their task's.
  - **The limits of a call stay** those of every call (entry 27): 8 turns,
    12 since 2026-12-23, and 5 minutes. The
    draft is on the disk and outlives the call: one that ended at a limit
    leaves what it wrote, and the learner's next message goes on from
    there.
  - The agent's: the binary holds no example of its kits (entry 41), so a
    draft begun from one has none until the tutor writes it, and the
    reading says so. The tools are given until the goal is confirmed, and
    after it while the course's kit is an own one or the course has none.
    In the context of a call, the contents of a kit's files, written or
    read in an earlier call, are always left out, each a path and its size
    in gradus's mark, though the opening of a course is given whole (entry
    43): it would carry them into every call of the course.
- **The card of the kit**, in the chat for a draft and on the page of a kit
  for a folder put there by hand, says before the confirmation:
  - the kit's picture, its name and what it is for;
  - the commands the tutor will run in it;
  - what its build downloads and from where, as the kit says it, or that
    the kit does not say;
  - the boundary of its container in gradus's words, with those of each
    name of `widen` (entry 44): a kit the model wrote may widen its
    boundary, by the same confirmation;
  - plainly, that the build runs the kit's `Dockerfile` with a way to the
    internet and to the learner's local network, that the hosts are those
    the kit names, and that gradus does not check them;
  - its `Dockerfile` and every other file, each opened in place; and for a
    new version of a kit confirmed before, which files changed, and that it
    replaces the earlier one.

  Its actions are «Подтвердить и собрать», one action, which confirms the
  files and starts the build, and, in the chat, «Попросить изменить», which
  opens the field with words to go on, as «Изменить» of the goal does. The
  build's progress stands under it. A card of an earlier version stays in
  the chat, replaced, and confirms nothing; the journal keeps with the call
  that showed it what the card draws and the hash, so that it is drawn with
  no files.
- **Two triggers more** (entry 7): **a kit confirmed in a course's chat**,
  after which the tutor drafts the goal while the image builds, or goes on
  with the course that has one, and **a failure given to the tutor**. A
  build that ends or fails, an example that fails and a kit confirmed on its
  page call no model. Each trigger is an entry of the journal, the
  learner's: `kit.confirmed`, `{tool, kit, hash}` — the call that showed the
  kit —, and `kit.failed`, `{kit, hash, stage, outcome, step, code, at,
  output}` — the build or the example, how the example ended or the step the
  build failed at, the code of exit, the time, and the end of the output, 8,000
  characters at most. Sent while a call runs, each is refused, 409, as a message is.
  The output is told to the model as data gradus gives, not as words of the
  learner's (the entries and the bound the agent's).
- **A failure goes to the tutor by the learner's action alone**, «Отдать
  тьютору» on the card of a failed build or example in a course — in its
  chat, or in the IDE's place in its lesson —, whose tutor it calls; the
  page of a kit has no course, and no such action. The tutor changes the kit
  and shows it again, and the learner confirms it again. A failure of a
  version since replaced is not given.
- **gradus runs the kit's example itself**, once a build of an own kit ends
  well, as a part of the learner's one action: a container of the kit, of
  the boundary and the limits of a course's, with a copy of `example/` as a
  lesson's folder, every file of it executable, since a kit's files are
  read, as those of an image's context are, without their modes, and an
  example may run a script of its own; the command of `teacher.yaml` checked
  as a command of the model and run for the kit's limit; a kit of no command
  is checked by its container started. The container is removed whatever the
  outcome. An example that failed marks the kit, on the card, on its tile
  and on its page; the card and the page have «Проверить снова», the card in
  a course «Отдать тьютору» too; and the tutor is told of it as a fact; it
  blocks neither the goal, which may be confirmed before the build ends, nor
  a lesson. The examples of the binary's kits are CI's (entry 41).
- **A course whose kit is not confirmed** — its files changed by hand since
  —, cannot be read or is gone is as a course with no kit (entry 41): its
  chat works, its system prompt has no subject's part, it has no `run` and
  starts no container, and the tutor is told which of the three it is. In
  the IDE's place stands a card that says so and leads to the kit's page. A
  container that runs already was started from files confirmed: it lives to
  its ordinary end, while `run` refuses. Confirmed, the kit serves the
  course again with nothing more to do.
- **«Наборы» shows own kits among the others**, in the same grid, with
  their pictures and categories, and with a mark that the kit is the
  learner's, «Пользовательский», on the tile and on the page, which is not
  to be taken for a category; a tile says too that its kit waits for a
  confirmation or cannot be read. The page of an own kit holds what the
  learner does with it: its confirmation, its build, its example checked
  again, its deletion. The page of a kit of the binary still launches
  nothing (entry 36).
- **An own kit is deleted by the learner**, by a menu «…» of its tile and
  its page and a dialog, as a course is (entry 37), which names the courses
  on it: its build is interrupted, its containers are removed, then its
  images, its volume, its mark and its folder. The courses stay, with no
  kit until the tutor drafts a goal with another. Where Docker does not
  answer, the folder does not go in silence: the learner is told which
  images and which volume stay. A kit of the binary has no such menu.
- **The IDE of every kit is of another origin than gradus's**, and each
  course's of its own: `http://<course id>.localhost`, on gradus's one
  port. What answers there is whatever the kit's relay joins to: for an own
  kit, any program, whose script in the learner's browser would on gradus's
  own origin call gradus's API as the learner does — confirm a kit, change
  the settings, write into a course —, past the container's boundary and
  past the confirmation. So the interface of a kit, of the binary or own,
  is served from an origin that is not that of gradus's pages and API:
  `/ide/{id}/` is answered there alone, and nothing else is; gradus's pages
  alone may frame it, in a sandbox; a WebSocket is taken only from that
  origin. gradus still listens on 127.0.0.1 alone. It closes the same way
  for a program of a lesson that takes the place of code-server's socket in
  a kit of the binary. What the probe in the browser found, and what was
  settled by it: below, "Settled in the task of the origin".
- **A container is removed with its anonymous volumes** (the agent's): a
  `VOLUME` of an own kit's `Dockerfile` makes one for each container, which
  `docker rm` leaves. It is so for every kit, one way for all.

**Why.**

- **Confirming the files, not the kit**: the model writes the list of the
  commands it will run, and the `Dockerfile` that runs with the network on
  the learner's machine. What stands between is the container's boundary,
  which is gradus's, and the learner's eye, which is worth something only
  if what was seen is what runs.
- **The draft apart from the kit**: a kit serves several courses, and a
  change under way in one would take the confirmation from all.
- **`own-` in gradus, not in the kit**: a journal names its kit by the id
  alone, for good. Without a prefix, a gradus that one day ships a kit
  `haskell` would move a course to another environment without a word, and
  the two would share the tags of images and the volume of a cache. Asked
  of the author, the prefix would make a kit copied from this repository
  fail to be read.
- **The tutor called on the confirmation**: the build takes minutes, and
  the goal can be agreed meanwhile, as an image is built while a route is.
- **A kit begun from another**: every kit of the binary with an IDE repeats
  the steps of code-server, of the learner's user and of the settings,
  which the model would write again from memory, inside 5 minutes.
- **An example that does not block**: entry 4 tolerates the model's
  mistakes, the example is the model's work too and may itself be the
  mistake, and a goal confirmed before the build ends would be stranded.
- **Another origin for every kit**, not for own ones alone: one way of the
  bridge to keep and to test.

**Rejected.**

- **A workshop of kits in «Наборы»**, with a chat and a journal of its
  own, and **a panel of the kit beside the chat**: drawn, and refused by
  the owner for the card in the chat; the learner thinks of no kit until a
  course needs one.
- **The folder of kits beside the folder of courses**, one for every
  `-courses`: a flag and an argument of `gradus mcp` more, and a stand or a
  test would share the learner's kits.
- **The draft in the folder of the kits**: see "Why"; drafts given up would
  gather in «Наборы».
- **The mark in the kit's folder**: a kit could bring its own confirmation.
  **In the course's journal**: a folder put by hand has no course, and a
  course deleted would take the confirmation of a kit others use.
- **An id shared with the binary's kits**, the binary's winning, or the
  learner's: the first changes a course's kit at an update of gradus, the
  second lets a folder take the place of a kit gradus vouches for.
- **The IDE on gradus's origin with a warning on the card**: the
  confirmation would grant more than it shows. **No web interface for own
  kits**: a lesson of code would have nowhere to write it. **Another origin
  for own kits alone**: see "Why".
- **A course going on with the last version confirmed**, from a copy kept
  by gradus: two copies of a kit, and a change by hand that does nothing
  and does not say why.
- **No call on the confirmation**: the chat would stop for the length of a
  build. **A call when a build fails**: no act of the learner's.
- **The kit written from nothing**: see "Why". **Higher limits of a call
  for a kit**: every provider changes for one use, and the draft outlives
  the call. If the probe on a real model shows that a kit does not fit, it
  is a question to the owner.
- **The goal blocked until the example passes**, and **the example run by a
  button alone**, which most would not press: see "Why".
- **The `Dockerfile` open on the card**: some hundreds of lines in the
  middle of the chat, over the warning. **No files on the card**: a
  confirmation of what is not shown.
- **The hosts checked by gradus**, by a proxy of the build or by reading
  the `Dockerfile`: a step of a build need not use the proxy, and an
  address may be put together as it runs; a check that can be passed would
  promise what it does not hold.
- **The bounds of the binary's largest kit**, with no room, and **20 MB**,
  room for data: a learner confirms what they can look through, and the
  folder is hashed whenever it changes.

**Known, and not closed.**

- **A build has the network**, the internet and the learner's local one, as
  Docker's network of a build gives it, and none of the limits of processes
  and memory of a course's container (entry 44). The confirmation is all
  that stands before it, and the card says so.
- **The `prompt.md` of a kit written by somebody else is words in the
  tutor's prompt.** What they can bring about is bounded by the tools of
  the course: its container, its `workspace/`, its journal, its drafts.
- **A kit's interface in the browser may reach the internet**, though its
  container has no network. A policy stops its ordinary requests, and is no
  boundary: a page answered by a service worker of the interface's own
  comes with no policy, and reached the internet in the probe; WebRTC, which
  no policy of Chromium's holds, began to gather its addresses; and a link
  opened in a new tab goes where it says. What it could send so is what the
  container holds: the course's `workspace/`. So no card promises anything
  of the interface's script and the internet.

**Settled in the task of the registry**, on 2026-12-22, by the agent.

- **The folder is read each time the kits are asked for**: at each request
  of a page, once at the start of a call of the model, once by
  `gradus mcp`. A kit of the size of this repository's takes a third of a
  millisecond, one at the bounds some seven. Rejected: **watching the
  folder**, a dependency and a second truth beside the disk; **the time and
  the size of the files as a sign that they changed**, which can miss a
  change, and saves a millisecond.
- **What is given is a snapshot**, which nothing changes: a call, a build
  and a container hold the kit they began with, by its bytes. The hash is
  the sha256 of the files in the order of their paths, each by its path, its
  length and its contents, as that of an image's context is; the modes of
  files are not in it, since gradus uses none.
- **Two bounds more**: 200 folders inside a kit, since folders of no file
  would else be read without end past the bound of the files; and a name of
  a file or a folder is UTF-8 with no control or format character, nor a
  separator of lines or paragraphs, which the card could not show as it is — a name that reads otherwise than it is
  written, or on two lines.
- **`example/` is required of every own kit**, one of no command too: entry
  41's reading of a kit of this repository asks it of each, and this entry
  names no other rule. A folder that holds no file is as none.
- **`kits/` itself may be a link**, as the folder of courses may: it is
  where the learner put it, and no tool of the model writes there. Nothing
  below it may.
- **A folder in `kits/` whose name is no id is a kit that cannot be read**,
  shown with the reason, not passed over.
- **Two categories of two keys and one name stay two**: only a key makes
  categories one, and a second button of the same name is a blemish, not a
  fault of a kit.
- **The log says one thing**, that `kits/` itself cannot be read, once
  until the reason changes; why a kit cannot be read is the kit's, for its
  page.
- **Only a build of the version of a kit asked for last removes its other
  images**: the build of a version replaced, ending after that of a newer
  one, or after an earlier version was put back, whose image is there and
  needs no build, would take the image in use for an earlier one, and
  remove it. What the late build left goes with the kit's next build.

**Settled in the task of the origin**, on 2026-12-22, by the agent and the
orchestrator of the work, after a probe with code-server of the Go kit in
Chromium and in Playwright's Firefox 159.

- **`<course id>.localhost` on the one port**, for every kit. A browser
  takes `*.localhost` for this machine by itself, asking no DNS, and counts
  it a secure context, which code-server's service worker and the clipboard
  need. No port more is opened, and none more is forwarded from a dev
  container: through a forward to another port the IDE worked, since the
  address takes the port of the request. The IDE of one course is a stranger
  to another's. A host under `localhost` has the IDE alone and 404 for all
  else, in any case, with the root's dot or not, one of several labels too,
  which names no course; `127.0.0.1` and `localhost` have no `/ide/`. The
  path stays `/ide/<id>/`, so that the bridge's addresses did not change,
  and its id must be the host's; since entry 46 a key of the course follows it.
  - **The price: the browser must take `*.localhost` for this machine.**
    Chromium and Firefox do. Safari does from macOS 26, by the report of
    WebKit's bug 160504, not tried here; in an earlier one the lesson's IDE
    would not open, and nothing else of gradus depends on the name. There is
    no second way for it.
  - Rejected: **a second port**, one more to forward and one origin for all
    the courses, so that a kit's script would reach the IDE of another
    course; **the names `127.0.0.1` and `localhost` of the one port**, one
    origin for all the courses too, and which of the two is gradus's would
    hang on the name the learner typed. Both were only reasoned about:
    `<id>.localhost` alone was built and run.
- **The frame's sandbox** lets the interface run its script, keep its own
  origin, send its forms, open a tab — with none of the sandbox in it, so
  that a link of a document opens as any page —, and save a file. It may not
  take the tab from gradus, nor open a dialog over it. `allow` gives it the
  clipboard, without which a paste in the terminal fails, and the layout of
  the keyboard, which code-server asks for.
- **gradus's pages may frame an IDE and nothing else** (`frame-src`), so the
  frame cannot be led to another site; the IDE may be framed by gradus's
  pages alone, at either of its names (`frame-ancestors`), and gradus's own
  by none. A page of gradus asked for at another name of this machine —
  `[::1]`, where a port is forwarded on IPv6, which no policy can name — is
  sent to `localhost`, on the same port. The bridge adds no
  `X-Frame-Options` any more: it knows no other origin than the answer's.
- **A policy for the IDE of every kit**, beside its own: it loads, sends and
  connects within its origin alone, but for the name code-server gives the
  files of its webviews, which its service worker answers. It broke nothing
  tried of code-server and stopped a `fetch` and a picture from the internet.
  It is a guard against ordinary requests, not a boundary ("Known, and not
  closed").
- **What was tried against it**: a program in the container that took
  code-server's socket, its page in the lesson's frame. It read nothing of
  the API; a request that changes something was stopped by the browser's
  preflight or refused by gradus, 403; the stream of events, the API as a
  script, the lesson's document, the tab, a page of gradus's or of the
  tutor's in a frame of its own, a WebSocket of gradus's origin and one of
  another course's IDE were refused. A test in Chromium holds it, once with
  the policies and once with them lifted.
- **No check of the site on a `GET`**. A page of another origin may send one,
  though it cannot read the answer. Every `GET` of the API was gone through:
  none starts a container or a build, writes an entry or a mark, or calls the
  model, and a test holds it. What one can bring about: a stream of a
  course's events held open keeps that course's container from stopping,
  as an open page does, and starts none; a state asked for asks Docker and
  reads the disk. Rejected: **refusing by `Sec-Fetch-Site` every `GET` of
  another site**, which would refuse a link to gradus from a page or a
  letter too, or need a list of the exceptions, against nothing found. It was
  only reasoned about. A `GET` that comes to change something is refused so,
  or is made a `POST`.
- **What it cost.** In Chromium a folder can no longer be downloaded from the
  IDE's explorer: `showDirectoryPicker`, which it asks for, is refused in a
  frame of another origin, whatever the page allows (the refusal was seen,
  the item of the menu not tried); the folder is in `workspace/` on the disk.
  The layout of the IDE a browser kept — its panels, its open files — starts
  afresh once, since it was kept for gradus's origin; each course then keeps
  its own. A lesson's page left open while gradus was replaced by this
  version must be reloaded, since its policy allows no such frame.
- As before: a preview of Markdown is empty in Playwright's Firefox, on the
  origin of gradus too, and an open window of the IDE does not turn with the
  theme until it is loaded again (entry 35).

**Settled in the task of the confirmation**, on 2026-12-22, by the agent and
the orchestrator of the work.

- **One place decides whether a kit may be used**: a snapshot of the
  registry, which says of an id that the kit is ready, not confirmed, not
  readable or gone, and gives the kit itself only when it is ready. An own
  kit whose very files are confirmed joins the binary's there, with the hash
  confirmed; the kits given to the interface to be confirmed carry none,
  not even one confirmed. Behind it stands a second line with no reading of
  the disk: what builds an image and what starts a container refuse an own
  kit that carries no such hash, whoever hands it to them.
- **A command of the model takes the kit as it is when the command comes**,
  not as the call began with it: the loop of an API and `gradus mcp` run it
  by one way in gradus, which finds the course's kit anew, checks the
  command against its list and gives it its limit. So a file changed during
  a call stops the commands that follow it, and a version confirmed during
  the call runs the next one, in a container of its own. A start that
  waited for Docker asks once more whether its version is still the one
  confirmed, so that a command given for the version before does not take
  the container back; the kit is then taken again.
- **`gradus mcp` serves the tools the call was given**, by their names among
  its arguments. It reads the kits a moment after gradus did, and a kit
  confirmed or changed in that moment would give or take `run`: an engine
  that holds other tools than gradus's is stopped (entry 27). A tool the kits
  no longer give is there, and refuses with the reason.
- **A version of a kit is its id and the hash confirmed**, and that is what
  a container is known by. Two versions of one image have one build and two
  containers. A container whose kit is no more confirmed keeps its IDE and
  its files on the lesson's page, beside the reason; its start, asked for,
  starts nothing.
- **The confirmation is one request**, `POST /api/kits/{id}/confirm` with
  the hash shown, which writes the mark and starts the build of those very
  bytes; its answer is the state of the environment. Where Docker does not
  answer the kit is confirmed all the same, and is built by the ordinary
  action. Rejected: **a request to confirm and one to build**, which the
  learner's one action would have to make in turn, with a state between them
  that nobody asked for.
- **What is shown is one answer**, `GET /api/kits/{id}/confirmation`: the
  card, of data alone, and the contents of the files that are text, all of
  one reading of the folder, so that no file is opened from a later one. The
  card without the contents is what a journal keeps: the bounds let a kit
  hold 1 MB, which is no entry of a journal. Rejected: **a request for each
  file**, which would have to name the hash each time and be refused in the
  middle of a card.
- **The mark holds the sha256 of each file** beside the hash of the whole,
  so that the card of the next version says which files are new, changed or
  gone. Rejected: **a copy of the confirmed files**, a second kit on the disk
  that a change by hand does not touch, which this entry refuses.
- **The marks are read strictly and each time with the folder**: an unknown
  field, a hash that is no hash or an id that is not an own kit's confirms
  nothing at all, said in the log once. A mark is written into a new file,
  brought to the disk and renamed into place, under a lock of the folder of
  courses, so that two graduses keep each other's marks; one that cannot be
  written is an error of the request, and nothing is confirmed or built. On
  Windows, where gradus takes no such lock, two graduses that confirm in the
  same moment may lose one of the two marks: its kit asks again.
- **A character not seen in the contents of a file is marked, not refused**,
  as one in a name is refused: a text of a kit may hold one with a reason,
  and the card says which file does, since such a text can read otherwise
  than it is — one of control or of format, among them those that turn the
  order of a line, a break that is no end of a line, or one Unicode has a
  program draw as nothing, as the selectors of a variation, which can carry a
  text of their own. An emoji written with such a selector is marked with
  them: gradus does not judge which of them is meant. The tab, the end of a
  line of Windows and the mark of the byte order at the start are none. In
  what the card itself shows — the name, the purpose, the commands, the
  hosts, the facts of the build — such a character is refused, as in the name
  of a file: YAML writes it by an escape too, and then no file holds it.
- **What the tutor is told of a kit it may not have is its id and which of
  the three it is**, as a fact, and that the course has it again once that
  changes. Why a kit cannot be read is the learner's: the words quote its
  files. The same words refuse a command.
- **A kit confirmed wakes the page of every open course**, so that the
  course that waited for it takes its IDE without a reload.

**Settled in the task of the replacement**, on 2026-12-22, by the agent and
the orchestrator of the work.

- **One order for both ways**, a draft in the place of a kit and the earlier
  version put back: the files, from memory, are written aside, brought to
  the disk and read back; the folder there is moved to `.replaced/<id>` and
  its hash taken once more, so that a file saved in the last moment refuses
  the replacement; the new folder is moved into the place; the mark is
  written; and then `.replaced/<id>` goes where it belongs: to
  `.previous/<id>`, or, where an earlier version is kept already, away. What
  cannot be done — a full disk, a move refused, a mark not written — leaves
  everything as it was.
- **What a stop of gradus leaves is settled by where the folders lie**, at the
  next start and before each action on the kit, with no journal of actions:
  a kit whose place is empty has the version of `.replaced/` back; else that
  version goes where it belongs. A stop between the folder and its mark
  leaves the new version to be confirmed. Rejected: **the earlier version
  returned to an empty place**, which would bring back a kit the learner
  removed by hand; **a replacement without its mark undone at the start**,
  which would erase a folder the learner may have changed since. A start
  waits for no other gradus, and fails for none of it: the log says what
  could not be done.
- **Files the learner never confirmed are never erased by gradus**: a folder
  put there by hand, or an edit by hand, that a draft replaced goes, once it
  would be erased — the new version built, an earlier one kept already, the
  earlier one put back —, to `kits/.kept/<id>/<the first 12 digits of its
  hash>/`, with a line in the log. gradus reads nothing back from there, and
  no screen shows it; it goes with the kit. After a stop in the middle a
  version that was confirmed may be kept there too. Rejected: **erasing them
  with a word on the card**, which loses the learner's own work to a build
  that ends well; **refusing the draft**, which leaves the learner to move
  folders by hand.
- **A folder gradus cannot take the hash of** — a link, past the bounds, not
  readable — **is not replaced**: the refusal says that it cannot be read, and
  the learner moves it.
- **The confirmation of a draft names the draft and what it replaces**, by
  their hashes, and may be asked again: where the kit is that draft already,
  it is done, whatever it replaced, and the draft leaves the course. A draft
  is read by the reading of a kit of the learner's folder, and through no
  link, the course's `kits/` among them.
- **The mark holds that of the earlier version**, `previous`, so that, put
  back, those very files are confirmed; one never confirmed, or changed in
  `.previous/` by hand, waits for it.
- **The earlier version goes once the image of the kit is there**, built, or
  found when its build is asked for, as where the commands alone changed,
  and before the images of other versions are removed, under the lock of
  its return: so a version that can be put back has its image. The image
  counts, not the version, since two versions may have one image and one
  build. Until then a build that ends well removes no image. A gradus stopped
  between the end of Docker's build and this keeps the earlier version until
  the next build that ends well.
- **The return is one request**, `POST /api/kits/{id}/previous` with the hash of
  the earlier version and that of the files in its place, both of which `GET
  /api/kits/{id}/confirmation` gives, of a kit that cannot be read too. It builds nothing; its answer is the state of
  the environment, or that the version waits to be confirmed. The version
  that failed is erased. It confirms nothing, so a `kits.json` that cannot be
  read refuses it and is not written over, as a confirmation writes it.
- **The kits are read by nobody of the same gradus while a folder takes the
  place of another**, so that no course finds its kit gone for that moment.
  Another gradus or `gradus mcp` may, between two renames; its next reading
  finds it. The folder of courses and `kits/` are locked each by itself, since
  two folders of courses may share one `kits/` by a link. On Windows, with no
  lock of a folder, two graduses that replace a kit in the same moment may
  refuse one another.

**Settled in the task of the page**, on 2026-12-22, by the agent and the
orchestrator of the work, from drawings; the look, with what was rejected of
it, is in [draft/mockup/README.md](../draft/mockup/README.md), "A kit of the
learner's own".

- **The page of an own kit is there whatever the kit is**: `/kits/{id}` is 200
  for one that waits and for one that cannot be read. `/api/kits/{id}` and
  `/kits/{id}/environment` stay 404 for both: until the confirmation the page
  draws the card alone, no example and no description of the kit's own.
- **The warning over the action follows what the kit says of its hosts**: named,
  that gradus does not check them; not said, that the kit does not say; none,
  that it says so and gradus does not check that either.
- **The words of a kit are drawn as text alone**, and its picture in an image by
  a `data:` address, where no script of it runs and nothing outside it loads. A
  character that is not seen is drawn in a file by its code, by the rule that
  marks the file.
- **The page asks anew when the learner comes back to it** — the tab shown, the
  window in front, the page from the browser's cache —, since a folder is
  edited outside gradus. Rejected: **a timer**, which reads the whole folder
  again and again for an edit that comes once. What is shown stays until the
  answer, the opened files with it; a card whose files changed says so, and the
  focus and the page go to where it does, away from the action: a learner who
  comes back right onto the action would else confirm files they have not read.
- **What gradus itself reads of an own kit is text**: a `Dockerfile`, a
  `prompt.md`, a `kit.yaml`, a `teacher.yaml` or a `kit.svg` that is not UTF-8,
  or holds a zero byte, is a kit that cannot be read. One such byte in a
  comment would leave the learner no way to open the file the build runs.
- **A folder of kits that cannot be read** makes each own kit one that cannot be
  read, with the reason, not one that is not there.
- **The build of an own kit is begun, and begun again, on its page**, which
  follows it by the stream of its environment; the page of a kit of the binary
  still begins none (entry 36).
- **A `kits.json` that cannot be read is said on the page too**, over the card,
  with what the next confirmation does to the other kits.

**Settled in the task of the list**, on 2026-12-22, by the agent and the
orchestrator of the work, from drawings; the look, with what was rejected of
it, is in [draft/mockup/README.md](../draft/mockup/README.md), "«Наборы» with
the learner's own".

- **`GET /api/kits` is one answer of what «Наборы» shows**: `kits`, the tiles,
  that of an own kit with what it is now, `standing`, and the hash of its
  files; `fault`, why the folder of the kits cannot be read; `marksFault`, why
  `kits.json` cannot. An own kit that waits is among them in its own words,
  and one gradus cannot read by its folder alone, whose name may be no id. The
  chat takes the names of the kits from the same answer, so the card of a goal
  names an own kit not confirmed by its name too, and one with none by its
  folder. A byte of a folder's name that is not UTF-8 is written `\xe9` in the
  id: JSON would hold every such byte as one character, and the id would lead
  nowhere.
- **An own kit stands by the name of its folder**, not by its id, whose
  `own-` would gather them all between two kits of the binary: `haskell`
  between `go` and `lean`, and a copy of a kit of the binary right after it.
- **The picture of a kit not confirmed is given at an address of its own**, as
  every kit's: an image runs no script of it, and opened as a page it has a
  policy of a sandbox under which nothing runs or loads. The reading of a kit
  refuses a picture that would do either already (entry 41). The address of an
  own kit's picture has the hash of its files, so that the page takes the new
  one once they change.
- **The categories of an own kit are among what is shown before the
  confirmation**, so a name of one that holds a character not seen is refused,
  as the kit's name is.
- **The filter's address of own kits is `/kits?own`**, which no key of a
  category can be taken for.
- **The page asks anew when the learner comes back to it**, as the page of a kit
  does, and never by a timer; a failure to ask leaves the tiles shown.
- **«Создать набор» opens the start screen with the beginning of a request**,
  the caret after it, and sends nothing: it comes in the address, as the request
  of an example of a course does, and is taken from a page of gradus's own
  alone, now that of the kits too.

**Settled in the task of the IDE's place**, on 2026-12-22, by the agent and the
orchestrator of the work, from drawings; the look, with what was rejected of
it, is in [draft/mockup/README.md](../draft/mockup/README.md), "The lesson on a
kit gradus may not use now".

- **A course whose kit gradus may not use keeps the IDE's area**, to say which of
  the three it is and where to go; a course whose goal names no kit has none, as
  before (entry 41). A kit is named by its folder, since one that cannot be read
  or is gone has no other name; one of the binary, which this version of gradus
  lacks, by its id.
- **Over an IDE that runs it is a strip, not a card in its place**, and the frame
  under it is not loaded again: the container goes on from files the learner
  confirmed, and their edits are in it. A container of no web interface leaves
  nothing to stand over, and has the card.
- **The lesson asks when the learner comes back to it**, `GET
  /api/courses/{id}/ide`, only in a course on a kit of their own, since gradus
  watches no folder and the course's stream is woken by a confirmation or a
  return of a version alone. Of the answer it takes only what is of the kit; all
  else is the stream's, and so is the last word where the stream has spoken
  meanwhile. It asks too where a build is refused for the kit; a start so refused
  says it itself. The stream watches the builds of the kit while it is not
  confirmed too: files put back by hand wake nobody, and the build after them is
  still told.
  Rejected: **a timer**, as on the page of a kit.
- **The kit opens in a tab of its own**, so that the lesson stays with its IDE and
  what is typed in it; the lesson goes on with nothing more to do once the kit is
  confirmed there.
- **The lesson's card of an image not built promises nothing of such a kit**: not
  the exact versions and the checks, which are of the kits of the binary, but the
  words its confirmation has over the action, by what the kit says of its hosts.
- **A version confirmed while the container of an earlier one runs** takes its
  place by the page's own start, right after the build, or at once where the
  image is there: that is "the next start" above. The IDE is loaded anew then;
  code-server saves the edits as they are typed, a second after the last.

**Settled in the task of the tools**, on 2026-12-22, by the agent and the
orchestrator of the work, after measurements of both engines and a probe on a
real model through Claude Code 2.1.354.

- **`read_kit` and `write_kit`**, package `internal/draft`, on the drafts of
  package `kits`. The first gives, by a kit's id alone, the contract of a
  kit's folder, the list of the kit's files and as many of their contents as
  fit; by paths, those files; with no kit, the contract. The second begins a
  draft, by `from`, as a copy of a kit of the list under the id of the draft,
  and removes files, writes files whole and replaces a piece of a file the file
  holds exactly once, in that order. The id is given with `own-` or without.
- **The contract told ends with what is of the kits there are**: the keys of
  their categories, of the kits a course may take alone, so that a kit takes a
  key there is and not a second one of the same name; and the kits with
  code-server, the least `Dockerfile` first, to begin from. The description of
  the environment of the kit copied is left out of the copy: it is of another
  image.
- **Each file is written or refused by itself**, and the result says which, what
  the draft holds, what of it is still as in a kit of the list, and what gradus
  finds wrong in it, a fault for each part of the kit and not the first alone:
  a call has 12 turns (entry 27). Past the bounds of a kit's folder the whole call is
  refused, with nothing written: which of the files to leave out is not
  gradus's to choose. What is written is read back by the very reading of an own
  kit. A draft is changed in memory first, then on the disk, file by file, each
  whole, and a write that fails on the way says that some of them may be changed;
  one that begins takes its place whole or not at all, so that a copy cut
  short is not taken for a draft. With every file removed it is gone, and begins
  again, from another kit if the tutor asks.
- **Of an own kit not confirmed as it is now the tools say only that it is so**,
  not a word of it, its file names and the keys of its categories among them. A
  draft cannot begin from it, and one under its id begins only from another kit:
  an empty draft in its place would be taken by the tutor for the kit.
- **A result is 34 KB at most**, since the engines cut a longer one, and the model
  cannot get back what was cut. Claude Code, measured, gives the first 2 KB of a
  result past 50,000 characters, and names a file no tool of gradus's reads;
  Codex, by its source, cuts the middle out of one past 10,000 tokens, which it
  counts as 4 bytes each of the result as JSON, and a kit's files as JSON are up
  to an eighth longer. What does not fit is named, and read by its path; a longer
  file by pages, as `read_file` gives one of a lesson's (entry 38). The description of a tool has a cap too, 4,096 characters in
  Claude Code.
  Rejected: **`MAX_MCP_OUTPUT_TOKENS`**, a variable of one engine's, where the
  bound is needed for both.
- **Later calls are given of a kit's files each path and size**, of the opening of
  a course as of a lesson, and so is `search_journal`; and gradus says last,
  while the call has these tools, which drafts the course holds and whether they
  read as kits. The journal keeps the inputs whole, as it does those of every
  tool.
- **The probe**: asked for a kit of Haskell, the model read the contract and the
  kit it chose to begin from, and wrote 17 files in one call of `write_kit` that
  reads with no fault, in 4 turns and 185 of the 300 seconds, 25 thousand tokens
  of output, its thinking counted. Built by hand, its image was made at the
  first try and its example passed. A draft spoiled by hand was
  mended in 27 seconds. So the limits of a call stay. An answer through
  Anthropic's API was cut at 16,000 tokens, its thinking counted
  (`internal/provider/anthropic`), and a call of a tool cut so is not run:
  `write_kit` tells the bound, and that a draft may take several calls.
- **The probe on Anthropic's API**, on 2026-12-23, `claude-opus-5-6`, the same
  request for a kit of Haskell twice. With the bound at 16,000 tokens the model
  read the kit it chose to begin from, and its next answer was cut, though
  `write_kit` told the bound: 136 seconds into the call, 16,473 tokens of
  output in it, no draft — what of the answer was thinking and what the kit the
  journal does not say —, and the learner is told that the call failed and to
  write again. So the bound there is 64,000 (entry 27). With it
  the card came in one call of the model, 235 of its 300 seconds, 5 requests,
  32,509 tokens of output: the model wrote the kit in one `write_kit`, whose
  `files` came as a text of broken JSON and were refused, then again in three
  calls in one answer, 12 files with no fault. The kit was not confirmed nor
  built.
- **The time of a call is now the nearer bound there**, 65 seconds from that
  probe's end: the first writing of the kit took 166 seconds and the second 61,
  and another such refusal might not have fitted. The 5 minutes stay (entry
  27). By the code and its tests, not a probe: a call the time ends after a
  `write_kit` leaves the draft, which each `write_kit` puts on the disk before
  its result, and the learner is told that the tutor was out of time, that the
  draft is saved and that «Продолжай» goes on from it; one it ends within the
  first writing leaves no draft, and the learner is told to write again, more
  briefly.

**Settled in the task of the showing**, on 2026-12-22, by the agent and the
orchestrator of the work, after a probe on a real model through Claude Code
2.1.354.

- **`show_kit`** takes a draft's id and says that the learner is shown it, with
  the hash of its files, or why not: every fault of the draft; that its files
  are the very ones of the kit the learner confirmed; that what lies in the
  kit's place in their folder is no folder gradus can read, a plain file among
  such things, which no draft replaces, nor its confirmation; that there is no
  draft.
- **gradus makes the card, not the tool**, once the tool's result comes, for
  every provider alike: `gradus mcp` is another process, of which only the text
  of the result comes back. So the hash in that text is what ties the two: of a
  draft whose files are others by then there is no card, and later calls are
  told so in the place of the result. Rejected: **the card in the result of the
  tool**, thousands of tokens that tell the model what it wrote itself.
- **The card is an optional field of `call.result`**, `card`: what the page of a
  kit draws before its confirmation, with the path, the size and the hash of
  each file and none of their contents. A journal without it reads as before.
  Rejected: **an entry of a type of its own**, a second record of one call to
  hold together with the first.
- **What the card says is replaced** is the kit in the learner's folder as it is,
  `replaces`, with `confirmed`, whether they confirmed that very version: the
  files that differ are counted from the folder, which may hold an edit by hand
  the learner never confirmed.
- **The prompt's part, `teacher/kit.md`**, is there while the call has the tools
  that write a kit, last in the system prompt: that a kit may be written, what
  becomes of it once confirmed, and the limits of a call, which a test holds to
  those of the providers. The contract stays with `read_kit`.
- **The probe.** «Хочу научиться писать на Prolog…», with no word of a kit: the
  tutor said that there is no ready environment, wrote a kit of 13 files and
  showed it, in 6 turns and 98 of the 300 seconds. The request «Создать набор»
  begins, on Elixir: 16 files from the Go kit, 4 turns, 131 seconds. Both read
  with no fault at the first write. A change asked for after the card gave a new
  card in 10 seconds. A request on SQL went to the kit of the list, and not a
  word of another. The images were not built. The words of the prompt were not
  changed after it.

**Settled in the task of the card's confirmation**, on 2026-12-22, by the agent
and the orchestrator of the work.

- **The confirmation is `POST /api/courses/{id}/kit`** with `{tool, hash}`: the
  call that showed the card, and the hash of its files. The kit and what it
  replaces are the card's own, read from the journal, not the request's. The
  draft takes the place of the kit, `kit.confirmed` is written and the model is
  called, under the lock without which no call of the course starts; then the
  pages of the courses are told and the build is started. The call and the build
  wait for each other in nothing, and what either ends with undoes no
  confirmation; the state of the build is the environment's own.
- **The latest card is of its kit, not of the course**: a card of another kit
  takes the place of none.
- **A refusal is 409 with `why`**: `replaced`, a later card of the kit;
  `confirmed`; `changed`, the draft since the card, or the kit it replaces,
  confirmed or not; `unreadable`, either of them; `none`, no such draft; and
  with no `why` while a call runs, which may be writing the draft. It changes
  nothing.
- **A stop between the kit's place and the entry** leaves the kit confirmed and
  its card waiting. The same confirmation, sent again, writes the entry, calls
  the model and builds, whatever the learner did meanwhile on the page of the
  kit with those very files; where the kit is another by then, it is refused.
  Rejected: **the entry first**, which would name a kit confirmed that is not.
- **The files of the card are one request**, `GET /api/courses/{id}/kit/{tool}`,
  since the journal holds none of their contents: the texts of all of them, as
  JSON, of the very files of the card, from the draft or, after such a stop, from
  the kit in its place. Of a card that may not be confirmed it is refused in the
  confirmation's own words, so that a page knows it before the learner acts; a
  call under way refuses it nothing.
- **What the tutor is told** is the learner's turn: that they confirmed the kit,
  by its id, which came into the list, and that the build of its image was asked
  for. It says that how the build goes is not told there: the model is called
  before Docker answers, which may be missing, and the end of a build calls
  nobody. It names no call, which a long course may no longer give, and holds in
  every later call. It is told as a lesson asked for is, not in a lesson given as
  a line; `search_journal` gives it with its lesson, and by no text, as
  `goal.confirmed`. The prompt's part says besides that writing a kit takes
  minutes, in which the learner sees only the words before it.
- **A call that ran out of its turns or its time** is not said to be too long a
  message. Once it had written a draft, the draft stays, and «Продолжай» goes on
  from it. Of any other the words were «Напишите снова, короче» until 2026-12-23:
  a local model, or a tutor that writes a kit, runs out of its time on a message
  of one word. What the call did is in the journal and in the workspace, and the
  next one goes on from it, so that the words say that, and «Продолжай».

**Settled in the task of the card in the chat**, on 2026-12-22, by the agent and
the orchestrator of the work.

- **The card is the page's**, part by part and word for word — what the tutor will
  run, what the build downloads, the boundary, the files, the warning over the
  action —, under a head of its own: the kit's picture, name and purpose, and what
  the card is now. It stands in the tutor's turn where `show_kit` was called, in
  the chat of the course and in that of the lesson, as wide as either.
- **What is confirmed is never folded.** Every command, host and widening of the
  boundary is in sight. Of the files, `image/Dockerfile`, which the build runs, and
  those with characters not seen stand by themselves, and the others are under one
  line with their number and size, each opened in its place. Rejected: **the
  commands folded** past the first ones: what is out of sight would be confirmed
  unread; and **every file in a line of its own**, as on the page: of a kit of 32
  files the card is twice as high.
- **A card confirms only what the learner could open**: the action waits for the
  files of the card, asked for once, again when a call of the model ends, which may
  have written the draft, and when the learner comes back to the page. A refusal of
  that request is the card's state before any press: replaced by a later card of
  the kit, or out of date, with an action that opens the field on a request to show
  the kit again. The learner sends it; no action of the card writes a message.
- **The build is on one card**: that of the kit confirmed last in the course, while
  the kit in the learner's folder is of its very hash and confirmed, as `/api/kits`
  says. Another course, or a hand in the folder, may have changed it since: then the
  card leads to the page of the kit, and says nothing of an image. The state of an image names
  the version of the kit it is of, `version`, by the hash the learner confirmed, since the stream is
  asked for by the kit's id: the card takes no other's. One confirmed
  stays so under a later card. Its state comes over the stream of the environment,
  one stream at a time, closed once no build is under way, since a browser holds six
  connections to an address; an action, and the learner's return, open it anew.
- **The chat's field waits for the entry**, which the stream brings with the call it
  starts, not for the answer of the confirmation, which comes once Docker has
  answered.
- **While the tutor writes a kit**, for minutes, the skeleton of the card stands under
  its words, from the first `read_kit` or `write_kit` of the call until the card, or
  the end of the call, by entry 39: its words are for a reader of the screen alone.
  Rejected: **a line of what it does, or a counter of the time**, which entry 39
  rejected.
- **The names of the kits are asked for again** with each kit confirmed, so that the
  card of the goal names the new one by its name.
- **The mockup draws the card as a sheet of its states**, `ChatKit.dc.html`, at the
  widths of the two chats, 772 and 388 px, and the comparison of the screens takes
  the card alone, cut out of the chat it stands in. Rejected: **a board of a whole
  screen for each state**: fourteen of them, whose chat and lesson other boards draw.

**Settled in the task of the example**, on 2026-12-22, by the agent and the
orchestrator of the work.

- **When it runs**: once a build of an own kit ends well, always; once a build is
  asked for and the image is there already — the kit confirmed again, or a version of
  the same image —, if the example of that version has not run; and on the learner's
  action, `POST /api/environment/{kit}/example`. gradus runs nothing by itself: not
  at its start, nor of a kit built before. It is run of the version the learner
  confirmed last, which may be another than the one built, of the same image.
- **The container is a course's**, by the same code, under an id no course has,
  `kit-example-…`: the bridge of the IDE, the list of the courses and the deletion
  do not know it, and the start and the stop of gradus remove it as any other. **Its
  cache has no name** and goes with it, so that the example sees what the image
  holds, as the first course of the kit does. Rejected: **the kit's own volume**: an
  example that passes on what an earlier version left there proves nothing, and one
  that fails leaves its rest to the courses.
- **The files are in `.examples/` of the folder of courses**, which Docker reaches as
  it reaches a course's, a folder for each run, removed after it whatever the
  outcome, written through no link. gradus holds a lock on the folder of its run, so
  that the start of another removes those of a gradus killed and never those of one
  that lives. Rejected: **the pid in the name**: another program may have it since.
- **Four outcomes**: `passed`; `failed`, with the code, a program that could not be run
  among them, by the code of a shell, 126 or 127; `timeout`; and `no-start`, the
  container that did not start or ended before the command did, or, of a kit of no
  command, did not last two seconds. What says nothing of the kit — Docker that does
  not answer or stops under the container, a disk that is full, a machine with no
  `/dev/net/tun` — is `unknown`, and in no mark: a kit is not marked for them, nor
  the tutor told.
- **The mark holds the outcome, the code and the time**, `example`, with no hash of its
  own: it is the mark's of one version, goes with it to `previous` and comes back with
  it, and a confirmation of another version begins without it. Rejected: **the hash
  beside the outcome**, as this entry first had it: it would repeat the mark's.
- **The output is in memory only**, its last 200 lines and 16 KB at most, the log of
  the container for one that did not start: after a restart of gradus the outcome
  stays, and the learner checks again to see the lines. Rejected: **the output in
  the marks**: the registry reads them each time the kits are asked for.
- **A run gives way**: another version confirmed ends it, with nothing written, and the
  build does not wait for its end; gradus stopping ends it too. A request that still
  holds the version before runs nothing and ends nothing.
- **The state of the kit's environment says it**, `example`, once the image is there:
  `running`, an outcome or `unknown`; a page sees the image built and its example running at
  once. The tile has the outcome alone.
- **The tutor is told one line** of an example that did not pass — how, and the code,
  not the output —, in the list of the kits and in the prompt of a course on the kit,
  while that version is the one confirmed. It calls nobody, and hinders no course.
- **The earlier version of a kit goes once the image of the new one is built**, whatever
  its example does, as decided above.

**Settled in the task of the example on the screens**, on 2026-12-22, by the agent
and the orchestrator of the work.

- **One part for the card of the chat and the page of the kit**, under the line on the
  image: that the example runs, how it ended, what follows from it and the action that
  runs it again, outlined, since what the learner came for is done. The words say that a
  failure hinders no course, and that the mistake may be the example's own; of a container
  that did not start, that the IDE will not open. Passed, it is a word more in the line on
  the image, and no action. The page, where no tutor is, sends the learner to the chat of
  a course on the kit.
- **The tile has a line only of an example that did not pass**, in red, as of a kit that
  cannot be read, and after what the learner is asked for: a kit that waits or cannot be
  read says that alone. Rejected: **the line in the accent**, the colour of what waits for
  the learner; and **a line of one that passed or has not run**: there is nothing to do.
- **The last twelve lines are shown**, as of a build that failed, as text alone, of those
  the server gives.
- **Nothing written and nothing known are told apart**: `output` is there and empty for a
  command that wrote nothing, and absent once gradus was started again, when the learner is
  told to check again to see it.
- **A kit of no command** is spoken of by its container, not by an example it has not.
- **The stream of the environment is held while a build or the example runs**, and closed
  after, on the page of the kit as on the card, one at a time: the check again and the
  learner's return open it anew. The page held it as long as it was open before, one of
  the six connections of the browser. What begins in another window is seen at the return.
- **A reader of the screen hears** the state of the image and the first words on the
  example, each a `status` that is there before it says anything; nothing moves the focus
  but an action that takes itself away, to the name of the kit or the heading of its
  environment.

**Settled in the task of the failure given**, on 2026-12-22, by the agent and the
orchestrator of the work.

- **The request names, gradus tells**: `POST /api/courses/{id}/kit/failure` with
  `{kit, hash, stage}`, `stage` being `build` or `example`; what failed is read from
  gradus's own memory, and Docker is not asked. Rejected: **the output from the page**,
  which would put any words into the prompt as a program's.
- **`kit.failed` holds `outcome`, `step` and `at` beside the five fields** this entry
  first gave it. With `code` and `output` alone the tutor would not know an example
  stopped at its limit from a container that did not start, nor the step a build failed
  at, which its output may no longer show; and nothing would tell a failure given from
  the next one of the same kit. `at` is, letter for letter, the time the state of the
  build or of the example has, in the kit's environment and in the course's IDE, so that a
  page knows what the tutor has. The step is named as the Dockerfile names it, not in the
  language of the interface.
- **What may be given**: the last build of the version confirmed, if `docker build` ran
  and exited with a code but 0 — a build that did not run, or left Docker no image, is no
  fault of the kit —; and its example that failed, passed its limit or did not start,
  while the gradus that ran it holds its output.
- **By whom**: a course on that kit, or in whose chat a card of it was confirmed, while
  its tutor has the tools that write a kit. Rejected: **any course**: the tutor of one on
  a kit of the binary would be told of a failure it cannot mend.
- **A refusal is 409 with `why`** and changes nothing: `unconfirmed`, `unreadable`,
  `gone`; `changed`, another version; `none`, no such failure; `lost`, an output that
  went with an earlier gradus; `another`, a kit not this tutor's to write; `given`, the
  same failure while the tutor is given its output whole, below; and with no `why` while
  a call runs. Any message of the learner calls the tutor on such a failure again; one
  whose output has left the context may be given anew.
- **It is told as two turns**: the learner's, that they gave it, and gradus's, what
  failed, of which version, when, and the output — one string of JSON on one line, with
  every character that is not seen as an escape, said to be written by programs, neither
  by the learner nor by gradus. So nothing in it ends the string or looks like a turn of
  another. How an example ended is told in the very words of the line on the kit.
  Rejected: **a block between two marks**, which an output may hold too; and **words that
  forbid the tutor to obey it**: the fact of whose words they are is enough.
- **The end of the output is whole lines**, the last that fit 8,000 characters as the model
  is given them; of one line longer than that, its end. What Docker said of a container
  that did not start comes before them, kept from its beginning.
- **The output is given whole while the failure is at hand**: in the current lesson, or in
  the opening before the first, until another failure of the kit is given or a card of it
  confirmed. So a call that ended with no answer leaves it to the next. After that, in the
  lesson before, and in the search of a lesson, a mark says how much is left out; an older
  lesson, given as a line, says nothing of it. The turns before the current lesson stay as
  they were, byte for byte.
- **The earlier version stands beside a failed build**, `previous` in the state of the
  kit's environment and of the course's IDE: the hash the return takes, only while the
  learner had confirmed that version and Docker says that it holds its image, since the
  return promises no build. The version kept is the first of those replaced since a build,
  so one that never built may be kept: the image decides. Asking for it does not make that
  version the kit's current one.
- **The IDE of a course whose container crashed says how the example ended** too,
  `example`: a container that did not start for the example will not for the lesson.

**Settled in the task of the actions on a failure**, on 2026-12-22, by the agent and
the orchestrator of the work.

- **A build that failed is one part in three places**: the card of the chat, the IDE's
  place in the lesson and the page of the kit show the lines and the same actions, in the
  same words — the failure given to the tutor, the build again, the earlier version put
  back —, and one at a time: while one is on its way none of the others is taken. The page
  of the kit has no course, and gives nothing. The example is given from the card of the
  chat, and from the lesson where the course's container never started, as it did not for the
  example: the state of a container that crashed says, `ran`, whether its web interface had
  answered. One that worked and fell later is no failure of the kit's, whatever its example.
- **An action stands only where gradus would take it**, by what the page knows: no code of
  a step, an output that went with an earlier gradus, a tutor with no tools that write a
  kit, no earlier version with its image — then it is not drawn, nor what it promises.
  Rejected: **the action muted with a reason**, which says of each failure what cannot be
  done about it. What the page could not know is a refusal said in words, or, where the kit
  is another by now, makes the page ask what it is.
- **The page knows what was given from the journal**, by the kit, the hash, the stage and
  the time, for as long as the server counts it given, while the tutor has its output whole:
  a page opened again says it too, and the next failure of the same version is offered. Where
  the server says that the tutor has it before the journal does, the page takes its word.
- **A step more before the return**, in its place, since the version that did not build is
  erased. Rejected: **a dialog**, for what the tutor can write again; **no question**, a
  press beside «Собрать снова» that erases.
- **A failure given in the lesson opens its chat**, where the tutor answers and shows the
  card of the kit mended.
- **What is done in one place is seen in the others**: the card in the chat asks anew when
  the course's stream says that the state of its kit changed.
- **The tutor is told what comes with a failure given**, in `teacher/kit.md`, as facts:
  that it is a turn of the learner's, after which gradus says what failed, and that a draft
  written then begins as the kit confirmed and takes a card and their confirmation as before.

**Settled in the task of the deletion**, on 2026-12-22, by the agent and the
orchestrator of the work.

- **The order of the decision is kept, and its details are these.** The kit is taken
  out of use before anything of it is removed: its folder is moved, whole, by one rename
  into `kits/.removed/<name>`. From then on it is in no list, and nothing of it starts or
  is built; it is not yet the removal of its files. Then its build is interrupted, and the
  containers of its courses and of its example go; then its images, the volume of its
  cache, the mark of its confirmation; and last its files — `.replaced/<name>`,
  `.previous/<name>`, `.kept/<name>` and what lies in `.removed/<name>`. Rejected: **the
  mark removed first**, or the files erased by that one step: a gradus stopped after it
  would know of no deletion, and Docker would hold the images unseen.
- **An empty folder is the sign of a deletion not over.** Where Docker does not answer, or
  refuses, the mark and the files go in the same request all the same, and
  `.removed/<name>` stays, empty, until Docker holds nothing of the kit. The answer names
  what may be left: the images and the volume by their names, or, where Docker did not say
  which there are, by the shape of them.
- **Stopped anywhere, a deletion is finished, never taken back.** The next gradus erases
  the mark and the files at once, and removes what Docker holds in the background, once the
  containers the gradus before it left are gone; so does the learner's action asked for
  again. A Docker silent at the start too leaves the sign to the one after. The log alone
  tells of it. Rejected: **a line in «Наборы»** of a kit that is no more.
- **The old mark never confirms a new folder.** While the sign is there, a mark of the id
  is of the kit deleted, so the same files put there anew wait for the learner. What makes
  a new kit of the id — a draft confirmed, a folder confirmed — first finishes the mark and
  the files of the one before, under the lock of the folder, and removes the sign: the
  deletion under way sees that before each thing it removes from Docker, and touches
  nothing more. Where the new kit is then not made, the disk being full, the sign is put
  back, and the deletion goes on. Marks gradus cannot read are not written over: the files go, and the sign
  stays while the mark may be among them.
- **What runs of the kit is given an end, and a bound.** The build is interrupted and its
  end waited for, the example given up, and each course's container asked to end by itself
  before it is removed, five seconds, so that code-server ends the save of a file; all of
  it is waited for thirty seconds at most. A command of the model cut so is not told as one
  that failed with 137: the model is told that the kit is gone.
- **Removed are the images of all the versions**, by their tags, for the learner's uid,
  never forced; one a container of somebody else's was made of stays, and is named. An
  image leaves with its name, but Docker's cache of builds keeps its layers by its own
  rules, so no word of gradus's promises how much room is freed.
- **A kit is deleted whatever its state**: one waiting, one gradus cannot read, a link —
  the link itself, never what it leads to —, a folder its owner may not write, one whose
  name is no text. Of one without a mark Docker is cleaned all the same: a mark is lost
  where a version never confirmed is put back, or a confirmation writes unreadable marks
  anew, though an image was built. Only, a Docker that does not answer is not told of
  then, since hardly anything is there: the next start looks.
- **The names in Docker of an own kit hold its home**: eight hex digits of the hash of the
  real path of the folder of the learner's own kits, after the id, in the tag and in the
  volume, `gradus-course:<uid>-<gid>-own-haskell-<home>-<hash>` and
  `gradus-cache-<uid>-own-haskell-<home>`. Two folders of courses, each with its own
  `haskell`, shared both before, and a build or a deletion in one would remove the other's.
  The links of the path are followed once, as gradus starts, so two ways to write one
  folder give one home. A folder moved has another: its kits are built again, from Docker's
  cache while it holds the steps, and the images and the volumes of the place before stay
  until the learner removes them; gradus's log names them, with the commands, after a build
  that ends well (entry 41, "Decided in the task of the kits that are no more"). The kits of the binary keep their names. Rejected: **a
  label on the image**: two versions of one tag would still take each other's place, and a
  volume created anew takes no label.
- **The API.** `GET /api/kits/{id}/deletion` gives what the dialog says: the courses whose
  goal confirmed last names the kit, those changed last first, whether Docker may hold
  something of it — it is confirmed or was, is being built, or its mark does not tell —, whether it is being
  built, and whether files never confirmed are kept.
  `DELETE /api/kits/{id}` answers once the deletion is over: 204, or 200 with what is left
  in Docker, and whether Docker was silent or refused; 404 for a kit that is not there and for one of the binary; 500 for one that
  was not taken out of use, or whose files stay, and it may be asked for again. It goes on
  if the page is closed, and is taken from gradus's own origin alone.
- **The dialog names the five courses changed last**, and says how many more there are.
- **What stays is the course's**: its journal, its lessons and its drafts, one of the kit
  deleted among them, which the learner may confirm again; and a draft of a goal that names
  the kit may still be confirmed: the course is told then, as any, that the kit is gone.

**Settled in the task of the deletion on the screens**, on 2026-12-22, by the agent and
the orchestrator of the work.

- **A deletion has one look**, a course's and a kit's, `web/src/DeleteMenu.tsx`: the menu
  «…» of one item, and the browser's own dialog. On a tile the button lies over the corner
  of the picture — since 2026-12-23 under it, below —, beside the link and not in it: the tile is a link whole, and a button in
  one is neither to the keyboard nor to a reader of the screen. Every kit of the learner's
  own has it, whatever its state, and no kit of the binary.
- **Nothing is deleted before the learner is told what goes.** The dialog asks as it opens,
  and until the answer its action is closed; where there is none it says so, and offers to
  ask again: the second press of a double one, or Enter held, on the action that asks again
  never reaches the one that deletes, which takes its place. Rejected: **the deletion offered
  without that**, the courses left out: the learner would learn of them from a lesson whose
  IDE is closed.
- **What gradus does not know it does not deny.** While the folder of the kits cannot be read,
  `GET /api/kits/{id}/deletion` fails, 500, and does not say that the kit is gone, which the page
  takes for deleted; and `docker` is true where the confirmations cannot be read, or the
  deletion of a kit of the same name is not over, as the deletion itself has it.
- **While the deletion runs nothing closes the dialog**, for a course too: the browser
  heeds a refusal to close on Escape once, and closes on the second, so the key is kept
  from it. The answer may take a minute, and tells what is left in Docker.
- **The kit gone already is deleted**, whoever asked: the page leaves it as after its own
  deletion.
- **The dialog is the page's, not the tile's.** The kit leaves the list at once, by its
  first rename, and a list read then would take away the dialog that has yet to say what
  is left in Docker.
- **After it the pages say what is so.** «Наборы» drop the tile and read the list anew, the
  focus on the tile in its place; the page of the kit leaves for the kits it was opened
  from, the address of the kit not kept in the browser's history; a page of it in another
  window says that there is no such kit once the learner is back; the lesson has the card of
  a kit that is gone. The card of the kit in the chat says «Набора больше нет», with no
  action and no link, by the list of the kits, which the chat reads again when the course's
  stream says so: never of a list read before its confirmation, nor where gradus could not
  read the folder, which holds none then.
- **The return of the earlier version and the deletion do not go together** on the page of
  the kit: while the first is on its way, or a confirmation, the item of the menu is muted.

**Settled in the task of the probe**, on 2026-12-22, by the agent, after the whole way
on a real model: Claude Code 2.1.354, `claude-opus-5-6`, Docker 29.10.1.

- **What was tried.** Haskell, and harmony for the entrance to a school of music, whose
  kits the tutor wrote; Lua, whose folder was put by hand. Each came to a first lesson
  with a check that failed and one that passed. Each of the three built at the first try,
  and its example passed; the tutor's two were read with no fault at the first showing.
- **Failures given.** A build of the tutor's own that failed, an example the learner had
  broken by hand, and a build with no network. The tutor read the end of the output,
  answered in words before the card, mended the kit in one call of twenty to twenty-five
  seconds, and each mended kit built and passed. Of the network it said that the kit is
  not at fault, showed no card and told what to check. Of a kit deleted it said what the
  course lost, wrote the kit anew and showed its card.
- **An example that passes is not an IDE that works.** The kit of GHC by ghcup built, its
  example passed and the tutor's commands ran, while the terminal of the IDE had no
  `ghci` and the language server found no GHC: code-server's terminal and extensions
  take their PATH from a login shell, which does not have what the image's `ENV` adds,
  and `docker exec` does. The tutor found it from the learner's words. The contract now
  says it, and that code-server opens a second side bar, of the chat of another AI, unless
  the settings hide it: a kit written after that hides it. Rejected: **a check of the IDE
  by gradus**, since what the learner is to find there only the kit knows.
- **The IDE of any kit is in the theme of the interface.** gradus set the light theme in
  the place of the one line that set the dark one, and a kit whose settings had no such
  line, which reads with no fault, opened a light IDE in a dark interface. It now sets the
  one key whatever the settings say, and changes nothing else in them.
- **The output kept of a failed build ends with the step's own words.** Docker repeats
  after them the lines of the Dockerfile, and the whole command up to three times: a dozen
  lines that pushed the reason out of those the pages show, and with a long command could
  fill all that is given to the tutor. gradus leaves out the first and cuts the second
  short, for both.
- **The tutor is told what the learner can do beside a failure**, in `teacher/kit.md`, as
  facts: build the same files again, put the version before back, run the example again;
  and that until the image is built a lesson has neither its IDE nor `run`. Before that it
  offered to show the card again for a build to be repeated; after, on the same failure
  again, it named the return. One observation of each.
- **The tutor is told that the kit is not as its last card had it**, in the line on the
  course's kit: a version put back, or files confirmed on the kit's page or in another
  course, call nobody and are in no journal of the course, whose last words on the kit
  were of the other. Before that the tutor noted a library as installed that the version
  put back does not have. Rejected: **an entry in the journal at the return**, which is
  the kit's and not one course's: every course on the kit would need it.

**Settled since**, on 2026-12-23, by the agent: the two small things the probe left.

- **The button of the menu on a tile stands under the picture**, at the right end of the
  line of the categories, which ends before it: a picture may be as wide as the tile, and the
  button hid its corner. Rejected: **a smaller picture**, which makes a wide one half its
  size for a button; **a line over the picture**, which makes the tile taller than those of gradus's kits.
- **A fault of the YAML of `kit.yaml` or of `teacher.yaml` is said in the words of a kit's
  file**, with its line and no name of a type of Go: a value of another kind than the field's, a
  field there is not, one given twice, an indent, a quote or a bracket. The reader's words
  become gradus's in one place, `kits/yaml.go`; the tutor is told them in English, and the
  page of the kit says them in the language of the interface. Its line is found anew where the
  reader names another. Words of the reader gradus does not know are given as they are. The
  other faults of a kit, of gradus's own checks, some thirty-five, stay in English and have no
  line: each names in a kit's own words the field and what is wrong with it, which was what the
  reader's did not, and is as the errors of a build beside it are. Rejected for now: **those in both
  languages too**, a second text for each check, to be kept in step with the first, for a file the
  tutor mostly writes, and is told of in English.

**Not decided here.** An exchange of
kits, by a link or a catalogue, stays out (entry 8).

## 46. gradus answers only who has its token — Accepted

Decided on 2026-12-23, in the epic of the debt, whose plan the owner accepted; the forks were
decided by the agent, to whom the owner had left them.

**Decision.** gradus has a token, and its pages and its API answer only who brings it. The learner
opens the address gradus prints, `http://127.0.0.1:8158/?token=…`, once in a browser, which keeps it
from then on.

**Why.** gradus listens on 127.0.0.1, which every user of the machine reaches. The checks of `Host`
and `Origin` (entry 35) hold against another site's page, whose browser says truly where it comes
from, and not against a program, which says what it likes: another user could read the courses, spend
the learner's subscription and run commands in a course's container.

- **The token lives on between starts**, in `token` of the folder of courses, beside
  `settings.json`: 32 random bytes in hex, in a file of mode 0600. A start that finds it
  open to others closes it, makes a new token, since they may have read the old one, and says so.
  A new one at each start would break every tab open and every bookmark. Two graduses
  of one folder have one token, taken under a lock of the folder. Deleting the file and starting
  gradus again makes another. The folder of courses is made at the start for it.
- **The browser keeps it in a cookie**: `HttpOnly`, `SameSite=Strict`, of this host alone, for 400
  days, the most a browser keeps one. Cookies know no ports, so its name ends in the start of a hash
  of the token: graduses of two folders on two ports do not drive out each other's, those of one
  folder share it. `127.0.0.1` and `localhost` are two hosts to a browser, each with a cookie of its
  own; any other name of this machine leads to `localhost` first, the token with it.
- **The address is exchanged by a page, not by a redirect.** It answers 200 with the cookie and a
  page that opens the same address without the token at once. Measured on 2026-12-23 in Chromium 159,
  Firefox 159 and WebKit 27.2 of Playwright: after a link on another site — a chat, the terminal of an
  editor in the browser — a redirect is still that site's request, and a `Strict` cookie just set is
  not sent with it; with the page it is, and the history of the tab does not hold the address with the
  token. By the same page a link of another site to gradus, first asked for without the cookie, is
  asked for once more; a frame is not, since one of gradus's sandbox is another site to the browser
  each time it asks.
- **The page of a lesson loads itself anew by a key of its own.** Its sandbox (entry 24) makes it
  another site to the browser: a reload by its own script or by a link comes with no cookie. A frame
  that asks for `/pages/{id}/{seq}` with the token is led to the same address with `?key=…`, an HMAC of
  that path by the token, which opens that page alone and gives nothing of the token.
- **With no token** the API answers 401 with an error in JSON, and a page says to open the address
  from the terminal, in the language and the theme of the interface. Every route asks, the files of
  the build too: a rule with no exception is one a test can hold, and one reads every route of the
  package.
- **A page open while the token was made anew** — its file deleted, or found open to others — loads its own
  address once more when its stream of the course is refused, and so shows the page that says what to open,
  not a lesson that no longer moves; one with a text not sent stays, and its chat says that the connection
  is lost. Tried in Chromium, Firefox and WebKit: one load, no more; with the new
  address opened in the same browser, a reload brings the lesson back with its IDE.
- **A script brings it in a header**, `Authorization: Bearer`, from the file. The API does not take it
  from an address, which is written down in more places.
- **`gradus mcp` reads it from the file** for its `run`, by the course's folder it is given, beside
  which it finds the learner's kits as well. The plan had it in the environment, which would have
  passed it through Claude Code or Codex; now the engine has it neither in its arguments, which every
  user of the machine reads, nor in its environment, nor in the configuration of the server.
- **The IDE of a course has a key of its own, in its path**: `/ide/{id}/{key}/` on the course's origin,
  the key an HMAC of the id by the token. gradus gives it to its own pages alone, in the address of the
  IDE, with its state, and the bridge asks it of each request and each WebSocket, before it says anything
  of the course, not even that there is one: without it the answer is 403. It is the same as long as the
  token is, so a restart of gradus leaves the address as it was, and one course's opens no other's.
  - **In the path, not in a cookie.** gradus's own cookie does not come to that origin, and one of that
    origin is another site's in a frame of gradus's page. Measured on 2026-12-23 by Playwright's
    browsers: WebKit 27.2 sends none there, whatever its attributes, and Chromium 159 that refuses the
    cookies of other sites only a `Partitioned` one.
  - **Tried with code-server 4.149.1 of the Go kit** in Chromium 159, with the cookies of other sites
    refused too, Firefox 159 and WebKit 27.2: the workbench, its two WebSockets, the terminal, the show of
    a file, its service workers, a preview of a picture and a reload of the page work, and a preview of
    Markdown but in Playwright's Firefox, where it is empty without the key too (entry 45); so does a
    restart of gradus, tried in Chromium and Firefox. Another program in place of code-server, which read its address, loaded a frame, set a cookie of its
    own and opened a WebSocket by relative addresses, worked in all three.
  - **What the container learns of it.** The bridge takes the key off the address, as it did the prefix,
    and off the `Referer`, of which only an address of the IDE itself is passed on. code-server put the
    address of the page into the environment of its terminal, as `VSCODE_PROXY_URI`; gradus starts the
    container of a kit of code-server with a value for it that holds no key. The one loss: in a kit of the
    learner's own with code-server's proxy of ports on, which the kits of the binary have off, a link to a
    port leads nowhere.
  - **It is no secret from the course itself**: a script of the IDE reads the address of its page, and may
    hand it to a program of the container. It opens there the IDE it came from, and nothing else: not
    gradus's API, whose cookie a browser holds back from another site's request and whose token a key
    does not give, nor another course's IDE. The container has no network to use it by.
  - **No other site is told the address** by a link of the IDE: the bridge adds `Referrer-Policy:
    same-origin` to each answer, after the interface's own, if it has one, and a browser takes the last. A
    page of the interface may still loosen it by a word of its own, as its script may send the address.
  - **An address that opens no more**, after the token was made anew, gives a page that says to open the
    lesson again, in the language and the theme of the interface, in the lesson's frame too.
- **It is printed in that address alone.** The type of the token does not print itself, so no line of
  the log holds it by mistake. The checks of `Host` and `Origin` stay as they were.

**What it does not hold.**

- The programs of the learner's own user, which read the file as gradus does.
- Another user who reads the address where it was written: a log of gradus that others may read, or
  the arguments of a browser that a link in a terminal starts, which stay readable as long as it runs.
  A browser already open, or the address pasted, leaves none.
- A gradus that runs while the token is made anew, by another gradus of the folder: it keeps the one it
  started with, `gradus mcp` reads the new one, and the tutor's commands are refused, 401, until that
  gradus is started again.
- A server of another user on another port of 127.0.0.1, once the learner opens it themselves: the
  browser sends it the cookies of 127.0.0.1, whatever the port.

**Rejected.**

- **A token for each start**, as above.
- **A code in the address that opens once**: it closes the arguments of the browser, and leaves the
  learner with a second browser, or a preview of the link, to start gradus again.
- **`SameSite=Lax`**, with which a redirect would do: it lets another site's link open a page of
  gradus with the cookie at once, and the one page costs less than to weigh each GET for it.
- **A pass that opens the IDE once, changed for a cookie of its origin**, for the IDE: see above; it would
  take two cookies, and WebKit would open no IDE at all.
- **The key taken out of the pages of the kit's interface**, by a change of its answers: the bridge changes
  none (entry 35), and a script reads its address all the same.
- **A password, or an account**: there is one learner (entry 8).
- **A socket of the system in place of a port**, which has an owner: a browser opens none.
