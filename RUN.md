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
was not done. The next free one: of a task — **T33**, raised here by whoever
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

## Current epic — E3. Первый урок: от цели до задачи, проверенной запуском

**Результат.** После «Подтвердить и построить маршрут» модель строит маршрут
курса к подтверждённой цели, и у курса появляется страница по
[draft/mockup/CourseHome.dc.html](draft/mockup/CourseHome.dc.html): граф тем
и «Продолжить урок». Урок — немного теории и задача в `workspace/` курса;
ученик решает её руками и нажимает «Проверить». Модель проверяет решение,
где можно, запуском — для Go `go test -race` — только командами из списка
учителя, и даёт вердикт с меткой, запуском он получен или на глаз. Всё, что
случилось, — в журнале; маршрут — проекция журнала. Владелец проходит путь от
цели до первого проверенного урока на своём курсе.

**Ветка.** `e3-first-lesson`, от `main`: E2 влит. Первый коммит — этот план,
дальше коммит на задачу.

**Основа.** [draft/mockup/README.md](draft/mockup/README.md): «The course's
page», «The states of a node», «A lesson», «What the owner decided», «Where
the documents differ», «What is open» 2, 4, 6, 8, 9, 12;
[docs/DESIGN.md](docs/DESIGN.md): «Principles», «Core loop», «Layer 3 · Tools
and context», «Layer 4 · Disk», «State», «Verification», «Open questions» 5,
7; [docs/DECISIONS.md](docs/DECISIONS.md): записи 2, 5, 6, 7, 9, 10, 12, 13,
14, 19, 22, 27, 28, 29; [AGENTS.md](AGENTS.md): «Do not hard-code
pedagogy», «Keep the execution boundary»; долг D7.

**Решено владельцем (2026-12-08).**

- Следующий эпик — урок целиком: маршрут, урок, задача и проверка запуском,
  а не только маршрут. Без урока в gradus нельзя учиться, а проверка делом —
  смысл продукта.
- Эпик начинается с решений: пока записи, которые макет поставил под
  вопрос, не решены, по ним не строят.

**Не входит.** Повторение и даты узлов. Несколько наборов и выбор набора
моделью. Каталог «Наборы», диалог «Новый курс», «Настройки». Удаление и архив
курса. Контекст: файлы, папка, репозиторий. Достижение финиша курса. Долги
D6, D7, D8 — по своим строкам.

**Риски.**

- Первое решение — где выполняется код ученика. Если владелец выберет
  контейнер набора с IDE в браузере, как в макете, эпик вырастет на образ,
  его выпуск и IDE: тогда план эпика переделывается до кода, а задачи после
  T25 переписываются (правило 3). Решено T25 (2026-12-08), запись 31: машина
  ученика, песочница ОС, свой редактор — план эпика остаётся.
- Без контейнера команды модели идут на машине ученика: список команд,
  граница записи в `workspace/` и песочница ОС — граница безопасности, а не
  педагогики (записи 14, 31). Ошибка в ней — запуск чужой команды или чужого
  кода. Landlock в dev container не проверен: если seccomp Docker его не
  пустит, `run` там отказывает, и нужна правка dev container.
- Проверка — несколько вызовов инструментов в одном вызове модели: предел в 8
  ходов (запись 27) и квота подписки, общая с работой ученика.
- Задача урока, тесты к ней и вердикт пишет модель: ложное «верно» на коде с
  гонкой — та ошибка, которую ученик не увидит (запись 6).

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T25 | Решение: где выполняется код ученика и граница исполнения | агент, читаю я | да | — |
| [ ] | T26 | Решения о маршруте и уроке: контракт, триггеры, вердикт | агент, читаю я | да | T25 |
| [ ] | T27 | Маршрут: инструменты модели, журнал, проекция графа | агент | да | T26 |
| [ ] | T28 | Страница курса с маршрутом и «Мои курсы» | агент | да | T27 |
| [ ] | T29 | Исполнение: `run` по списку учителя и запись в `workspace/` | агент | да | T25, T26 |
| [ ] | T30 | Урок: теория и задача в `workspace/`, экран урока | агент | да | T27, T29 |
| [ ] | T31 | «Проверить» и «Пропустить»: вызов, вердикт, журнал, экран | агент | да | T30 |
| [ ] | T32 | Промпт учителя для маршрута и урока и проба на настоящей модели | я + агент | да | T28, T31 |

**Почему такой порядок.**

- T25 первая: от того, где выполняется код, зависят граница исполнения,
  экран урока (IDE в браузере или свой редактор) и сам объём эпика.
- T26 отдельно от T25: контракт маршрута и урока ложится на любой ответ
  T25, но вердикт и `run` — на его границу. Вместе это больше одного ревью.
- T27 до экранов: страница курса и урок строятся на записях журнала и
  проекции графа, как экран чата строился на вызове (E2).
