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
request that is a subject and a goal (entry 25 of the decision log). On
2026-12-08 it
took in what the first conversation with the tutor needs: a course as a
folder with its journal (entry 28), and the course's chat — what calls the
model, the widgets, the goal confirmed as the course's finish, the contract
of a call there (entry 29), and where code runs: on the learner's machine,
the model's commands in a sandbox of the OS, the learner's code written in
their own editor — no kit's container and no IDE in the browser (entry 31).
It does not hold yet: more than one kit, the route as the whole graph. The mockup's README lists the places
found where this document differs from it; a place it missed counts the
same. Until this document and the decision log take those in, such a place
is not built from.

## Goal

A local, single-user application in which an LLM leads a learner to a goal
in a subject in short iterations: a little theory, hands-on practice, a
check, and then a reshaped route.

The learner begins with a request: a subject and a goal, what they want to
learn and why. Sending it creates a course, a folder with its journal, and
opens the course's chat (entry 28 of the decision log). There the tutor
settles the details and drafts the goal, and the learner confirms it: the
course's finish, written down, what the learner will be able to do (entry
29). The goal is what the route leads to.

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

A course begins in its chat (entries 28 and 29 of the decision log): the
tutor answers the request, asks what it needs through widgets, and drafts the
goal, which the learner confirms. The loop below runs once the course has a
route; it stands as it was before the interface mockup.

1. The LLM picks a node of the graph and produces a short piece of theory and a
   task.
2. The learner solves the task in their own editor (entry 31 of the decision
   log). The LLM is not called while they work.
3. The learner presses a button in the interface. The LLM decides how to
   verify the solution, based on the teacher prompt or on what the learner
   asked for, and gives a verdict.
4. The LLM updates its picture of the learner's skills and reshapes the graph
   toward the learner's goal: it compresses the route when things are easy,
   and adds intermediate or side nodes when things are hard or when the
   learner asked a question.

Triggers for an LLM call:

- A course was created: its request is the first thing the tutor answers
  (entry 29).
- The learner sent a message in the course's chat; a ready reply and a
  question or "stuck" are messages (entry 29).
- The learner sent a widget, or sent it again (entry 29).
- The learner finished a task ("Check") or skips it ("Skip"); with the
  lesson, in question since the interface mockup.

The goal confirmed is recorded and calls nothing until the course has a
route. The LLM is never called on file save or on a timer.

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
        |  append                     ^                        |  executes, in a
        v                             |  reads                 v  sandbox of the OS
4 · Disk: state/ and workspace/ in the folder of each course; teacher/ in the binary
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
- **The course's chat** (entry 29 of the decision log): one column of
  messages under the course's name and a field at the bottom. The tutor's
  answer comes in a stream, and the tutor asks through widgets, cards in the
  chat that it fills in: a scale, a choice, a free text, ready replies above
  the field, and «Цель курса», the draft of the goal the learner confirms. A
  course whose goal is not confirmed opens its chat (entry 28). A course
  created, a message and a widget sent call the LLM.
- **The lesson and the route**, as they stood before the interface mockup,
  which puts them in question but for the editor, the learner's own (entry
  31)
  ([draft/mockup/README.md](../draft/mockup/README.md), "Where the documents
  differ"): tabs, Lesson (theory and task) and Route, next to the editor, and
  the buttons Check and Skip, which call the LLM. The Dialog tab and the
  button Question / stuck are the chat above.
- **Route, not the full graph.** The interface shows what is done, the
  current node, the next two or three nodes and the queue of side branches.
  The far future will be rebuilt anyway, so it is not drawn.
- **Editor**: any, the learner's own (entry 31 of the decision log). The
  learner edits files in the course's `workspace/`. There is no editor
  extension and no IDE in the browser: the lesson's page says where the
  task's files lie.
- For subjects without code, the interface also holds the working area (a
  text editor).

### Layer 2 · Core

- **HTTP server and session**: serves the interface, receives the learner's
  messages, widgets and button presses,
  streams updates over SSE, renders the state files. A course's stream
  gives the entries of its journal, the call under way when the page came,
  the pieces of the message the model is writing and the share of the
  subscription; one call runs in a course at a
  time, in gradus's own context, so a tab closed does not end it (entry 29
  of the decision log).
- **Agent loop**: a tool-use loop that runs until a verdict is reached. A "check"
  is a short agent run with tools, not a single API request. With an API
  adapter the loop is gradus's own, of 8 turns at most; an engine runs its
  own loop, bounded by gradus to 8 turns, or, for Codex, which has no limit
  of turns, to 8 calls of tools; either has 5 minutes a call (entry 27 of the
  decision log).
