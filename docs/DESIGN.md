# gradus — design

Status: design agreed on 2026-12-06. The code has begun: a binary that serves on
127.0.0.1 the shell of its interface, built from `web/` and embedded in it.

Items marked **(proposed)** were suggested during design and not yet confirmed
by the owner. Treat them as the default direction, not as settled. Everything
else is decided. The reasoning and the rejected alternatives are in
[DECISIONS.md](DECISIONS.md).

Later the same day the owner agreed an interface mockup,
[draft/mockup/](../draft/mockup/README.md), and decided with it things this
document did not hold. On 2026-12-07 it took in what the first screen
needs: the frame of the interface, the start screen as the first screen and a
request that is a subject and a goal (entry 25 of the decision log); entry
24 put the IDE of a lesson in an iframe beside the chat. It does not hold
yet: the finish of a course, kits, a container, the IDE as part of a kit in
place of the learner's own editor. The mockup's README lists the places
found where this document differs from it; a place it missed counts the
same. Until this document and the decision log take those in, such a place
is not built from.

## Goal

A local, single-user application in which an LLM leads a learner to a goal
in a subject in short iterations: a little theory, hands-on practice, a
check, and then a reshaped route.

The learner begins with a request: a subject and a goal, what they want to
learn and why. The goal is what the route leads to. What happens once the
request is sent is open (open question 7).

The first subject is concurrency in Go, and the first goal the owner's: from
the basics to an advanced level, to pass an interview for Staff Golang. The
owner is the first learner. The design must not be specific to Go or to
code: the same engine should later teach other subjects.

## Principles

1. **Nothing is written in advance.** Theory, tasks and checks are generated on
   the fly for the specific learner. There is no static lesson plan.
2. **The learner does the work by hand.** The LLM is a mentor, not an executor.
3. **The LLM builds the course.** A base skill graph exists, but the LLM
   restructures it as it learns what the learner can do. Code does not impose
   pedagogical rules on the model (no fixed repetition schedule, no fixed task
   format).
4. **Bet on models improving.** LLM mistakes are tolerated today. The harness
   stays thin so that a better model gives a better tutor without a rewrite.
5. **Local and single-user.** Everything runs on the learner's machine. The only
   thing that leaves it is the call to the model the learner chose: through
   their own Claude Code or Codex under their subscription, or through an API
   with their key; a local model leaves nothing. gradus never handles the
   credentials of the learner's engines. There is no server.

## Core loop

1. The LLM picks a node of the graph and produces a short piece of theory and a
   task.
2. The learner solves the task in their own editor. The LLM is not called while
   they work.
3. The learner presses a button in the interface. The LLM decides how to
   verify the solution, based on the teacher prompt or on what the learner
   asked for, and gives a verdict.
4. The LLM updates its picture of the learner's skills and reshapes the graph
   toward the learner's goal: it compresses the route when things are easy,
   and adds intermediate or side nodes when things are hard or when the
   learner asked a question.

Triggers for an LLM call:

- The learner finished a task ("Check").
- The learner asked a question or is stuck **(proposed)**.

The LLM is never called on file save or on a timer.

## Architecture

Four layers, all on the learner's machine except the model the learner
chose. Its call goes through the learner's own engine, Claude Code by
default, or through an API (entry 27 of the decision log).

```
1 · Learner
    Web interface (localhost)            Editor (any)
    pages under a rail of icons          the learner edits files in workspace/
        |
        |  buttons down, SSE up
        v
2 · Core (one Go process)
    HTTP server and session  -->  Agent loop  -->  LLM client  <-->  The model
                                      |                             (the learner's
                                      |  calls                       choice, the only
                                      v                              part off the machine)
3 · Tools and context
    State writes                 Context assembly          Execution and files
    verdict, graph_ops, lesson   teacher prompt, state,    run, read_file, write_file
        |                        journal, solution             |
        |  append                     ^                        |  executes
        v                             |  reads                 v
4 · Disk
    state/                       teacher/                  workspace/ and toolchain
    journal.jsonl, graph.json,   prompt.md, teacher.yaml   task, tests, solution
    lesson.md                                              go test -race, go vet
```

The agent loop is the only place where the model runs.

### Layer 1 · Learner

- **Web interface** served by the local process on localhost: pages in the
  browser under a rail of icons with tooltips, which opens into a panel. The
  first page is the start screen, whose one field asks what the learner wants
  to learn and why (entry 25 of the decision log).
