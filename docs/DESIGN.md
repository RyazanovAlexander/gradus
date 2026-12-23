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
their own editor — no kit's container and no IDE in the browser (entry 31),
and the route and the lesson: the graph the model builds from the goal and
changes by its tool, the lesson, «Проверить» and «Пропустить», and the
verdict with its mark (entry 32). On 2026-12-09 it took in how a course of
many lessons is given to the model, and the date of a node (entry 33), and
the finish: proposed by the model, confirmed by the learner, blocked by no
state of the nodes (entry 34). The same day it took in the lesson in
code-server, the IDE in the browser, on the lesson's page, from a container
of the course that gradus builds on the learner's machine and that is also
the boundary of the model's commands, in place of the learner's own editor
and the sandbox of the OS (entry 35); the image, the container, the
model's commands in it and the lesson's screen with the IDE are built. On
2026-12-13 it took in entry 36: «Наборы», a page that only
shows the kits built into the binary — what each is for, its environment
with its versions, its IDE, what the tutor may run, whether its image is
built —, and creates no course; the kit's file, the server's API of the
kits, the page of the kits and the page of a kit are built. It does not
hold yet, though decided on 2026-12-16 by entry 41: more than one kit —
a kit a folder `kits/<id>/` with an image wholly its own, chosen by the
model in the goal —, which the tasks of the plan build.
The mockup's README lists the places found where this document differs
from it; a place it missed counts the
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
the basics to an advanced level. The owner is the first learner. The design must not be specific to Go or to
code: the same engine should later teach other subjects.

## Principles

1. **Nothing is written in advance.** Theory, tasks and checks are generated on
   the fly for the specific learner. There is no static lesson plan.
2. **The learner learns by doing.** The LLM is a mentor: what it does in the
   lesson's files for the learner, and what the learner writes by hand, is the
   model's judgment and the learner's wish (entry 38).
3. **The LLM builds the course.** The LLM builds the skill graph from the
   learner's goal and restructures it as it learns what the learner can do;
   no base graph is written as data (entry 32). Code does not impose
   pedagogical rules on the model (no fixed repetition schedule, no fixed task
   format), and neither does the teacher's prompt, which states facts and no
   prohibitions (entry 38).
4. **Bet on models improving.** LLM mistakes are tolerated today. The harness
   stays thin so that a better model gives a better tutor without a rewrite.
5. **Local and single-user.** Everything runs on the learner's machine. The only
   thing that leaves it is the call to the model the learner chose: through
   their own Claude Code or Codex under their subscription, or through an API
   with their key; a local model leaves nothing. One written exception: the
   build of the course's image, once, fetches programs, not the learner's
   data (entry 35); that of a kit of the learner's own, from hosts gradus
   does not check, once the learner confirms it (entry 45). gradus never
   handles the credentials of the learner's engines. There is no server.

## Core loop

A course begins in its chat (entries 28 and 29 of the decision log): the
tutor answers the request, asks what it needs through widgets, and drafts the
goal, which the learner confirms. The confirmed goal calls the model, which
builds the route to it: the whole graph to the finish, its far part as large
topics (entry 32 of the decision log). The loop below runs once the course
has a route.

1. The LLM picks a node of the graph and opens a lesson on it: a short piece
   of theory and a task, or several tasks given one at a time (entry 40),
   each described on its own step, seen when it is current, whose files it
   writes into a folder of the lesson in `workspace/`.
2. The learner solves the task in code-server, the IDE in the browser on the
   lesson's page (entry 35 of the decision log). The LLM is not called while
   they work but by their message in the chat; what they ask of it there it
   may do in the lesson's files, which the IDE shows (entry 38).
3. The learner presses «Проверить». gradus records the files of the lesson's
   folder, and the LLM decides how to verify the solution, based on the
   teacher prompt or on what the learner asked for — running it where it
   can — and gives a verdict marked `executed` or `judged` (entry 32). In a
   lesson of several tasks the check and the verdict are on the current
   task: «верно» opens the next, and the last one closes the lesson (entry
   40).
4. The LLM updates its picture of the learner's skills and reshapes the graph
   toward the learner's goal: it compresses the route when things are easy,
   and adds intermediate or side nodes when things are hard or when the
   learner asked a question.
5. When the LLM judges the goal reached, it proposes the finish, a card of
   the chat, and the learner confirms it (entry 34). gradus blocks no finish
   by the state of the nodes: the finish shows what is proven by doing, what
   was judged by eye, what rests on the learner's word and what is still
   ahead. The course stays
   open after it: lessons go on, and a new goal confirmed changes the route.

Triggers for an LLM call:

- A course was created: its request is the first thing the tutor answers
  (entry 29).
- The learner sent a message in the course's chat; a ready reply and a
  question or "stuck" are messages (entry 29).
- The learner sent a widget, or sent it again (entry 29).
- The learner confirmed the goal, «Подтвердить и построить маршрут»: the
  model builds the route (entry 32).
- The learner asks for a lesson, «Продолжить урок», while none is open
  (entry 32).
- The learner finished a task, «Проверить», or skips it, «Пропустить»
  (entry 32). What a skip means is the model's.
- The learner confirmed, in the chat, a kit the tutor wrote, «Подтвердить и
  собрать» (entry 45). The end of its build and of its example calls nothing.
- The learner gave the tutor a failure of the build or of the example of a kit of
  their own, «Отдать тьютору» (entry 45).

A question in a lesson is a message of the chat, and so is "I know this",
which the model marks «со слов» or checks by a short lesson (entry 34). The
finish confirmed calls no model. The LLM is never called on file save or on
a timer.

## Architecture

Four layers, all on the learner's machine except the model the learner
chose. Its call goes through the learner's own engine, Claude Code by
default, or through an API (entry 27 of the decision log).

```
1 · Learner
    Web interface (localhost)            IDE: code-server, in an iframe of
    pages under a rail of icons          the lesson's page, on an origin of its own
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
    give_verdict, change_route,  teacher prompt, route,    run, read_file, write_file
    start_lesson, widgets        journal, solution             |
        |                             ^                        |
        |  append                     |  reads                 |  executes: docker
        v                             |                        v  exec in the container
4 · Disk: state/ and workspace/ in the folder of each course; teacher/, kits/ in the binary
    state/                       teacher/, kits/<id>/      workspace/, mounted into
    journal.jsonl; projections   prompt.md, teacher.yaml   the container, no network:
    rebuilt from it in memory                              a folder for each lesson;
                                                           go test -race, go vet
```

The IDE and its container are entry 35's: the image and its build
(`internal/image`) and the course's container with the bridge of `/ide/`
(`internal/container`) are built, the model's commands run in that
container, and the lesson's screen holds the IDE, where the learner edits
`workspace/`.

The agent loop is the only place where the model runs.

### Layer 1 · Learner

