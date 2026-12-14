# RUN.md — work plan of gradus

What gradus is and what it has still to decide —
[docs/DESIGN.md](docs/DESIGN.md); why — [docs/DECISIONS.md](docs/DECISIONS.md);
how every task ends — [AGENTS.md](AGENTS.md), "Finishing a task". This file is
the plan: small tasks, one at a time, each reviewed by the owner. Only the
current epic is in detail.

| What | Where |
|---|---|
| The current epic: its description, its table of tasks, their bodies | here, "Current epic" |
| Epics for later | [run/EPICS.md](run/EPICS.md) |
| Open tasks outside an epic | [run/TASKS.md](run/TASKS.md) |
| Debt: what was put off on purpose | [run/DEBT.md](run/DEBT.md) |
| Done epics and done tasks | the archives, [docs/plan/](docs/plan/README.md) |

Each file of `run/` opens with its own rules. There is no file of questions to
the owner: rule 3 says where a question goes.

**Language.** The rules and the tables of `run/` are in English, for the
session. The current epic — its description, its table and the bodies of its
tasks —, the bodies of `run/TASKS.md` and the archives are in Russian: the
owner writes them and reads them line by line.

## Rules

One task — one session: the next task starts after `/clear` or in a new
session, in the dev container. Its prompt is written by the session before:
the report of a task, and of the planning of an epic, ends with the prompt of
the next task, in Russian, ready to paste. It opens with «Выполни задачу T01
из RUN.md» and adds only what the plan does not hold yet: the branch, what the
owner decided in the session that the body does not say, what to look at
first. It does not retell the body. The last task of an epic writes no such
prompt: the next epic is the owner's choice ("Epics").

1. **Do only the named task.** Touch the files of other tasks only where it
   requires. One departure: the session first closes the findings on the
   previous task, as step 8 of "Finishing a task" in [AGENTS.md](AGENTS.md)
   says, and reports them apart from its own task.
2. **Read first:** [AGENTS.md](AGENTS.md) and the documents it names; the task
   — in "Current epic", or only its own body of `run/TASKS.md`, whose opening
   says how —; the sections and the entries the task cites. From
   `run/DEBT.md` take only the rows the task names and those `grep -n` finds
   by the paths it changes. Never read an archive whole: take the task cited.
3. **Never guess.** A conflict with the documents, or something missing: stop
   and ask in the session. What is still open when the task ends is a row or
   an entry, not text left in the task:
   - an open question of the design — [docs/DESIGN.md](docs/DESIGN.md), "Open
     questions";
   - a decision that waits for the owner — an entry of
     [docs/DECISIONS.md](docs/DECISIONS.md) with the status Proposed or
     Deferred;
   - what was put off on purpose — a row of [run/DEBT.md](run/DEBT.md);
   - anything else the owner has to answer — the report, under what is still
     open.
4. **A task is one review:** about 30–60 minutes of the owner's reading. A
   larger one: propose a split before starting.
5. **End as [AGENTS.md](AGENTS.md), "Finishing a task", says:** the checks,
   the review, no commit, the report.
6. **Close the task in the plan,** in the same change:
   - a task of an epic — its row: `[ ]` → `[x]`. A task outside an epic has
     no row: it is open while its body is in `run/TASKS.md`;
   - append «Сделано (дата)» to its body: what was done, how it was checked,
     what the review found or why there was none — a few lines;
   - move the body verbatim, relative links fixed, to the archive: a task of
     an epic — to `docs/plan/E<n>.md`; a task outside an epic — from
     `run/TASKS.md` to `docs/plan/TASKS.md`. The body does not stay behind: a
     search by its heading finds one body. The shape of an archive —
     [docs/plan/README.md](docs/plan/README.md).

**Statuses** of a row of the epic's table. `[ ]` not started; `[x]` done, the
executor marks it; `[-]` not done — the owner's decision, the body gets «Не
делаем (дата)» with the reason; `[?]` deferred — the owner's decision, the
body gets «Отложено (дата)» with the reason and when to return. A task that
fails the owner's review returns to `[ ]`, and its body comes back from the
archive with what to fix.

A task outside an epic keeps the same in its body: one the owner will not do
leaves for the archive with «Не делаем (дата)»; a deferred one stays in
`run/TASKS.md` with «Отложено (дата)»; one that fails the review comes back
there from the archive.

**Who.** «агент» — the agent does it, the owner reviews; «агент, читаю я» —
texts the owner reads line by line; «я + агент» — the owner does some of the
steps: decisions, sign-ins, the settings of GitHub and of the services.