- **The lesson, the dialog and the route**, as they stood before the
  interface mockup, which puts them in question
  ([draft/mockup/README.md](../draft/mockup/README.md), "Where the documents
  differ"): three tabs, Lesson (theory and task), Dialog, Route, next to the
  editor. Three buttons: Check, Question / stuck, Skip. Only the buttons call
  the LLM.
- **Route, not the full graph.** The interface shows what is done, the
  current node, the next two or three nodes and the queue of side branches.
  The far future will be rebuilt anyway, so it is not drawn.
- **Editor**: any. The learner edits files in `workspace/`. There is no editor
  extension.
- For subjects without code, the interface also holds the working area (a
  text editor).

### Layer 2 · Core

- **HTTP server and session**: serves the interface, receives button presses,
  streams updates over SSE, renders the state files.
- **Agent loop**: a tool-use loop that runs until a verdict is reached. A "check"
  is a short agent run with tools, not a single API request. With an API
  adapter the loop is gradus's own; an engine runs its own loop, bounded by
  gradus in turns and time (entry 27 of the decision log).
- **LLM client**: gradus's own `Provider` interface (entry 27). Behind it, an
  engine — the learner's Claude Code by default, or Codex if its tools can
  be locked — started one process per call, locked to gradus's tools, which
  it reaches through an MCP server of gradus; or an API adapter on
  `net/http`, for the OpenAI-compatible format (OpenAI, OpenRouter, Ollama,
  llama.cpp) or Anthropic's messages. The learner chooses by flags; with
  none, Claude Code.

### Layer 3 · Tools and context

- **Context assembly** (done by the core before the call, not a tool): teacher
  prompt, current state, journal, the learner's solution.
- **Execution and files**: `run`, `read_file`, `write_file`. `run` accepts only
  the commands listed in `teacher.yaml`; `write_file` writes only inside
  `workspace/` **(proposed)**. Without a container the model executes commands
  directly on the learner's machine, so this is a safety boundary, not a
  pedagogical one.
- **State writes**: `verdict`, `graph_ops`, `lesson`. The model's output goes
  only through tool calls, not through free-form JSON **(proposed)**.

### Layer 4 · Disk

- `teacher/` — the "teacher" is a folder: `prompt.md` (base graph, practices,
  pedagogy, how to verify) and `teacher.yaml` (allowed commands, paths)
  **(proposed for `teacher.yaml`)**.
- `state/` — `journal.jsonl` (append-only log of everything that happened),
  `graph.json` and `lesson.md` (projections the interface renders).
- `workspace/` — the current task: statement, tests, the learner's solution.
- The subject's toolchain is installed on the machine (for Go: `go test -race`,
  `go vet`).

## State **(proposed, except that state lives in files)**

- **The journal is the source of truth.** It stores raw evidence: code, test
  output, time, hints, verdicts. Mastery scores are derived from it. A better
  model can later re-evaluate the whole history, which makes today's LLM
  mistakes reversible.
- **The graph is a projection of the journal.** The model does not return a new
  graph. It emits operations (`add_node`, `skip`, `reorder`,
  `adjust_difficulty`) with a reason; code applies them and appends them to the
  log. The model restructures freely, and it stays possible to see why the
  learner ended up at a node and to roll back.
- **Each verdict records how it was reached**: `executed` (tests or commands
  ran) or `judged` (the model assessed the text). Judged verdicts are the ones
  to trust less and to re-evaluate later.
- **Each node carries the date of its last successful use**, passed into the
  context. This is data, not a rule: the model has no sense of time, and
  without the date it cannot decide whether something needs revisiting.
- **Intermediate test runs are logged locally without calling the LLM**, so the
  model can tell "solved first try" from "solved on the fifteenth attempt".

## Verification

The LLM decides how to verify. Three things make that work:

1. An execution tool, so the model can run `go test -race`, an SQL query or a
   script itself.
2. A line in the teacher prompt: if the answer can be checked by execution,
   execute it instead of judging the text **(proposed)**.
3. The `executed` / `judged` mark on each verdict **(proposed)**.

Where nothing can be executed (history, philosophy), nobody verifies the model
and its mistakes are accepted. The cheap mitigation is asking the model for
sources the learner can spot-check.

## Repetition

There is no fixed repetition schedule. In hierarchical subjects, later skills
depend on earlier ones, so earlier material is revisited naturally. Explicit
repetition happens when the LLM decides it is needed or when the learner asks.