- **Web interface** served by the local process on localhost: pages in the
  browser under a rail of icons with tooltips, which opens into a panel;
  the rail and the panel stay in place while the page scrolls beside them,
  and hold «Настройки» apart at their bottom; the panel opened stays open
  from page to page, kept in the browser;
  the lesson's page alone has no rail, and its top line leads back to the
  course's page (entry 25 of the decision log). The first page is the start
  screen, whose one field asks what the learner wants
  to learn and why (entry 25 of the decision log). The interface is in
  English, or in Russian once the learner chooses it on the page of the
  settings; the server gives each page in the language of the settings, its
  own words the learner reads with it, and the tutor answers in the
  learner's language whatever it is (entry 24 of the decision log).
- **«Мои курсы»** (entries 25 and 26 of the decision log): the list of the
  courses at `/courses`, a card for each, those changed last first; a card
  says where the course is — its goal still settled in the chat, its route
  before the first lesson, the node of its open lesson, or the next lesson
  to come — and opens the course where it opens.
  «Новый курс» leads to the start screen while there is no dialog. With no
  course the page says what a course is.
- **The course's chat** (entry 29 of the decision log): one column of
  messages under the course's name and a field at the bottom. The tutor's
  answer comes in a stream, and the tutor asks through widgets, cards in the
  chat that it fills in: a scale, a choice, a free text, ready replies above
  the field, and «Цель курса», the draft of the goal the learner confirms. A
  kit the tutor wrote for the course is a card too (entry 45): what the
  learner confirms of it, as on the page of a kit, then the build of its
  image and how its example ended; while the tutor writes it, the skeleton of the card. A
  course whose goal is not confirmed opens its chat (entry 28). A course
  created, a message and a widget sent call the LLM. The tutor's words are
  drawn by their Markdown, with TanStack Markdown, with no picture by its
  address and with HTML as text, their blocks of code highlighted, in the
  language each names, in the colours of the lesson's IDE and each with an
  action that copies it, a block of SVG drawn as the picture it holds,
  an image that loads nothing, and their formulas in LaTeX drawn, by Temml
  into MathML (entry 24); the learner's are text.
- **The course's page** (entry 32 of the decision log): a course with a
  route opens it. It shows the goal, the lesson to continue with
  «Продолжить урок», and the route: the whole graph to the finish, the far
  part as large topics the model splits when the learner comes near, so the
  far future is drawn without a precision it lacks. A node shows its state:
  current or ahead, added after a gap or a question, a large topic, and what
  is known — «со слов», «проверено на глаз», «подтверждено делом». The page
  is at `/courses/{id}`, the chat at `/courses/{id}/chat`; a link leads from
  each to the other, and the chat opens the page once the first route is
  built. The graph runs from top to bottom, a node a row, each after all it
  builds on, with the tracks between them on the left as a graph of commits
  draws its lines; it is as wide as the page's column and follows the
  window's width, with no scroll to the side.