- T28 после T27: странице нужен граф, но не урок.
- T29 отдельно и до урока: граница исполнения — своё ревью, с тестами на
  отказ, и урок пишет задачу через неё.
- T30 после T27 и T29: урок — узел маршрута, а его задача ложится в
  `workspace/` через границу T29.
- T31 после T30: проверять можно только готовую задачу.
- T32 последняя: промпт пробуют на готовом пути, как T18 в E2.

### Задачи

#### T26. Решения о маршруте и уроке: контракт, триггеры, вердикт

**Цель.** Решено, как модель строит и меняет маршрут, что такое урок, что
вызывает модель в уроке и что записывает вердикт — так, как T12 решила это
для чата.

**Сделать.** Решения записью DECISIONS.md: маршрут — операции модели
(`graph_ops` или иначе) в журнале, граф — их проекция (запись 12), базовый
граф или граф с нуля по цели (запись 2 и макет); состояния узла и откуда
факт — «со слов» и «подтверждено делом» (README макета, «What is open» 6);
урок — инструменты модели для теории и задачи, файлы задачи в
`workspace/`, как задача получает модули вне стандартной библиотеки, когда
песочница ничего не скачивает (запись 31); триггеры «Подтвердить и построить маршрут», «Проверить»,
«Пропустить», вопрос в уроке (запись 7); вердикт и его метка `executed` /
`judged` (записи 5, 6), промежуточные запуски (запись 13); контекст вызова
урока; схемы инструментов. Правки DESIGN.md («Core loop», «State»,
«Verification», «Open questions» 5), README макета.

**Как проверить.** Владелец читает решения построчно. `just check` зелёный.

**Разделы.** README макета: «The course's page», «The states of a node», «A
lesson», «What is open» 2, 4, 6, 12; DESIGN.md: «Core loop», «State»,
«Verification», «Open questions» 5; DECISIONS.md: записи 2, 5, 6, 7, 12,
13, 22, 27, 28, 29, 30; AGENTS.md: «Do not hard-code pedagogy», «Do not
call the LLM outside the agreed triggers»; решение T25.

**Решить при планировании.** Можно ли курсу дойти до финиша с узлами «со
слов» (запись 22) — или это остаётся отложенным.

#### T27. Маршрут: инструменты модели, журнал, проекция графа

**Цель.** «Подтвердить и построить маршрут» вызывает модель, она строит
маршрут инструментами, операции ложатся в журнал, и gradus собирает из них
граф курса.

**Сделать.** По решению T26: схемы инструментов маршрута, их записи в
журнале, проекция графа из журнала (производный файл перестраивается из
журнала, AGENTS.md), триггер на подтверждённую цель, контекст вызова,
инструменты в адаптерах API и в MCP-сервере. Заглушка сверки — по
необходимости.

**Как проверить.** Тесты на подставном провайдере: цель подтверждена —
вызов, операции в журнале, граф из журнала; журнал с неизвестной операцией.
`just check` зелёный.

**Разделы.** Решения T26; DECISIONS.md: записи 12, 27, 28, 29, 30;
AGENTS.md: «The journal is append-only».

#### T28. Страница курса с маршрутом и «Мои курсы»

**Цель.** У курса с маршрутом — своя страница по
[draft/mockup/CourseHome.dc.html](draft/mockup/CourseHome.dc.html), а курсы
находятся через «Мои курсы» по
[draft/mockup/CourseList.dc.html](draft/mockup/CourseList.dc.html). Экраны
сверяются с макетом снимками.

**Сделать.** Страница курса: граф тем, состояния узлов, «Продолжить урок»;
дорога из страницы обратно в чат (README макета, «What is open» 4). «Мои
курсы»: список курсов, пустой список по `Courses.dc.html`. Пункты полосы,
которые сейчас приглушены, — по решению. Сверка в `tools/screens/` с
отклонениями владельца.

**Как проверить.** Сверка снимками в `just check`; руками — курс с
маршрутом от подставного тьютора. `just check` зелёный.

**Разделы.** README макета: «The flow», ««Мои курсы», with courses», «The
course's page», «The states of a node», «What is open» 4, 11, 12;
DECISIONS.md: записи 25, 26.

**Решить при планировании.** Не больше ли это одного ревью: страница курса и
«Мои курсы» — две задачи, если да (правило 4).

#### T29. Исполнение: `run` по списку учителя и запись в `workspace/`

**Цель.** У модели есть инструменты исполнения по решениям T25 и T26:
команды только из списка учителя, запись файлов только внутри
`workspace/` курса, с пределом времени, и каждая команда — в песочнице ОС
(запись 31).

