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
was not done. The next free one: of a task — **T58**, raised here by whoever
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

## Current epic — E7. Наборы

**Результат.** «Наборы» на рейле и в панели ведут на страницу наборов:
плитки наборов, встроенных в gradus, — сейчас одна, «Go». Плитка
открывает набор: для чего он и его описание, что в его среде — образ
контейнера с версиями (Go, gopls, gcc для детектора гонок) и IDE
(code-server с расширением Go), — и что тьютор может запускать
(`teacher/teacher.yaml`). Страница только показывает: курса она не
создаёт, набор выбирает модель.

**Ветка.** `e7-kits`, от `main` после слияния PR #11 и #12. Первый
коммит — этот план, дальше коммит на задачу.

**Основа.** [docs/DECISIONS.md](docs/DECISIONS.md): записи 8, 9 (с
поправками записей 31 и 35: набор — папка в бинарнике), 14, 25, 26, 35.
[README макета](draft/mockup/README.md): «Наборы» — `Kits.dc.html`,
«What the owner decided» → «Kits», «Where the documents differ», «What is
open» 1 и 8. [docs/DESIGN.md](docs/DESIGN.md): «Out of scope for now»,
«Open questions» 7. Сейчас «Наборы» — кнопка, помеченная недоступной
(`web/src/Frame.tsx`); понятия набора в коде нет: есть `teacher/` и файлы
образа `internal/image/files/`, у шагов Dockerfile имена с версиями
(`image.StepNames()`).

**Не входит.** Второй набор, реестр наборов и выбор набора моделью
(«What is open» 8). Сборка образа со страницы набора. Devcontainer как
формат набора: среда набора остаётся Dockerfile'ом в бинарнике (запись
35).

**Решено владельцем (2026-12-13).**

- «Наборы» — страница плиток собранных наборов: образ контейнера, IDE и
  настройки тьютора, из которых модель выбирает набор для нового курса.
  Плитка открывается и показывает, что в наборе, для чего он и его
  описание.
- На странице нет кнопок, которые создают курс: кнопка «Новый курс на
  этом наборе» уходит («What is open» 1, рекомендация README принята).
- Ветка эпика — от `main`, после того как другая сессия слила свою ветку.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T54 | Решение: страница наборов | агент, читаю я | да | — |
| [ ] | T55 | Наборы в макете | я + агент | да | T54 |
| [ ] | T56 | Набор в бинарнике и `/api/kits` | агент | да | T54 |
| [ ] | T57 | Экран «Наборы» и открытый набор | агент | да | T55, T56 |

**Почему такой порядок.**

- T54 первая: пока запись 8 числит каталог отвергнутым, его не строят
  (AGENTS.md, «Do not reintroduce rejected options»). Что такое набор в
  бинарнике и что из него показывается — одно решение, до рисунка и до
  кода.
- T55 после T54: кадр рисует решённое. С ним сравнивается экран T57.
- T56 после T54, параллельно с T55: данные набора от рисунка не зависят.
- T57 последняя: экран ложится на согласованный кадр и на `/api/kits`.

#### T54. Решение: страница наборов

**Цель.** Запись 36 в DECISIONS.md: страница «Наборы» строится, и что она
показывает.

**Сделать.**

- Запись 36: страница, которая только показывает наборы, встроенные в
  бинарник, — не «a teacher catalog with a launcher and a reverse proxy»
  записи 8. Что изменилось: набор — папка в бинарнике (записи 31 и 35),
  нет ни запуска, ни прокси, ни загрузки. Кнопка «Новый курс на этом
  наборе» отвергнута: набор выбирает модель.
- Что такое набор в бинарнике сейчас: `teacher/` и файлы образа
  `internal/image/files/`. Где лежит его описание — имя, для чего,
  описание. Версии — из одного источника, имён шагов Dockerfile
  (`image.StepNames()`), не вторым списком.
- Что показывает открытый набор: описание и назначение; среда — образ и
  версии; IDE; команды тьютора (`teacher.Commands`, с пределом времени);
  состояние образа — собран или нет, по `/api/environment`, без кнопки
  сборки.
- Где открытый набор: отдельная страница `/kits/{id}` или раскрытая
  плитка.