- **The lesson** (entries 32 and 35): a page at `/courses/{id}/lesson`
  in three areas, which a menu of icons in its top line opens: the main area
  is the lesson — its theory and the tutor's words that opened it —, or the
  lesson's page, which the tutor writes to show a mechanism in motion, in a
  frame of an opaque origin that reaches neither the network nor gradus
  (entry 24, "the page of a lesson"), or the
  IDE, code-server of the course's container, in an iframe of an origin of
  the course's own, edge to edge; the panel on the right, which hides, has
  the tasks — the
  task, under «Об уроке» on a lesson of several, its tasks one at a time —
  those done or skipped and the current one, those after it counted,
  hidden (entry 40) —, and under them, always
  in sight, «Проверить» and «Пропустить», which call the LLM — and the
  course's one chat from the lesson on, where a question is a message.
  Beside the menu, the tokens the lesson took, and under the pointer what
  they are made of: its opening, its chat, its checks and its skips, the
  cache read apart (entry 42).
  Code of the tutor's text that names a file of the lesson, `NOTES.md`, is a
  link there, dotted at rest, which turns the main area to the IDE and shows
  the file in it, through a layer of gradus that does not name the IDE
  (entry 35, "the paths of the lesson's files").
  Nothing stands beside the IDE: its explorer and its terminal show the lesson's files and the
  learner's runs; the verdict is a card of the chat — «Верно» or «Неверно»,
  and whether it was reached by running or by eye, with the runs it rests
  on. «Продолжить урок» of the course's page leads to it, and with no lesson
  open asks the LLM for one first. Until the IDE runs, and once it has
  fallen, a card of its state takes its place, with the chat working beside
  it, so that the lesson's page opens without the IDE: Docker missing or out
  of the learner's reach, Podman or a rootless Docker in its place (entry
  35), or a Docker not able to hold the container's limits of
  memory and processes (entry 44), with «Проверить снова»; the image not built — what
  the course's environment is, how long its build takes, how much it
  downloads and from where —, with «Собрать среду», the learner's action and
  the only way the image is built; the image building, its step, its time
  and its last lines; failed, with «Собрать снова»; the container starting;
  the container fallen, with its code of exit and «Перезапустить». The page
  starts the container itself once the image is built (entries 32 and 35,
  "Decided since … by the frame of the lesson", and entry 35, "What the
  lesson's screen chose"). Built as the mockup's boards draw it, with the
  departures `draft/mockup/README.md` lists; the words that promise the IDE,
  «практика в IDE» of «Мои курсы» with no course, are the mockup's again
  (entries 26 and 35).
- **While the tutor works** (entry 39 of the decision log), each place the
  learner waits shows it by motion, not by a line of words: three dots for
  the tutor's answer in the chat, the lesson's skeleton for a lesson being
  prepared, a ring in «Проверить» and a running bar under it for a check, a
  frame with a sketch for a picture being drawn, a ring in «Удалить» for a
  course, or a kit, being deleted. The old words stay for a screen reader, and with
  less motion asked by the system nothing moves.
- **«Настройки»** (entries 25 and 27 of the decision log): the settings of
  gradus at `/settings`, a card of the model — a tile for each provider,
  Claude Code, Codex, the OpenAI-compatible API and Anthropic's messages,
  the model and, for an API, its base URL —, kept as soon as chosen, with
  no button, and used from the next call of the model; whether the API kept
  is called with `GRADUS_API_KEY`, which goes to the API gradus started
  with alone, never the key; under it, a card of the language of the
  interface (entry 24), English or Russian; and under that a card of its
  theme (entry 24), dark or light, which the IDE of the lesson (entry 35)
  and the code in the chat take too.
- **«Наборы»** (entries 36 and 41 of the decision log): the kits built into
  the binary at `/kits`, a tile for each, in the order of their ids — its
  picture, which writes its name, and what it is for, with no name under
  the picture (entry 41) —, the whole tile a link to the kit's page at
  `/kits/{id}`: its description, examples of courses on it — cards of a
  level, a title, a request and its topics, each with «Начать курс», which
  opens the start screen with the request in its field, for the learner
  to edit and send —, its environment — whether the
  image is built on this machine, by `/api/environment/{id}` when the page
  opens, by the heading, and the kit's own description of its environment,
  from its `image/`: Markdown drawn as the chat draws the tutor's words,
  or HTML in a frame with no script, dressed by the page in the theme and
  the colours of the interface; the Go kit's is HTML, the diagram of layers
  in the frames of the machine, Docker and the course's container —, and
  what the tutor may run, with its limit of time, as a terminal's synopsis.
  Both only show: no course is created, no kit chosen and, but for a kit of the
  learner's own, no image built there. A kit that is not there is not found, 404, as a course that is not
  there. Built as the mockup's boards draw it, the board of the kits taking
  its tiles from `kits/`, the board of a kit's diagram framed for the
  comparison (entry 26). Built by entry 45: the kits of the learner's own
  stand in the same grid, each by the name of its folder, whatever they are
  now, with the mark «Пользовательский» over the picture and, under what the
  kit is for, that it waits for a confirmation, cannot be read or did not pass
  its example, one not to be read with its folder in the place of a picture; the filter has a button for
  them, `/kits?own`; «Создать набор» opens the start screen with the beginning
  of a request; and what gradus cannot read, `kits.json` or the folder, is said
  over the filter. The page of one, with its mark: it says why the kit cannot be read, or shows what the
  learner confirms — what changed, the commands, the hosts, the boundary, every
  file —, and, once they did, builds its image, follows the build and the run of the
  example after it, and says how it ended, with the last lines and its check again. Both
  pages ask anew when the learner comes back to them, for the folder is changed outside
  gradus. The menu «…» of its tile and of its page deletes a kit of
  the learner's own, after a dialog that says what goes with it and which courses are on
  it, and, once it is deleted, what of it may be in Docker still.
- **Editor**: code-server, Coder's server of VS Code in the browser, with
  the Go extension `golang.Go`, gopls and the debugger Delve, its profiles
  of debugging given in its settings (entry 35 of the decision log). It
  runs in a container of the course, which holds it and the subject's
  toolchain and nothing of gradus or of an engine, with no network, as the
  learner's uid, with `workspace/` and gradus's cache mounted and nothing of
  the learner's home. gradus serves it under `/ide/{id}/{key}/`, by
  a key of the course's own that only gradus's pages are given (entry 46), of an origin of
  the course's own, `http://<id>.localhost` on its one port, where nothing
  else is, through `docker exec` to code-server's socket in the container,
  and checks `Host` and, on an upgrade to a WebSocket, `Origin`: to
  gradus's API the IDE's script is another site's. No site but gradus may
  frame it, in a sandbox, and a policy keeps its ordinary requests within
  that origin, which is a guard and no boundary (entry 45). The browser must
  take `*.localhost` for this machine, as Safari does from macOS 26. The
  lesson's page starts the course's container
  (`POST /api/courses/{id}/ide`), which
  stays while a page of the course is open — a stream of its events — and
  stops a minute after the last one goes, and when gradus stops; its state,
  from the image's build to the container starting, running or fallen, is
  given at that address and in the stream of the course's events. Its
  terminal is the learner's own, inside the same boundary; Copilot is cut
  out of the image and its AI features are off. It is the only editor: the
  learner's own is neither a choice nor a fallback.
- For subjects without code, the interface also holds the working area (a
  text editor).

### Layer 2 · Core

- **HTTP server and session**: serves the interface, receives the learner's
  messages, widgets and button presses,
  streams updates over SSE, renders the state files. It listens on 127.0.0.1
  and answers only who brings its token, which the learner opens once in the
  address gradus prints and the browser keeps in a cookie; without it a page
  says what to open, and the API is 401 (entry 46). The origin of a course's
  IDE does not ask for it yet. A course's stream
  gives the entries of its journal, the call under way when the page came,
  the pieces of the message the model is writing and the share of the
  subscription; a call's end holds the tokens it took, as the provider
  reports them, and the route the tokens of the open lesson, a projection
  of the journal (entry 42); one call runs in a course at a
  time, in gradus's own context, so a tab closed does not end it (entry 29
  of the decision log).
- **Agent loop**: a tool-use loop that runs until a verdict is reached. A "check"
  is a short agent run with tools, not a single API request. With an API
  adapter the loop is gradus's own, of 12 turns at most; an engine runs its
  own loop, bounded by gradus to 12 turns, or, for Codex, which has no limit
  of turns, to 12 calls of tools; either has 5 minutes a call (entry 27 of the
  decision log).
- **LLM client**: gradus's own `Provider` interface (entry 27). Behind it, an
  engine — the learner's Claude Code by default, or the learner's Codex —
  started one process per call, locked to gradus's tools, which
  it reaches through gradus's MCP server — gradus itself, which the engine
  starts as `gradus mcp -course DIR -call N` over stdio, with the course's
  folder and the call, whose journal up to the call's start
  it reads for the state its tools check (entry 32), and which
  runs their calls one at a time, in the order they came; or an API adapter on
  `net/http`, for the OpenAI-compatible format (OpenAI, OpenRouter, Ollama,
  llama.cpp) or Anthropic's messages. The learner chooses on the page of
  the settings, kept in `settings.json` of the folder of courses, or for one
  run by flags — `-provider`, `-base-url`, `-model` —, with the key of an API
  in `GRADUS_API_KEY`; with neither, Claude Code with its own model (entry
  27).

### Layer 3 · Tools and context

- **Context assembly** (done by the core before the call, not a tool): teacher
  prompt, current state, journal, the learner's solution. In the course's
  chat: the teacher prompt as the system prompt, the course's journal, whole
  and in order, as a conversation, with the time of each entry, and today's
  date; nothing else (entry 29 of the decision log). Once the course has a
  goal, also the route as it stands, after the journal, the last verdict
  on each node with its time and the node of the open lesson marked, and
  the open lesson; and the learner's solution as the files of the lesson's
  folder that «Проверить» recorded, within its bounds (entries 32 and 33).
  Once the course has lessons, the journal is given shortened, always and
  by the count of lessons of the projection of the lessons, the same for
  every provider, while the journal itself does not change (entries 33 and
  43), and it does not grow with the length of the course: the course's
  opening and the current lesson whole; the lesson before the current one
  without its raw evidence — a snapshot by paths and sizes, the files
  written and read, the output of runs and the results of the search left
  out, each said by a mark of gradus's, the theory and the task left out
  —; the ten lessons before it each as one line of gradus's — its node,
  title, folder and the paths of its files, verdicts with their marks and
  dates, how it closed, its changes of the route by their keys and
  reasons, and the tutor's summary of it, written in the `start_lesson`
  that followed it —, followed by the learner's messages and answers in
  the lesson; an older lesson is not given, and `search_journal` finds
  it. Before the lessons, the course's memory, the tutor's notes kept by
  `remember`, 8,000 characters at most, as it stood when the current
  lesson opened: a note set in the lesson is seen as its call among the
  lesson's turns, and in the memory from the next lesson on. The goal
  confirmed last is given whole wherever it is. All but the current
  lesson and the route is held to 100 thousand characters, the learner's
  words counted, whatever the course's length (entry 43). The context goes from what does not change to what
  does, so that the provider's cache holds its head from one call to the
  next (entry 33, amended on 2026-12-17): the system prompt; the turns
  before the current lesson — the opening, the goal, the memory, the
  lines and the lesson shortened —, the same in every call until another
  lesson opens; the current lesson; the route and today's date last. An engine
  gets the first two in its system prompt's file, the only part its cache
  keeps between calls, and the rest on stdin; Anthropic's own API is sent
  marks of the cache on the system prompt, the end of the turns before the
  lesson, the end of the lesson's turns, before the route and the date, and
  the last message.
