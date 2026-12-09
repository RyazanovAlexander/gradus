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
was not done. The next free one: of a task — **T46**, raised here by whoever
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

## Current epic — E5. Финиш курса: скорость или доказательство

**Результат.** Курс доходит до финиша — подтверждённой цели. Решено, может ли
курс закончиться с узлами «со слов» и «проверено на глаз» (запись 22), что
делает тьютор, когда ученик говорит «я это знаю», кто и как признаёт финиш
достигнутым, что ученик видит на финише и что с курсом после него. Агент
доводит узкий курс до финиша на настоящей модели.

**Ветка.** `e5-course-finish`, от `e4-long-course`: E3 и E4 ещё не влиты в
`main`. Первый коммит — этот план, дальше коммит на задачу. После слияния
E3 и E4 ветка переносится на `main`.

**Основа.** [docs/DECISIONS.md](docs/DECISIONS.md): записи 3, 11, 22, 29,
32, 33; [docs/DESIGN.md](docs/DESIGN.md): «Core loop», «State»,
«Verification»; [draft/mockup/README.md](draft/mockup/README.md): «The
course's page», «The states of a node», «What is open» 2, 12;
[AGENTS.md](AGENTS.md): «Do not hard-code pedagogy». Сейчас финиш только
нарисован — карточка на странице курса; в журнале, проекции и промпте его
нет.

**Не входит.** IDE в браузере — следующий эпик
([run/EPICS.md](run/EPICS.md)). Повторение по расписанию — запись 11 его
отвергает. Архив и удаление курса («What is open» 3). Несколько наборов.
Долги D7, D10, D11 — по своим строкам.

**Риски.**

- Финиш, который признаёт модель, может прийти рано — или не прийти: тесты
  этого не поймают, нужна проба (T45).
- Правило «финиш только с узлами, подтверждёнными делом», записанное в код,
  — педагогика в коде (AGENTS.md); решение T41 должно провести границу
  между состоянием, которое держит gradus, и выбором модели.
- Сравнение экранов с макетом (`tools/screens`) ведёт свой тьютор: ему
  нужно дойти до финиша, это работа T44.
- Открытие урока уже тратит 6–7 из 8 вызовов инструментов (D11); вызов,
  который и закрывает урок, и признаёт финиш, может упереться в предел.

**Решено владельцем (2026-12-09).**

- Запись 22 и то, что с курсом после финиша, решает первая задача: агент
  раскладывает варианты с рекомендацией, владелец решает при чтении.
- Экран финиша — сначала кадр в макете, согласованный владельцем, потом
  стройка и сравнение со снимком, как у других экранов.
- Проба — новый узкий курс на 3–5 узлов: агент сам, через HTTP API gradus,
  на Claude Code в dev container, доводит его до финиша.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T41 | Решение: финиш курса, «я это знаю» и курс после финиша | агент, читаю я | да | — |
| [ ] | T42 | Финиш в макете | я + агент | да | T41 |
| [ ] | T43 | Финиш: инструмент, журнал, проекция, промпт | агент | да | T41 |
| [ ] | T44 | Экран финиша | агент | да | T42, T43 |
| [ ] | T45 | Проба: узкий курс до финиша на настоящей модели | агент | да | T43, T44 |

**Почему такой порядок.**

- T41 первая: пока запись 22 Deferred, финиш не строят (запись 32). Что
  такое финиш, кто его признаёт и что после него — одно решение, одно
  ревью, до кода и до рисунка.
- T42 после T41: кадр рисует то, что решено, — состояния узлов на финише и
  что после него. Макет — то, с чем сравниваются экраны.
- T43 после T41, параллельно с T42 по смыслу: ядро от рисунка не зависит.
- T44 после T42 и T43: экран ложится на согласованный кадр и готовое ядро.
- T45 последняя: проба на готовом пути, как T32 и T40.

### Задачи

#### T41. Решение: финиш курса, «я это знаю» и курс после финиша

**Цель.** Запись 22 решена; решено, кто и как признаёт финиш, что журнал
об этом пишет, что видит ученик и что с курсом после финиша.

**Сделать.** Варианты с примерами на курсе к собеседованию и рекомендацией:

- может ли курс дойти до финиша с узлами «со слов» и «проверено на глаз» —
  доказательство первым, скорость, выбор ученика в цели курса;
- «я это знаю»: что делает тьютор — отметка `said`, короткая проверка
  уроком, выбор модели — и что из этого промпт, а что код;
