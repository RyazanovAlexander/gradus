THE CONTRACT OF A KIT'S FOLDER

At its top: kit.yaml, kit.svg, prompt.md, teacher.yaml, image/ and example/, all required, and
nothing else. 200 files and 1 MB in all, 256 KB a file, 64 KB each of the four at the top; what is
larger, the build downloads. These four and image/Dockerfile are text in UTF-8, and what the card
shows holds no character that is not seen.

kit.yaml — read strictly: a field not here is a fault. Each {en, ru} has both languages; a value
with ": " or " #" in it, or with a comma within { }, stands in quotes.

id: haskell            # the folder's name: a-z, 0-9 and hyphens, a letter first, 60 at most
name: Haskell          # one line, one for both languages
purpose: {en: "Learn Haskell.", ru: "Изучать Haskell."}   # one line: under the picture of its tile
description: {en: "A few sentences.", ru: "Несколько фраз."}   # the kit's page
categories:            # one or more; the filter of the page of kits
  - id: languages
    name: {en: Programming languages, ru: Языки программирования}
tutor: >-              # English, 2000 characters at most: which courses it serves and the facts a
  Courses on Haskell.  # goal rests on; the list of the kits tells it to you before a goal
examples:              # one to three courses, a request each, one line a word
  - title: {en: "Haskell from scratch", ru: "Haskell с нуля"}
    level: {en: "From scratch", ru: "С нуля"}
    request: {en: "Teach me Haskell.", ru: "Научи меня Haskell."}
    topics: [{en: "types", ru: "типы"}]
hosts:                 # optional: what the build downloads and from which hosts; the card says
  - what: {en: The base, ru: Основа}   # it, or that the kit does not say
    hosts: [registry-1.docker.io, auth.docker.io, production.cloudfront.docker.com]
steps: {Настройки: Settings}   # optional: in English, the `# step:` names that are in Russian
build:                 # optional, for the card; contents a few sentences, the rest a line
  contents: {en: "An IDE and GHC.", ru: "IDE и GHC."}
  time: {en: 5 minutes, ru: 5 минут}
  download: {en: 1 GB, ru: 1 ГБ}
  disk: {en: 3 GB, ru: 3 ГБ}
container:             # each part optional
  relay: [socat, STDIO, "UNIX-CONNECT:/run/ide/ide.sock"]
  codeServer: {settings: /home/coder/data/User/settings.json}
  tmpfs: [/home/coder, /run/ide]
  cache: /cache
  widen: [aslr]

teacher.yaml — what you may run in a lesson. A command is a list of arguments, with no shell: one
that starts with run, then flags of the list, then, with paths: true, paths inside the lesson's
folder. A flag that takes a value ends in "=" and is given as --flag=value. run names a program by
its name in PATH, one of the kit's own among them. reads: true, optional, says that a command only
reads and checks nothing — prints a file or a document —: a verdict that names no other run is marked
judged, not executed. limit is 4m at most.

limit: 1m
commands:
  - run: [runghc]
    flags: [-Wall]
    paths: true
example: [runghc, -Wall, Main.hs]   # a command of the list that exits 0 in example/
A kit that runs nothing has `commands: []` alone: with no limit and no example.

example/ — a lesson's folder as a task of the kit leaves it when solved: its files, which the
command of the example passes in the kit's container. gradus runs it itself once the image of a
confirmed kit is built, each file executable and `cache` as the image leaves it; of a kit that runs
nothing it starts the container.

prompt.md — the subject's part of your prompt in a course on the kit: facts of its toolchain, how
a solution is checked by its commands, what a lesson's folder holds, what the container lacks.

kit.svg — the picture of its tile, 80 high and 130 to 300 wide by its viewBox, with the kit's name
written in it, since the tile shows no other. Shapes, text, groups, gradients, clipPath and mask,
their colours in attributes; no style, script, image or address. It lies on a dark or a light ground.

image/ — the context of the build, wholly the kit's, with a Dockerfile. gradus passes the
arguments LEARNER_UID and LEARNER_GID, the uid and gid the container runs as. Files come with the
mode 0644: a script is made executable by COPY --chmod=0755. `# step: a name` over FROM, RUN, COPY,
ADD or WORKDIR names that step in the build's progress, one name an instruction. Every version is
the kit's choice: gradus checks none. You have no network here: a version or a sum you name is from
your memory, and the build stops on one that does not exist; a base's own package manager gives the
version it has, and what a kit of the list pins is known to build. README.md with README.ru.md,
optional, describe the environment on the kit's page.

The container — started by the image's own ENTRYPOINT or CMD, as LEARNER_UID, and it lives while
that runs. No network at all, no capability, no root and no sudo, set-uid bits without effect; the
root is read-only; written are /workspace, the course's folder, /tmp, the paths of tmpfs, empty at
each start, 256 MB each, from which no program runs, and cache, a volume that stays. Everything a
lesson needs is in the image: compilers, libraries, documentation. 4096 processes, three quarters of
the machine's memory. A command of yours runs in the lesson's folder under /workspace by docker
exec, with the image's ENV and PATH, killed after limit by `timeout` of the image.

The IDE — relay is a command of the image that joins its standard input and output to the socket or
port of the web interface, once for each connection; with none, a lesson has no IDE and the learner
has nothing to write in. codeServer says that it is code-server, whose user's settings.json gradus
writes in the theme of the interface: it lies under a tmpfs, and image/settings.json is what gradus
starts from. code-server opens a second side bar, of the chat of another AI, unless that file has
"workbench.secondarySideBar.defaultVisibility": "hidden" and "chat.disableAIFeatures": true. A .vscode/ in
/workspace has no effect: profiles of launch and paths of tools stand in image/settings.json. Its
terminal and its extensions take their PATH from a login shell, which sets it anew by /etc/profile,
not from the image's ENV: they find a program in /usr/local/bin or /usr/bin, or linked there.
image/start.sh of a kit with code-server copies the settings into the home, a tmpfs, at each start
and opens the socket. Extensions are installed in the build, into a folder of the image.

widen — names that widen the container's boundary, which the card tells the learner:
namespaces, user namespaces and networks of the learner's own inside the container; tun, with it, a
TUN device; aslr, a process may turn off the randomization of its addresses, for sanitizers and gdb;
perf, the hardware's counters of its own processes.