- **Execution and files**: `run`, `read_file`, `write_file`, given once the
  goal is confirmed (entry 32). `run` takes a list of arguments, not a line
  of a shell, and accepts only
  the commands listed in `teacher.yaml`, with a limit of time; `write_file`
  and `read_file` reach only inside the course's `workspace/`. The model's
  commands run in the course's container, by `docker exec`, as the
  learner's uid and with `umask 022`, and their limit of time is enforced
  inside it, since a `docker exec` killed on the machine leaves its command
  running: the container is their boundary — no network, no capability,
  `no-new-privileges`, a read-only root, only `workspace/`, gradus's cache
  and its own temporary folders writable, nothing of the learner's home
  (entry 35 of the decision log), at most 4,096 processes and three
  quarters of the memory Docker has, with no swap (entry 44) — on a
  Docker that cannot hold the limit of processes or of memory no container
  starts, and one that cannot hold that of swap is said over the IDE —. A kit
  widens it only by a name of gradus's short list in its `kit.yaml`
  (entry 44) — user namespaces of the learner's own, where a network of
  their own is theirs, the randomization of a process's addresses
  turned off by itself, as ThreadSanitizer and gdb do, and the
  hardware's counters of the container's own processes, as perf counts
  them, by gradus's profile of seccomp, Docker's with the rules of those
  names more, and a TUN device —, never by a capability or a network; the
  kit's page and the card of its build say so in gradus's words. `write_file` refuses paths under
  `.vscode/` and files `*.code-workspace`, which the IDE reads and may act
  on, and the container of a kit of code-server has an empty folder,
  read-only, over the workspace's `.vscode/`, whatever wrote it, since its
  settings start programs by themselves (entry 35, "The settings of a
  folder"). A command starts the course's container if it does not run, and holds
  it while it runs, as an open page does; with no container to run in — no
  Docker, or one that cannot limit it, the image not built, a container that
  crashed — `run` refuses,
  saying why. In an API's loop `run` reaches the container in gradus itself;
  in `gradus mcp`, which an engine starts, it asks gradus's own API,
  `/api/courses/{id}/run`, which checks the command again. The list names
  the start of each command, its flags and whether paths follow, and the
  program is the container's toolchain. The allowlist alone would not hold:
  `go test` runs the code the model wrote. `write_file` writes only in the
  folder of the lesson open when it writes — one the same call may have
  opened —, and with none open it writes nothing; it replaces a file only
  while the file is as the tutor last saw it, so the learner's edits since
  then stay, and `read_file` gives a long file in pages (entry 38); `start_lesson` makes a
  new folder, never one that holds or lies inside an earlier lesson's.
  This is a safety boundary, not a pedagogical one. The chat has none of
  them.
- **State writes**: in the chat, the widgets and the draft of the goal (entry
  29); with the route and the lesson, `change_route`, `start_lesson`,
  `give_verdict` and `show_page`, the lesson's page (entries 32 and 24); at the finish, `propose_finish` (entry 34). What
  the model gives beyond its words to the learner goes only through tool
  calls, not through free-form JSON; each tool is described once, by JSON
  Schema (entry 27). A widget's tool returns at once; the learner's answer
  comes with the next call. The chat's tools — `ask_scale`, `ask_choice`,
  `ask_text`, `offer_replies` and `draft_goal` —, their schemas and the
  entries they make are in entry 29; those of the route and the lesson, in
  entry 32; that of the finish, in entry 34. The course's memory is the
  tutor's notes, by key, set by `remember` from the opening on, and the
  summary of a lesson a field of the `start_lesson` that follows it,
  `previous`; `search_journal` only reads the journal — by a text, by a
  node, or a lesson whole (entry 43).

- **A kit of the learner's own** (entry 45): `read_kit`, `write_kit` and
  `show_kit`, given until the goal is confirmed, and after it while the
  course's kit is the learner's own or it has none. The first gives the contract of a kit's
  folder, which no prompt holds, and files of a kit a course may take or of the
  course's draft; the second writes several files of a draft, begun from such a
  kit or from nothing, whole or by the replacement of a piece, and answers with
  every fault gradus finds in the draft as a kit. They write in the draft of the
  course's folder alone, and build and run nothing. A result is 34 KB at most,
  since the engines cut a longer one. The third shows the learner a draft that
  has no fault, as a card: gradus makes it once the tool's result comes, from the
  files on the disk, if they are still the ones the tool showed, and keeps it in
  the journal with that result; the model is not given it. The contents of a
  kit's files are left out of the context of later calls, which are told which
  drafts the course holds.
  That a kit may be written, and what becomes of it, is said by `teacher/kit.md`.
  The learner confirms the card by `POST /api/courses/{id}/kit`, with the call
  that showed it and the hash: the draft takes the kit's place, the entry
  `kit.confirmed` is written, the model is called on it and the image built,
  neither waiting for the other. `GET /api/courses/{id}/kit/{tool}` gives the
  files of the card while it may be confirmed, and else why it may not. A failure of
  the build or of the example of a kit goes to the tutor by `POST
  /api/courses/{id}/kit/failure`, with the kit, the hash and the stage: gradus writes
  `kit.failed` with what it remembers of it — the step or the outcome, the code, the
  time and the end of the output —, and calls the model, which is told it as gradus's
  data. The action is where the learner sees the failure, on the card of the kit in the
  chat and in the IDE's place in the lesson, `web/src/KitFailure.tsx`. The chat
  draws the card, in the course and in the lesson, by the parts of the page of a
  kit, `web/src/ChatKit.tsx` and `KitCard.tsx`: one that waits, with its
  confirmation; one confirmed, with the build of its image and the check of its example
  while the kit in the learner's folder is that very one; one replaced or out of date, which
  confirms nothing; and one whose kit is gone, deleted since.

### Layer 4 · Disk

- `teacher/` — the "teacher" is a folder of the repository, embedded into the
  binary (entry 9 of the decision log): `prompt.md`, the system prompt of a
  course's chat until the goal is confirmed, the same for every subject, and
  `route.md`, the part of the route and the lesson added once it is (entries
  9 and 32), and `kit.md`, the part for a kit of the learner's own, added while
  a call has the tools that write one (entry 45). A subject's practices and how to verify come with the kit, and
  its prompt may suggest a graph in words, but no base graph is kept as
  data.
- `kits/<id>/` — **a kit is a folder of the repository**, embedded into the
  binary but its example, and gradus knows only its contract, no kit by its
  name (entry 41):
  - `kit.yaml` — its id, name, purpose and description, for «Наборы», in
    both languages of the interface (entry 36); `categories`, one or more,
    each its key and its name in both languages, by which «Наборы» filters
    its tiles; `tutor`, what the tutor is told of it before the goal, so
    that it can choose it; `examples`, one to three examples of courses
    on it, for its page, each a title, a level, a request and topics, in
    both languages; and, optional,
    `hosts`, the hosts its build reaches, `steps`, the names of its steps in
    English, `build`, the facts of its build for the card of a build — what
    the environment holds, its time, its download, its place on the disk —,
    and `container`, what gradus needs to run its image — the relay to the
    web interface the learner works in, a command of its image, whether
    that interface is code-server, the paths it writes, the path of its
    cache;
  - `kit.svg` — the picture of its tile, read strictly (entry 36);
  - `prompt.md` — the subject's part of the prompt, added after `route.md`
    once the goal is confirmed;
  - `teacher.yaml` — what the model may run, with its limit of time
    (entries 14 and 35), which of the commands only read, checking nothing
    (entry 32), and the command of the example; it may hold no
    command, and then no limit and no example, and a course of the kit has
    no `run`;
  - `image/` — the image of the kit's container, wholly the kit's: its
    `Dockerfile`, the files it copies, and, if it has one, the description
    of its environment, in Markdown or in HTML, in each language of the
    interface, which the kit's page shows;
  - `example/` — a lesson's folder, which the command of the example passes
    in a container of the kit: a test with Docker builds the image of every
    kit, starts its container and runs the example there. The binary does not
    embed it — gradus never reads it while it runs, and Go cannot embed a
    module of its own, as the Go kit's example is —; the tests read it from
    the repository's folder.

  The model chooses the kit of a course by the field `kit` of `draft_goal`,
  from the list of the kits gradus adds to the prompt before the goal, and
  the learner confirms it with the goal (entries 29 and 41). The server
  gives the kits' tiles at `/api/kits`, the learner's own among them (entry
  45), a tile's picture at
  `/api/kits/{id}/picture` and a kit at `/api/kits/{id}`: its description,
  and the commands and the limit of `teacher.yaml`; the interface shows
  them at `/kits` and `/kits/{id}`, with the state of the kit's image from
  `/api/environment/{id}`. **Built today**: the package `kits` reads the
  folders of `kits/`, each by `kit.yaml`, `kit.svg`, `prompt.md` and
  `teacher.yaml`, and the tests add a kit of their own; sixteen kits, those
  `kits/` holds, `kits/compilers/` the latest; the course's kit chosen in the
  draft of the goal, from the list of the kits by their `tutor` in the
  prompt before the goal, its `prompt.md` and its commands the course's
  from the goal confirmed last, and a course whose goal names no kit told
  so, with no `run` until it has
  one; its image in its folder's `image/`, wholly the kit's — code-server,
  Go, gopls, Delve, the Go extension, Debian's `gcc` and `libc6-dev` —, the
  hosts of its build and the English names of its steps in its `kit.yaml`,
  built by gradus for the learner's uid under a tag of the kit, with a
  volume of the cache of the uid and the kit — both, of a kit of the learner's
  own, by the hash of the folder it lies in too (entry 45) —, a course's container from the
  image of its kit, and a course of no kit with no container and no IDE;
  the description of its environment, HTML, in its `image/` too; the
  kit's container from what its `container` names — the relay of the
  bridge, code-server for the show of a file and the theme, the tmpfs and
  the cache —, started with `--interactive`, its limit held as the image
  allows, stopped when a goal names another kit, and the card of a build
  with the kit's facts of its `build`; its example, a module of Go with a
  test that `go test -race` passes, and the test with Docker of every kit,
  the kit of the tests among them, whose image has one program of its own
  and no shell — on a change of gradus's code that kit and the one its
  tests run in, and each other kit on a change of its folder, on a runner
  of CI of its own, a kit of `ci: false` by its author alone (entry 41);
  after a build that ended well, the removal of the kit's images of
  earlier versions for the uid, of those of no kit and of the volume of the
  cache of one uid, by their tags, an image a container was made of kept,
  said in gradus's log; and of those, with the volumes of their caches, of
  the kits the binary once had, by their ids in `kits/retired.go`, while
  what Docker holds of a kit of the learner's own whose folder is gone is
  only named in the log, with the commands that remove it.
- **The learner's own kits** (entry 45; **built today**: the registry, which
  reads them each time the kits are asked for, by the bounds of entry 45,
  and holds each with its hash or the reason it cannot be read; the
  confirmation, `GET /api/kits/{id}/confirmation` and `POST
  /api/kits/{id}/confirm`, which builds the kit; what puts a draft in the
  place of a kit; and the return of the version it replaced, `POST
  /api/kits/{id}/previous`; the page of a kit, which has the confirmation
  and the build; their tiles in «Наборы»; what the lesson says of one
  gradus may not use now; the tutor's tools that read a kit, write a
  draft and show it, and its card in the chat, with its confirmation and its
  build; the run of the example, `internal/example`, and how it ended, on the
  card, on the page and on the tile, `web/src/KitCheck.tsx`; the deletion, `DELETE
  /api/kits/{id}`, with `GET /api/kits/{id}/deletion` for its dialog, `web/src/KitDeletion.tsx`; and the
  learner's actions on
  a failure, the return among them, `web/src/KitFailure.tsx`) lie outside the binary,
  `kits/<id>/` of the folder of courses, of the same contract, each known
  inside gradus as `own-<id>`. gradus builds, runs and tells the model
  nothing of one until the learner confirms its very files, by the
  hash of the whole folder, kept in `kits.json` beside `settings.json`; a
  file changed asks for the confirmation again, and until then a course of
  the kit has its chat, with no `run` and no new container, and its tutor
  is told so, though no word of the kit; its lesson says so in the IDE's
  place, or in a strip over an IDE that runs from the version confirmed
  earlier, leads to the kit, and asks again when the learner comes back. A command of the model takes the
  kit as it is when it comes, in the loop of an API and through `gradus
  mcp` alike, and runs in a container of the very version confirmed. A kit
  the tutor
  writes is a draft, `kits/<id>/` of the course's folder, until it is
  confirmed; then it takes the place of the kit there, whose version is
  kept in `kits/.previous/<id>/` until the new one is built, and can be put
  back with no build; the state of the environment, and of a course's IDE, names it,
  `previous`, beside a build that failed, while its image is there. A gradus stopped in the middle leaves no kit confirmed
  whose files the learner did not confirm, and files they never confirmed
  are never erased by a replacement, but kept in `kits/.kept/`. After the build of one gradus runs its example in a
  container of the kit made for it, of the boundary and the limits of a course's,
  with its files in `.examples/` of the folder of courses, and removes both. How it
  ended — passed, failed, past the limit, or the container did not start — is in the
  mark of `kits.json`, in the state of `/api/environment/{id}`, which gives the end of
  the output while that gradus runs, and on the kit's tile of `/api/kits`; `POST
  /api/environment/{id}/example` runs it again. It blocks nothing, and the tutor is told
  in a line of one that did not pass; so it is of a kit whose files are no longer those of
  the last card confirmed in the course, the version before put back among them. A deletion takes the kit out of use by one rename,
  into `kits/.removed/<id>`, then removes its containers, its images and the volume of its
  cache, its mark and its files; the courses stay, told that the kit is gone. Where Docker
  does not answer the rest goes all the same, the answer names what may be left, and
  gradus finishes at its next start. Docker's cache of builds keeps the layers by its own
  rules, so how much room comes back gradus does not say. A kit that
  cannot be read stands in «Наборы» with the reason and stops nothing.
- A folder of courses, `gradus/courses` in the system's folder of the data
  of programs — `~/.local/share` or `$XDG_DATA_HOME` on Linux,
  `~/Library/Application Support` on macOS, `%LOCALAPPDATA%` on Windows
  (entry 30) — or the one the flag `-courses` names, with `settings.json`, the learner's settings — the model, the
  language and the theme of the interface (entries 24 and 27) —, `token`, gradus's
  token, readable by the learner alone (entry 46), and in it
  one folder for each course, named by the time it was
  created, `2026-12-08-153012-k7f2` (entries 28 and 30 of the decision log),
  which holds:
  - `state/` — `journal.jsonl` (append-only log of everything that happened
    in the course); its projections, such as the graph, are rebuilt from it
    in memory each time they are read, and no file holds them yet (entry 32);
  - `workspace/` — a folder for each lesson, named by the model: statement,
    tests, the learner's solution. The next lesson writes a folder of its
    own, and gradus deletes nothing here (entry 32). A course has it once it
    has a task.
- The subject's toolchain is in the course's container (entries 35 and 41
  of the decision log), from the image of the course's kit, which gradus
  builds on the learner's machine, once, on the learner's explicit action,
  from the kit's `Dockerfile` in the binary, with the learner's uid and gid
  as its build arguments. What is in the image is the kit's: a toolchain, a
  server, an IDE or none; gradus requires nothing of it and adds nothing to
  it. The boundary is gradus's: the container starts with no network, no
  capability, a read-only root, as the learner's uid, with a limit of
  processes and memory (entry 44), widened only by a name of gradus's
  short list the kit gives (entry 44). The build
  alone
  reaches the network, for the kit's programs, from the hosts the kit's
  file names; the kits of this repository pin each download by version and
  sha256 and their bases by digest; no image is pulled ready and gradus
  releases none. Each kit has its own image, under a tag of its own, and
  its own volume of Docker's for its cache, named by the learner's uid and
  the kit; the home of the container is a tmpfs, lost when the container
  stops. The learner needs no toolchain on the machine; gradus's cache of
  entry 31 on the machine, `~/.cache/gradus`, is no longer used and may be
  deleted. A task uses what the container holds, as the kit's prompt says:
  the commands download nothing (entry 32).

## State **(decided by entries 28, 32, 33, 34 and 43, except the intermediate runs)**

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
  mistakes reversible. A last line cut off by a crash is set aside, never
  cut away: gradus ends it and appends an entry of its own that names it
  (entry 30). One gradus at a time writes into a course: its first action
  there takes the course until it ends, and another over the same folder of
  courses only reads it (entry 30). «Удалить» erases a course's folder whole, with its journal,
  after the learner confirms it: the end of the course, not an edit of its
  journal (entry 37).
- **The graph is a projection of the journal** (entry 32). The model does not
  return a new graph. It changes it by one tool, `change_route`, whose call
  adds, changes, removes nodes and marks them «со слов», with a reason; gradus
  checks the graph it leaves — keys, no cycle, bounds — and applies the
  change whole or not at all, and the journal records the call as every call
  of a tool. The model restructures freely, and it stays possible to see why
  the learner ended up at a node and to roll back.
- **The state of a node** is derived from the journal: current or ahead,
  added from another node, a large topic, and what is known, which the last
  verdict on the node sets — «подтверждено делом» by a verdict «верно»
  reached by running, «проверено на глаз» by one reached by judging — and,
  with no verdict, the model's mark «со слов» (entry 32). A lesson of
  several tasks gives the node «верно» once every task is right, reached by
  running if any of them was; «неверно» on a task is the node's at once
  (entry 40).
- **Each verdict records how it was reached**: `executed` (tests or commands
  ran) or `judged` (the model assessed the text). The mark is gradus's: a
  verdict that names a run of the same call, which ran within the boundary of
  execution — the course's container (entry 35) —, of a command that checks,
  not one the kit says only reads (entry 32), is `executed`. Judged verdicts are the ones to trust less and to re-evaluate
  later. The result of a verdict names the folder of its lesson, which is
  that lesson's alone: the verdict is read on that lesson whatever the order
  in which the provider gave the results of one call (entry 32).
- **Each node carries the date of its last verdict**, of either kind, given
  with that verdict in the route of the context, `verdict: {passed, mark,
  at}` (entries 11 and 33): whether and how the node was last confirmed, and
  when. A mark `said`, a skip and a lesson opened do not change it. The date
  is read from the journal alone: a verdict given in the call under way has
  none until its result is written. This is data, not a rule: the model has
  no sense of time, and without the date it cannot decide whether something
  needs revisiting.
- **The course's memory and the summaries of its lessons are projections of
  the journal** (entry 43): each note is a call of `remember`, and each
  summary the field `previous` of a call of `start_lesson`; no entry of a
  new type is written.
- **The finish is a projection of the journal too** (entry 34): the model's
  proposal is a call of the tool `propose_finish`, the learner's
  confirmation the entry `finish.confirmed`, and the course is at its finish
  when its latest confirmation comes after its latest goal confirmed. What
  is known of the nodes at the finish is the route's projection up to the
  confirmation. The finish locks nothing.
- **Intermediate test runs are logged locally without calling the LLM**, so the
  model can tell "solved first try" from "solved on the fifteenth attempt"
  **(deferred, entry 13)**: the learner runs tests in their own terminal,
  which gradus does not see; meanwhile each «Проверить», with its snapshot
  and verdict, is the signal.

## Verification

The LLM decides how to verify. Three things make that work:

1. An execution tool, so the model can run `go test -race`, an SQL query or a
   script itself.
2. A fact in the teacher prompt: a reading of code misses what shows only
   while it runs, and a run of what shows a solution works misses what a run
   that would show it wrong finds (entries 6, 32 and 38).
3. The `executed` / `judged` mark on each verdict, set by gradus: the verdict,
   `give_verdict {passed, runs}`, names the ids of the runs it rests on, and
   is `executed` when they are runs of the same call that ran within the
   boundary of execution in the lesson's folder, one of them at least of a
   command that checks and does not only read (entries 6 and 32). Only a
   verdict «верно» reached by running makes a node «подтверждено делом».

Where `run` refuses — no container to run in: Docker missing, rootless or
Podman in its place, or not able to hold the container's limits, the image not
built or building, a container that crashed (entry 35) — the model is told why, and a verdict it gives is `judged`.
What «Проверить» does while there is no container stays open («Open
questions», 7): today it calls the model as it does with one.

Where nothing can be executed (history, philosophy), nobody verifies the model
and its mistakes are accepted. The cheap mitigation is asking the model for
sources the learner can spot-check.

## Repetition

There is no fixed repetition schedule. In hierarchical subjects, later skills
depend on earlier ones, so earlier material is revisited naturally. Explicit
repetition happens when the LLM decides it is needed or when the learner asks.
To decide it, the model is given the date of each node's last verdict with
the route (entry 33), and the prompt adds no rule of repetition.

## Stack **(proposed but for the frontend, the IDE, the agent loop, the LLM client, execution and the teacher)**

| Layer | Choice | Alternative and when it is better |
|---|---|---|
| Core language | Go, single binary | TypeScript, for a ready-made agent runtime instead of an own loop |
| HTTP and interface | `net/http`; the build of the interface served from `embed`; JSON and SSE | — |
| Frontend | **Decided, entry 24:** an SPA in React 19 and TypeScript 7, built by Vite 8, checked by Biome and Vitest in Node and Chromium; its words in English and Russian, its own, with no library; no editor of its own: the lesson's page frames the IDE (entry 35) | — |
| IDE | **Decided, entry 35:** code-server 4.149.1 (MIT) in a container of the course, from an image gradus builds on the learner's machine by `docker build` — Go, `golang.Go` 0.58.0 from Open VSX (MIT), gopls v0.24.0, Delve v1.27.2, Debian's `gcc` and `libc6-dev` —, framed under `/ide/` of gradus's origin through `docker exec`; Docker on the learner's machine; the image and its build, `internal/image`, and the container with the bridge of `/ide/`, `internal/container`, are built, and the lesson's screen with it. **Entry 41:** the image is its kit's whole, these programs the Go kit's, and the IDE of a lesson the kit's web interface | OpenVSCode Server, `code serve-web`, Eclipse Theia, an editor in the SPA, the learner's own editor: rejected, entry 35 |
| Agent loop | **Decided, entry 27:** an own loop for an API adapter, of 12 turns at most; for an engine, its own loop, bounded by gradus in turns and time | Eino or ADK Go: rejected, entry 27 |
| LLM client | **Decided, entry 27:** an own `Provider` interface; the learner's Claude Code by default, the learner's Codex, locked by its configuration and a catalog of gradus's own and watched in its stream, and adapters on `net/http` for the OpenAI-compatible API, which also opens local models, and for Anthropic's messages; chosen by flags | A library over several providers: rejected, entry 27 |
| Model output | **Decided, entries 24, 29, 32 and 34:** the tutor's words as Markdown, drawn by the interface, the rest by tool calls only — the widgets and the draft of the goal; `change_route`, `start_lesson` with the steps of a task, `give_verdict` with their marks; `propose_finish` | Free-form JSON with parsing: more fragile and provider-dependent |
| Execution | **Decided, entry 35:** `docker exec` in the course's container, with a command allowlist from the teacher config, `umask 022` and a limit of time enforced inside by `timeout -s KILL`; the container has no network, no capability, a read-only root, and runs as the learner's uid. **Decided and built, entry 44:** a limit of processes and memory for every course's container, and a kit that widens the boundary only by a name of gradus's short list — user namespaces of the learner's own, the randomization of a process's addresses turned off by itself and the hardware's counters of the container's own processes, by gradus's profile of seccomp, and a TUN device. Built: in gradus through the learner's `docker` program, `internal/container`, and from `gradus mcp` through gradus's own `/api/courses/{id}/run`; no `run` without the container. The sandbox of the OS of entry 31 is removed | The sandbox of the OS kept beside the container: rejected, entry 35 |
| State | Files: `journal.jsonl`, and its projections rebuilt from it in memory (entry 32) | JSON files of projections, once reading the journal is too slow; SQLite (`modernc.org/sqlite`, no cgo), once queries over the journal are needed |
| Teacher | `teacher/prompt.md`, `route.md` and `kit.md`; a kit's folder `kits/<id>/`, its `kit.yaml` and `teacher.yaml` read by `go.yaml.in/yaml/v3` | — |

## Development environment

The project itself is developed in a dev container (`.devcontainer/`): Go,
Node, the tools of the checks, the browser the interface is tested in and
compared with the interface mockup in (entries 24 and 26 of the decision
log), gopls, Claude Code, the GitHub CLI and Docker at pinned versions. It is
the developer's environment, not part of the product: a learner needs no dev
container. When gradus runs inside it, the dev container is the learner's
machine: gradus builds the image of a course's container and starts the
container through the dev container's own Docker, below, and the lesson's
IDE and the model's commands run there (entry 35).

The container of a course was probed there on 2026-12-09, as entry 35
records: the image built, the container with no network as the learner's
uid, the bridge of `/ide/`, the iframe in Chromium through Playwright, `go
test -race` inside, and what it reaches, by `tools/hostlog/` and `strace`
on the daemon. Its tests need the dev container's Docker, and CI a job with
Docker of its own.

Docker in Docker (entry 19, amended by entry 35): the container
runs a Docker daemon of its own — Docker's static release and the buildx
plugin, at pinned versions with their sums —, privileged, started by
`.devcontainer/dockerd.sh` each time the container starts, with its images
and containers in a volume of their own on `/var/lib/docker`, which may be
created beforehand as a bind on a folder of another disk, as
`.devcontainer/devcontainer.json` says; `vscode`
reaches it through the group `docker`. It is there to build and test the
container of a course where gradus is developed. A privileged container with
`sudo` is root on the host for whatever runs in it.

CI runs the checks inside the stage of the same image that holds their tools.
How quality is held — the checks, CI, the review that ends every task — is
in [QUALITY.md](QUALITY.md) and in `AGENTS.md`, "Finishing a task".

The work is planned in files of the repository: [RUN.md](../RUN.md) holds the
rules of a task and the current epic, split into tasks of one review each;
`run/` holds the epics for later, the tasks outside an epic and what was put
off; a done task moves to an archive under `docs/plan/`.

## Out of scope for now

- A server, multiple users, a catalog of teachers with a launcher, a
  reverse proxy or an orchestrator (entry 8). «Наборы» is not one: it only
  shows the kits built into the binary, and launches, proxies and
  downloads nothing (entry 36); with the learner's own kits, folders on
  their machine, it is still none: no kit comes by a link, and none is
  shared (entry 45).
- A kit's container with gradus and the engines in it, teacher dev
  containers, an image released by gradus to a registry: entries 31 and 35
  reject them. The container of a course (entry 35) holds code-server and
  the subject's toolchain alone, from an image built on the learner's
  machine.
- Docker Desktop on macOS and Windows with Docker: not checked, Windows not
  decided, and both accepted as a risk (entry 35).
- Podman, and Docker without root: a course's container does not run on
  them, probed on 2026-12-23; gradus knows them and says so on the card in the
  IDE's place (entry 35). A learner who asks for Podman brings it back.
- Ubuntu's Docker of a snap: not checked; its `docker` program does not see
  gradus's temporary files, and the card of the container says to start gradus
  with `TMPDIR` in the home folder (entry 44); whether its daemon reaches the
  default folder of courses, which is hidden, is not known (entry 30).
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
   diagnostic tasks by binary search over a base graph, which entry 32 has
   since dropped, with everything below the found level marked "presumed
   mastered"); it is not built into code, and the model may still choose it.
5. **The LLM call contract.** Exactly what goes into the context, the tool
   schemas, and what the model returns. Its frame is entry 27: tools
   described once by JSON Schema, for every provider; the context put
   together from the journal for every call; nothing only one provider has.
   For the course's chat, entry 29 decides what goes into the context, which
   tools there are, what the model returns and what the journal records,
   and, since, the names and schemas of the tools. For the route and the
   lesson, entry 32 decides the same: the tools, the triggers, the context
   and the verdict, and that a task uses the standard library alone while
   the commands download nothing (entries 31 and 35); since 2026-12-16 a
   task uses what the container of the course's kit holds, and the model
   chooses the kit in `draft_goal`, from a list of the kits in the prompt
   before the goal, and gets the kit's part of the prompt after (entry
   41). How a journal longer than the
   model's context is cut was decided on 2026-12-09, entry 33: always and by
   the count of lessons, the current lesson whole, the three before it
   without their raw evidence, each older one as a line, within a bound of
   gradus's own; the journal itself does not change. The size of a call in
   tokens is in the journal since entry 42, and the head of the context, up
   to the current lesson, is read from the provider's cache since
   2026-12-17. Since 2026-12-20, entry 43, the context does not grow with
   the course: one lesson shortened before the current one, ten as lines
   with the tutor's summaries, none older, the tutor's memory of the course
   at the head, and a search of the journal for the rest. Open with it: the
   route of a long course, given whole, which grows with the graph the
   model builds, a node 150 to 250 characters — to return to when a
   course's route passes about 30,000 characters, by giving nodes long
   mastered shorter —; and the growth within one lesson, each «Проверить»
   of the current lesson given with its snapshot whole, 25 to 104 thousand
   characters in a lesson of the owner's course.
6. **iPad.** Conflicts with "no server" for subjects that need a toolchain.
   Deferred.
7. **What the interface mockup leaves open.** The start screen is the first
   screen (entry 25 of the decision log); sending its request creates a
   course and opens its chat, and the dialog «Новый курс» does the same with
   a name and context (entry 28). The widgets are decided by entry 29.
   «Наборы» is decided by entry 36, on 2026-12-13: a page of the kits
   built into the binary, each opening on a page of its own, `/kits/{id}`,
   with no button of a kit — the model chooses the kit —, built the same
   day. A course is
   deleted by entry 37, on 2026-12-14: its folder erased whole, after the
   learner confirms it, and no archive. More than one kit is decided by
   entry 41, on 2026-12-16: a kit a folder of its own, chosen by the model
   in the goal, its image wholly its own; kits the learner writes, or the
   model at the learner's request, are decided by entry 45, on 2026-12-22,
   and built the same day; the IDE of every kit left gradus's own origin for one
   of its course's own, for them, the same day.
   Open are context and what is not drawn.
   Entry 31 decided the IDE and the image: none, the learner's own editor; entry 35 decided
   otherwise on 2026-12-09: code-server in the browser, on the lesson's
   page, in a container of the course built on the learner's machine, which
   is also the boundary of the model's commands. How the lesson's page holds
   the IDE, and its states — Docker missing or out of reach, the image not
   built, building or failed, the container starting or fallen —, is drawn
   in the mockup and agreed by the owner on 2026-12-09, and built on
   2026-12-10, with the departures it lists:
   [draft/mockup/README.md](../draft/mockup/README.md), "The lesson with the
   IDE". Open with it: whether a build of the image may be cancelled, and
   what becomes of one when the learner leaves the page; what «Проверить»
   does while there is no container — no Docker, no image, a build running
   —, since the model's commands run in it, while the chat and the lesson's
   card work beside the IDE's state. Entry 32 decides the mark of where a fact came from
   on a node of the route, and the way from a course's page back to its chat. Each
   with its options is in [draft/mockup/README.md](../draft/mockup/README.md),
   "What is open". Which
   comes first, speed or proof, entry 22 of the decision log, was decided
   on 2026-12-09 by entry 34, with the finish: the model's, by the goal, and
   the finish shows what is proven; how the finish looks is drawn in the
   mockup and agreed by the owner on 2026-12-09, and built the same day,
   with the departures entries 26 and 34 name:
   [draft/mockup/README.md](../draft/mockup/README.md), "The finish".
8. **A page of the lesson in motion.** The tutor draws a simple picture as
   SVG within its text (entry 24, decided on 2026-12-14). A mechanism better
   shown in motion — goroutines moving between the queues of the scheduler,
   a goroutine parked on a channel — is to be a page of the lesson of its
   own, written by the model as Claude's artifacts are, the owner's decision
   of the same day. Decided on 2026-12-14, entry 24, "the page of a lesson":
   the tutor makes it by a tool of its own, `show_page`, kept in the journal,
   64 KiB at most; the learner sees it in an area of the lesson of its own,
   which a card of the chat opens (entry 35); gradus serves it at an address
   of its own whose policy sandboxes it, in a frame of an opaque origin that
   reaches neither the network nor gradus.
