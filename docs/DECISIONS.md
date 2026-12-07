# Decision log

Each entry: what was decided, why, and what was rejected. Rejected options are
listed on purpose, so that they are not reintroduced without a new reason.

Status values: **Accepted** (decided by the owner), **Proposed** (suggested
during design, not yet confirmed), **Deferred** (to be decided later).

All entries date from the design session of 2026-12-06.

**In question since the interface mockup.** Later the same day the owner
agreed an interface mockup and decided with it things that put entries 2, 5,
6, 7, 8, 9, 10, 12, 14, 15, 16 and 19 in question. What was decided, and each
difference by entry, is in
[draft/mockup/README.md](../draft/mockup/README.md), "What the owner decided"
and "Where the documents differ". The entries below are not amended yet: an
entry on that list reads as it stood before the mockup, and a task that
rests on it stops and asks.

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

## 9. No teacher Docker image for now — Accepted

**Decision.** A teacher is a folder with a prompt, not a Docker image or dev
container. The subject's toolchain is installed on the machine.

**Why.** With a single local user and one subject, an image adds build and
distribution work and no value yet.

**Not rejected, only postponed.** Packaged environments may return when there
are several subjects with different toolchains or third-party teachers.

## 10. UI is a local web panel next to the editor — Accepted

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

## 15. Own agent loop, Go, htmx — Proposed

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
provider, htmx vs SPA.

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

## 23. The mockup is opened by gradus's own runtime, tested in `check` and not in CI — Proposed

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
into gradus, and the stack of entry 15 is not chosen by it.

**Open.** The owner has not confirmed that these tests stay outside CI. To
run them there, Node goes into the toolchain stage of the image, at a pinned
version (entry 19), and CodeQL takes JavaScript too (entry 20).

**Rejected.** A copy of the canvas's runtime. A server and tests in Go: the
runtime runs in the browser and is JavaScript either way, and the first
`go.mod` of the repository would be a tool for a draft. A package for a
document to test on, such as jsdom: the tests use a small document of their
own.