**Plan.** «да» — plan mode first: the task needs decisions the documents do
not have, or may be larger than one review (rule 4); «—» — run at once.

**Epic.** The heading `## Current epic — E1. <название>`, then, in Russian:
«Результат», «Ветка», «Основа»; as needed «Не входит», «Риски», «Решено владельцем
(дата)»; the table of tasks; «Почему такой порядок»; the bodies of the tasks.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|

**Task body.** The heading `#### T01. <название>`, then, in Russian: «Цель»,
«Сделать», «Как проверить», «Разделы»; as needed «Не делать», «Решить при
планировании», «Мой шаг», «Риски»; from planning «Почему», «Решено владельцем
(дата)»; when done «Сделано (дата)» (rule 6). «Разделы» names what the task
rests on: sections of the documents, entries of the log, rows of the debt. A
task outside an epic has no row, so its body opens with what the row would
hold: «Кто», «План» and, if any, «Зависит от».

**Numbers.** Tasks are `T01`, epics `E1`, rows of the debt `D1`. Each kind
counts on its own, and a number is never reused, not even that of a task that
was not done. The next free one: of a task — **T66**, raised here by whoever
writes a task down; of an epic and of a row of the debt — in the opening of
its file. No program checks the numbers: the files' rules hold them.

**Citations.** A decision is «entry 20», a section is its document and its
heading, a row of the debt is «D3», a task is «T03». The number of a task, of
an epic or of a row of the debt stands only here, in `run/` and in
`docs/plan/`: code, comments and the other documents may name this file and
its rules, never such a number. To find a task:
`grep -n '^#### T03\.' RUN.md run/TASKS.md docs/plan/*.md`.

## Epics

- **The current epic** is the section below: its tasks in detail, run one at a
  time.
- **The next epic.** Once every task of the current one is closed — `[x]` or,
  by the owner's decision, `[-]` or `[?]` —, the owner picks the next from
  [run/EPICS.md](run/EPICS.md) and splits it with the agent, in plan mode,
  into tasks of one review each. Its description, its table and the bodies go
  below, and its row leaves `run/EPICS.md`.
- **A branch per epic.** The session that plans an epic makes its branch,
  `e<n>-<slug>`, and names it in the epic's description. The plan of the epic
  is the first commit on it, and each task is one commit more: the task with
  its closing in the plan (rule 6), made when the owner says so (AGENTS.md,
  "Finishing a task", step 6). A fix of the findings on the previous task
  (rule 1) is a commit of its own. The epic leaves its branch by one pull
  request.
- **A done epic** goes to `docs/plan/E<n>.md`. The bodies of its done tasks
  are there already (rule 6); its description, its table of tasks and the
  bodies of the tasks `[-]` move verbatim, relative links fixed, as
  [docs/plan/README.md](docs/plan/README.md) lays the archive out. «Этот
  файл» and «правило N» in what was moved mean this file as it was then.
- **What stays open.** The body of a task `[?]` moves to `run/TASKS.md` with
  its number, opened by «Кто», «План» and «Зависит от» of its row: a deferred
  task stays in the plan. The debt stays in `run/`. Until the next epic the
  section below reads "none" and names the last done one.

## Current epic — E8. Замечания к интерфейсу

**Результат.** Интерфейс, построенный к E7, исправлен по замечаниям
владельца. Владелец даёт замечания по одному, и каждое становится задачей
этого эпика. Первое замечание: панель больше не держит «Недавние» —
список курсов есть только на «Мои курсы», `/courses`.

**Ветка.** `e8-remarks`, от `main` после слияния PR #13 (E7). Первый
коммит — этот план, дальше по коммиту на задачу.

**Основа.** [docs/DECISIONS.md](docs/DECISIONS.md): записи 25, 26 и 36.
[README макета](draft/mockup/README.md): «The rail and the panel»,
«Наборы» — `Kits.dc.html` и `Kit.dc.html`, «What the owner decided».
Архив [docs/plan/E7.md](docs/plan/E7.md): T55 и T57. Если замечание
расходится с решением или с согласованной доской, сначала правятся
решение и кадр макета, потом код.

**Решено владельцем (2026-12-13).**

- Задачи идут последовательно: одна задача — одна сессия, без режима
  оркестратора. Отчёт задачи заканчивается промптом следующей задачи
  для новой сессии. Ветка у эпика одна.
- Каждое следующее замечание владельца дописывается в эпик задачей
  (T59 и дальше). Эпик закрывается, когда владелец так скажет.
