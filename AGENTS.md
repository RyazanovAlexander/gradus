# Instructions for coding agents

## What this is

`gradus` is a local, single-user AI tutor. An LLM leads a learner through a
subject in short iterations (a little theory, hands-on practice, a check) and
reshapes the learning route as it goes. The first subject is concurrency in Go.

The code of the product has just begun: `cmd/gradus` is the binary and
`internal/server` its HTTP server on 127.0.0.1, which serves the interface
from the binary (`just run`), lists, creates, reads and deletes the
courses — a deletion interrupts the call of the model, removes the
course's container and erases its folder whole —, takes the
learner's messages, «Продолжить урок», «Проверить», «Пропустить», a kit of
the tutor's confirmed by its card and a failure of its build or its example
given to the tutor, at `/api/courses/{id}/kit/failure`, and the finish confirmed, streams what happens in a course over SSE and gives the
kits, those built into the binary and the learner's own, at `/api/kits` and their pages at `/kits`, with
the description of a kit's environment in HTML at `/kits/{id}/environment`,
sandboxed by a policy of its own, and shows a kit of the learner's own at
`/api/kits/{id}/confirmation` and takes its confirmation, which builds it,
at `/api/kits/{id}/confirm`, and puts the version a draft replaced back at
`/api/kits/{id}/previous`, and deletes the kit whole at `/api/kits/{id}`, what
its dialog says at `/api/kits/{id}/deletion`, and gives the files of a draft the tutor showed at
`/api/courses/{id}/kit/{tool}` and takes its confirmation, which calls the
model and builds the kit, at `/api/courses/{id}/kit`, and
lists the paths of a course's workspace its environment shows and shows one
there, at `/api/courses/{id}/paths` and `/api/courses/{id}/show`, naming no
IDE, and serves the pages the tutor wrote for its lessons at `/pages/{id}/{seq}`,
each sandboxed by a policy of its own, and reads and changes the learner's
settings at `/api/settings`, and gives each page and its own words the
learner reads in the language of them, and each page in their theme;
all of it only for who brings its token, but the IDE of a course (entry 46);
`internal/token` keeps that, in `token` of the folder of courses, readable by
the learner alone: the address gradus prints holds it, the browser that opened
it once keeps it in a cookie, and `gradus mcp` and a script send it in a
header; `internal/settings` keeps the settings, what the model is called through and the
language and the theme of the interface, in
`settings.json` of the folder of courses, and gives a choice to the tutor
from its next call, and `internal/language` the two languages of the
interface, English and Russian, and `internal/theme` its two themes, dark and
light; `internal/course` keeps the courses, one folder each, which the first action
of a gradus in one takes for it until it ends, another gradus only reading it
(entry 30), and `internal/journal`
the journal of a course, only appended to. `internal/provider` is gradus's
own interface to the model, with a fake provider for the tests in
`internal/provider/fake` and the learner's Claude Code, locked, in
`internal/provider/claudecode`, by default, the learner's Codex, locked, in
`internal/provider/codex`, on what the engines share in
`internal/provider/engine`, and an OpenAI-compatible API in
`internal/provider/openai` and Anthropic's messages in
`internal/provider/anthropic`, on what the adapters of an API share in
`internal/provider/api`: `cmd/gradus` takes the one the settings choose,
or for one run its flags.
`internal/widget` holds the tools of the chat, `internal/route` the
course's route — `change_route` and the graph as a projection of the
journal —, `internal/lesson` the lesson — `start_lesson`, its folder,
`give_verdict` with its mark, «Проверить» and «Пропустить», and the open
lesson and the verdicts as a projection of the journal —, `internal/finish`
the finish — `propose_finish`, the finish confirmed, which calls no model, and
the finish as a projection of the journal —, `internal/pages` the page of a
lesson — `show_page`, the tutor's own HTML for a mechanism in motion, and the
pages of the lessons as a projection of the journal —, `internal/memory` the
course's memory — `remember`, the tutor's notes by key, and the memory as a
projection of the journal —, `internal/draft` the tools that write a kit of
the learner's own — `read_kit`, with the contract of a kit's folder,
`write_kit`, on the drafts of the course's folder, which `kits` reads and
writes, and `show_kit`, after which gradus keeps the draft's card in the
journal, with the tool's result, the cards shown and confirmed as a
projection of the journal, and a failure of a kit given to the tutor, with the
words it is told in (entry 45) —, all checked against their JSON Schema by
`internal/schema`;
`internal/toolset` builds the tools of a call from the journal, and
`internal/toolserver` is gradus's MCP server of them, which an engine starts
as `gradus mcp` with the course's folder, the call and gradus's own
address, and which runs their calls one at a time, in the order they came;
`internal/workspace` holds the tools of execution — `write_file`,
`read_file`, a long file in pages, and `run` on the course's `workspace/`, with
what the tutor has seen of its files, so that a write replaces no edit of the
learner's it has not (entry 38), and the snapshot of a
lesson's folder that «Проверить» hands in —; `run` runs its command in the
course's container, in gradus or, from `gradus mcp`, through gradus's own
`/api/courses/{id}/run`. A kit is a folder `kits/<id>/` (entry 41), which
the package `kits` embeds, but its example, and reads strictly, gradus
knowing a kit only by that contract: `kit.yaml` describes it for «Наборы»,
in both languages, `kit.svg` is the picture of its tile, `prompt.md` the
subject's part of the prompt, `teacher.yaml` lists what the model may run,
which of it only reads, so that a verdict on it is judged, and the command
of the example, `image/` holds the image of its container, wholly the
kit's, its `Dockerfile` among it, and the description of its environment,
and `example/` a lesson the command of the example passes,
which the tests read from the repository's folder; sixteen kits are built
today, `kits/c/`, `kits/compilers/`, `kits/cpp/`, `kits/cpu/`, `kits/go/`,
`kits/lean/`, `kits/linux/`, `kits/llm/`, `kits/math/`, `kits/networks/`,
`kits/python/`, `kits/rattle/`, `kits/rust/`, `kits/sql/`,
`kits/system-design/` and `kits/typescript/`, and `internal/kittest` gives
the tests a kit of their own, whose image has one program of its own and no
shell. The model chooses a
course's kit in `draft_goal`, from the list of the kits its prompt holds
before the goal, and the course takes the prompt, the commands and the
image of the kit of the goal confirmed last; a course whose goal names no
kit is told so, and has no `run`, no container and no IDE until it has
one. A test with Docker builds the image of a kit, starts its container
and passes its example there: on a change of gradus's code, of the kit of
the tests and of the one its tests run in; on a change of a kit's folder,
of that kit, on a runner of CI of its own; a kit whose `kit.yaml` says
`ci: false` is checked by `just check` alone. The registry of `kits`
gives the kits as they are when asked, a snapshot nothing changes: those
of the binary, and beside them the learner's own
(entry 45), folders of the same contract in `kits/` of the folder of
courses, their ids begun with `own-`, each read anew within its bounds,
no link followed, with the hash of its files or the reason it cannot be
read; one of them is a kit a course may take only while its files are the
very ones the learner confirmed, by the marks of `kits.json` beside
`settings.json`, which the registry alone writes: any other is refused by
the build, the container and `run`, is not offered to the tutor, and the
tutor of its course is told only that it is not confirmed, not readable or
gone. The registry alone changes that folder too: it puts a draft of a
course, once confirmed, in the place of the kit, keeps the version replaced
in `kits/.previous/` until the image of the new one is built, puts it back
on the learner's action, takes a kit deleted out of use by one rename, into
`kits/.removed/`, whose empty folder stays while Docker may hold something of
it, and settles at the start what a gradus stopped in the middle left.
`internal/disk` replaces a file whole, as the settings and the marks are,
writes the files of a kit to the disk, erases a folder whole and locks one
between two graduses.
`internal/docker` is gradus's thin wrapper of the learner's `docker`
program, and `internal/image` the image of each kit's container (entries 35
and 41 of `docs/DECISIONS.md`) — built from the kit's `image/`, wholly the
kit's, with the learner's uid and gid as its arguments, its tag by the
learner's uid, the kit — of the learner's own, with the hash of the folder it
lies in — and the hash of those files, the kit's settings of
code-server in the theme of the interface, and its build on the learner's
action, whose state the server gives at `/api/environment/{kit}`, and
which, once it ends well and no earlier version is kept to be put back,
removes the kit's images of earlier versions,
an image a container was made of kept, and says so in gradus's log, as the
deletion of a kit of the learner's own removes them all, and after which the
images and the caches of the kits the binary once had, whose ids
`kits/retired.go` keeps, leave Docker, and what it holds of a kit of the
learner's own whose folder is gone is named in the log;
`internal/container` the container of a course from the image of its kit,
with what the kit's `container` names, of which gradus requires nothing,
a limit of processes and of memory with no swap, and what widens its
boundary of gradus's short list, by gradus's profile of seccomp, embedded
from Docker's, and a TUN device, only where the kit's `kit.yaml` names it
(entry 44)
— started by the lesson's page at
`/api/courses/{id}/ide`, which gives its state too, as the course's stream
does, or by a command of the model, stopped once no page of the course is
open and no command runs, when a goal names another kit, at the next start or command once another
version of its kit is confirmed, when the course or its kit
is deleted and when gradus stops —, the bridge of `/ide/{id}/{key}/`, by a key gradus's own pages
alone are given (entry 46), on an origin of the course's own, `{id}.localhost` on gradus's port, where nothing
else is (entry 45), to the kit's web interface in it by the kit's relay,
the model's commands in it,
their limit held as the image allows, and, for a kit of code-server, the
theme of its IDE and the show of a file of the lesson in its IDE, by the
socket of code-server's CLI, all by `docker exec`; and the example of a kit of
the learner's own in a container made for it alone, as a course's is.
`internal/example` runs that example (entry 45) — once a build of the kit ends
well, or its image is found there with an example that has not run, and on the
learner's action at `/api/environment/{kit}/example` —, its files in
`.examples/` of the folder of courses while it runs, writes how it ended into
the mark of the kit, which the state of the environment gives, the tile too, and
the tutor is told in a line of one that did not pass, as of a kit whose files are not
those of the last card confirmed in its course, and keeps the end of its
output in memory; and it carries out the deletion of such a kit, its build, its
containers, its images, its cache and its files, and at the start finishes one
that was stopped or that Docker did not answer.
`internal/tutor`
calls the model on the triggers of the chat, on the goal confirmed, on a kit
confirmed by its card and on a lesson asked for, checked or skipped, with the context put together from the
journal, bounded by its lessons on a long course, with the course's memory and
the tutor's summaries of its lessons, gives `search_journal`, which reads the
journal and tells a lesson as that context does, and writes the call into it; its
system prompt is the teacher's, `teacher/prompt.md`, with `teacher/route.md`
and the course's kit's `prompt.md` once the goal is confirmed, and with
`teacher/kit.md` while the call has the tools that write a kit, embedded into
the binary. The interface is an
SPA in `web/`, built by Vite into `web/dist/`, which the Go package `web`
embeds, its words in English and in Russian in `web/src/text/`; for now it
holds the frame of the screens, the start screen, whose request creates a
course, and the chat of a course, which shows the conversation with the tutor
as the course's stream gives it, the tutor's words drawn by their Markdown
with TanStack Markdown, their blocks of code highlighted by TanStack
Highlight, Lean by a definition of gradus's own, and copied by an action of each, its blocks of SVG drawn as
pictures and its formulas in LaTeX by Temml, into MathML, with the cards of the tutor's widgets, of
its lessons, of its verdicts, of its proposals of the finish, of the kits it
wrote and its ready replies, sends the learner's messages and answers,
confirms the course's goal, its finish and a kit, by what the page of the kit
shows, follows the build of that kit and the run of its example on its card, gives a failure
of either to the tutor and puts the kit's earlier version back, and hands a lesson in with
«Проверить» or skips it; the page
of a course with a route, its goal, the block of its lesson with «Продолжить
урок», the graph of its route, with what is known of each node, and at the
finish its card; the lesson, in three areas a menu of icons opens, the
tokens it took beside the menu, as the journal's ends of its calls hold
them, and the share of the subscription Claude Code reports, as in the
chat's header: the
lesson's theory, or its page in a frame of that sandbox, which a card of the
chat opens too, or the IDE of the course's container in an iframe in the
whole main area, or the card of its state in its place — Docker missing,
out of reach, rootless or Podman in its place, or not able to hold the container's limits, the image not built, building or failed, the container
starting or fallen —, which starts the container and builds the image on
the learner's action, and, of a kit of the learner's own that failed, gives the failure to the
tutor and puts its earlier version back, or, of a kit gradus may not use now — of the learner's
own, not confirmed or not to be read, or gone —, the card that says so and leads
to it, a strip over an IDE that runs from the version confirmed earlier; and a panel that hides, with the lesson's tasks, their
steps marked as the tutor's verdict says and «Проверить» under them, and the
chat from the lesson on; in all of it the tutor's code that names a file of
the lesson is a link that shows the file in the IDE;
«Мои курсы», the list of the courses, and with none what a course is,
each card with a menu «…» whose one item deletes the course after a
dialog, as the same menu does on the course's page and in its chat; and
«Наборы», the tiles of the kits built into the binary and of the learner's own,
these with their mark and with what they wait for, or that their example did not pass, and with a menu «…»
that deletes them, filtered by their
categories and by whose they are, the filter in the page's address, with the
action that opens the start screen on the beginning of a request for a new
kit, and the page of a
kit, with whether its image is built and the kit's own description of its
environment, from its `image/` — Markdown drawn as the tutor's words, or
HTML in a frame with no script, dressed in the theme and the colours of the
interface, as the Go kit's diagram of layers is —, and what the tutor may
run as a synopsis, and the page of a kit of the learner's own, a folder of
`kits/` in the folder of courses, which says why gradus cannot read it, or
shows what the learner confirms, each file opened in its place and every word
of the kit as text alone, then builds its image on their action, follows the
build and the run of the example, says how it ended and puts the earlier version back,
with the same menu, whose dialog says what goes with the kit and which courses are on it, and, once it
is deleted, what of it may be in Docker still; and «Настройки», at the bottom of the rail, with the card of
the model: a tile for each provider, the model and the address of an API,
and the cards of the language and of the theme of the interface, dark or
light, whose colours are `web/src/theme.css`'s.
`tools/mockup/` holds the runtime that opens the mockup, with its tests, and
the program in Go that gives the board of the kits the kits of `kits/`;
`tools/licenses/` the check of the npm packages' licenses and of `NOTICE`,
with the license texts kept for packages that ship none, or that npm may not
install here;
`tools/hostlog/` the proxy that logs the hosts an engine reaches, for the
check by hand of entry 27 (`just proxy`);
`tools/screens/` the comparison of the start screen, of «Мои курсы», of the
chat, of the course's page, of the lesson with its IDE, in each state of
the IDE and on a kit of the learner's own that waits or failed, of the finish, of «Наборы», with kits of the learner's own and with none, of
the page of a kit, its image
built and not, of that of a kit of the learner's own, one whose build failed too, of the dialog that deletes one, of the card of a kit in the chat of a
course and of a lesson, of the places where the learner waits for the tutor, and of «Настройки», with the mockup by snapshots, in Russian, with a tutor of its
own that answers in the mockup's words and widgets, builds its route, opens
lessons and checks them by a run, opens its lesson and proposes the finish, and holds its call where the learner waits,
and a `docker` of its own that answers as a Docker in the state a screen
draws and gives the board's workbench in place of the live IDE, which
leaves what differs in `.screens/`; its `token.mjs` brings gradus's token with
a request and gives it to a browser. The design is in `docs/`, the work plan in
`RUN.md`, the interface mockup the owner agreed in `draft/mockup/`.