**Сделать.** Первым шагом — проба Landlock ABI 6 и фильтра seccomp в dev
container (seccomp Docker); если отказаны — остановиться и спросить владельца
о правке dev container. `teacher.yaml` со списком команд для Go; инструменты
`run`, `write_file`, `read_file` или их замена по T26 — схемы, исполнение,
отказы, записи в журнале; путь вне `workspace/` для записи и для чтения,
ссылки, команды вне списка — отказ. Песочница по записи 31: окружение
команды — явный короткий список gradus, без унаследованного (ни ключа API,
ни переменных движков), `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOENV=off`; на
Linux — Landlock не ниже ABI 6 (запись — `workspace/`, кэш gradus с его
временными файлами, `/dev/null`; чтение — они же, тулчейн, библиотеки,
`/etc`, свой `/proc`; ни сигналов, ни абстрактных сокетов наружу) и фильтр
seccomp, который не даёт создать сокет, `io_uring` тоже; на macOS —
`sandbox-exec`; где песочницы нет — `run` отказывает. Вызовы — из
`golang.org/x/sys`, который станет прямой зависимостью: спросить владельца.
На движках — через MCP-сервер gradus, запирание записи 27 не ослабевает.
SECURITY.md — если граница уточнится.

**Как проверить.** Тесты отказа: команда вне списка, аргументы, путь
`../` для записи и для чтения, символическая ссылка, превышение времени; код
под `go test`, который пишет вне `workspace/`, читает домашнюю папку, видит
ключ API в окружении, открывает TCP, шлёт UDP, подключается к файлу сокета,
шлёт сигнал наружу; отказ `run` без песочницы и на Landlock ниже ABI 6;
разрешённая команда выполняется, `go test -race` проходит в песочнице.
`just check` зелёный.

**Разделы.** Решения T25 и T26; DECISIONS.md: записи 14, 27, 31; AGENTS.md:
«Keep the execution boundary», «Ask before adding a dependency»;
SECURITY.md.

**Решить при планировании.** Не больше ли это одного ревью: песочница —
отдельная задача, если да (правило 4). Как проверить профиль macOS: CI и dev
container — Linux. Модули вне стандартной библиотеки — если T26 это не
решит (запись 31, «Not decided here»).

#### T30. Урок: теория и задача в `workspace/`, экран урока

**Цель.** «Продолжить урок» вызывает модель, она даёт теорию узла и задачу,
файлы задачи ложатся в `workspace/`, и ученик видит урок по
[draft/mockup/Course.dc.html](draft/mockup/Course.dc.html) — без IDE: ученик
пишет в своём редакторе (запись 31).

**Сделать.** По решениям T25 и T26: инструменты урока, их записи, триггер,
контекст; экран урока — теория, задача, где лежат файлы, чат урока; место
IDE и терминала макета — отклонение, согласовать с владельцем (README макета,
«A lesson»); сверка с макетом с отклонениями владельца.

**Как проверить.** Тесты на подставном провайдере: урок в журнале, файлы в
`workspace/`; сверка снимками. `just check` зелёный.

**Разделы.** Решения T25 и T26; README макета: «A lesson»; DECISIONS.md:
записи 24, 26, 29, 31.

#### T31. «Проверить» и «Пропустить»: вызов, вердикт, журнал, экран

**Цель.** «Проверить» вызывает модель на решение ученика; модель запускает
проверку, где можно, и даёт вердикт с меткой; узел маршрута меняет
состояние. «Пропустить» — по решению T26.

**Сделать.** Триггеры, контекст с решением из `workspace/`, вердикт и его
метка в журнале, промежуточные запуски (запись 13, если T26 её примет),
состояние узла в проекции графа, экран вердикта (в макете не нарисован:
README, «What is open» 12 — отклонение с владельцем).

**Как проверить.** Тесты на подставном провайдере: решение верное, с
гонкой, без запуска — вердикт и метка; «Пропустить». `just check`
зелёный.

**Разделы.** Решения T26; DECISIONS.md: записи 5, 6, 7, 13, 22; DESIGN.md:
«Verification».

#### T32. Промпт учителя для маршрута и урока и проба на настоящей модели

**Цель.** Владелец проходит путь от подтверждённой цели до первого
проверенного урока на своём курсе (конкурентность в Go к собеседованию
Staff), и тьютор ведёт его так, как владелец ждёт.

**Сделать.** Промпт учителя для маршрута и урока — в `teacher/` (запись 9
и решение T25), без зашитой педагогики; строка запуска, а не суждения на
глаз (запись 6). Проба с владельцем на Claude Code и на Anthropic API;
правки промпта; что не так у модели или провайдера — в отчёт и в долг.
Трафик Claude Code — через `just proxy`, как в T18. D7 — по его строке.

**Как проверить.** Владелец доходит до проверенного урока; журнал
читается; вердикт на решении с гонкой — «неверно» и «запуском»; в логе
прокси — только хосты Anthropic. `just check` зелёный.

**Разделы.** DESIGN.md: «Principles», «Core loop», «Verification»;
DECISIONS.md: записи 3, 6, 9, 27; AGENTS.md: «Do not hard-code pedagogy»;
долг D7.

**Мой шаг.** Пройти путь на своём курсе, на Claude Code и на Anthropic API.