- **LLM client**: gradus's own `Provider` interface (entry 27). Behind it, an
  engine — the learner's Claude Code by default, or the learner's Codex —
  started one process per call, locked to gradus's tools, which
  it reaches through gradus's MCP server — gradus itself, which the engine
  starts as `gradus mcp` over stdio; or an API adapter on
  `net/http`, for the OpenAI-compatible format (OpenAI, OpenRouter, Ollama,
  llama.cpp) or Anthropic's messages. The learner chooses by flags —
  `-provider`, `-base-url`, `-model` — with the key of an API in
  `GRADUS_API_KEY`; with no flag, Claude Code.

### Layer 3 · Tools and context

- **Context assembly** (done by the core before the call, not a tool): teacher
  prompt, current state, journal, the learner's solution. In the course's
  chat: the teacher prompt as the system prompt, the course's journal, whole
  and in order, as a conversation, with the time of each entry, and today's
  date; nothing else (entry 29 of the decision log).
- **Execution and files**: `run`, `read_file`, `write_file`. `run` accepts only
  the commands listed in `teacher.yaml`, with a limit of time; `write_file`
  and `read_file` reach only inside the course's `workspace/`. There is no
  container: the model's commands run on the learner's machine, each in a
  sandbox of the OS — Landlock with a seccomp filter on Linux, `sandbox-exec`
  on macOS — with an environment of gradus's own and no download, that lets
  it write only in the workspace and a cache of gradus's own, read only
  those, the toolchain and what a program needs to start, and create no
  socket; where there is no sandbox, or Landlock is older than ABI 6, `run`
  refuses (entries 14 and 31 of the decision log). The allowlist alone would not hold: `go test` runs the code the
  model wrote. This is a safety boundary, not a pedagogical one. The chat
  has none of them.
- **State writes**: in the chat, the widgets and the draft of the goal (entry
  29); with the route and the lesson, `verdict`, `graph_ops`, `lesson`. What
  the model gives beyond its words to the learner goes only through tool
  calls, not through free-form JSON; each tool is described once, by JSON
  Schema (entry 27). A widget's tool returns at once; the learner's answer
  comes with the next call. The chat's tools — `ask_scale`, `ask_choice`,
  `ask_text`, `offer_replies` and `draft_goal` —, their schemas and the
  entries they make are in entry 29.

### Layer 4 · Disk

- `teacher/` — the "teacher" is a folder of the repository, embedded into the
  binary (entry 9 of the decision log): `prompt.md` and `teacher.yaml`
  (allowed commands, paths; entries 14 and 31). Today
  `prompt.md` is the system prompt of a course's chat, the same for every
  subject: until the goal is confirmed no kit is chosen. A subject's base
  graph, practices and how to verify come with the kit: a folder like
  `teacher/`, not an image (entry 31); more than one kit is still open.
- A folder of courses, `~/gradus/courses` or the one the flag `-courses`
  names, and in it one folder for each course, named by the time it was
  created, `2026-12-08-153012-k7f2` (entries 28 and 30 of the decision log),
  which holds:
  - `state/` — `journal.jsonl` (append-only log of everything that happened
    in the course), `graph.json` and `lesson.md` (projections the interface
    renders);
  - `workspace/` — the current task: statement, tests, the learner's
    solution. A course has it once it has a task.
- The subject's toolchain is installed on the machine (for Go: `go test -race`,
  `go vet`); no image is pulled (entry 31).

## State **(proposed, except that state lives in files and the journal, entry 28)**

- **The journal is the source of truth**, one for each course, only appended
  to (entry 28 of the decision log). It stores raw evidence: the learner's
  messages and answers, the model's calls and answers, code, test output,
  time, hints, verdicts. Every entry says whose it is: the learner's, the
  model's or gradus's. An entry is one line of JSON, an envelope — its
  number, which is gradus's id for it, its time, its author, its type — and
  the data of its type (entry 30). The context of every call is put together
  from it.
  Mastery scores are derived from it. A better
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

## Stack **(proposed but for the frontend, the agent loop, the LLM client, execution and the teacher)**