## Read first

1. `docs/DESIGN.md` — goal, principles, core loop, architecture, stack, open
   questions.
2. `docs/DECISIONS.md` — what was decided, why, and what was rejected.
3. `docs/QUALITY.md` — the checks, CI and the services behind the badges: what
   each one holds and where its result is read.
4. `RUN.md` — the work plan: the rules of a task, the current epic and its
   tasks. The files of `run/` and the archives `docs/plan/` are not read
   whole: `RUN.md` says what a task takes from them.
5. `draft/mockup/README.md` — the interface mockup: its screens, what the
   owner decided with it, and where the documents above still differ from it.
   A task that meets such a difference stops and asks. The files of the
   canvas beside it, `*.dc.html`, are read only by a task on the interface.

## Rules

- **Do not reintroduce rejected options.** `docs/DECISIONS.md` lists them. If
  you think one should come back, say so and explain what changed; do not just
  build it.
- **Respect the status of each decision.** "Accepted" is settled. "Proposed" is
  the default direction but needs the owner's confirmation before it is built
  as a fixed part of the system. "Deferred" means do not design it yet.
- **No server, no multi-user, no accounts.** Everything runs on the learner's
  machine. Nothing leaves it but the call to the model the learner chose:
  through their own Claude Code or Codex, under their subscription, or
  through an API with their key; a local model leaves nothing. An engine is
  started with its telemetry, error reports and updates switched off
  (`docs/DECISIONS.md`, entry 27). One written exception: the build of the
  image of a course's container, on the learner's action, fetches programs,
  not the learner's data, from the hosts the file of the course's kit names,
  and from no other; gradus has no hosts of its own there (entries 35 and
  41). A kit of the learner's own names its hosts itself, and gradus does
  not check them: the card the learner confirms the kit by says so (entry
  45).