- кто признаёт финиш — модель инструментом, gradus по состоянию
  маршрута, ученик кнопкой, их сочетание; что это в журнале (вызов
  инструмента, как `change_route`, или новый тип записи) и в проекции;
  триггер вызова модели, если он нужен (запись 7, «Core loop»);
- что ученик видит на финише: состояния узлов, что подтверждено делом,
  что со слов; где — страница курса, чат;
- курс после финиша: закрыт и только читается; новая цель на том же
  курсе; дальше по тому же маршруту; что с `draft_goal` после финиша.

Решение владельца — записью DECISIONS.md: запись 22 из Deferred, новая
запись или поправка к 32; DESIGN.md: «Core loop», «State»; README макета:
«What is open» 2 и 12 — что решено, что остаётся кадру T42.

**Как проверить.** Владелец читает решение построчно. `just check` зелёный.

**Разделы.** DECISIONS.md: записи 3, 7, 22, 29, 32, 33; DESIGN.md: «Core
loop», «State», «Verification»; README макета: «The course's page», «The
states of a node», «What is open» 2, 12; AGENTS.md: «Do not hard-code
pedagogy».

**Решить при планировании.** Если решение даёт больше одного ревью кода —
как делится T43.

#### T42. Финиш в макете

**Цель.** Финиш нарисован в макете и согласован владельцем: с ним
сравнивается экран T44.

**Сделать.** Кадр финиша в холсте макета (`draft/mockup/*.dc.html`) по
решению T41: страница курса на финише — состояния узлов, итог, что
дальше; если решение так велит — карточка в чате. README макета: экран в
«The screens», «What is open» 12 — финиш нарисован. Как открывается макет —
`draft/mockup/README.md`, «How to open it».

**Как проверить.** Владелец открывает макет и согласует кадр. Тесты
рантайма макета и `just check` зелёные.

**Разделы.** README макета: «The course's page», «The states of a node»,
«The look», «What is open» 12; запись T41; DECISIONS.md: записи 23, 26.

**Мой шаг.** Посмотреть кадр, поправить или согласовать.

#### T43. Финиш: инструмент, журнал, проекция, промпт

**Цель.** Курс доходит до финиша так, как решено в T41: журнал это пишет,
проекция знает, модель видит в ходе gradus с маршрутом.

**Сделать.** По T41: инструмент финиша или новый тип записи, его схема и
проверка gradus; проекция курса на финише (`internal/route` или свой
пакет); что видит модель после журнала (запись 33); триггер и HTTP, если
они нужны (`internal/tutor`, `internal/server`); строки в
`teacher/route.md` — о финише и «я это знаю», без правил повторения и без
порядка тем. Страница не рисует — это T44.

**Как проверить.** Тесты: финиш пишется и читается из журнала, как решено;
отказ там, где T41 его требует; ход gradus называет финиш; на курсе без
финиша ничего не меняется. `just check` зелёный.

**Разделы.** DECISIONS.md: записи 22, 27, 29, 32, 33 и запись T41;
DESIGN.md: «Core loop», «State».

#### T44. Экран финиша

**Цель.** Ученик видит финиш так, как нарисовано в T42.

**Сделать.** Страница курса на финише и, если решено, карточка в чате —
`web/` по кадру T42; что идёт из сервера; тьютор `tools/screens` доходит
до финиша, и сравнение со снимком включает его экран.

**Как проверить.** Сравнение экранов с макетом — финиш среди них; тесты
интерфейса. `just check` зелёный.

**Разделы.** README макета: экран финиша из T42; DECISIONS.md: записи 24,
26 и запись T41.

#### T45. Проба: узкий курс до финиша на настоящей модели

**Цель.** Курс с узкой целью доходит до финиша на настоящей модели, и
тьютор признаёт его так, как решено в T41.

**Сделать.** Агент сам, через HTTP API gradus, на Claude Code в dev
container: новый курс с целью на 3–5 узлов, от запроса до финиша — с «я это
знаю», с пропуском, с неверным и верным решением. gradus и прокси — на
своих портах, курсы — в scratchpad; курсы владельца в `~/gradus/courses`
только читаются. После каждого вызова — что изменилось в маршруте и
финише, пределы. Правки промпта; что не так у модели — в отчёт и в долг.
Anthropic API — по желанию владельца, с его ключом.

**Как проверить.** Курс дошёл до финиша; что видит ученик — как в T42;
`just check` зелёный.

**Разделы.** DESIGN.md: «Core loop», «Verification»; DECISIONS.md: записи
22, 27, 32 и запись T41; долги D7, D10, D11.

**Мой шаг.** Прочесть отчёт пробы; для API — запустить gradus со своим
ключом, если проба на нём нужна.
