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
was not done. The next free one: of a task — **T41**, raised here by whoever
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

## Current epic — E4. Курс на месяцы: длинный журнал, даты узлов, целый журнал

**Результат.** Курс живёт неделями: десятки уроков, и вызов модели не
растёт вместе с журналом без предела — контекст длинного курса сокращается
так, как решено в эпике, а журнал остаётся целым и только дописывается.
Модель видит, когда узел последний раз подтверждён, и сама решает, что
повторить. Курс не теряется из-за оборванной последней строки журнала. Агент
проходит на настоящей модели несколько уроков подряд на курсе владельца, и
тьютор меняет маршрут по вердиктам.

**Ветка.** `e4-long-course`, от `e3-first-lesson`: E3 ещё не влит в `main`.
Первый коммит — этот план, дальше коммит на задачу. После слияния E3 ветка
переносится на `main`.

**Основа.** [docs/DESIGN.md](docs/DESIGN.md): «Core loop» 4, «State»,
«Repetition», «Open questions» 5; [docs/DECISIONS.md](docs/DECISIONS.md):
записи 3, 11, 12, 13, 22, 27, 28, 29, 30, 32; долг D5. Замер T32: журнал —
46–63 КБ на урок с одной–тремя проверками, и каждый вызов получает его
целиком, со всеми снимками «Проверить».

**Не входит.** Финиш курса и запись 22 — следующий эпик
([run/EPICS.md](run/EPICS.md)). IDE в браузере — эпик после него.
Повторение по расписанию — запись 11 его отвергает. Промежуточные запуски
ученика — запись 13, Deferred. Даты узлов на странице курса — макет их не
рисует. Долг D4 — по своей строке.

**Риски.**

- Сокращение контекста — это то, что модель перестаёт видеть. Ошибка в нём —
  тьютор, который «забыл» решение ученика или свою же задачу. Тесты этого
  не поймают: нужна проба на длинном курсе (T40).
- Итог урока, если его пишет модель, — ещё один вызов инструмента в пределе
  8 (запись 27), рядом с вердиктом.
- Проба на нескольких уроках подряд расходует квоту подписки владельца.

**Решено владельцем (2026-12-09).**

- Следующий эпик — курс на месяцы: до финиша курса нужно сначала дойти, а
  журнал курса на 30–40 уроков — сотни тысяч токенов в каждом вызове.
  Финиш курса и запись 22 — следующий эпик, IDE в браузере — после него
  (`run/EPICS.md`).
- Пробу проходит агент сам, через HTTP API gradus, на Claude Code в dev
  container; от владельца — только запуск gradus со своим ключом, если нужна
  проба на API.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T36 | Решение: контекст длинного курса и даты узлов | агент, читаю я | да | — |
| [ ] | T37 | Контекст длинного курса | агент | да | T36 |
| [ ] | T38 | Даты узлов в маршруте | агент | да | T36, T37 |
| [ ] | T39 | Оборванная последняя строка журнала | агент | да | — |
| [ ] | T40 | Проба: несколько уроков подряд на настоящей модели | агент | да | T37, T38, T39 |

**Почему такой порядок.**

- T36 первая: что модель перестаёт видеть и что получает взамен — решения о
  контракте вызова (записи 29 и 32), а дата узла — тоже то, что входит в
  контекст. Вместе это одно ревью решения, до кода.
- T37 после T36: строит решённое.
- T38 после T37: дата идёт в ход gradus с маршрутом, который собирается там
  же, где T37 сокращает контекст; после неё дата ложится на готовый код, а
  не на меняющийся.
- T39 ни от чего не зависит, но до пробы: длинный курс — больше случаев
  оборванной строки, и курс на месяцы терять дороже.
- T40 последняя: проба на готовом пути, как T18 и T32.

### Задачи

#### T36. Решение: контекст длинного курса и даты узлов

**Цель.** Решено, что модель видит из длинного журнала и что получает вместо
остального, и что такое дата узла. Открытый вопрос 5 DESIGN.md о длинном
журнале закрыт; предложение записи 11 о дате узла принято или отвергнуто.

**Сделать.** Замер: размер контекста вызова — символы и оценка токенов — на
журналах проб T32 и на синтетическом курсе в 30 уроков; что в нём весит —
снимки «Проверить», теория и задачи уроков, файлы `write_file`, вывод
`run`. Обзор вариантов сокращения:

- механическое: gradus заменяет старое строкой — снимок путём и вердиктом,
  файлы задачи путями и размерами;
- окно: последние N уроков целиком, раньше — как решено;
- итог урока от модели — инструмент или поле `give_verdict`, и его место в
  пределе 8 вызовов;
- их сочетание; когда сокращать — всегда или по размеру.