- **Never handle the learner's credentials.** gradus offers no sign-in to
  claude.ai and does not read, store or pass on the credentials of Claude or
  of another engine: the files of `~/.claude` and `~/.codex`, the keychain,
  `CLAUDE_CODE_OAUTH_TOKEN`, the output of `claude setup-token`. It passes
  the engine `HOME` and `CLAUDE_CONFIG_DIR` unchanged, so that the engine
  finds its own sign-in, and never reads what lies behind them. The learner
  signs in to the unmodified engine by its vendor's own flow.
- **Do not hard-code pedagogy.** Code handles state, safety and execution. The
  model decides what to teach next, how to verify, and when to revisit. Do not
  add fixed schedules, fixed task formats or fixed scoring rules.
- **Do not call the LLM outside the agreed triggers.** No calls on file save or
  on a timer, nor when a build ends or fails: a failure of a kit of the
  learner's own goes to the tutor by the learner's action alone (entry 45).
- **Nothing of a kit of the learner's own is built, run or put into a prompt
  before the learner confirms its very files**, by the hash of its whole
  folder; the mark of it lies outside the kit's folder, and gradus alone
  writes it, on the learner's action. A file changed asks for it again
  (entry 45). The one exception is the draft of a course, which its own
  tutor reads. A replacement of a kit writes the mark last, and erases no
  files the learner never confirmed.