## Stack **(proposed but for the frontend, the agent loop and the LLM client)**

| Layer | Choice | Alternative and when it is better |
|---|---|---|
| Core language | Go, single binary | TypeScript, for a ready-made agent runtime instead of an own loop |
| HTTP and interface | `net/http`; the build of the interface served from `embed`; JSON and SSE | — |
| Frontend | **Decided, entry 24:** an SPA in React 19 and TypeScript 7, built by Vite 8, checked by Biome and Vitest in Node and Chromium; the IDE of a lesson in an iframe beside the chat | — |
| Agent loop | **Decided, entry 27:** an own loop for an API adapter; for an engine, its own loop, bounded by gradus in turns and time | Eino or ADK Go: rejected, entry 27 |
| LLM client | **Decided, entry 27:** an own `Provider` interface; the learner's Claude Code by default, Codex if its tools can be locked, and adapters on `net/http` for the OpenAI-compatible API, which also opens local models, and for Anthropic's messages; chosen by flags | A library over several providers: rejected, entry 27 |
| Model output | Tool calls only (`verdict`, `graph_ops`, `lesson`) | Free-form JSON with parsing: more fragile and provider-dependent |
| Execution | `os/exec` with a timeout and a command allowlist from the teacher config | A container, once third-party teachers appear |
| State | Files: `journal.jsonl` and JSON projections | SQLite (`modernc.org/sqlite`, no cgo), once queries over the journal are needed |
| Teacher | `prompt.md` and `teacher.yaml` | — |

## Development environment

The project itself is developed in a dev container (`.devcontainer/`): Go,
Node, the tools of the checks, the browser the interface is tested in and
compared with the interface mockup in (entries 24 and 26 of the decision log), gopls, Claude Code and the GitHub CLI at pinned
versions. It is the
developer's environment, not part of the product: a learner needs no
container. When gradus runs inside it, the container is the learner's machine
and its Go is the subject's toolchain.

CI runs the checks inside the stage of the same image that holds their tools.
How quality is held — the checks, CI, the review that ends every task — is
in [QUALITY.md](QUALITY.md) and in `AGENTS.md`, "Finishing a task".

The work is planned in files of the repository: [RUN.md](../RUN.md) holds the
rules of a task and the current epic, split into tasks of one review each;
`run/` holds the epics for later, the tasks outside an epic and what was put
off; a done task moves to an archive under `docs/plan/`.

## Out of scope for now

- A server, multiple users, a catalog of teachers with an orchestrator.
- Teacher Docker images or teacher dev containers.
- iPad. The main scenario is a desktop or laptop.
- Calling the LLM on every save or on small actions.

## Open questions

1. **Agent loop: own, or Eino / ADK Go?** Decided on 2026-12-07, entry 27 of
   the decision log: an own loop for an API adapter; an engine runs its own,
   bounded by gradus. No framework.
2. **Which LLM provider first?** Decided on 2026-12-07, entry 27: the
   learner's own Claude Code by default; Codex, if its tools can be locked,
   an OpenAI-compatible API and Anthropic's messages as the learner chooses.
3. **htmx or an SPA?** Decided on 2026-12-07, entry 24 of the decision log:
   an SPA on React, built by Vite into the binary.
4. **Starting level.** How the tutor determines what the learner already knows.
   Deferred. A proposal exists (two or three free-text questions, then two to
   four diagnostic tasks by binary search over the base graph, with everything
   below the found level marked "presumed mastered"), but it is not agreed.
5. **The LLM call contract.** Exactly what goes into the context, the tool
   schemas, and what the model returns. Not written yet. Its frame is entry
   27: tools described once by JSON Schema, for every provider; the context
   put together from the journal for every call; nothing only one provider
   has.
6. **iPad.** Conflicts with "no server" for subjects that need a toolchain.
   Deferred.
7. **What the interface mockup leaves open.** The start screen is the first
   screen (entry 25 of the decision log); what sending its request does and
   how it stands beside the dialog «Новый курс» are open. So are the button
   of a kit in «Наборы», a course deleted or archived, a course whose goal
   is not confirmed, the widgets, the mark of where a fact came from,
   context, more than one kit, the server of the IDE in the browser, the
   image, and what is not drawn. Each with its options is in
   [draft/mockup/README.md](../draft/mockup/README.md), "What is open". Which
   comes first, speed or proof, is entry 22 of the decision log.