- «Недавние» в панели не нужны: список дублирует страницу «Мои курсы».

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T58 | Убрать «Недавние» из панели | агент | — | — |
| [x] | T59 | Картинка набора вместо текста «go» на плитке | я + агент | да | — |
| [x] | T60 | Схема среды и «Что запускает тьютор» на странице набора | я + агент | да | — |
| [x] | T61 | Вид графа маршрута на странице курса | я + агент | да | — |
| [x] | T62 | Урок без рельса gradus | агент | — | — |
| [x] | T63 | Markdown тьютора, урок в трёх областях и шаги задачи | я + агент | да | — |
| [x] | T64 | Подсветка кода и «Скопировать» в блоках кода | я + агент | да | T63 |
| [ ] | T65 | Пути файлов урока в тексте тьютора открывают их в IDE | я + агент | да | T64 |

**Почему такой порядок.** Задачи идут в том порядке, в каком владелец
даёт замечания.

#### T65. Пути файлов урока в тексте тьютора открывают их в IDE

**Цель.** Код в строке, который называет файл или папку урока
(`01-pprof-cpu`, `NOTES.md`, `wordfreq.go`), — ссылка: клик
показывает этот файл или папку в IDE урока.

**Почему.** Вопрос владельца 2026-12-14 после T64: «можно ли сделать
такие вещи как 01-pprof-cpu кликабельны… этот текст означает название
папки в VSCode. Можно ли сделать так чтобы при клике на этот текст
кликалась папка в VSCode?».

**Что уже известно (проба 2026-12-14).** code-server 4.149.1 в
контейнере курса держит сокет своего CLI, `/tmp/vscode-ipc-*.sock`, —
им встроенный терминал открывает файлы в открытом окне.
`docker exec … VSCODE_IPC_HOOK_CLI=<сокет> code-server -r
/workspace/01-pprof-cpu/wordfreq.go` открыл файл в живой IDE урока, и
Explorer сам раскрыл его папку — расширение не нужно. Папку так не
показать: `-r` с папкой сменил бы рабочую область окна (перезагрузка
IDE). Для папки нужно своё маленькое расширение gradus в образе
(команда `revealInExplorer` по сигналу gradus) или другой ход.

**Сделать.**

- Сначала решение и варианты на странице в Claude Artifacts: какой код в
  строке — ссылка, как он выглядит (до и под указателем), что делает клик
  на странице урока и вне её. До выбора владельца ни решение, ни макет,
  ни код не меняются.
- Потом, как в T58–T64: решение — запись 35 (IDE урока, образ, мост к
  code-server), при надобности запись 24; README макета и доски с такими
  путями; код — сервер (открыть путь урока в IDE курса), `Markdown.tsx`
  или `Code.tsx`, `Lesson.tsx`, тесты, `tools/screens/screens.mjs`
  и его `docker`.

**Решить при планировании.**

- Что ссылка: только код в строке, чей текст — существующий путь в папке
  урока или в `workspace/` курса (по списку файлов, без угадывания по
  виду); `wordfreq` — имя пакета, не путь, и ссылкой не становится.
- Папка: своё расширение gradus в образе (новая часть образа, его хеш и
  пересборка, запись 35) или без него — только файлы; что делать с папкой
  тогда.
- Клик на странице урока: переключить главную область на IDE и открыть.
  Вне её (чат курса, карточки): вести на урок с IDE или не делать ссылкой.
  IDE не запущена или образа нет: что видит ученик.
- Как сервер зовёт code-server: `docker exec` от uid ученика (как мост
  `/ide/`), поиск сокета CLI, путь только внутри `/workspace`, без
  `..` и ссылок наружу; какой это маршрут API.
- Как это держат доски и сравнение экранов (`docker` сравнения).

**Как проверить.** `just check` зелёный. `just run -port 8160`: в уроке
«CPU-профиль из бенчмарка…» клик по `01-pprof-cpu` и по `NOTES.md` в
области «Урок», во вкладке «Задачи» и в чате панели показывает их в IDE.

**Разделы.** DECISIONS.md: запись 35 (IDE урока, образ, `docker exec`,
мост `/ide/`), запись 24 (Markdown тьютора, решение 2026-12-14 о блоках
кода), запись 32 (папка урока). AGENTS.md: «Keep the execution boundary»,
«Ask before adding a dependency». README макета: «The lesson with the
IDE». Архив [docs/plan/E8.md](docs/plan/E8.md): T63 и T64.

**Мой шаг.** Выбрать, что ссылка, её вид и как быть с папкой; разрешить
расширение в образе, если оно понадобится.

**Не делать.** Не менять того, что модель уже записала в журнал. Не
давать модели команд вне её списка и не трогать настройки IDE урока
(`.vscode/`). Не открывать ничего вне `workspace/` курса.