- **The journal is append-only.** Never rewrite or delete entries in a
  course's `state/journal.jsonl`. Derived files are rebuilt from it.
  Deleting a course, which erases its folder whole after the learner
  confirms it, is the end of the course, not an edit of its journal (entry
  37).
- **Keep the execution boundary.** Commands the model runs must come from the
  allowlist of the course's kit — of a kit of the learner's own, which the
  model may have written, the list the learner confirmed —; the tools that
  write a kit write only in its draft in the course's folder, which no
  container mounts (entry 45); `write_file` writes only inside the course's
  `workspace/`, and no setting of the IDE — nothing under `.vscode/`, no
  `*.code-workspace`; the container of a kit of code-server has an empty
  folder, read-only, over the workspace's `.vscode/`, whose settings start
  programs by themselves (entry 35); every command runs in the course's container — no
  network, no capability, a read-only root, nothing of the learner's home or
  environment passed in —, by `docker exec`, as the learner's uid, with its
  limit of time held as the image allows — inside it by `timeout` where the
  image has `timeout` and `sh`, else by stopping the container once the
  limit has passed —; with no container it does not run
  (`docs/DECISIONS.md`, entries 35 and 41). Every course's container has a
  limit of processes and of memory, with no swap, and starts only on a
  Docker that says it holds the first two; with no limit of swap it starts,
  and gradus says so (entry 44). On Podman and on a rootless Docker none
  starts (entry 35). A kit widens
  its boundary only by a name of gradus's short list, which its `kit.yaml`
  gives — user namespaces of the learner's own, the randomization of a
  process's addresses turned off by itself and the hardware's counters
  of the container's own processes, by gradus's profile of seccomp, a
  TUN device — (entry 44), never by a capability or by a
  network. The boundary is gradus's, by the flags
  the container starts with, never a part of the kit's image, which is
  wholly the kit's and of which gradus requires nothing (entry 41).
  An engine runs with none of its own tools, only gradus's, in a directory of
  gradus's own; if it shows, or the model uses, any other tool, MCP server
  or plugin than entry 27 accepts, the call is stopped.