Для каждого — что теряет модель, что она может перечитать (`read_file` в
`workspace/`), сколько кода, что в журнале: журнал не меняется, сокращается
только контекст. Дата узла: какая — последний вердикт «верно» запуском,
любой вердикт, последнее открытие урока; как её видит модель в ходе gradus
с маршрутом. Решение владельца — записью DECISIONS.md, новой или к записям
11 и 32; DESIGN.md: «Open questions» 5, «Repetition», «State».

**Как проверить.** Владелец читает решение построчно. `just check` зелёный.

**Разделы.** DESIGN.md: «Core loop», «State», «Repetition», «Open
questions» 5; DECISIONS.md: записи 3, 11, 12, 27, 29, 32.

**Решить при планировании.** Как получить синтетический длинный курс —
журналы проб, размноженные, или сгенерированные; с каким пределом
контекста считать — Claude Code, API Anthropic.

#### T37. Контекст длинного курса

**Цель.** Вызов на длинном курсе укладывается в то, что решено в T36;
журнал не меняется.

**Сделать.** Сокращение контекста по T36 там, где запрос собирается из
журнала (`internal/tutor`), и в `gradus mcp`, если решение его касается.
Если итог урока пишет модель — инструмент, его схема, строка в
`teacher/route.md`. Тесты на длинном синтетическом журнале: что уходит
модели, что остаётся, каждый вызов инструмента по-прежнему со своим
результатом (запись 27).

**Как проверить.** Тесты: размер запроса на длинном журнале — в пределах
решения; последние уроки — целиком; старые — как решено. `just check`
зелёный.

**Разделы.** DECISIONS.md: записи 12, 27, 29, 32 и запись T36; DESIGN.md:
«Open questions» 5.

#### T38. Даты узлов в маршруте

**Цель.** Модель видит, когда узел последний раз подтверждён, и сама
решает, что повторить (запись 11): данные для её решения, не правило.

**Сделать.** Дата узла по T36 — в проекции маршрута и уроков
(`internal/route`, `internal/lesson`) и в ходе gradus с маршрутом; строка в
`teacher/route.md`, если так решит T36, без правил повторения. Страница
курса дат не рисует: макет их не рисует.

**Как проверить.** Тесты проекции: дата появляется по вердикту, как решено,
и не меняется от `said` и пропуска, если так решено; ход gradus её
называет. `just check` зелёный.

**Разделы.** DECISIONS.md: записи 3, 11, 32 и запись T36; DESIGN.md:
«Repetition», «State».

#### T39. Оборванная последняя строка журнала

**Цель.** Курс, чей журнал оборвался на последней строке, открывается, и
ничего в журнале не переписано (долг D5).

**Сделать.** Решение и код: как строгое чтение журнала откладывает
оборванную последнюю строку, не удаляя её (append-only), и что делает
следующая запись — например, начинается с перевода строки; что видит
ученик и что пишет лог gradus. Решение — к записи 28 или 30. Строка D5
удаляется. Сначала тест, который без правки падает.

**Как проверить.** Тесты: журнал с оборванной последней строкой
открывается, новая запись после неё читается, оборванная остаётся в файле;
испорченная строка не в конце — по-прежнему отказ. `just check` зелёный.

**Разделы.** DECISIONS.md: записи 12, 28, 30; долг D5.

**Решить при планировании.** Не нарушает ли «append-only» перевод строки,
дописанный за оборванной; говорит ли gradus ученику, что последнее событие
потеряно.

#### T40. Проба: несколько уроков подряд на настоящей модели

**Цель.** Курс владельца — конкурентность в Go к собеседованию Staff — идёт
урок за уроком, и тьютор ведёт его так, как владелец ждёт: меняет маршрут
по вердиктам, возвращается к узлам, где нужно, и вызов не растёт с журналом
без предела.

**Сделать.** Агент проходит сам, через HTTP API gradus, на Claude Code в dev
container: пять–шесть уроков подряд, с верными и неверными решениями, с
пропуском и с вопросом в чате посреди урока. После каждого вызова — журнал:
размер контекста, изменения маршрута, вердикты, пределы. Правки промпта; что
не так у модели или провайдера — в отчёт и в долг. Anthropic API — по
желанию владельца, с его ключом.

**Как проверить.** Журнал читается; размер вызовов к концу пробы — в
пределах T36; маршрут менялся по вердиктам; `just check` зелёный.

**Разделы.** DESIGN.md: «Core loop», «Verification»; DECISIONS.md: записи
3, 6, 11, 27, 32 и запись T36; долг D7.

**Мой шаг.** Прочесть отчёт пробы; для API — запустить gradus со своим
ключом, если проба на нём нужна.