- Закрыть: строку вступления DECISIONS.md «Still in question: entry 8, for
  the catalogue of kits…»; DESIGN.md — «Out of scope for now», «Open
  questions» 7; README макета — строку «Where the documents differ» о
  каталоге и «What is open» 1.

**Как проверить.** Владелец читает запись 36. `just check` зелёный.

**Разделы.** DECISIONS.md: записи 8, 9, 25, 26, 31, 35. README макета:
«Наборы» — `Kits.dc.html`, «Kits», «Where the documents differ», «What is
open» 1 и 8.

**Решить при планировании.**

- Открытый набор — отдельная страница или раскрытая плитка. Рекомендация:
  страница `/kits/{id}` — ссылка на неё живёт, «Назад» браузера работает,
  как у страницы курса.
- Где описание набора. Рекомендация: файл набора в `teacher/`, рядом с
  `teacher.yaml`, встроенный в бинарник.
- Показывать ли состояние образа.

#### T55. Наборы в макете

**Цель.** Кадры «Наборы» и открытого набора, согласованные владельцем: с
ними сравниваются экраны T57.

**Сделать.** По записи 36, в `draft/mockup/`:

- `Kits.dc.html`: без кнопки «Новый курс на этом наборе», плитка
  открывает набор;
- новая доска открытого набора, например `Kit.dc.html`; в `canvas.json` —
  её `boards` и `order`, под «Каталог наборов»;
- README макета: «The files», «Наборы», «What is open» — что нарисовано и
  что решено.

**Как проверить.** Владелец открывает кадры в рантайме макета (`just
mockup`) и согласовывает. `just check` зелёный: тесты рантайма макета.

**Разделы.** README макета: «Наборы» — `Kits.dc.html`, «The look».
DECISIONS.md: записи 26, 36.

**Мой шаг.** Согласовать кадры.

#### T56. Набор в бинарнике и `/api/kits`

**Цель.** Сервер отдаёт наборы и открытый набор из того, что встроено в
бинарник.

**Сделать.**

- Описание набора по записи 36 и его разбор со строгой проверкой, как
  `teacher.ReadList` разбирает `teacher.yaml`.
- `GET /api/kits` — плитки наборов; `GET /api/kits/{id}` — набор:
  описание, среда из `image.StepNames()`, команды из `teacher.Commands`;
  неизвестный набор — 404. Маршруты — в `internal/server`, как
  `routeEnvironment`, ответы через `writeJSON` и `writeError`.
- Тесты Go: разбор описания, ответы, 404, что версии берутся из
  Dockerfile.

**Как проверить.** `just check` зелёный. На `just run` —
`curl 127.0.0.1:8158/api/kits` и `/api/kits/go`.

**Разделы.** Запись 36. `teacher/run.go`, `internal/image/image.go`,
`internal/server/environment.go`, `internal/server/courses.go`.

#### T57. Экран «Наборы» и открытый набор

**Цель.** «Наборы» на рейле и в панели — ссылка на страницу наборов;
плитка открывает набор.

**Сделать.**

- Сервер: страницы наборов (`/kits` и, если так решит T54, `/kits/{id}`)
  отдают `index.html`, как `/courses`.
- `web/src`: экраны в `paths.ts` и `App.tsx`; клиент наборов в `api.ts` с
  проверкой формы ответа, как `listCourses`; в `Frame.tsx` «Наборы»
  становится ссылкой с `aria-current`, как «Мои курсы».
- Тесты: `Frame.test.tsx`, `Frame.browser.test.tsx`,
  `Start.browser.test.tsx` — «Наборы» больше не недоступна; тесты страниц
  в Chromium.
- `tools/screens`: сравнение «Наборы» и открытого набора с кадрами T55;
  убрать из всех экранов отступления, которые красят «Наборы» во
  вторичный цвет (`railColour` и цвет пункта в панели): тест сравнения
  требует, чтобы каждое отступление ещё что-то меняло.
- README макета («Built since», отступления сравнения), DESIGN.md,
  AGENTS.md («What this is») — что построено.

**Как проверить.** `just check` зелёный, со сравнением экранов. На `just
run`: «Наборы» → плитка «Go» → открытый набор.

**Разделы.** Запись 36. README макета: «Наборы» — `Kits.dc.html`. Записи
24, 26.