- **Ask before adding a dependency.** The harness is meant to stay thin.
- **Exact versions only.** No `latest`, floating tags or ranges. Images are
  pinned by tag and digest, actions by SHA with the version beside it, a
  downloaded archive by version and a sha256 written beside it. A tool that Go
  or npm fetches at an exact version — `go install` or `go run` of
  `module@version`, `npm install` of `package@version` — needs no sha256 here:
  the Go checksum database and the registry's hash vouch for it.
- **gradus's token is said in one place.** It is in its file and in the address
  gradus prints at its start, given to a browser as its cookie, and in no other line, log, journal, answer,
  argument of a process or environment of an engine (entry 46). A new route of
  gradus's own is behind it, as every one is.
- **No secrets in the repository.** A learner's API key comes from an
  environment variable gradus names, never from a committed file, and gradus
  passes it to its adapter explicitly; an engine is given none.
- **Comments in code are in English only.** A label of the interface is
  described by what it means, not quoted: "the action that continues the
  lesson", not the label itself. Russian stays in the strings of the
  interface, in the tests of those strings and in the documents that already
  hold it.

## Finishing a task

Every task ends the same way, whatever its size.

1. **Work in the dev container.** It has the tools of the checks at the
   versions CI uses. A session outside it says so in its report and names every
   check it could not run.