| Layer | Choice | Alternative and when it is better |
|---|---|---|
| Core language | Go, single binary | TypeScript, for a ready-made agent runtime instead of an own loop |
| HTTP and interface | `net/http`; the build of the interface served from `embed`; JSON and SSE | — |
| Frontend | **Decided, entry 24:** an SPA in React 19 and TypeScript 7, built by Vite 8, checked by Biome and Vitest in Node and Chromium; no IDE in the page, the learner's own editor (entry 31) | — |
| Agent loop | **Decided, entry 27:** an own loop for an API adapter, of 8 turns at most; for an engine, its own loop, bounded by gradus in turns and time | Eino or ADK Go: rejected, entry 27 |
| LLM client | **Decided, entry 27:** an own `Provider` interface; the learner's Claude Code by default, the learner's Codex, locked by its configuration and a catalog of gradus's own and watched in its stream, and adapters on `net/http` for the OpenAI-compatible API, which also opens local models, and for Anthropic's messages; chosen by flags | A library over several providers: rejected, entry 27 |
| Model output | **Decided for the chat, entry 29:** the tutor's words as text, the rest by tool calls only — the widgets and the draft of the goal; later `verdict`, `graph_ops`, `lesson` | Free-form JSON with parsing: more fragile and provider-dependent |
| Execution | **Decided, entry 31:** `os/exec` with a timeout and a command allowlist from the teacher config, each command in a sandbox of the OS — Landlock at ABI 6 or later with a seccomp filter on Linux, `sandbox-exec` on macOS —, and no `run` where there is none | A container for the model's commands, once a subject needs a toolchain the learner cannot install, or third-party teachers appear |
| State | Files: `journal.jsonl` and JSON projections | SQLite (`modernc.org/sqlite`, no cgo), once queries over the journal are needed |
| Teacher | `prompt.md` and `teacher.yaml` | — |

## Development environment

The project itself is developed in a dev container (`.devcontainer/`): Go,
Node, the tools of the checks, the browser the interface is tested in and
compared with the interface mockup in (entries 24 and 26 of the decision log), gopls, Claude Code and the GitHub CLI at pinned
versions. It is the
developer's environment, not part of the product: a learner needs no
container. When gradus runs inside it, the container is the learner's machine
and its Go is the subject's toolchain; the model's commands run in the
sandbox of entry 31 there too, if Docker's seccomp profile lets Landlock
through, which is not checked yet.

CI runs the checks inside the stage of the same image that holds their tools.
How quality is held — the checks, CI, the review that ends every task — is
in [QUALITY.md](QUALITY.md) and in `AGENTS.md`, "Finishing a task".

The work is planned in files of the repository: [RUN.md](../RUN.md) holds the
rules of a task and the current epic, split into tasks of one review each;
`run/` holds the epics for later, the tasks outside an epic and what was put
off; a done task moves to an archive under `docs/plan/`.

## Out of scope for now

- A server, multiple users, a catalog of teachers with an orchestrator.
- Teacher Docker images or teacher dev containers: entry 31 rejects the
  kit's container for now.
- iPad. The main scenario is a desktop or laptop.
- Calling the LLM on every save or on small actions.

## Open questions

1. **Agent loop: own, or Eino / ADK Go?** Decided on 2026-12-07, entry 27 of
   the decision log: an own loop for an API adapter; an engine runs its own,
   bounded by gradus. No framework.
2. **Which LLM provider first?** Decided on 2026-12-07, entry 27: the
   learner's own Claude Code by default; the learner's Codex, built on
   2026-12-08 under the same entry; an OpenAI-compatible API and Anthropic's
   messages, as the learner chooses.
3. **htmx or an SPA?** Decided on 2026-12-07, entry 24 of the decision log:
   an SPA on React, built by Vite into the binary.
4. **Starting level.** How the tutor determines what the learner already
   knows. Decided on 2026-12-08, entry 29 of the decision log: the model finds
   it out in the chat, through widgets, and gradus fixes no method. A
   proposal was made (two or three free-text questions, then two to four
   diagnostic tasks by binary search over the base graph, with everything
   below the found level marked "presumed mastered"); it is not built into
   code, and the model may still choose it.
5. **The LLM call contract.** Exactly what goes into the context, the tool
   schemas, and what the model returns. Its frame is entry 27: tools
   described once by JSON Schema, for every provider; the context put
   together from the journal for every call; nothing only one provider has.
   For the course's chat, entry 29 decides what goes into the context, which
   tools there are, what the model returns and what the journal records,
   and, since, the names and schemas of the tools. Still open: how a journal
   longer than the model's context is cut, and the contract of the route and
   the lesson — with it, how a task gets a module outside the standard
   library when the sandbox downloads nothing (entry 31).
6. **iPad.** Conflicts with "no server" for subjects that need a toolchain.
   Deferred.
7. **What the interface mockup leaves open.** The start screen is the first
   screen (entry 25 of the decision log); sending its request creates a
   course and opens its chat, and the dialog «Новый курс» does the same with
   a name and context (entry 28). The widgets are decided by entry 29. Open
   are the button of a kit in «Наборы», a course deleted or archived, the way
   from a course's page back to its chat, the mark of where a fact came from
   on a node of the route, context, more than one kit, and what is not drawn.
   Entry 31 decides the IDE and the image: none, the learner's own editor. Each with its options is in
   [draft/mockup/README.md](../draft/mockup/README.md), "What is open". Which
   comes first, speed or proof, is entry 22 of the decision log.