2. **Code comes with its tests.** A change of behaviour adds or changes tests
   in the same change. A bug fix starts with a test that fails without the fix.
   Codecov holds a pull request to 90 % of its changed lines.
3. **Run `just check`** and end with it green: the build of the interface;
   for Go and for the interface, lint and formatting, the tests — Go's with
   the race detector — and known vulnerabilities; the licenses of the Go
   packages; the tests of the mockup's runtime; and the comparison of the
   screens with the mockup. What can run locally runs first: CI
   confirms, it does not find.
4. **Then `/code-review high`, one round.** Fix what it finds and do not rerun
   it; after the fixes run `just check` again and end with it green. A small
   change — a typo, a comment, a raised version — may skip the review.
   `/code-review` is a Claude Code command: an agent that cannot run it stops
   and asks the owner to run it.
5. **Close the task in the plan.** A task of `RUN.md` or of `run/TASKS.md` is
   closed there and its body moves to the archive, in the same change:
   `RUN.md`, rule 6. What it leaves open goes where rule 3 there says.
6. **Do not commit or push** unless the owner says so: the owner reviews first.
7. **Report** to the owner, shortly, in the language the owner writes in: what
   was done, which files, how to check it, what the review found or why there
   was none, what is still open. It ends with the prompt of the next task,
   for a new session: `RUN.md`, "Rules", says what it holds.
8. **Before the next task, close the findings on the previous one.** SonarCloud
   sees merged code: its verdict is in
   [New Code](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus).
   CodeQL and Scorecard:
   `gh api --paginate 'repos/RyazanovAlexander/gradus/code-scanning/alerts?state=open'`.
   Fix in code first. "False positive" is the last resort, with the reason in
   words. Never skip a finding silently. Report these fixes apart from the
   task, so that the owner can commit them separately.

   Some findings no change of code closes: Scorecard also judges the
   repository itself — its age, how many people review, a badge it has not
   applied for. Do not fix around such a finding and do not dismiss it: name
   it in the report once, with the reason, and go on. The owner dismisses it on
   GitHub, and a dismissed alert is no longer open.

## When a decision changes

Update `docs/DECISIONS.md` (add or amend an entry, keep the rejected option and
the reason) and `docs/DESIGN.md` in the same change.
